package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// patchPrefs sends PATCH /api/channels/{id}/me with a raw JSON body and returns the status and decoded answer.
func patchPrefs(t *testing.T, srv *httptest.Server, token, chID string, body map[string]any) (int, models.ChannelPrefs) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodPatch, srv.URL+"/api/channels/"+chID+"/me", token, jsonBody(t, body)))
	var p models.ChannelPrefs
	if resp.StatusCode == http.StatusOK {
		decodeJSON(t, resp, &p)
	} else {
		resp.Body.Close()
	}
	return resp.StatusCode, p
}

func mustUnmarshal(t *testing.T, raw []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
}

// listedChannel returns the caller's own view of a channel from GET /api/channels.
func listedChannel(t *testing.T, srv *httptest.Server, token, chID string) api.ChannelResponse {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels", token, nil))
	for _, c := range decodeItems[api.ChannelResponse](t, resp) {
		if c.ID == chID {
			return c
		}
	}
	t.Fatalf("channel %s is not in the list", chID)
	return api.ChannelResponse{}
}

func prefsFixture(t *testing.T) (srv *httptest.Server, st *store.Store, tokA, tokB, chID string, idA string) {
	t.Helper()
	srv, st, cleanup := setupWhisperTestServer(t)
	t.Cleanup(cleanup)
	tokA = registerAndLogin(t, srv, "prefs_alice", "Password123!")
	tokB = registerAndLogin(t, srv, "prefs_bob", "Password123!")
	b := getUser(t, srv, tokB)
	chID = createGroupChannel(t, srv, tokA, "room", b.ID)
	return srv, st, tokA, tokB, chID, getUser(t, srv, tokA).ID
}

func TestChannelPrefs_MuteValidationAndList(t *testing.T) {
	t.Parallel()
	srv, _, tokA, tokB, chID, _ := prefsFixture(t)

	until := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	code, p := patchPrefs(t, srv, tokA, chID, map[string]any{"muted_until": until.Format(time.RFC3339)})
	if code != http.StatusOK || p.MutedUntil == nil || !p.MutedUntil.Equal(until) {
		t.Fatalf("mute = %d %+v, want 200 until %v", code, p, until)
	}
	if got := listedChannel(t, srv, tokA, chID); got.MutedUntil == nil || !got.MutedUntil.Equal(until) {
		t.Errorf("list muted_until = %v, want %v", got.MutedUntil, until)
	}
	// Per user: the other member is not muted.
	if got := listedChannel(t, srv, tokB, chID); got.MutedUntil != nil {
		t.Errorf("bob sees alice's mute: %v", got.MutedUntil)
	}

	// Always, then unmute with null.
	code, p = patchPrefs(t, srv, tokA, chID, map[string]any{"muted_until": "9999-12-31T23:59:59Z"})
	if code != http.StatusOK || p.MutedUntil == nil || !p.MutedUntil.Equal(models.MuteForever) {
		t.Fatalf("mute always = %d %+v", code, p)
	}
	code, p = patchPrefs(t, srv, tokA, chID, map[string]any{"muted_until": nil})
	if code != http.StatusOK || p.MutedUntil != nil {
		t.Fatalf("unmute = %d %+v", code, p)
	}

	for name, body := range map[string]map[string]any{
		"past time":      {"muted_until": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)},
		"not a time":     {"muted_until": "tomorrow"},
		"a number":       {"muted_until": 5},
		"empty":          {},
		"pin and archive": {"pinned": true, "archived": true},
		"order below 1":  {"pin_order": 0},
	} {
		if code, _ := patchPrefs(t, srv, tokA, chID, body); code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, code)
		}
	}
}

func TestChannelPrefs_OnlyMembersCanChangeThem(t *testing.T) {
	t.Parallel()
	srv, _, _, _, chID, _ := prefsFixture(t)
	tokE := registerAndLogin(t, srv, "prefs_eve", "Password123!")
	if code, _ := patchPrefs(t, srv, tokE, chID, map[string]any{"archived": true}); code != http.StatusNotFound && code != http.StatusForbidden {
		t.Errorf("non-member status = %d, want 403/404", code)
	}
	resp := mustDo(t, newJSONReq(t, http.MethodPatch, srv.URL+"/api/channels/"+chID+"/me", "", jsonBody(t, map[string]any{"archived": true})))
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("anonymous status = %d, want 401", resp.StatusCode)
	}
}

func TestChannelPrefs_PinOrderLimitAndReorder(t *testing.T) {
	t.Parallel()
	srv, _, tokA, _, first, _ := prefsFixture(t)

	ids := []string{first}
	for i := 1; i < models.MaxPinnedChats+1; i++ {
		ids = append(ids, createGroupChannel(t, srv, tokA, "room-"+string(rune('a'+i))))
	}
	for i := 0; i < models.MaxPinnedChats; i++ {
		code, p := patchPrefs(t, srv, tokA, ids[i], map[string]any{"pinned": true})
		if code != http.StatusOK || !p.Pinned || p.PinOrder != i+1 {
			t.Fatalf("pin %d = %d %+v, want order %d", i, code, p, i+1)
		}
	}
	// The 11th is refused with a conflict, and pinning one that is already pinned is not "another" pin.
	if code, _ := patchPrefs(t, srv, tokA, ids[models.MaxPinnedChats], map[string]any{"pinned": true}); code != http.StatusConflict {
		t.Errorf("11th pin status = %d, want 409", code)
	}
	if code, _ := patchPrefs(t, srv, tokA, ids[0], map[string]any{"pinned": true}); code != http.StatusOK {
		t.Errorf("re-pin status = %d, want 200", code)
	}

	// Move the last pinned chat to the top with the reorder endpoint.
	order := []string{ids[9], ids[0], ids[1]}
	resp := mustDo(t, newJSONReq(t, http.MethodPut, srv.URL+"/api/channels/pins/order", tokA, jsonBody(t, api.PinOrderRequest{ChannelIDs: order})))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reorder status = %d", resp.StatusCode)
	}
	resp.Body.Close()
	want := map[string]int{ids[9]: 1, ids[0]: 2, ids[1]: 3, ids[2]: 4, ids[8]: 10}
	for id, pos := range want {
		if got := listedChannel(t, srv, tokA, id); !got.Pinned || got.PinOrder != pos {
			t.Errorf("channel %s: pinned=%v order=%d, want %d", id, got.Pinned, got.PinOrder, pos)
		}
	}
	// An unpinned chat in the list is refused, and so is an empty list.
	for _, bad := range [][]string{{ids[10]}, {}, {ids[0], ids[0]}} {
		resp := mustDo(t, newJSONReq(t, http.MethodPut, srv.URL+"/api/channels/pins/order", tokA, jsonBody(t, api.PinOrderRequest{ChannelIDs: bad})))
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("reorder %v status = %d, want 400", bad, resp.StatusCode)
		}
	}

	// Unpinning frees a slot and clears the order.
	code, p := patchPrefs(t, srv, tokA, ids[9], map[string]any{"pinned": false})
	if code != http.StatusOK || p.Pinned || p.PinOrder != 0 {
		t.Fatalf("unpin = %d %+v", code, p)
	}
	if code, _ := patchPrefs(t, srv, tokA, ids[10], map[string]any{"pinned": true}); code != http.StatusOK {
		t.Errorf("pin after a free slot status = %d, want 200", code)
	}
	// An order for an unpinned chat makes no sense.
	if code, _ := patchPrefs(t, srv, tokA, ids[9], map[string]any{"pin_order": 2}); code != http.StatusBadRequest {
		t.Errorf("order of an unpinned chat status = %d, want 400", code)
	}
}

func TestChannelPrefs_ArchiveUnpinsAndNewMessageBringsItBack(t *testing.T) {
	t.Parallel()
	srv, st, tokA, tokB, chID, idA := prefsFixture(t)
	idB := getUser(t, srv, tokB).ID

	if code, _ := patchPrefs(t, srv, tokA, chID, map[string]any{"pinned": true}); code != http.StatusOK {
		t.Fatal("pin failed")
	}
	code, p := patchPrefs(t, srv, tokA, chID, map[string]any{"archived": true})
	if code != http.StatusOK || !p.Archived || p.Pinned || p.PinOrder != 0 {
		t.Fatalf("archive = %d %+v, want archived and unpinned", code, p)
	}
	if code, _ := patchPrefs(t, srv, tokA, chID, map[string]any{"pinned": true}); code != http.StatusBadRequest {
		t.Errorf("pinning an archived chat status = %d, want 400", code)
	}
	// Bob archives too, but mutes: his stays archived.
	patchPrefs(t, srv, tokB, chID, map[string]any{"archived": true})
	patchPrefs(t, srv, tokB, chID, map[string]any{"muted_until": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)})

	wsURL := "ws" + srv.URL[4:] + "/ws"
	devA := dialUser(t, wsURL, tokA)
	devB := dialUser(t, wsURL, tokB)

	nonce, ct := sealForChannel(t, st, chID, "hello")
	if err := st.SaveMessage(&models.Message{
		ID: store.NewMessageID(), ChannelID: chID, SenderID: idB, Type: models.MessageTypeText,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}

	ev := userRead(t, devA, "channel_prefs")
	var got models.ChannelPrefs
	mustUnmarshal(t, ev, &got)
	if got.ChannelID != chID || got.Archived {
		t.Errorf("event = %+v, want chat %s back in the main list", got, chID)
	}
	if listedChannel(t, srv, tokA, chID).Archived {
		t.Error("alice's chat is still archived after a new message")
	}
	if !listedChannel(t, srv, tokB, chID).Archived {
		t.Error("bob's muted chat came back")
	}
	_ = devB
	_ = idA

	// Once bob unmutes, the next message brings it back for him as well.
	patchPrefs(t, srv, tokB, chID, map[string]any{"muted_until": nil})
	if err := st.SaveMessage(&models.Message{
		ID: store.NewMessageID(), ChannelID: chID, SenderID: idA, Type: models.MessageTypeText,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if listedChannel(t, srv, tokB, chID).Archived {
		t.Error("bob's unmuted chat stayed archived")
	}
}

func TestChannelPrefs_WorkOnAMirroredChannelAndSyncToOtherDevices(t *testing.T) {
	t.Parallel()
	srv, st, tokA, _, chID, _ := prefsFixture(t)
	ch, err := st.GetChannel(chID)
	if err != nil {
		t.Fatal(err)
	}
	ch.FedDomain, ch.FedConvID = "other.example", chID
	if err := st.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}

	wsURL := "ws" + srv.URL[4:] + "/ws"
	phone := dialUser(t, wsURL, tokA)
	if code, _ := patchPrefs(t, srv, tokA, chID, map[string]any{"pinned": true}); code != http.StatusOK {
		t.Fatalf("pin on a mirrored channel status = %d", code)
	}
	var ev models.ChannelPrefs
	mustUnmarshal(t, userRead(t, phone, "channel_prefs"), &ev)
	if ev.ChannelID != chID || !ev.Pinned || ev.PinOrder != 1 {
		t.Errorf("other device got %+v, want the chat pinned at 1", ev)
	}
	if got := listedChannel(t, srv, tokA, chID); got.FederatedDomain != "other.example" || !got.Pinned {
		t.Errorf("mirrored channel list entry = %+v", got)
	}
}

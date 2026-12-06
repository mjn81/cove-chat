package tests

// Saved Messages: every user's private, single-member chat of kind "saved". It is created lazily by
// POST /api/me/saved, is a real channel (key, history, prefs) and must stay private and local: nobody can be added,
// invited, joined, explored, shared with another server or handed to a bot.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// savedChat calls POST /api/me/saved and returns the status and the chat.
func savedChat(t *testing.T, srv *httptest.Server, token string) (int, api.ChannelResponse) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodPost, srv.URL+"/api/me/saved", token, nil))
	var ch api.ChannelResponse
	if resp.StatusCode < 300 {
		decodeJSON(t, resp, &ch)
	} else {
		resp.Body.Close()
	}
	return resp.StatusCode, ch
}

func savedStatus(t *testing.T, srv *httptest.Server, method, path, token string, body any) int {
	t.Helper()
	var req *http.Request
	if body != nil {
		req = newJSONReq(t, method, srv.URL+path, token, jsonBody(t, body))
	} else {
		req = newJSONReq(t, method, srv.URL+path, token, nil)
	}
	resp := mustDo(t, req)
	resp.Body.Close()
	return resp.StatusCode
}

func TestSavedMessages_CreatedLazilyAndIdempotent(t *testing.T) {
	t.Parallel()
	srv, _, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tok := registerAndLogin(t, srv, "saved_alice", "Password123!")

	// Nothing exists before first use.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels", tok, nil))
	if items := decodeItems[api.ChannelResponse](t, resp); len(items) != 0 {
		t.Fatalf("channels before first use = %d, want 0", len(items))
	}

	code, first := savedChat(t, srv, tok)
	if code != http.StatusCreated {
		t.Fatalf("first call = %d, want 201", code)
	}
	if first.Kind != models.ChannelKindSaved || first.InviteLink != "" || !first.Pinned || first.PinOrder != 1 {
		t.Fatalf("saved chat = %+v, want kind saved, no invite link, pinned at 1", first)
	}
	if len(first.Members) != 1 || first.UserRole != models.RoleOwner {
		t.Fatalf("saved chat members = %v role %d, want only the owner", first.Members, first.UserRole)
	}
	code, again := savedChat(t, srv, tok)
	if code != http.StatusOK || again.ID != first.ID {
		t.Fatalf("second call = %d id %s, want 200 and %s", code, again.ID, first.ID)
	}

	// It is a normal member of the channel list, and a different user gets a different chat.
	if got := listedChannel(t, srv, tok, first.ID); got.Kind != models.ChannelKindSaved {
		t.Errorf("listed kind = %q", got.Kind)
	}
	tokB := registerAndLogin(t, srv, "saved_bob", "Password123!")
	if code, other := savedChat(t, srv, tokB); code != http.StatusCreated || other.ID == first.ID {
		t.Errorf("bob's chat = %d %s, want his own", code, other.ID)
	}
	// Bob cannot read alice's chat, and the user can unpin theirs; calling again does not pin it back.
	if c := savedStatus(t, srv, http.MethodGet, "/api/channels/"+first.ID, tokB, nil); c != http.StatusNotFound {
		t.Errorf("bob reading alice's saved chat = %d, want 404", c)
	}
	if c, _ := patchPrefs(t, srv, tok, first.ID, map[string]any{"pinned": false}); c != http.StatusOK {
		t.Fatalf("unpin = %d", c)
	}
	if _, third := savedChat(t, srv, tok); third.Pinned {
		t.Error("an existing saved chat was pinned again")
	}
}

func TestSavedMessages_ConcurrentCreationMakesOneChat(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tok := registerAndLogin(t, srv, "saved_race", "Password123!")
	// A pinned chat the new one must be placed above.
	other := createGroupChannel(t, srv, tok, "other")
	if c, _ := patchPrefs(t, srv, tok, other, map[string]any{"pinned": true}); c != http.StatusOK {
		t.Fatalf("pin = %d", c)
	}

	const n = 12
	var wg sync.WaitGroup
	codes := make([]int, n)
	ids := make([]string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := newJSONReq(t, http.MethodPost, srv.URL+"/api/me/saved", tok, nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return
			}
			codes[i] = resp.StatusCode
			var ch api.ChannelResponse
			decodeJSON(t, resp, &ch)
			ids[i] = ch.ID
		}()
	}
	wg.Wait()

	created := 0
	for i := range codes {
		if codes[i] == http.StatusCreated {
			created++
		} else if codes[i] != http.StatusOK {
			t.Fatalf("call %d = %d", i, codes[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("call %d returned %s, call 0 %s", i, ids[i], ids[0])
		}
	}
	if created != 1 {
		t.Errorf("%d calls created the chat, want exactly 1", created)
	}
	members, err := st.GetChannelMembers(ids[0])
	if err != nil || len(members) != 1 {
		t.Fatalf("members = %d (%v), want 1", len(members), err)
	}
	if got := listedChannel(t, srv, tok, ids[0]); !got.Pinned || got.PinOrder != 1 {
		t.Errorf("saved chat pin = %v/%d, want pinned at the top", got.Pinned, got.PinOrder)
	}
	if got := listedChannel(t, srv, tok, other); !got.Pinned || got.PinOrder != 2 {
		t.Errorf("earlier pin = %v/%d, want moved to 2", got.Pinned, got.PinOrder)
	}
}

func TestSavedMessages_Guards(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tokA := registerAndLogin(t, srv, "guard_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "guard_bob", "Password123!")
	bob := getUser(t, srv, tokB)
	alice := getUser(t, srv, tokA)
	_, saved := savedChat(t, srv, tokA)
	id := saved.ID

	// Nobody can be added, neither by the owner nor by a stranger.
	for _, tok := range []string{tokA, tokB} {
		if c := savedStatus(t, srv, http.MethodPost, "/api/channels/"+id+"/members", tok, map[string]any{"user_ids": []string{bob.ID}}); c != http.StatusForbidden && c != http.StatusNotFound {
			t.Errorf("add member = %d, want 403/404", c)
		}
	}
	if c := savedStatus(t, srv, http.MethodPost, "/api/channels/"+id+"/members", tokA, map[string]any{"user_ids": []string{bob.ID}}); c != http.StatusForbidden {
		t.Errorf("owner adding a member = %d, want 403", c)
	}
	if err := st.AddMemberToChannel(id, bob.ID, models.RoleMember); err == nil {
		t.Error("the store let a second member into a saved chat")
	}
	if members, _ := st.GetChannelMembers(id); len(members) != 1 {
		t.Errorf("members = %d, want 1", len(members))
	}

	// No invite link exists, can be made or resolved; joining by id or by an empty link fails.
	if c := savedStatus(t, srv, http.MethodPost, "/api/channels/"+id+"/invite/regenerate", tokA, nil); c != http.StatusForbidden {
		t.Errorf("regenerate invite = %d, want 403", c)
	}
	for _, link := range []string{id, "-", "%20"} {
		if c := savedStatus(t, srv, http.MethodPost, "/api/join/"+link, tokB, nil); c != http.StatusNotFound {
			t.Errorf("join %q = %d, want 404", link, c)
		}
		if c := savedStatus(t, srv, http.MethodGet, "/api/join/"+link, tokB, nil); c != http.StatusNotFound {
			t.Errorf("preview %q = %d, want 404", link, c)
		}
	}
	if c := savedStatus(t, srv, http.MethodPost, "/api/join/"+id, tokA, nil); c != http.StatusNotFound {
		t.Errorf("owner joining by id = %d, want 404", c)
	}
	if _, err := st.GetChannelByInviteLink(""); err == nil {
		t.Error("an empty invite link resolved to a channel")
	}

	// Not in explore, not even when searched for.
	for _, path := range []string{"/api/channels/explore", "/api/channels/explore?q=saved"} {
		resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+path, tokB, nil))
		for _, c := range decodeItems[api.ExploreChannelResponse](t, resp) {
			if c.ID == id {
				t.Errorf("%s lists the saved chat", path)
			}
		}
	}
	// A saved chat made public by a direct store edit still does not show up.
	ch, _ := st.GetChannel(id)
	ch.IsPrivate = false
	if err := st.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/explore", tokB, nil))
	for _, c := range decodeItems[api.ExploreChannelResponse](t, resp) {
		if c.ID == id {
			t.Error("explore lists a saved chat that is marked public")
		}
	}
	if c := savedStatus(t, srv, http.MethodPost, "/api/join/"+id, tokB, nil); c != http.StatusNotFound {
		t.Errorf("join of a public-marked saved chat = %d, want 404", c)
	}

	// Fixed title and privacy, no leaving, no role changes, no deletion; clearing is allowed.
	for name, body := range map[string]map[string]any{
		"rename":   {"name": "mine"},
		"public":   {"is_private": false},
		"avatar":   {"avatar_id": "x"},
		"describe": {"description": "hi"},
	} {
		if c := savedStatus(t, srv, http.MethodPatch, "/api/channels/"+id, tokA, body); c != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", name, c)
		}
	}
	if c := savedStatus(t, srv, http.MethodDelete, "/api/channels/"+id+"/members/"+alice.ID, tokA, nil); c != http.StatusForbidden {
		t.Errorf("leaving = %d, want 403", c)
	}
	if c := savedStatus(t, srv, http.MethodPatch, "/api/channels/"+id+"/members/"+alice.ID, tokA, map[string]any{"role": 0}); c != http.StatusForbidden {
		t.Errorf("role change = %d, want 403", c)
	}
	for _, q := range []string{"", "?for_both=true"} {
		if c := savedStatus(t, srv, http.MethodDelete, "/api/channels/"+id+q, tokA, nil); c != http.StatusForbidden {
			t.Errorf("delete%s = %d, want 403", q, c)
		}
	}
	if c := savedStatus(t, srv, http.MethodPost, "/api/channels/"+id+"/clear", tokA, nil); c != http.StatusOK {
		t.Errorf("clear = %d, want 200", c)
	}
	if got := listedChannel(t, srv, tokA, id); got.ID != id {
		t.Error("the cleared saved chat left the list")
	}
}

func TestSavedMessages_DeletedAccountTakesItsChatAway(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tok := registerAndLogin(t, srv, "saved_gone", "Password123!")
	_, saved := savedChat(t, srv, tok)
	if err := st.DeleteUser(getUser(t, srv, tok).ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetChannel(saved.ID); err == nil {
		t.Error("the saved chat of a deleted account is still stored")
	}
}

func TestSavedMessages_StaysLocal(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	_, mirrorID := shareChannel(t, alice, bob, "shared")

	var saved api.ChannelResponse
	if code := alice.do("POST", "/api/me/saved", nil, &saved); code != 201 {
		t.Fatalf("create saved chat: %d", code)
	}
	// Inviting someone from another server is refused.
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+b.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	if code := alice.do("POST", "/api/channels/"+saved.ID+"/members", map[string]any{"user_ids": []string{found.ID}}, nil); code != 403 {
		t.Fatalf("inviting a remote user: %d, want 403", code)
	}
	// Messages saved there never queue anything for a peer.
	queued := a.queued(b.domain)
	alice.send(saved.ID, "a note to myself")
	if got := a.queued(b.domain); got != queued {
		t.Errorf("saving a message queued %d events for the peer", got-queued)
	}
	// A peer that names the chat by its id writes into nothing.
	got := deliver(t, b, a, event(store.FedMessageCreate, saved.ID, wireFrom(bob), "", newMessage(b, mirrorID, "text", "let me in")))
	if len(got) != 1 || !strings.HasPrefix(got[0], "rejected") {
		t.Fatalf("a delivery into the saved chat: %v, want rejected", got)
	}
	if texts := a.texts(saved.ID); len(texts) != 1 || texts[0] != "a note to myself" {
		t.Fatalf("saved chat texts = %q", texts)
	}
	if models.ChannelKindSaved != "saved" || (&models.Channel{Kind: "saved", FedDomain: "x"}).IsFederated() {
		t.Error("a saved chat reports itself as federated")
	}
}

func TestSavedMessages_PublishesShiftedPins(t *testing.T) {
	t.Parallel()
	srv, _, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tok := registerAndLogin(t, srv, "saved_pins", "Password123!")
	other := createGroupChannel(t, srv, tok, "other")
	if c, _ := patchPrefs(t, srv, tok, other, map[string]any{"pinned": true}); c != http.StatusOK {
		t.Fatalf("pin = %d", c)
	}
	// A second device is connected when the first one creates the chat.
	dev := dialUser(t, "ws"+srv.URL[4:]+"/ws", tok)
	_, saved := savedChat(t, srv, tok)

	got := map[string]models.ChannelPrefs{}
	for len(got) < 2 {
		var p models.ChannelPrefs
		mustUnmarshal(t, userRead(t, dev, "channel_prefs"), &p)
		got[p.ChannelID] = p
	}
	if p := got[saved.ID]; !p.Pinned || p.PinOrder != 1 {
		t.Errorf("saved chat prefs event = %+v, want pinned at 1", p)
	}
	if p := got[other]; !p.Pinned || p.PinOrder != 2 {
		t.Errorf("shifted chat prefs event = %+v, want pinned at 2", p)
	}
}

// Clearing the history empties the list's last-message preview too: the chat no longer holds that message.
func TestSavedMessages_ClearDropsLastMessagePreview(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tok := registerAndLogin(t, srv, "clear_alice", "Password123!")
	alice := getUser(t, srv, tok)
	_, saved := savedChat(t, srv, tok)

	nonce, ct := sealForChannel(t, st, saved.ID, "a note")
	if err := st.SaveMessage(&models.Message{
		ID: store.NewMessageID(), ChannelID: saved.ID, SenderID: alice.ID, Type: models.MessageTypeText,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: time.Now().UTC(),
	}); err != nil {
		t.Fatal(err)
	}
	if listedChannel(t, srv, tok, saved.ID).LastMessageID == "" {
		t.Fatal("the saved note is missing from the list preview")
	}
	if c := savedStatus(t, srv, http.MethodPost, "/api/channels/"+saved.ID+"/clear", tok, nil); c != http.StatusOK {
		t.Fatalf("clear = %d, want 200", c)
	}
	if got := listedChannel(t, srv, tok, saved.ID); got.LastMessageID != "" || len(got.LastMessageCiphertext) != 0 {
		t.Errorf("preview after clear = %+v, want none", got.LastMessageID)
	}
}

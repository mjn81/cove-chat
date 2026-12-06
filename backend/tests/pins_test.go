package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"

	"github.com/coder/websocket"
)

func pinCall(t *testing.T, base, method, token, channelID, messageID string) *http.Response {
	t.Helper()
	url := base + "/api/channels/" + channelID + "/pins"
	if messageID != "" {
		url += "/" + messageID
	}
	return mustDo(t, newJSONReq(t, method, url, token, nil))
}

func pinList(t *testing.T, base, token, channelID string) []api.PinnedMessage {
	t.Helper()
	resp := pinCall(t, base, http.MethodGet, token, channelID, "")
	wantStatus(t, resp, http.StatusOK)
	var out api.PinListResponse
	decodeJSON(t, resp, &out)
	return out.Items
}

func TestPins_PermissionsAndSetting(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()

	tokA := registerAndLogin(t, srv, "pin_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "pin_bob", "Password123!")
	tokC := registerAndLogin(t, srv, "pin_carol", "Password123!")
	tokE := registerAndLogin(t, srv, "pin_eve", "Password123!")
	alice, bob, carol := getUser(t, srv, tokA), getUser(t, srv, tokB), getUser(t, srv, tokC)
	befriend(t, st, alice.ID, bob.ID)
	befriend(t, st, alice.ID, carol.ID)
	ch := createGroupChannel(t, srv, tokA, "g", bob.ID, carol.ID)
	if err := st.UpdateMemberRole(ch, carol.ID, models.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	msg := saveTextMessage(t, st, ch, alice.ID)

	// A plain member may not pin by default, the owner and an admin may.
	wantCode(t, pinCall(t, srv.URL, http.MethodPost, tokB, ch, msg), http.StatusForbidden, "forbidden")
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, ch, msg), http.StatusOK)
	wantCode(t, pinCall(t, srv.URL, http.MethodDelete, tokB, ch, msg), http.StatusForbidden, "forbidden")
	wantStatus(t, pinCall(t, srv.URL, http.MethodDelete, tokC, ch, msg), http.StatusOK)
	// Not a member: the chat does not exist for them.
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokE, ch, msg), http.StatusNotFound)
	wantStatus(t, pinCall(t, srv.URL, http.MethodGet, tokE, ch, ""), http.StatusNotFound)

	// Only an admin can switch the setting, and it is reported on the channel.
	patch := func(tok string, on bool) int {
		resp := mustDo(t, newJSONReq(t, http.MethodPatch, srv.URL+"/api/channels/"+ch, tok, jsonBody(t, map[string]any{"members_can_pin": on})))
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := patch(tokB, true); code != http.StatusForbidden {
		t.Fatalf("a member changing the setting = %d, want 403", code)
	}
	if code := patch(tokA, true); code != http.StatusOK {
		t.Fatalf("owner enabling the setting = %d", code)
	}
	getCh := func(tok string) api.ChannelResponse {
		var c api.ChannelResponse
		decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/"+ch, tok, nil)), &c)
		return c
	}
	if c := getCh(tokB); !c.MembersCanPin || !c.CanPin {
		t.Fatalf("member's view with the setting on: members_can_pin=%v can_pin=%v", c.MembersCanPin, c.CanPin)
	}
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokB, ch, msg), http.StatusOK)
	wantStatus(t, pinCall(t, srv.URL, http.MethodDelete, tokB, ch, msg), http.StatusOK)
	if code := patch(tokA, false); code != http.StatusOK {
		t.Fatalf("owner disabling the setting = %d", code)
	}
	if c := getCh(tokB); c.MembersCanPin || c.CanPin {
		t.Fatalf("member's view with the setting off: %+v", c)
	}
	wantCode(t, pinCall(t, srv.URL, http.MethodPost, tokB, ch, msg), http.StatusForbidden, "forbidden")
	if c := getCh(tokC); !c.CanPin {
		t.Fatal("an admin should always be able to pin")
	}

	// A message of another chat or that does not exist cannot be pinned.
	other := createGroupChannel(t, srv, tokA, "other")
	otherMsg := saveTextMessage(t, st, other, alice.ID)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, ch, otherMsg), http.StatusNotFound)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, ch, "no-such-message"), http.StatusNotFound)
}

func TestPins_DirectAndSavedChats(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tokA := registerAndLogin(t, srv, "pd_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "pd_bob", "Password123!")
	alice, bob := getUser(t, srv, tokA), getUser(t, srv, tokB)
	befriend(t, st, alice.ID, bob.ID)

	// Both people of a direct message pin and unpin, whoever sent the message.
	var dm api.ChannelResponse
	resp := mustDo(t, newJSONReq(t, http.MethodPost, srv.URL+"/api/channels", tokA, jsonBody(t, api.CreateChannelRequest{Members: []string{bob.ID}})))
	decodeJSON(t, resp, &dm)
	msg := saveTextMessage(t, st, dm.ID, alice.ID)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokB, dm.ID, msg), http.StatusOK)
	if items := pinList(t, srv.URL, tokA, dm.ID); len(items) != 1 || items[0].PinnedBy != bob.ID || items[0].Message == nil || len(items[0].Message.Ciphertext) == 0 {
		t.Fatalf("pins as alice = %+v", items)
	}
	wantStatus(t, pinCall(t, srv.URL, http.MethodDelete, tokA, dm.ID, msg), http.StatusOK)
	if items := pinList(t, srv.URL, tokB, dm.ID); len(items) != 0 {
		t.Fatalf("pins after unpin = %+v", items)
	}

	// Saved Messages: its owner pins.
	code, saved := savedChat(t, srv, tokA)
	if code != http.StatusCreated {
		t.Fatalf("saved chat = %d", code)
	}
	note := saveTextMessage(t, st, saved.ID, alice.ID)
	if !saved.CanPin {
		t.Error("saved chat should report can_pin")
	}
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, saved.ID, note), http.StatusOK)
	if items := pinList(t, srv.URL, tokA, saved.ID); len(items) != 1 {
		t.Fatalf("saved pins = %+v", items)
	}
	// Nobody else can see or touch it.
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokB, saved.ID, note), http.StatusNotFound)
}

func TestPins_LimitIs50AndConcurrentPinsRespectIt(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	tokA := registerAndLogin(t, srv, "pl_alice", "Password123!")
	alice := getUser(t, srv, tokA)
	ch := createGroupChannel(t, srv, tokA, "g")
	var ids []string
	for range models.MaxPinsPerChat + 5 {
		ids = append(ids, saveTextMessage(t, st, ch, alice.ID))
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for _, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := pinCall(t, srv.URL, http.MethodPost, tokA, ch, id)
			resp.Body.Close()
			mu.Lock()
			codes[resp.StatusCode]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if codes[http.StatusOK] != models.MaxPinsPerChat || codes[http.StatusConflict] != 5 {
		t.Fatalf("status counts = %v, want %d x 200 and 5 x 409", codes, models.MaxPinsPerChat)
	}
	items := pinList(t, srv.URL, tokA, ch)
	if len(items) != models.MaxPinsPerChat {
		t.Fatalf("pins = %d, want %d", len(items), models.MaxPinsPerChat)
	}
	var refused string
	for _, id := range ids {
		pinned := false
		for _, it := range items {
			pinned = pinned || it.MessageID == id
		}
		if !pinned {
			refused = id
			break
		}
	}
	wantCode(t, pinCall(t, srv.URL, http.MethodPost, tokA, ch, refused), http.StatusConflict, "pin_limit_reached")
	// Unpinning makes room.
	wantStatus(t, pinCall(t, srv.URL, http.MethodDelete, tokA, ch, items[0].MessageID), http.StatusOK)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, ch, refused), http.StatusOK)
}

func TestPins_FanOutOrderDeleteAndClearHistory(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tokA := registerAndLogin(t, srv, "pf_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "pf_bob", "Password123!")
	alice, bob := getUser(t, srv, tokA), getUser(t, srv, tokB)
	befriend(t, st, alice.ID, bob.ID)
	dm := createDM(t, srv, tokA, bob.ID)
	ca, cb := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB)
	wsSync(t, ctx, ca)
	wsSync(t, ctx, cb)

	m1 := saveTextMessage(t, st, dm, alice.ID)
	m2 := saveTextMessage(t, st, dm, bob.ID)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, dm, m1), http.StatusOK)
	for name, c := range map[string]*websocket.Conn{"alice": ca, "bob": cb} {
		p := wsWait(t, ctx, c, "pins_update")
		if p["channel_id"] != dm || p["message_id"] != m1 || p["pinned"] != true || p["pinned_by"] != alice.ID || p["pinned_at"] == nil {
			t.Fatalf("%s got pins_update = %v", name, p)
		}
	}
	// A repeat changes nothing and announces nothing: the next event is for the next message.
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokA, dm, m1), http.StatusOK)
	time.Sleep(5 * time.Millisecond)
	wantStatus(t, pinCall(t, srv.URL, http.MethodPost, tokB, dm, m2), http.StatusOK)
	if p := wsWait(t, ctx, ca, "pins_update"); p["message_id"] != m2 || p["pinned_by"] != bob.ID {
		t.Fatalf("a repeated pin was announced: %v", p)
	}
	wsWait(t, ctx, cb, "pins_update")

	items := pinList(t, srv.URL, tokA, dm)
	if len(items) != 2 || items[0].MessageID != m2 || items[1].MessageID != m1 {
		t.Fatalf("pins = %+v, want newest pinned first [m2 m1]", items)
	}

	// Unpin announces pinned=false.
	wantStatus(t, pinCall(t, srv.URL, http.MethodDelete, tokB, dm, m1), http.StatusOK)
	if p := wsWait(t, ctx, ca, "pins_update"); p["pinned"] != false || p["message_id"] != m1 {
		t.Fatalf("unpin event = %v", p)
	}

	// Clearing history for one side hides the pin from them only.
	if err := st.ClearHistoryForUser(alice.ID, dm, time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if items := pinList(t, srv.URL, tokA, dm); len(items) != 0 {
		t.Fatalf("alice still sees pins after clearing: %+v", items)
	}
	if items := pinList(t, srv.URL, tokB, dm); len(items) != 1 {
		t.Fatalf("bob lost his pin when alice cleared: %+v", items)
	}

	// Deleting the message removes the pin for everyone.
	if err := st.DeleteMessage(dm, m2); err != nil {
		t.Fatal(err)
	}
	if items := pinList(t, srv.URL, tokB, dm); len(items) != 0 {
		t.Fatalf("pin of a deleted message survived: %+v", items)
	}
}

func createDM(t *testing.T, srv *httptest.Server, token, otherID string) string {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodPost, srv.URL+"/api/channels", token, jsonBody(t, api.CreateChannelRequest{Members: []string{otherID}})))
	var ch api.ChannelResponse
	decodeJSON(t, resp, &ch)
	return ch.ID
}

func TestFederation_PinsAreRefused(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	homeID, mirrorID := shareChannel(t, alice, bob, "shared")
	msg := alice.send(homeID, "pin me")
	for _, c := range []struct {
		u  *fedUser
		id string
	}{{alice, homeID}, {bob, mirrorID}} {
		resp := mustDo(t, newJSONReq(t, http.MethodPost, c.u.node.web.URL+"/api/channels/"+c.id+"/pins/"+msg.ID, c.u.token, nil))
		wantCode(t, resp, http.StatusConflict, "pin_unsupported")
	}
	// The channel reports that nobody can pin there.
	var home api.ChannelResponse
	if code := alice.do("GET", "/api/channels/"+homeID, nil, &home); code != 200 || home.CanPin {
		t.Fatalf("federated channel: code=%d can_pin=%v", code, home.CanPin)
	}
}

func TestCluster_PinsReachOtherNode(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	befriend(t, c.store, aliceID, bobID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID)
	msgID := saveTextMessage(t, c.store, channel, aliceID)

	bobWS := c.b.connect(t, bob)
	wantStatus(t, pinCall(t, c.a.srv.URL, http.MethodPost, alice, channel, msgID), http.StatusOK)
	bobWS.waitFor("pins_update", msgID, aliceID, `"pinned":true`)
	wantStatus(t, pinCall(t, c.b.srv.URL, http.MethodDelete, alice, channel, msgID), http.StatusOK)
	bobWS.waitFor("pins_update", msgID, `"pinned":false`)
}

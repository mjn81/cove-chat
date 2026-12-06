package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
)

func (e *schedEnv) putDraft(t *testing.T, tok, text string, at time.Time) *http.Response {
	t.Helper()
	nonce, ct := sealForChannel(t, e.st, e.ch, text)
	return mustDo(t, newJSONReq(t, http.MethodPut, e.srv.URL+"/api/channels/"+e.ch+"/draft", tok,
		jsonBody(t, map[string]any{"ciphertext": ct, "nonce": nonce, "updated_at": at})))
}

func (e *schedEnv) drafts(t *testing.T, tok string) []api.DraftResponse {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/me/drafts", tok, nil))
	wantStatus(t, resp, http.StatusOK)
	var out api.DraftListResponse
	decodeJSON(t, resp, &out)
	return out.Items
}

// wsNoEvent fails when a connection receives an event of type typ within d.
func wsNoEvent(t *testing.T, c *websocket.Conn, typ string, d time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	for {
		var m models.WSMessage
		if err := wsjson.Read(ctx, c, &m); err != nil {
			return // the time ran out: nothing arrived
		}
		if m.Type == typ {
			t.Fatalf("unexpected %s event: %s", typ, m.Payload)
		}
	}
}

func TestDrafts_PutListDeleteAndLastWriterWins(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "dp")
	defer cleanup()
	t0 := time.Now().Add(-time.Minute).UTC().Truncate(time.Millisecond)

	// Validation.
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPut, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA, jsonBody(t, map[string]any{}))), http.StatusBadRequest)
	big := make([]byte, models.MaxDraftCiphertextBytes+1)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPut, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA,
		jsonBody(t, map[string]any{"ciphertext": big, "nonce": []byte("123456789012")}))), http.StatusBadRequest)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPut, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA,
		jsonBody(t, map[string]any{"ciphertext": []byte("x"), "nonce": make([]byte, models.MaxDraftNonceBytes+1)}))), http.StatusBadRequest)

	// Save, list.
	resp := e.putDraft(t, e.tokA, "first", t0)
	wantStatus(t, resp, http.StatusOK)
	var put api.PutDraftResponse
	decodeJSON(t, resp, &put)
	if !put.Applied || !put.Item.UpdatedAt.Equal(t0) {
		t.Fatalf("first put = %+v", put)
	}
	if got := e.drafts(t, e.tokA); len(got) != 1 || got[0].ChannelID != e.ch {
		t.Fatalf("list = %+v", got)
	}

	// The server only holds ciphertext.
	stored, _ := e.st.ListDrafts(e.alice.ID)
	if len(stored) != 1 || string(stored[0].Ciphertext) == "first" {
		t.Fatalf("stored draft is not ciphertext: %+v", stored)
	}

	// Last writer wins: newer replaces, older is ignored (and answered with the stored one).
	resp = e.putDraft(t, e.tokA, "newer", t0.Add(time.Second))
	decodeJSON(t, resp, &put)
	if !put.Applied {
		t.Fatal("newer write was not applied")
	}
	newer := put.Item.Ciphertext
	resp = e.putDraft(t, e.tokA, "stale", t0.Add(-time.Second))
	wantStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp, &put)
	if put.Applied || string(put.Item.Ciphertext) != string(newer) {
		t.Fatalf("stale write won: %+v", put)
	}
	if got := e.drafts(t, e.tokA); len(got) != 1 || string(got[0].Ciphertext) != string(newer) {
		t.Fatalf("list after stale write = %+v", got)
	}
	// A client clock far in the future is cut back to now, so it cannot pin the draft.
	e.putDraft(t, e.tokA, "future", time.Now().Add(24*time.Hour))
	if got := e.drafts(t, e.tokA); got[0].UpdatedAt.After(time.Now().Add(2 * time.Minute)) {
		t.Fatalf("future updated_at kept: %v", got[0].UpdatedAt)
	}

	// Ownership: bob has none; a stranger cannot write in the chat; each user has their own draft.
	if got := e.drafts(t, e.tokB); len(got) != 0 {
		t.Fatalf("bob sees %d drafts", len(got))
	}
	tokE := registerAndLogin(t, e.srv, "dp_eve", "Password123!")
	wantStatus(t, e.putDraft(t, tokE, "x", t0), http.StatusNotFound)
	wantStatus(t, e.putDraft(t, e.tokB, "bob's", t0), http.StatusOK)
	if len(e.drafts(t, e.tokB)) != 1 || len(e.drafts(t, e.tokA)) != 1 {
		t.Fatal("drafts are not per user")
	}

	// Delete.
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodDelete, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA, nil)), http.StatusNoContent)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodDelete, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA, nil)), http.StatusNoContent)
	if len(e.drafts(t, e.tokA)) != 0 || len(e.drafts(t, e.tokB)) != 1 {
		t.Fatal("delete removed the wrong drafts")
	}
}

func TestDrafts_PerUserLimit(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "dl")
	defer cleanup()
	for i := 0; i < models.MaxDraftsPerUser; i++ {
		if err := putDraftDirect(e, e.alice.ID, i); err != nil {
			t.Fatal(err)
		}
	}
	wantCode(t, e.putDraft(t, e.tokA, "one too many", time.Now()), http.StatusConflict, "draft_limit_reached")
	// Another user is not affected.
	wantStatus(t, e.putDraft(t, e.tokB, "fine", time.Now()), http.StatusOK)
}

func putDraftDirect(e *schedEnv, userID string, i int) error {
	_, _, err := e.st.PutDraft(&models.Draft{UserID: userID, ChannelID: "chan-" + string(rune('a'+i/26)) + string(rune('a'+i%26)),
		Ciphertext: []byte("c"), Nonce: []byte("123456789012")})
	return err
}

func TestDrafts_EventsReachOnlyTheOwnersConnections(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "de")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a1, a2, cb := wsDial(t, ctx, e.srv, e.tokA), wsDial(t, ctx, e.srv, e.tokA), wsDial(t, ctx, e.srv, e.tokB)
	wsSync(t, ctx, a1)
	wsSync(t, ctx, a2)
	wsSync(t, ctx, cb)

	e.putDraft(t, e.tokA, "typing on the phone", time.Now())
	for _, c := range []*websocket.Conn{a1, a2} {
		p := wsWait(t, ctx, c, "draft_update")
		item, _ := p["item"].(map[string]any)
		if p["action"] != "put" || p["channel_id"] != e.ch || item == nil || item["ciphertext"] == nil || item["updated_at"] == nil {
			t.Fatalf("draft_update = %v", p)
		}
		if _, leaked := item["user_id"]; leaked {
			t.Fatalf("draft_update leaks user_id: %v", item)
		}
	}
	// A stale write changes nothing, so announces nothing.
	e.putDraft(t, e.tokA, "stale", time.Now().Add(-time.Hour))
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodDelete, e.srv.URL+"/api/channels/"+e.ch+"/draft", e.tokA, nil)), http.StatusNoContent)
	for _, c := range []*websocket.Conn{a1, a2} {
		if p := wsWait(t, ctx, c, "draft_update"); p["action"] != "delete" || p["channel_id"] != e.ch {
			t.Fatalf("delete event = %v (the stale write must not have been announced)", p)
		}
	}
	// Bob, in the same chat, heard none of it.
	wsNoEvent(t, cb, "draft_update", 500*time.Millisecond)
}

func TestDrafts_SendingClearsAndTellsOtherDevices(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "ds")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a1, a2, cb := wsDial(t, ctx, e.srv, e.tokA), wsDial(t, ctx, e.srv, e.tokA), wsDial(t, ctx, e.srv, e.tokB)
	wsSync(t, ctx, a1)
	wsSync(t, ctx, a2)
	wsSync(t, ctx, cb)
	e.putDraft(t, e.tokA, "about to send", time.Now())
	e.putDraft(t, e.tokB, "bob's own", time.Now())
	wsWait(t, ctx, a2, "draft_update")
	wsWait(t, ctx, cb, "draft_update") // bob's own draft reaches bob, and only bob

	nonce, ct := sealForChannel(t, e.st, e.ch, "about to send")
	wsSend(t, ctx, a1, "message", map[string]any{"channel_id": e.ch, "type": "text", "ciphertext": ct, "nonce": nonce, "compression": "none"})
	if p := wsWait(t, ctx, a2, "draft_update"); p["action"] != "delete" || p["channel_id"] != e.ch {
		t.Fatalf("other device got %v", p)
	}
	if len(e.drafts(t, e.tokA)) != 0 {
		t.Fatal("alice's draft survived sending")
	}
	if len(e.drafts(t, e.tokB)) != 1 {
		t.Fatal("bob's draft was cleared by alice's message")
	}
	wsNoEvent(t, cb, "draft_update", 300*time.Millisecond)
}

// A scheduled message coming due is sent by the server, not typed: it must not wipe what the user is typing now.
func TestDrafts_ScheduledSendKeepsDraft(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "dk")
	defer cleanup()
	item := e.create(t, "later", time.Now().Add(time.Hour))
	wantStatus(t, e.putDraft(t, e.tokA, "next thing", time.Now()), http.StatusOK)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/me/scheduled/"+item.ID+"/send", e.tokA, nil)), http.StatusOK)
	if len(e.drafts(t, e.tokA)) != 1 {
		t.Fatal("a server-sent scheduled message deleted the draft")
	}
}

func TestDrafts_RemovedWhenUserLeavesOrAccountDeleted(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "dr")
	defer cleanup()
	wantStatus(t, e.putDraft(t, e.tokA, "a", time.Now()), http.StatusOK)
	wantStatus(t, e.putDraft(t, e.tokB, "b", time.Now()), http.StatusOK)

	// Bob leaves the chat: his draft goes, alice's stays.
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodDelete, e.srv.URL+"/api/channels/"+e.ch+"/members/"+e.bob.ID, e.tokB, nil)), http.StatusOK)
	if got, _ := e.st.ListDrafts(e.bob.ID); len(got) != 0 {
		t.Fatalf("bob's draft survived leaving: %d", len(got))
	}
	if got, _ := e.st.ListDrafts(e.alice.ID); len(got) != 1 {
		t.Fatal("alice's draft was removed when bob left")
	}

	// Deleting an account removes all its drafts.
	if err := e.st.DeleteUser(e.alice.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := e.st.ListDrafts(e.alice.ID); len(got) != 0 {
		t.Fatalf("deleted account kept %d drafts", len(got))
	}
}

func TestDrafts_RemovedWithTheChannel(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "dc")
	defer cleanup()
	wantStatus(t, e.putDraft(t, e.tokA, "a", time.Now()), http.StatusOK)
	wantStatus(t, e.putDraft(t, e.tokB, "b", time.Now()), http.StatusOK)
	if err := e.st.DeleteChannel(e.ch); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{e.alice.ID, e.bob.ID} {
		if got, _ := e.st.ListDrafts(id); len(got) != 0 {
			t.Fatalf("draft of %s survived the channel", id)
		}
	}
}

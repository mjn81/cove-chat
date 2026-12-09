package tests

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

type schedEnv struct {
	srv        *httptest.Server
	st         *store.Store
	hub        *ws.Hub
	tokA, tokB string
	alice, bob models.User
	ch         string
}

func newSchedEnv(t *testing.T, tag string) (*schedEnv, func()) {
	t.Helper()
	srv, st, hub, cleanup := setupWhisperTestServerHub(t)
	e := &schedEnv{srv: srv, st: st, hub: hub}
	e.tokA = registerAndLogin(t, srv, tag+"_alice", "Password123!")
	e.tokB = registerAndLogin(t, srv, tag+"_bob", "Password123!")
	e.alice, e.bob = getUser(t, srv, e.tokA), getUser(t, srv, e.tokB)
	befriend(t, st, e.alice.ID, e.bob.ID)
	e.ch = createGroupChannel(t, srv, e.tokA, "g", e.bob.ID)
	return e, cleanup
}

func (e *schedEnv) schedule(t *testing.T, tok, text string, at time.Time) *http.Response {
	t.Helper()
	nonce, ct := sealForChannel(t, e.st, e.ch, text)
	return mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", tok,
		jsonBody(t, map[string]any{"type": "text", "ciphertext": ct, "nonce": nonce, "compression": "none", "send_at": at})))
}

func (e *schedEnv) create(t *testing.T, text string, at time.Time) api.ScheduledMessageResponse {
	t.Helper()
	resp := e.schedule(t, e.tokA, text, at)
	wantStatus(t, resp, http.StatusCreated)
	var out api.ScheduledMessageResponse
	decodeJSON(t, resp, &out)
	return out
}

func (e *schedEnv) list(t *testing.T, tok string) []api.ScheduledMessageResponse {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/me/scheduled", tok, nil))
	wantStatus(t, resp, http.StatusOK)
	var out api.ScheduledListResponse
	decodeJSON(t, resp, &out)
	return out.Items
}

func (e *schedEnv) messages(t *testing.T) []*models.Message {
	t.Helper()
	msgs, err := e.st.ListMessages(e.ch, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	return msgs
}

func TestScheduled_APIWindowTypeLimitAndOwnership(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sw")
	defer cleanup()
	now := time.Now()

	wantCode(t, e.schedule(t, e.tokA, "x", now.Add(30*time.Second)), http.StatusBadRequest, "scheduled_time_invalid")
	wantCode(t, e.schedule(t, e.tokA, "x", now.Add(366*24*time.Hour)), http.StatusBadRequest, "scheduled_time_invalid")
	wantCode(t, e.schedule(t, e.tokA, "x", time.Time{}), http.StatusBadRequest, "scheduled_time_invalid")
	wantStatus(t, e.schedule(t, e.tokA, "edge", now.Add(61*time.Second)), http.StatusCreated)
	wantStatus(t, e.schedule(t, e.tokA, "edge", now.Add(364*24*time.Hour)), http.StatusCreated)

	// Only text can be scheduled.
	nonce, ct := sealForChannel(t, e.st, e.ch, "x")
	resp := mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", e.tokA,
		jsonBody(t, map[string]any{"type": "file", "ciphertext": ct, "nonce": nonce, "send_at": now.Add(time.Hour)})))
	wantStatus(t, resp, http.StatusBadRequest)
	resp = mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", e.tokA,
		jsonBody(t, map[string]any{"type": "text", "send_at": now.Add(time.Hour)})))
	wantStatus(t, resp, http.StatusBadRequest)

	// Ownership: bob sees none of alice's and cannot touch them; a stranger cannot schedule in the chat.
	item := e.list(t, e.tokA)[0]
	if got := e.list(t, e.tokB); len(got) != 0 {
		t.Fatalf("bob sees %d of alice's scheduled messages", len(got))
	}
	for _, method := range []string{http.MethodDelete, http.MethodPatch} {
		resp := mustDo(t, newJSONReq(t, method, e.srv.URL+"/api/me/scheduled/"+item.ID, e.tokB, jsonBody(t, map[string]any{"send_at": now.Add(time.Hour)})))
		wantStatus(t, resp, http.StatusNotFound)
	}
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/me/scheduled/"+item.ID+"/send", e.tokB, nil)), http.StatusNotFound)
	tokE := registerAndLogin(t, e.srv, "sw_eve", "Password123!")
	wantStatus(t, e.schedule(t, tokE, "x", now.Add(time.Hour)), http.StatusNotFound)

	// Limit: 100 pending per user (2 already exist).
	for i := 0; i < models.MaxScheduledPerUser-2; i++ {
		wantStatus(t, e.schedule(t, e.tokA, fmt.Sprint(i), now.Add(time.Hour)), http.StatusCreated)
	}
	wantCode(t, e.schedule(t, e.tokA, "one too many", now.Add(time.Hour)), http.StatusConflict, "scheduled_limit_reached")
	// The limit is per user.
	nonce, ct = sealForChannel(t, e.st, e.ch, "bob")
	resp = mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", e.tokB,
		jsonBody(t, map[string]any{"type": "text", "ciphertext": ct, "nonce": nonce, "send_at": now.Add(time.Hour)})))
	wantStatus(t, resp, http.StatusCreated)
}

func TestScheduled_FederatedChannelRefused(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sf")
	defer cleanup()
	ch, _ := e.st.GetChannel(e.ch)
	ch.FedDomains = []string{"other.example"}
	if err := e.st.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}
	wantCode(t, e.schedule(t, e.tokA, "x", time.Now().Add(time.Hour)), http.StatusConflict, "scheduled_unsupported")
}

func TestScheduled_EditSendNowDeleteAndEvents(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "se")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ca, cb := wsDial(t, ctx, e.srv, e.tokA), wsDial(t, ctx, e.srv, e.tokB)
	wsSync(t, ctx, ca)
	wsSync(t, ctx, cb)

	item := e.create(t, "hello later", time.Now().Add(time.Hour))
	if p := wsWait(t, ctx, ca, "scheduled_update"); p["action"] != "created" || p["id"] != item.ID {
		t.Fatalf("created event = %v", p)
	}
	// Edit the time and the text.
	nonce, ct := sealForChannel(t, e.st, e.ch, "hello edited")
	newAt := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	resp := mustDo(t, newJSONReq(t, http.MethodPatch, e.srv.URL+"/api/me/scheduled/"+item.ID, e.tokA,
		jsonBody(t, map[string]any{"ciphertext": ct, "nonce": nonce, "send_at": newAt})))
	wantStatus(t, resp, http.StatusOK)
	var edited api.ScheduledMessageResponse
	decodeJSON(t, resp, &edited)
	if !edited.SendAt.Equal(newAt) || string(edited.Ciphertext) != string(ct) {
		t.Fatalf("edit not applied: %+v", edited)
	}
	if p := wsWait(t, ctx, ca, "scheduled_update"); p["action"] != "updated" {
		t.Fatalf("updated event = %v", p)
	}
	// An edit into the past is refused.
	resp = mustDo(t, newJSONReq(t, http.MethodPatch, e.srv.URL+"/api/me/scheduled/"+item.ID, e.tokA, jsonBody(t, map[string]any{"send_at": time.Now()})))
	wantCode(t, resp, http.StatusBadRequest, "scheduled_time_invalid")

	// Send now: bob gets an ordinary message from alice immediately, alice's devices hear "sent".
	resp = mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/me/scheduled/"+item.ID+"/send", e.tokA, nil))
	wantStatus(t, resp, http.StatusOK)
	m := wsWait(t, ctx, cb, "message")
	if m["sender_id"] != e.alice.ID || m["channel_id"] != e.ch {
		t.Fatalf("bob got %v", m)
	}
	if p := wsWait(t, ctx, ca, "scheduled_update"); p["action"] != "sent" || p["message_id"] != m["id"] {
		t.Fatalf("sent event = %v", p)
	}
	if len(e.list(t, e.tokA)) != 0 {
		t.Fatal("sent message is still pending")
	}
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/me/scheduled/"+item.ID+"/send", e.tokA, nil)), http.StatusNotFound)

	// Delete.
	item2 := e.create(t, "never", time.Now().Add(time.Hour))
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodDelete, e.srv.URL+"/api/me/scheduled/"+item2.ID, e.tokA, nil)), http.StatusOK)
	if len(e.list(t, e.tokA)) != 0 {
		t.Fatal("deleted message is still pending")
	}
}

// A message due at its time is sent once, as an ordinary message: mentions counted, link-preview blob kept.
func TestScheduled_DueSendsOnceWithMentionsAndPreview(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sd")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cb := wsDial(t, ctx, e.srv, e.tokB)
	wsSync(t, ctx, cb)

	nonce, ct := sealForChannel(t, e.st, e.ch, "@bob hi")
	preview := []byte("opaque-preview-blob")
	resp := mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", e.tokA,
		jsonBody(t, map[string]any{"type": "text", "ciphertext": ct, "nonce": nonce, "compression": "none",
			"mentions": []string{e.bob.ID}, "preview": preview, "send_at": time.Now().Add(2 * time.Minute)})))
	wantStatus(t, resp, http.StatusCreated)

	// Not due: nothing happens.
	if n := e.hub.SendDueScheduled(ctx, time.Now().Add(time.Minute)); n != 0 {
		t.Fatalf("handled %d messages before they were due", n)
	}
	if len(e.messages(t)) != 0 {
		t.Fatal("message sent early")
	}
	// Due: several passes at once (a leader change in a cluster) still send it exactly once.
	due := time.Now().Add(3 * time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); e.hub.SendDueScheduled(ctx, due) }()
	}
	wg.Wait()
	msgs := e.messages(t)
	if len(msgs) != 1 {
		t.Fatalf("%d messages after concurrent passes, want exactly 1", len(msgs))
	}
	got := msgs[0]
	if got.SenderID != e.alice.ID || string(got.Ciphertext) != string(ct) || string(got.Preview) != string(preview) || len(got.Mentions) != 1 {
		t.Fatalf("sent message = %+v", got)
	}
	if !got.SentAt.After(time.Now().Add(-time.Minute)) {
		t.Fatalf("sent_at %v is not the send time", got.SentAt)
	}
	m := wsWait(t, ctx, cb, "message")
	if m["id"] != got.ID {
		t.Fatalf("bob got %v", m)
	}
	// The mention counted for bob like for any message. Mentions are counted by a worker after the message is
	// queued, so bob can hear the message before the count is written: wait for the worker.
	e.st.WaitMentions()
	chans, err := e.st.ListUserChannels(e.bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chans {
		if c.ID == e.ch {
			uc, _ := e.st.GetUserChannel(e.bob.ID, e.ch)
			if uc.UnreadMentions < 1 {
				t.Fatalf("bob's unread mentions = %d, want >= 1", uc.UnreadMentions)
			}
		}
	}
	if e.hub.SendDueScheduled(ctx, due) != 0 || len(e.messages(t)) != 1 {
		t.Fatal("sent again")
	}
}

// A server that went down between storing the message and removing the record neither loses nor repeats it, and one
// that was down at the due time sends on start.
func TestScheduled_RestartCatchUpAndCrashAfterStore(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sr")
	defer cleanup()
	ctx := context.Background()
	nonce, ct := sealForChannel(t, e.st, e.ch, "late")
	key, _ := e.st.GetChannel(e.ch)
	keyID, err := e.st.ChannelKeyID(key, inviteTestKEK())
	if err != nil {
		t.Fatal(err)
	}
	mk := func(at time.Time) *models.ScheduledMessage {
		sm := &models.ScheduledMessage{ChannelID: e.ch, UserID: e.alice.ID, Type: models.MessageTypeText, Ciphertext: ct, Nonce: nonce,
			Compression: "none", SendAt: at, KeyID: keyID}
		if err := e.st.CreateScheduled(sm); err != nil {
			t.Fatal(err)
		}
		return sm
	}
	// Came due two hours ago while the server was down (and one a day ago): both go out on the first pass.
	mk(time.Now().Add(-2 * time.Hour))
	mk(time.Now().Add(-24 * time.Hour))
	if n := e.hub.SendDueScheduled(ctx, time.Now()); n != 2 {
		t.Fatalf("catch-up handled %d, want 2", n)
	}
	if len(e.messages(t)) != 2 {
		t.Fatalf("%d messages after catch-up", len(e.messages(t)))
	}

	// Crash after the message was stored but before the record was removed.
	sm := mk(time.Now().Add(-time.Minute))
	claimed, err := e.st.ClaimScheduled(sm.UserID, sm.ID, time.Now(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.st.SaveMessage(&models.Message{ID: claimed.MessageID, ChannelID: e.ch, SenderID: e.alice.ID, Type: models.MessageTypeText,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	// While the claim is fresh another sender leaves it alone.
	if n := e.hub.SendDueScheduled(ctx, time.Now()); n != 0 {
		t.Fatalf("took over a fresh claim (%d)", n)
	}
	// After the claim expired the restarted sender finds the message already stored and just removes the record.
	if n := e.hub.SendDueScheduled(ctx, time.Now().Add(store.ScheduledClaimTTL+time.Second)); n != 1 {
		t.Fatalf("takeover handled %d, want 1", n)
	}
	if len(e.messages(t)) != 3 {
		t.Fatalf("%d messages after the takeover, want 3 (no duplicate)", len(e.messages(t)))
	}
	if left, _ := e.st.ListScheduled(e.alice.ID, ""); len(left) != 0 {
		t.Fatalf("%d records left", len(left))
	}
}

func TestScheduled_DroppedWhenAuthorLosesAccessOrKeyChanges(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		break_ func(e *schedEnv)
		reason string
		notice string
	}{
		{"left", func(e *schedEnv) {
			if err := e.st.RemoveMemberFromChannel(e.ch, e.alice.ID, models.StatusLeft); err != nil {
				panic(err)
			}
		}, ws.ScheduledDropNotMember, "no longer a member"},
		{"kicked", func(e *schedEnv) {
			if err := e.st.RemoveMemberFromChannel(e.ch, e.alice.ID, models.StatusKicked); err != nil {
				panic(err)
			}
		}, ws.ScheduledDropNotMember, "no longer a member"},
		{"deleted channel", func(e *schedEnv) {
			if err := e.st.DeleteChannel(e.ch); err != nil {
				panic(err)
			}
		}, ws.ScheduledDropChannelDeleted, "no longer exists"},
		{"key changed", func(e *schedEnv) {
			ch, _ := e.st.GetChannel(e.ch)
			k, _ := crypto.GenerateAES256Key()
			enc, err := crypto.EncryptAES256GCM(inviteTestKEK(), k)
			if err != nil {
				panic(err)
			}
			ch.AESKeyEncrypted = enc
			if err := e.st.UpdateChannel(ch); err != nil {
				panic(err)
			}
		}, ws.ScheduledDropKeyChanged, "encryption key changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			e, cleanup := newSchedEnv(t, "sx"+tc.name[:2])
			defer cleanup()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			ca := wsDial(t, ctx, e.srv, e.tokA)
			wsSync(t, ctx, ca)
			item := e.create(t, "will not go", time.Now().Add(2*time.Minute))
			wsWait(t, ctx, ca, "scheduled_update") // created
			tc.break_(e)

			if n := e.hub.SendDueScheduled(ctx, time.Now().Add(3*time.Minute)); n != 1 {
				t.Fatalf("handled %d, want 1", n)
			}
			p := wsWait(t, ctx, ca, "scheduled_update")
			if p["action"] != "dropped" || p["reason"] != tc.reason || p["id"] != item.ID {
				t.Fatalf("event = %v, want dropped (%s)", p, tc.reason)
			}
			if tc.name != "deleted channel" {
				for _, m := range e.messages(t) {
					t.Fatalf("a message was sent anyway: %+v", m)
				}
			}
			if left, _ := e.st.ListScheduled(e.alice.ID, ""); len(left) != 0 {
				t.Fatal("dropped message is still pending")
			}
			// The author is told in their Cove chat, even if offline.
			sys, err := e.st.FindSystemDM(e.alice.ID)
			if err != nil {
				t.Fatalf("no Cove chat for the author: %v", err)
			}
			msgs, _ := e.st.ListMessages(sys.ID, "", 10)
			if len(msgs) != 1 {
				t.Fatalf("%d notices, want 1", len(msgs))
			}
			key, _ := e.st.DecryptChannelKey(sys, inviteTestKEK())
			text, err := crypto.OpenGCM(key, msgs[0].Nonce, msgs[0].Ciphertext)
			if err != nil || !strings.Contains(string(text), tc.notice) {
				t.Fatalf("notice = %q (%v), want it to mention %q", text, err, tc.notice)
			}
		})
	}
}

// "Send now" of a message that can no longer be sent answers 409 scheduled_dropped with the reason.
func TestScheduled_SendNowDropped(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sn")
	defer cleanup()
	item := e.create(t, "x", time.Now().Add(time.Hour))
	if err := e.st.RemoveMemberFromChannel(e.ch, e.alice.ID, models.StatusLeft); err != nil {
		t.Fatal(err)
	}
	resp := mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/me/scheduled/"+item.ID+"/send", e.tokA, nil))
	wantCode(t, resp, http.StatusConflict, "scheduled_dropped")
	if len(e.messages(t)) != 0 {
		t.Fatal("sent after leaving")
	}
	// The author may still cancel what is left (nothing is left after the drop).
	if got := e.list(t, e.tokA); len(got) != 0 {
		t.Fatalf("%d left", len(got))
	}
}

// Deleting the account removes the pending messages.
func TestScheduled_DeletedAccountSendsNothing(t *testing.T) {
	t.Parallel()
	e, cleanup := newSchedEnv(t, "sa")
	defer cleanup()
	e.create(t, "x", time.Now().Add(time.Hour))
	if err := e.st.DeleteUser(e.alice.ID); err != nil {
		t.Fatal(err)
	}
	if left, _ := e.st.ListScheduled(e.alice.ID, ""); len(left) != 0 {
		t.Fatal("scheduled messages survived the account")
	}
}

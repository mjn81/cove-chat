package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

func (e *repEnv) setSlow(t *testing.T, tok string, sec int) *http.Response {
	t.Helper()
	return mustDo(t, newJSONReq(t, http.MethodPatch, e.srv.URL+"/api/channels/"+e.ch, tok, jsonBody(t, map[string]any{"slow_mode_seconds": sec})))
}

func (e *repEnv) channelInfo(t *testing.T, tok string) api.ChannelResponse {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/channels/"+e.ch, tok, nil))
	wantStatus(t, resp, http.StatusOK)
	var out api.ChannelResponse
	decodeJSON(t, resp, &out)
	return out
}

func TestSlowMode_SettingPermissionsAndValidation(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "ss")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cRep := wsDial(t, ctx, e.srv, e.rep)
	wsSync(t, ctx, cRep)

	// Only owners and admins.
	wantStatus(t, e.setSlow(t, e.rep, 30), http.StatusForbidden)
	for _, bad := range []int{-1, 5, 61, 7200} {
		wantCode(t, e.setSlow(t, e.own, bad), http.StatusBadRequest, "validation_failed")
	}
	for _, sec := range models.SlowModeSeconds {
		resp := e.setSlow(t, e.ca, sec)
		wantStatus(t, resp, http.StatusOK)
		var out api.ChannelResponse
		decodeJSON(t, resp, &out)
		if out.SlowModeSeconds != sec {
			t.Fatalf("answer slow_mode_seconds = %d, want %d", out.SlowModeSeconds, sec)
		}
	}
	wantStatus(t, e.setSlow(t, e.own, 30), http.StatusOK)
	if got := e.channelInfo(t, e.rep).SlowModeSeconds; got != 30 {
		t.Fatalf("a member reads %d", got)
	}
	// Members hear about it live, so the composer hint appears without reloading.
	if p := wsWait(t, ctx, cRep, "channel_update"); p["slow_mode_seconds"] != float64(30) {
		// the earlier changes arrive first; read until the last one
		for p["slow_mode_seconds"] != float64(30) {
			p = wsWait(t, ctx, cRep, "channel_update")
		}
	}
	// The change is in the audit log.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/admin/audit/export", e.adm, nil))
	wantStatus(t, resp, http.StatusOK)
	buf := make([]byte, 1<<16)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "channel.slow_mode") {
		t.Error("no audit entry for slow mode")
	}

	// Not in a direct chat (nobody there is an admin to ask, and the server refuses anyway), and not in a channel
	// shared with another server.
	dm := createGroupChannel(t, e.srv, e.rep, "", e.tgtU.ID)
	wantStatus(t, mustDo(t, newJSONReq(t, http.MethodPatch, e.srv.URL+"/api/channels/"+dm, e.rep, jsonBody(t, map[string]any{"slow_mode_seconds": 10}))), http.StatusForbidden)
	ch, _ := e.st.GetChannel(e.ch)
	ch.FedDomains = []string{"other.example"}
	if err := e.st.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, e.setSlow(t, e.own, 60), http.StatusConflict)
	wantStatus(t, e.setSlow(t, e.own, 0), http.StatusOK)
}

func decodeP(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var p map[string]any
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func chatBody(channel, text string) map[string]any {
	return map[string]any{"channel_id": channel, "ciphertext": []byte(text), "nonce": []byte("123456789012")}
}

func TestSlowMode_EnforcedOnTheSendPath(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "se")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cRep, cTgt, cCa, cOwn := wsDial(t, ctx, e.srv, e.rep), wsDial(t, ctx, e.srv, e.tgt), wsDial(t, ctx, e.srv, e.ca), wsDial(t, ctx, e.srv, e.own)
	wsSync(t, ctx, cRep)
	wsSync(t, ctx, cTgt)
	wsSync(t, ctx, cCa)
	wsSync(t, ctx, cOwn)
	wantStatus(t, e.setSlow(t, e.own, 60), http.StatusOK)
	stored := func() int {
		msgs, _ := e.st.ListMessages(e.ch, "", 100)
		return len(msgs)
	}

	// First message passes, the second is refused with a typed event saying how long to wait, and is not stored.
	wsSend(t, ctx, cRep, "message", chatBody(e.ch, "one"))
	if got := wsSync(t, ctx, cRep); hasType(got, "message_error") {
		t.Fatalf("first message refused: %+v", got)
	}
	wsSend(t, ctx, cRep, "message", chatBody(e.ch, "two"))
	got := wsSync(t, ctx, cRep)
	var refusal *models.WSMessage
	for i := range got {
		if got[i].Type == "message_error" {
			refusal = &got[i]
		}
	}
	if refusal == nil {
		t.Fatalf("second message was not refused: %+v", got)
	}
	p := decodeP(t, refusal.Payload)
	retry, _ := p["retry_after_ms"].(float64)
	if p["code"] != "slow_mode" || p["channel_id"] != e.ch || retry < 1 || retry > 60000 {
		t.Fatalf("refusal = %v", p)
	}
	if stored() != 1 {
		t.Fatalf("%d messages stored, want 1", stored())
	}
	// The wait is also on the channel the client loads.
	if ms := e.channelInfo(t, e.rep).SlowModeRetryMS; ms < 1 || ms > 60000 {
		t.Fatalf("slow_mode_retry_ms = %d", ms)
	}

	// Each member has their own turn, and a member whose last message is older than the interval may send (the record
	// of their last message is placed an hour back).
	tch, _ := e.st.GetChannel(e.ch)
	tuc, _ := e.st.GetUserChannel(e.tgtU.ID, e.ch)
	if _, wait, err := e.st.TakeSlowModeSlot(tch, tuc, time.Now().Add(-2*time.Hour)); err != nil || wait != 0 {
		t.Fatalf("seeding an old record: %v %v", wait, err)
	}
	wsSend(t, ctx, cTgt, "message", chatBody(e.ch, "tgt"))
	if hasType(wsSync(t, ctx, cTgt), "message_error") {
		t.Fatal("another member was held back by someone else's message")
	}
	// Owner and admin are exempt, however fast.
	for i := 0; i < 4; i++ {
		wsSend(t, ctx, cOwn, "message", chatBody(e.ch, "owner"))
		wsSend(t, ctx, cCa, "message", chatBody(e.ch, "admin"))
	}
	if hasType(wsSync(t, ctx, cOwn), "message_error") || hasType(wsSync(t, ctx, cCa), "message_error") {
		t.Fatal("an owner or admin was held back")
	}
	if ms := e.channelInfo(t, e.own).SlowModeRetryMS; ms != 0 {
		t.Fatalf("exempt owner told to wait %d ms", ms)
	}
	if n := stored(); n != 10 {
		t.Fatalf("%d messages stored, want 10", n)
	}

	// Slow mode off: no limit.
	wantStatus(t, e.setSlow(t, e.own, 0), http.StatusOK)
	wsSend(t, ctx, cRep, "message", chatBody(e.ch, "four"))
	wsSend(t, ctx, cRep, "message", chatBody(e.ch, "five"))
	if hasType(wsSync(t, ctx, cRep), "message_error") {
		t.Fatal("refused with slow mode off")
	}
	// A direct chat is never slowed (even if a stale value were set).
	dm := createGroupChannel(t, e.srv, e.rep, "", e.tgtU.ID)
	wsSend(t, ctx, cRep, "message", chatBody(dm, "a"))
	wsSend(t, ctx, cRep, "message", chatBody(dm, "b"))
	if hasType(wsSync(t, ctx, cRep), "message_error") {
		t.Fatal("a direct chat was slowed")
	}
}

func TestSlowMode_TurnIsTakenOnceAndGivenBack(t *testing.T) {
	t.Parallel()
	srv, st, _, cleanup := setupWhisperTestServerHub(t)
	defer cleanup()
	tokA := registerAndLogin(t, srv, "st_a", "Password123!")
	tokB := registerAndLogin(t, srv, "st_b", "Password123!")
	a, b := getUser(t, srv, tokA), getUser(t, srv, tokB)
	befriend(t, st, a.ID, b.ID)
	chID := createGroupChannel(t, srv, tokA, "g", b.ID)
	ch, _ := st.GetChannel(chID)
	ch.SlowModeSeconds = 30
	uc, _ := st.GetUserChannel(b.ID, chID)
	now := time.Now().Truncate(time.Millisecond)

	// Many sends in the same instant, as two servers (or two devices) can make: exactly one passes.
	var passed atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, wait, err := st.TakeSlowModeSlot(ch, uc, now); err != nil {
				t.Error(err)
			} else if wait == 0 {
				passed.Add(1)
			}
		}()
	}
	wg.Wait()
	if passed.Load() != 1 {
		t.Fatalf("%d concurrent sends passed, want exactly 1", passed.Load())
	}
	// The wait counts down, and is over after the interval.
	if _, wait, _ := st.TakeSlowModeSlot(ch, uc, now.Add(10*time.Second)); wait != 20*time.Second {
		t.Fatalf("wait after 10s = %v, want 20s", wait)
	}
	slot, wait, err := st.TakeSlowModeSlot(ch, uc, now.Add(31*time.Second))
	if err != nil || wait != 0 {
		t.Fatalf("after the interval: wait %v err %v", wait, err)
	}
	// A message that failed to be stored gives the turn back...
	st.ReleaseSlowModeSlot(slot)
	if _, wait, _ := st.TakeSlowModeSlot(ch, uc, now.Add(32*time.Second)); wait != 0 {
		t.Fatalf("turn not given back: wait %v", wait)
	}
	// ...but never wipes a newer one.
	stale := slot
	st.ReleaseSlowModeSlot(stale)
	if _, wait, _ := st.TakeSlowModeSlot(ch, uc, now.Add(33*time.Second)); wait <= 0 {
		t.Fatal("releasing an old turn erased a newer message's record")
	}
	// Exempt people, other channels and channels without slow mode never wait and never write a record.
	admin, _ := st.GetUserChannel(a.ID, chID)
	for i := 0; i < 3; i++ {
		if _, wait, _ := st.TakeSlowModeSlot(ch, admin, now); wait != 0 {
			t.Fatal("exempt admin waited")
		}
	}
	plain := *ch
	plain.SlowModeSeconds = 0
	for i := 0; i < 3; i++ {
		if _, wait, _ := st.TakeSlowModeSlot(&plain, uc, now); wait != 0 {
			t.Fatal("waited without slow mode")
		}
	}
	if !store.SlowModeExempt(admin) || store.SlowModeExempt(uc) {
		t.Fatal("exemption rule is wrong")
	}
}

func TestSlowMode_ScheduledMessagesAreCheckedWhenSent(t *testing.T) {
	t.Parallel()
	e, cleanup := newRepEnv(t, "sc")
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cRep := wsDial(t, ctx, e.srv, e.rep)
	wsSync(t, ctx, cRep)
	wantStatus(t, e.setSlow(t, e.own, 3600), http.StatusOK)

	schedule := func(tok string, text string) api.ScheduledMessageResponse {
		nonce, ct := sealForChannel(t, e.st, e.ch, text)
		resp := mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", tok,
			jsonBody(t, map[string]any{"type": "text", "ciphertext": ct, "nonce": nonce, "send_at": time.Now().Add(2 * time.Minute)})))
		wantStatus(t, resp, http.StatusCreated) // scheduling itself is never refused: the rule applies when it is sent
		var out api.ScheduledMessageResponse
		decodeJSON(t, resp, &out)
		return out
	}
	due := time.Now().Add(3 * time.Minute)
	count := func() int {
		msgs, _ := e.st.ListMessages(e.ch, "", 100)
		return len(msgs)
	}

	// 1. The member typed a message a moment ago: the scheduled one is dropped, the author is told why, nothing is sent.
	wsSend(t, ctx, cRep, "message", chatBody(e.ch, "typed"))
	wsSync(t, ctx, cRep)
	item := schedule(e.rep, "scheduled while cooling down")
	wsWait(t, ctx, cRep, "scheduled_update") // created
	if n := e.hub.SendDueScheduled(ctx, due); n != 1 {
		t.Fatalf("handled %d", n)
	}
	if p := wsWait(t, ctx, cRep, "scheduled_update"); p["action"] != "dropped" || p["reason"] != ws.ScheduledDropSlowMode || p["id"] != item.ID {
		t.Fatalf("dropped event = %v", p)
	}
	if count() != 1 {
		t.Fatalf("%d messages after a dropped scheduled message", count())
	}
	left := mustDo(t, newJSONReq(t, http.MethodGet, e.srv.URL+"/api/me/scheduled", e.rep, nil))
	var list api.ScheduledListResponse
	decodeJSON(t, left, &list)
	if len(list.Items) != 0 {
		t.Fatal("dropped message is still pending")
	}
	note := false
	chs, _ := e.st.ListUserChannels(e.repU.ID)
	for _, ch := range chs {
		msgs, _ := e.st.ListMessages(ch.ID, "", 10)
		for _, m := range msgs {
			note = note || m.SenderID == models.SystemUserID
		}
	}
	if !note {
		t.Fatal("the author got no note from the Cove account")
	}

	// 2. A member who did not write for a while: the scheduled message is sent, and it takes their turn.
	cTgt := wsDial(t, ctx, e.srv, e.tgt)
	wsSync(t, ctx, cTgt)
	nonce, ct := sealForChannel(t, e.st, e.ch, "scheduled ok")
	resp := mustDo(t, newJSONReq(t, http.MethodPost, e.srv.URL+"/api/channels/"+e.ch+"/scheduled", e.tgt,
		jsonBody(t, map[string]any{"type": "text", "ciphertext": ct, "nonce": nonce, "send_at": time.Now().Add(2 * time.Minute)})))
	wantStatus(t, resp, http.StatusCreated)
	if n := e.hub.SendDueScheduled(ctx, due); n != 1 {
		t.Fatalf("handled %d", n)
	}
	if count() != 2 {
		t.Fatalf("%d messages, want the scheduled one stored", count())
	}
	wsSend(t, ctx, cTgt, "message", chatBody(e.ch, "right after"))
	if !hasType(wsSync(t, ctx, cTgt), "message_error") {
		t.Fatal("the scheduled message did not use up the member's turn")
	}

	// 3. An admin's scheduled message is never held back.
	// Wait until the server has stored the typed message: wsSend alone only queues the frame, and counting the
	// messages below before it was handled made this test fail now and then on a busy machine.
	cCA := wsDial(t, ctx, e.srv, e.ca)
	wsSync(t, ctx, cCA)
	wsSend(t, ctx, cCA, "message", chatBody(e.ch, "admin typed"))
	wsSync(t, ctx, cCA)
	schedule(e.ca, "admin scheduled")
	if n := e.hub.SendDueScheduled(ctx, due); n != 1 {
		t.Fatalf("handled %d", n)
	}
	if count() != 4 {
		t.Fatalf("%d messages, want the admin's two", count())
	}
}

func TestSlowMode_BotsAreNotSlowedDown(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	ch := e.channel(t, "room")
	c, err := e.store.GetChannel(ch)
	if err != nil {
		t.Fatal(err)
	}
	c.SlowModeSeconds = 3600
	if err := e.store.UpdateChannel(c); err != nil {
		t.Fatal(err)
	}
	b := e.createBot(t, e.admin, "talker", nil)
	e.install(t, ch, b.ID, models.ScopeMessagesSend)
	for i := 0; i < 3; i++ {
		wantStatus(t, e.asBot(t, "POST", "/api/bots/me/channels/"+ch+"/messages", b.Token, map[string]any{"text": "hi"}), http.StatusCreated)
	}
}

func TestCluster_SlowModeHoldsAcrossNodes(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, _, bob, _, channel := c.channelWith(t)
	if got := status(t, c.a, http.MethodPatch, "/api/channels/"+channel, alice, map[string]any{"slow_mode_seconds": 3600}); got != http.StatusOK {
		t.Fatalf("set slow mode: %d", got)
	}
	bobA, bobB := c.a.connect(t, bob), c.b.connect(t, bob)
	aliceB := c.b.connect(t, alice)

	// bob's first message goes through on node A; his second, on node B a moment later, is refused there: the rule
	// lives in the shared database, not in a map of one process.
	bobA.send("message", chatBody(channel, "from A"))
	aliceB.waitFor("message")
	bobB.send("message", chatBody(channel, "from B"))
	bobB.waitFor("message_error", "slow_mode")
	if _, ok := bobA.find("message_error"); ok {
		t.Fatal("node A refused the first message")
	}
	msgs, _ := c.store.ListMessages(channel, "", 50)
	if len(msgs) != 1 {
		t.Fatalf("%d messages stored, want 1", len(msgs))
	}
	// The channel's owner is exempt on either node.
	aliceB.send("message", chatBody(channel, "x1"))
	aliceB.send("message", chatBody(channel, "x2"))
	eventually(t, "the owner's two messages", func() bool {
		msgs, _ := c.store.ListMessages(channel, "", 50)
		return len(msgs) == 3
	})
}

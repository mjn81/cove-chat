package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/models"

	"github.com/coder/websocket"
)

func sendMentionMessage(t *testing.T, ctx context.Context, c *websocket.Conn, ch string, extra map[string]any) {
	t.Helper()
	body := map[string]any{"channel_id": ch, "type": "text", "ciphertext": []byte("cipher"), "nonce": []byte("123456789012"), "compression": "none"}
	for k, v := range extra {
		body[k] = v
	}
	wsSend(t, ctx, c, "message", body)
}

func mentionIDs(t *testing.T, srv *httptest.Server, token, ch string, limit string) []string {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/"+ch+"/mentions?limit="+limit, token, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mentions status = %d", resp.StatusCode)
	}
	var out api.MentionIDsResponse
	decodeJSON(t, resp, &out)
	return out.Items
}

func strs(v any) []string {
	var out []string
	for _, x := range v.([]any) {
		out = append(out, x.(string))
	}
	return out
}

func TestWS_Mentions_ValidateCountSyncAndReset(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()

	tokA := registerAndLogin(t, srv, "mn_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "mn_bob", "Password123!")
	tokC := registerAndLogin(t, srv, "mn_carol", "Password123!")
	tokE := registerAndLogin(t, srv, "mn_eve", "Password123!")
	alice, bob, carol, eve := getUser(t, srv, tokA), getUser(t, srv, tokB), getUser(t, srv, tokC), getUser(t, srv, tokE)
	chID := createGroupChannel(t, srv, tokA, "room", bob.ID, carol.ID)

	// Started after the setup: registering takes a few Argon2id hashes, which on a loaded CI runner used to eat most
	// of the budget meant for the socket waits below.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	ca, cb, cc := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB), wsDial(t, ctx, srv, tokC)
	for _, c := range []*websocket.Conn{ca, cb, cc} {
		wsSync(t, ctx, c)
	}

	// Bob is mentioned; a non-member, the sender and a repeat are dropped. Everyone sees the validated metadata.
	sendMentionMessage(t, ctx, ca, chID, map[string]any{"mentions": []string{bob.ID, eve.ID, alice.ID, bob.ID, "ghost"}})
	p := wsWait(t, ctx, cb, "message")
	if got := strs(p["mentions"]); len(got) != 1 || got[0] != bob.ID {
		t.Fatalf("mentions = %v, want only bob", got)
	}
	msgID := p["id"].(string)
	if _, set := p["mention_everyone"]; set {
		t.Errorf("mention_everyone must be absent: %v", p)
	}
	// Bob's devices learn the new count; carol (not mentioned) hears nothing about mentions.
	if pr := wsWait(t, ctx, cb, "channel_prefs"); pr["channel_id"] != chID || pr["unread_mentions"] != float64(1) {
		t.Fatalf("channel_prefs = %v", pr)
	}
	st.WaitMentions() // counting is asynchronous: once it is done, anything carol was going to get has been sent
	for _, m := range wsSync(t, ctx, cc) {
		if m.Type == "channel_prefs" {
			t.Fatalf("an unmentioned member got channel_prefs: %s", m.Payload)
		}
	}
	if got := listedChannel(t, srv, tokB, chID).UnreadMentions; got != 1 {
		t.Errorf("bob unread_mentions = %d, want 1", got)
	}
	if got := listedChannel(t, srv, tokC, chID).UnreadMentions; got != 0 {
		t.Errorf("carol unread_mentions = %d, want 0", got)
	}
	if ids := mentionIDs(t, srv, tokB, chID, "5"); len(ids) != 1 || ids[0] != msgID {
		t.Errorf("bob mention ids = %v", ids)
	}
	if ids := mentionIDs(t, srv, tokC, chID, "5"); len(ids) != 0 {
		t.Errorf("carol mention ids = %v", ids)
	}
	if resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/"+chID+"/mentions?limit=0", tokB, nil)); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("limit=0 status = %d", resp.StatusCode)
	}

	// History carries the metadata.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/"+chID+"/messages?limit=10", tokB, nil))
	var page struct {
		Items []models.Message `json:"items"`
	}
	decodeJSON(t, resp, &page)
	if len(page.Items) != 1 || len(page.Items[0].Mentions) != 1 || page.Items[0].Mentions[0] != bob.ID {
		t.Fatalf("history = %+v", page.Items)
	}

	// An edit that adds a mention updates the metadata but does not count or notify again.
	wsSend(t, ctx, ca, "message_edit", map[string]any{"channel_id": chID, "message_id": msgID, "ciphertext": []byte("edited"), "nonce": []byte("123456789012"), "mentions": []string{bob.ID, carol.ID}})
	up := wsWait(t, ctx, cc, "message_update")
	if got := strs(up["mentions"]); len(got) != 2 {
		t.Fatalf("edited mentions = %v", got)
	}
	for _, c := range []*websocket.Conn{cb, cc} {
		for _, m := range wsSync(t, ctx, c) {
			if m.Type == "channel_prefs" {
				t.Fatalf("an edit re-notified: %s", m.Payload)
			}
		}
	}
	if got := listedChannel(t, srv, tokC, chID).UnreadMentions; got != 0 {
		t.Errorf("carol unread_mentions after edit = %d, want 0", got)
	}
	if got := listedChannel(t, srv, tokB, chID).UnreadMentions; got != 1 {
		t.Errorf("bob unread_mentions after edit = %d, want 1", got)
	}

	// @everyone (allowed: the chat has 3 members) counts for everyone but the sender, a second mention adds up.
	sendMentionMessage(t, ctx, cc, chID, map[string]any{"mention_everyone": true, "mentions": []string{bob.ID}})
	if pr := wsWait(t, ctx, cb, "channel_prefs"); pr["unread_mentions"] != float64(2) {
		t.Fatalf("bob channel_prefs = %v", pr)
	}
	if pr := wsWait(t, ctx, ca, "channel_prefs"); pr["unread_mentions"] != float64(1) {
		t.Fatalf("alice channel_prefs = %v", pr)
	}
	if got := listedChannel(t, srv, tokC, chID).UnreadMentions; got != 0 {
		t.Errorf("the sender counted her own @everyone: %d", got)
	}

	// Reading the chat resets the counter and tells the other devices.
	wsSend(t, ctx, cb, "read_receipt", map[string]any{"channel_id": chID})
	if pr := wsWait(t, ctx, cb, "channel_prefs"); pr["unread_mentions"] != float64(0) {
		t.Fatalf("after read: %v", pr)
	}
	if got := listedChannel(t, srv, tokB, chID).UnreadMentions; got != 0 {
		t.Errorf("bob unread_mentions after read = %d", got)
	}

	// Non-text messages carry no mentions.
	wsSend(t, ctx, ca, "message", map[string]any{"channel_id": chID, "type": "voice", "ciphertext": []byte("v"), "nonce": []byte("123456789012"), "compression": "none", "mentions": []string{bob.ID}})
	if p := wsWait(t, ctx, cb, "message"); p["mentions"] != nil {
		t.Errorf("a voice message kept mentions: %v", p["mentions"])
	}
}

func TestWS_Mentions_EveryoneNeedsAdminInBigChats(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()

	tokA := registerAndLogin(t, srv, "mb_owner", "Password123!")
	owner := getUser(t, srv, tokA)
	var ids []string
	var firstTok string
	for i := 0; i < models.MentionAllMaxMembers; i++ { // owner + 10 = 11 members
		name := "mb_user" + string(rune('a'+i))
		tok := registerAndLogin(t, srv, name, "Password123!")
		if i == 0 {
			firstTok = tok
		}
		u := getUser(t, srv, tok)
		befriend(t, st, owner.ID, u.ID)
		ids = append(ids, u.ID)
	}
	chID := createGroupChannel(t, srv, tokA, "big", ids...)

	// Started after the setup (11 Argon2id registrations): the deadline must only cover the socket waits.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	member, owned := wsDial(t, ctx, srv, firstTok), wsDial(t, ctx, srv, tokA)
	wsSync(t, ctx, member)
	wsSync(t, ctx, owned)

	// A plain member of an 11-member chat may not use @everyone / @here: the message is delivered without them.
	sendMentionMessage(t, ctx, member, chID, map[string]any{"mention_everyone": true, "mention_here": true})
	p := wsWait(t, ctx, owned, "message")
	if p["mention_everyone"] != nil || p["mention_here"] != nil {
		t.Fatalf("member's @everyone was accepted: %v", p)
	}
	if got := listedChannel(t, srv, tokA, chID).UnreadMentions; got != 0 {
		t.Errorf("owner counted a refused @everyone: %d", got)
	}

	wsWait(t, ctx, member, "message") // the member's own message comes back to them too

	// The owner may.
	sendMentionMessage(t, ctx, owned, chID, map[string]any{"mention_everyone": true})
	p = wsWait(t, ctx, member, "message")
	if p["mention_everyone"] != true {
		t.Fatalf("owner's @everyone was refused: %v", p)
	}
	if pr := wsWait(t, ctx, member, "channel_prefs"); pr["unread_mentions"] != float64(1) {
		t.Fatalf("member channel_prefs = %v", pr)
	}
}

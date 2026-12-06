package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"cove/backend/internal/models"
	"cove/backend/internal/store"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// wsWait reads frames until one of type typ arrives and returns its payload.
func wsWait(t *testing.T, ctx context.Context, c *websocket.Conn, typ string) map[string]any {
	t.Helper()
	for {
		var m models.WSMessage
		if err := wsjson.Read(ctx, c, &m); err != nil {
			t.Fatalf("waiting for %s: %v", typ, err)
		}
		if m.Type == typ {
			var p map[string]any
			if err := json.Unmarshal(m.Payload, &p); err != nil {
				t.Fatal(err)
			}
			return p
		}
	}
}

func saveTextMessage(t *testing.T, st *store.Store, channelID, senderID string) string {
	t.Helper()
	m := &models.Message{ID: store.NewMessageID(), ChannelID: channelID, SenderID: senderID, Type: models.MessageTypeText,
		Ciphertext: []byte("c"), Nonce: []byte("123456789012"), Compression: "none", SentAt: time.Now().UTC()}
	if err := st.SaveMessage(m); err != nil {
		t.Fatalf("save message: %v", err)
	}
	return m.ID
}

func reactionsOf(t *testing.T, srvURL, token, channelID, messageID string) []models.ReactionSummary {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srvURL+"/api/channels/"+channelID+"/messages?limit=100", token, nil))
	var page struct {
		Items []models.Message `json:"items"`
	}
	decodeJSON(t, resp, &page)
	for _, m := range page.Items {
		if m.ID == messageID {
			return m.Reactions
		}
	}
	t.Fatalf("message %s not in history", messageID)
	return nil
}

func TestWS_Reactions_FanOutLimitsAndHistory(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tokA := registerAndLogin(t, srv, "rx_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "rx_bob", "Password123!")
	tokE := registerAndLogin(t, srv, "rx_eve", "Password123!")
	alice, bob := getUser(t, srv, tokA), getUser(t, srv, tokB)
	befriend(t, st, alice.ID, bob.ID)
	chID := createGroupChannel(t, srv, tokA, "g", bob.ID)
	otherCh := createGroupChannel(t, srv, tokA, "other")
	msgID := saveTextMessage(t, st, chID, alice.ID)

	ca, cb, ce := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB), wsDial(t, ctx, srv, tokE)
	wsSync(t, ctx, ca)
	wsSync(t, ctx, cb)
	react := func(c *websocket.Conn, typ, channel, message, emoji string) {
		wsSend(t, ctx, c, typ, map[string]any{"channel_id": channel, "message_id": message, "emoji": emoji})
	}

	// Adding fans out to every member, the reactor included.
	react(ca, "reaction_add", chID, msgID, "👍")
	for _, c := range []*websocket.Conn{ca, cb} {
		p := wsWait(t, ctx, c, "reaction_update")
		if p["emoji"] != "👍" || p["user_id"] != alice.ID || p["added"] != true || p["count"] != float64(1) || p["message_id"] != msgID || p["channel_id"] != chID {
			t.Fatalf("reaction_update = %v", p)
		}
	}
	react(cb, "reaction_add", chID, msgID, "👍")
	if p := wsWait(t, ctx, ca, "reaction_update"); p["count"] != float64(2) || p["user_id"] != bob.ID {
		t.Fatalf("second reactor: %v", p)
	}
	wsWait(t, ctx, cb, "reaction_update")

	// A repeat changes nothing and announces nothing: the next update seen is for the next emoji.
	react(ca, "reaction_add", chID, msgID, "👍")
	react(ca, "reaction_add", chID, msgID, "❤️")
	if p := wsWait(t, ctx, ca, "reaction_update"); p["emoji"] != "❤️" {
		t.Fatalf("a repeated add was announced: %v", p)
	}
	react(ca, "reaction_add", chID, msgID, "custom:no")             // not an emoji
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "invalid_emoji" {
		t.Fatalf("invalid emoji: %v", p)
	}
	react(ca, "reaction_add", chID, msgID, ":nosuchemoji:") // unknown custom emoji
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "invalid_emoji" {
		t.Fatalf("unknown custom emoji: %v", p)
	}
	react(ca, "reaction_add", chID, "no-such-message", "😂")
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "not_found" {
		t.Fatalf("missing message: %v", p)
	}

	// Three different emoji per user, then the fourth is refused to that user only.
	react(ca, "reaction_add", chID, msgID, "😂")
	wsWait(t, ctx, ca, "reaction_update")
	react(ca, "reaction_add", chID, msgID, "😮")
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "reaction_user_limit" {
		t.Fatalf("per-user limit: %v", p)
	}
	react(cb, "reaction_add", chID, msgID, "😮")
	for {
		if p := wsWait(t, ctx, cb, "reaction_update"); p["emoji"] == "😮" {
			break
		}
	}

	// Members only, and the message has to belong to the channel.
	react(ce, "reaction_add", chID, msgID, "🎉")
	react(ca, "reaction_add", otherCh, msgID, "🎉")
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "not_found" {
		t.Fatalf("message of another channel: %v", p)
	}
	wsSync(t, ctx, ce)

	// History is aggregated per viewer.
	got := reactionsOf(t, srv.URL, tokA, chID, msgID)
	want := map[string]struct {
		count int
		me    bool
	}{"👍": {2, true}, "❤️": {1, true}, "😂": {1, true}, "😮": {1, false}}
	if len(got) != len(want) {
		t.Fatalf("history reactions = %+v", got)
	}
	for _, r := range got {
		w, ok := want[r.Emoji]
		if !ok || r.Count != w.count || r.Me != w.me || len(r.UserIDs) != r.Count {
			t.Errorf("reaction %+v, want %+v", r, w)
		}
	}
	if got[0].Emoji != "👍" || got[0].UserIDs[0] != alice.ID {
		t.Errorf("first emoji / first reactor not kept in order: %+v", got[0])
	}
	if b := reactionsOf(t, srv.URL, tokB, chID, msgID); !b[0].Me || b[1].Me {
		t.Errorf("bob's view: %+v", b)
	}

	// Removing announces, and an emoji nobody uses disappears.
	react(ca, "reaction_remove", chID, msgID, "❤️")
	if p := wsWait(t, ctx, cb, "reaction_update"); p["added"] != false || p["count"] != float64(0) || p["emoji"] != "❤️" {
		t.Fatalf("remove: %v", p)
	}
	react(ca, "reaction_remove", chID, msgID, "❤️") // nothing to remove: silent
	wsSync(t, ctx, ca)

	// A kicked member can no longer react.
	if err := st.RemoveMemberFromChannel(chID, bob.ID, models.StatusKicked); err != nil {
		t.Fatal(err)
	}
	react(cb, "reaction_remove", chID, msgID, "👍")
	wsSync(t, ctx, cb)
	for _, r := range reactionsOf(t, srv.URL, tokA, chID, msgID) {
		if r.Emoji == "👍" && r.Count != 2 {
			t.Fatalf("a kicked member changed reactions: %+v", r)
		}
	}

	// Deleting the message deletes its reactions.
	if err := st.DeleteMessage(chID, msgID); err != nil {
		t.Fatal(err)
	}
	if rs, err := st.GetReactions(chID, msgID, alice.ID); err != nil || len(rs) != 0 {
		t.Fatalf("reactions of a deleted message: %v %v", rs, err)
	}
}

func TestWS_Reactions_PerMessageLimit(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tokA := registerAndLogin(t, srv, "rl_alice", "Password123!")
	alice := getUser(t, srv, tokA)
	chID := createGroupChannel(t, srv, tokA, "g")
	msgID := saveTextMessage(t, st, chID, alice.ID)
	// Seven other users take 20 distinct emoji (3 each).
	n := 0
	for u := 0; u < 7 && n < models.MaxReactionsPerMessage; u++ {
		for k := 0; k < models.MaxReactionsPerUser && n < models.MaxReactionsPerMessage; k++ {
			if _, err := st.SetReaction(chID, msgID, fmt.Sprintf("x%d", u), fmt.Sprintf("%c", rune(0x1F600+n)), true); err != nil {
				t.Fatalf("seed %d: %v", n, err)
			}
			n++
		}
	}
	ca := wsDial(t, ctx, srv, tokA)
	wsSync(t, ctx, ca)
	wsSend(t, ctx, ca, "reaction_add", map[string]any{"channel_id": chID, "message_id": msgID, "emoji": "🙏"})
	if p := wsWait(t, ctx, ca, "reaction_error"); p["code"] != "reaction_limit" {
		t.Fatalf("per-message limit: %v", p)
	}
	// Joining an existing one is still fine.
	wsSend(t, ctx, ca, "reaction_add", map[string]any{"channel_id": chID, "message_id": msgID, "emoji": string(rune(0x1F600))})
	if p := wsWait(t, ctx, ca, "reaction_update"); p["count"] != float64(2) {
		t.Fatalf("join existing: %v", p)
	}
}

func TestCluster_ReactionsReachOtherNode(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	befriend(t, c.store, aliceID, bobID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID)
	msgID := saveTextMessage(t, c.store, channel, aliceID)

	aliceWS := c.a.connect(t, alice)
	bobWS := c.b.connect(t, bob)
	aliceWS.send("reaction_add", map[string]any{"channel_id": channel, "message_id": msgID, "emoji": "🔥"})
	bobWS.waitFor("reaction_update", msgID, aliceID, "🔥", `"added":true`)
	bobWS.send("reaction_add", map[string]any{"channel_id": channel, "message_id": msgID, "emoji": "🔥"})
	aliceWS.waitFor("reaction_update", msgID, bobID, `"count":2`)
	bobWS.send("reaction_remove", map[string]any{"channel_id": channel, "message_id": msgID, "emoji": "🔥"})
	aliceWS.waitFor("reaction_update", bobID, `"added":false`, `"count":1`)
}

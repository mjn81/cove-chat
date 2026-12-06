package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/models"
	"cove/backend/internal/store"

	"github.com/coder/websocket"
)

// sendPoll posts a poll message over the WebSocket. The server never reads the question and options, so the body is
// opaque bytes here.
func sendPoll(t *testing.T, ctx context.Context, c *websocket.Conn, channelID string, poll map[string]any) {
	t.Helper()
	wsSend(t, ctx, c, "message", map[string]any{
		"channel_id": channelID, "type": "poll", "ciphertext": []byte("opaque-question-and-options"),
		"nonce": []byte("123456789012"), "compression": "none", "poll": poll,
	})
}

func savePollMessage(t *testing.T, st *store.Store, channelID, senderID string, s models.PollSettings) string {
	t.Helper()
	m := &models.Message{ID: store.NewMessageID(), ChannelID: channelID, SenderID: senderID, Type: models.MessageTypePoll,
		Ciphertext: []byte("c"), Nonce: []byte("123456789012"), Compression: "none", SentAt: time.Now().UTC(), Poll: &s}
	if err := st.SaveMessage(m); err != nil {
		t.Fatalf("save poll: %v", err)
	}
	return m.ID
}

// historyOf returns the raw JSON body and the decoded message of the channel history.
func historyOf(t *testing.T, srvURL, token, channelID, messageID string) (string, models.Message) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srvURL+"/api/channels/"+channelID+"/messages?limit=100", token, nil))
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Items []models.Message `json:"items"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		t.Fatal(err)
	}
	for _, m := range page.Items {
		if m.ID == messageID {
			return string(raw), m
		}
	}
	t.Fatalf("message %s not in history", messageID)
	return "", models.Message{}
}

func floats(v any) []float64 {
	var out []float64
	for _, x := range v.([]any) {
		out = append(out, x.(float64))
	}
	return out
}

func TestWS_Polls_VotingClosingAndHistory(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tokA := registerAndLogin(t, srv, "pl_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "pl_bob", "Password123!")
	tokC := registerAndLogin(t, srv, "pl_carol", "Password123!")
	tokE := registerAndLogin(t, srv, "pl_eve", "Password123!")
	alice, bob, carol := getUser(t, srv, tokA), getUser(t, srv, tokB), getUser(t, srv, tokC)
	befriend(t, st, alice.ID, bob.ID)
	befriend(t, st, alice.ID, carol.ID)
	chID := createGroupChannel(t, srv, tokA, "g", bob.ID, carol.ID)
	if err := st.UpdateMemberRole(chID, carol.ID, models.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	ca, cb, cc, ce := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB), wsDial(t, ctx, srv, tokC), wsDial(t, ctx, srv, tokE)
	for _, c := range []*websocket.Conn{ca, cb, cc, ce} {
		wsSync(t, ctx, c)
	}

	// Settings are validated: 2 to 10 options, a close time in the future.
	for name, bad := range map[string]map[string]any{
		"one option":  {"options": 1},
		"11 options":  {"options": 11},
		"past close":  {"options": 2, "closes_at": time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)},
		"far close":   {"options": 2, "closes_at": time.Now().Add(800 * 24 * time.Hour).UTC().Format(time.RFC3339)},
		"no settings": nil,
	} {
		sendPoll(t, ctx, ca, chID, bad)
		if p := wsWait(t, ctx, ca, "message_error"); p["code"] != "poll_invalid" {
			t.Fatalf("%s: %v", name, p)
		}
	}

	// A valid multiple-choice, named poll reaches the members with its settings.
	sendPoll(t, ctx, ca, chID, map[string]any{"options": 3, "multiple": true})
	msg := wsWait(t, ctx, cb, "message")
	pollID := msg["id"].(string)
	if msg["type"] != "poll" || msg["poll"].(map[string]any)["options"] != float64(3) || msg["poll"].(map[string]any)["multiple"] != true {
		t.Fatalf("poll message = %v", msg)
	}
	wsWait(t, ctx, ca, "message")

	vote := func(c *websocket.Conn, channel, message string, opts ...int) {
		if opts == nil {
			opts = []int{}
		}
		wsSend(t, ctx, c, "poll_vote", map[string]any{"channel_id": channel, "message_id": message, "option_indexes": opts})
	}

	// Voting fans a tally out to every member; a named poll says who voted. Own votes go to the voter only.
	vote(cb, chID, pollID, 2, 0)
	// poll_me is sent before the broadcast, so it is read first.
	if p := wsWait(t, ctx, cb, "poll_me"); len(floats(p["my_votes"])) != 2 {
		t.Fatalf("poll_me = %v", p)
	}
	for _, c := range []*websocket.Conn{ca, cb, cc} {
		p := wsWait(t, ctx, c, "poll_update")
		if p["message_id"] != pollID || p["total_voters"] != float64(1) || p["closed"] != false || p["voter_id"] != bob.ID {
			t.Fatalf("poll_update = %v", p)
		}
		if cs := floats(p["counts"]); cs[0] != 1 || cs[1] != 0 || cs[2] != 1 {
			t.Fatalf("counts = %v", cs)
		}
		if _, leaked := p["my_votes"]; leaked {
			t.Fatalf("a broadcast carries a viewer's own votes: %v", p)
		}
	}
	vote(ca, chID, pollID, 1)
	wsWait(t, ctx, cc, "poll_update")
	wsWait(t, ctx, ca, "poll_update")
	// Only the voter got a poll_me; carol's connection saw none.
	for _, f := range wsSync(t, ctx, cc) {
		if f.Type == "poll_me" {
			t.Fatalf("poll_me reached another member: %s", f.Payload)
		}
	}

	// A repeat changes nothing and announces nothing (the voter still hears their selection).
	vote(cb, chID, pollID, 0, 2)
	wsWait(t, ctx, cb, "poll_me")
	for _, f := range wsSync(t, ctx, ca) {
		if f.Type == "poll_update" {
			t.Fatalf("an unchanged vote was announced: %s", f.Payload)
		}
	}

	// Refusals go to the sender alone.
	vote(cb, chID, pollID, 5)
	if p := wsWait(t, ctx, cb, "poll_error"); p["code"] != "poll_invalid" {
		t.Fatalf("bad option: %v", p)
	}
	vote(cb, chID, "no-such-message", 0)
	if p := wsWait(t, ctx, cb, "poll_error"); p["code"] != "not_found" {
		t.Fatalf("missing message: %v", p)
	}
	textID := saveTextMessage(t, st, chID, alice.ID)
	vote(cb, chID, textID, 0)
	if p := wsWait(t, ctx, cb, "poll_error"); p["code"] != "not_found" {
		t.Fatalf("a text message is not a poll: %v", p)
	}
	vote(ce, chID, pollID, 0) // not a member: dropped
	for _, f := range wsSync(t, ctx, ce) {
		if f.Type == "poll_update" || f.Type == "poll_me" {
			t.Fatalf("an outsider took part in a poll: %s", f.Payload)
		}
	}

	// History: counts, my votes for the caller, and the voters of a named poll.
	_, hm := historyOf(t, srv.URL, tokB, chID, pollID)
	ps := hm.PollState
	if ps == nil || ps.TotalVoters != 2 || ps.Counts[0] != 1 || ps.Counts[1] != 1 || ps.Counts[2] != 1 || len(ps.MyVotes) != 2 {
		t.Fatalf("bob's poll state = %+v", ps)
	}
	if len(ps.Voters) != 3 || len(ps.Voters[1]) != 1 || ps.Voters[1][0] != alice.ID {
		t.Fatalf("voters = %v", ps.Voters)
	}
	if _, hc := historyOf(t, srv.URL, tokC, chID, pollID); len(hc.PollState.MyVotes) != 0 {
		t.Fatalf("carol sees votes that are not hers: %+v", hc.PollState)
	}

	// Retract.
	vote(cb, chID, pollID)
	if p := wsWait(t, ctx, ca, "poll_update"); p["total_voters"] != float64(1) || p["voter_id"] != bob.ID {
		t.Fatalf("retract: %v", p)
	}

	// Closing: not a stranger-member, yes the creator or an admin.
	wsSend(t, ctx, cb, "poll_close", map[string]any{"channel_id": chID, "message_id": pollID})
	if p := wsWait(t, ctx, cb, "poll_error"); p["code"] != "forbidden" {
		t.Fatalf("close by a member: %v", p)
	}
	wsSend(t, ctx, cc, "poll_close", map[string]any{"channel_id": chID, "message_id": pollID})
	for _, c := range []*websocket.Conn{ca, cb} {
		if p := wsWait(t, ctx, c, "poll_update"); p["closed"] != true || p["total_voters"] != float64(1) {
			t.Fatalf("close by admin: %v", p)
		}
	}
	vote(cb, chID, pollID, 0)
	if p := wsWait(t, ctx, cb, "poll_error"); p["code"] != "poll_closed" {
		t.Fatalf("vote on a closed poll: %v", p)
	}
	if _, hm := historyOf(t, srv.URL, tokB, chID, pollID); !hm.PollState.Closed {
		t.Fatal("history does not say the poll is closed")
	}

	// A poll is not editable; its creator can delete it and the votes go with it.
	wsSend(t, ctx, ca, "message_edit", map[string]any{"channel_id": chID, "message_id": pollID, "ciphertext": []byte("x"), "nonce": []byte("123456789012")})
	wsSync(t, ctx, ca)
	if m, err := st.GetMessage(chID, pollID); err != nil || string(m.Ciphertext) != "opaque-question-and-options" {
		t.Fatalf("a poll was edited: %v %v", m, err)
	}
	wsSend(t, ctx, ca, "message_delete", map[string]any{"channel_id": chID, "message_id": pollID})
	wsWait(t, ctx, cb, "message_delete")
	if _, err := st.GetPollState(chID, pollID, alice.ID); err == nil {
		t.Fatal("the state of a deleted poll can still be read")
	}

	// The creator who is not an admin can close their own poll; a kicked member cannot vote.
	bobPoll := savePollMessage(t, st, chID, bob.ID, models.PollSettings{Options: 2})
	wsSend(t, ctx, cb, "poll_close", map[string]any{"channel_id": chID, "message_id": bobPoll})
	if p := wsWait(t, ctx, ca, "poll_update"); p["closed"] != true {
		t.Fatalf("close by the creator: %v", p)
	}
	open := savePollMessage(t, st, chID, alice.ID, models.PollSettings{Options: 2})
	if err := st.RemoveMemberFromChannel(chID, bob.ID, models.StatusKicked); err != nil {
		t.Fatal(err)
	}
	vote(cb, chID, open, 0)
	wsSync(t, ctx, cb)
	if ps, _ := st.GetPollState(chID, open, alice.ID); ps.TotalVoters != 0 {
		t.Fatalf("a kicked member voted: %+v", ps)
	}
}

func TestWS_Polls_AnonymousNeverLeaksVoters(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	tokA := registerAndLogin(t, srv, "an_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "an_bob", "Password123!")
	tokC := registerAndLogin(t, srv, "an_carol", "Password123!")
	alice, bob, carol := getUser(t, srv, tokA), getUser(t, srv, tokB), getUser(t, srv, tokC)
	befriend(t, st, alice.ID, bob.ID)
	befriend(t, st, alice.ID, carol.ID)
	chID := createGroupChannel(t, srv, tokA, "g", bob.ID, carol.ID)
	pollID := savePollMessage(t, st, chID, alice.ID, models.PollSettings{Options: 2, Anonymous: true})
	ca, cb, cc := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB), wsDial(t, ctx, srv, tokC)
	for _, c := range []*websocket.Conn{ca, cb, cc} {
		wsSync(t, ctx, c)
	}

	wsSend(t, ctx, cb, "poll_vote", map[string]any{"channel_id": chID, "message_id": pollID, "option_indexes": []int{1}})
	wsSend(t, ctx, cc, "poll_vote", map[string]any{"channel_id": chID, "message_id": pollID, "option_indexes": []int{1}})
	wsWait(t, ctx, cb, "poll_me")
	wsWait(t, ctx, cc, "poll_me")
	// Everything alice (the creator) and the voters received about the poll names nobody.
	for _, who := range []struct {
		c    *websocket.Conn
		name string
	}{{ca, "alice"}, {cb, "bob"}, {cc, "carol"}} {
		var last map[string]any
		for last == nil || last["total_voters"] != float64(2) {
			last = wsWait(t, ctx, who.c, "poll_update")
			for _, k := range []string{"voter_id", "voter_options", "voters", "user_id", "my_votes"} {
				if _, ok := last[k]; ok {
					t.Fatalf("%s: anonymous poll_update has %q: %v", who.name, k, last)
				}
			}
		}
		if cs := floats(last["counts"]); cs[0] != 0 || cs[1] != 2 {
			t.Fatalf("%s: counts = %v", who.name, cs)
		}
	}
	// A retraction and a re-vote are as anonymous as the first vote.
	wsSend(t, ctx, cb, "poll_vote", map[string]any{"channel_id": chID, "message_id": pollID, "option_indexes": []int{}})
	if p := wsWait(t, ctx, ca, "poll_update"); p["total_voters"] != float64(1) || p["voter_id"] != nil {
		t.Fatalf("anonymous retraction: %v", p)
	}

	// History: the creator, a voter and a bystander all see counts and their own vote, never voter ids.
	for name, tok := range map[string]string{"creator": tokA, "voter": tokC, "bystander": tokB} {
		raw, m := historyOf(t, srv.URL, tok, chID, pollID)
		for _, id := range []string{bob.ID, carol.ID} {
			if strings.Contains(raw, id) {
				t.Fatalf("%s: history of an anonymous poll contains voter id %s: %s", name, id, raw)
			}
		}
		if m.PollState.Voters != nil || m.PollState.TotalVoters != 1 || m.PollState.Counts[1] != 1 {
			t.Fatalf("%s: state %+v", name, m.PollState)
		}
	}
	if _, m := historyOf(t, srv.URL, tokC, chID, pollID); len(m.PollState.MyVotes) != 1 || m.PollState.MyVotes[0] != 1 {
		t.Fatalf("carol's own vote is not reported to her: %+v", m.PollState)
	}
}

func TestWS_Polls_FederatedAndSaved(t *testing.T) {
	t.Parallel()
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tokA := registerAndLogin(t, srv, "fs_alice", "Password123!")
	alice := getUser(t, srv, tokA)
	ca := wsDial(t, ctx, srv, tokA)
	wsSync(t, ctx, ca)

	// A chat shared with another server refuses polls and votes with poll_unsupported.
	chID := createGroupChannel(t, srv, tokA, "shared")
	pollID := savePollMessage(t, st, chID, alice.ID, models.PollSettings{Options: 2})
	ch, err := st.GetChannel(chID)
	if err != nil {
		t.Fatal(err)
	}
	ch.FedDomains = []string{"peer.example"}
	if err := st.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}
	sendPoll(t, ctx, ca, chID, map[string]any{"options": 2})
	if p := wsWait(t, ctx, ca, "message_error"); p["code"] != "poll_unsupported" {
		t.Fatalf("poll in a shared chat: %v", p)
	}
	wsSend(t, ctx, ca, "poll_vote", map[string]any{"channel_id": chID, "message_id": pollID, "option_indexes": []int{0}})
	if p := wsWait(t, ctx, ca, "poll_error"); p["code"] != "poll_unsupported" {
		t.Fatalf("vote in a shared chat: %v", p)
	}
	wsSend(t, ctx, ca, "poll_close", map[string]any{"channel_id": chID, "message_id": pollID})
	if p := wsWait(t, ctx, ca, "poll_error"); p["code"] != "poll_unsupported" {
		t.Fatalf("close in a shared chat: %v", p)
	}

	// Saved Messages (one member) works end to end.
	code, saved := savedChat(t, srv, tokA)
	if code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("saved chat status %d", code)
	}
	sendPoll(t, ctx, ca, saved.ID, map[string]any{"options": 2})
	id := wsWait(t, ctx, ca, "message")["id"].(string)
	wsSend(t, ctx, ca, "poll_vote", map[string]any{"channel_id": saved.ID, "message_id": id, "option_indexes": []int{1}})
	if p := wsWait(t, ctx, ca, "poll_update"); p["total_voters"] != float64(1) || floats(p["counts"])[1] != 1 {
		t.Fatalf("vote in Saved Messages: %v", p)
	}
}

func TestCluster_PollsReachOtherNode(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	befriend(t, c.store, aliceID, bobID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID)
	named := savePollMessage(t, c.store, channel, aliceID, models.PollSettings{Options: 2})
	anon := savePollMessage(t, c.store, channel, aliceID, models.PollSettings{Options: 2, Anonymous: true})

	aliceWS := c.a.connect(t, alice)
	bobWS := c.b.connect(t, bob)
	vote := func(w *client, id string, opt int) {
		w.send("poll_vote", map[string]any{"channel_id": channel, "message_id": id, "option_indexes": []int{opt}})
	}
	vote(bobWS, named, 1)
	aliceWS.waitFor("poll_update", named, bobID, `"total_voters":1`)
	bobWS.waitFor("poll_me", named, `"my_votes":[1]`)
	vote(aliceWS, anon, 0)
	bobWS.waitFor("poll_update", anon, `"counts":[1,0]`)
	aliceWS.waitFor("poll_me", anon, `"my_votes":[0]`)
	if m, ok := bobWS.find("poll_update", anon); ok && strings.Contains(string(m.Payload), aliceID) {
		t.Fatalf("an anonymous poll_update names its voter across nodes: %s", m.Payload)
	}
	wsClose := func(w *client) {
		w.send("poll_close", map[string]any{"channel_id": channel, "message_id": named})
	}
	wsClose(aliceWS)
	bobWS.waitFor("poll_update", named, `"closed":true`)
}

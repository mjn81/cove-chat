package tests

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/bots"
	"cove/udpmedia"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestCluster_MessagesPresenceAndLogoutAcrossNodes(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)

	// A session made on one node works on the other.
	if got := status(t, c.b, http.MethodGet, "/api/me", alice, nil); got != http.StatusOK {
		t.Fatalf("alice's session on node B: %d", got)
	}
	befriend(t, c.store, aliceID, bobID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID)

	aliceWS := c.a.connect(t, alice)
	bobWS := c.b.connect(t, bob)
	// Presence crosses nodes: alice hears that bob connected elsewhere.
	aliceWS.waitFor("presence", bobID, "online")
	if !c.a.hub.IsUserOnline(bobID) {
		t.Fatal("node A must see bob online")
	}

	for i, text := range []string{"first", "second", "third"} {
		aliceWS.send("message", map[string]any{"channel_id": channel, "ciphertext": []byte(text), "nonce": []byte("123456789012")})
		bobWS.waitFor("message", base64.StdEncoding.EncodeToString([]byte(text)))
		_ = i
	}
	bobWS.send("message", map[string]any{"channel_id": channel, "ciphertext": []byte("reply"), "nonce": []byte("123456789012")})
	aliceWS.waitFor("message", base64.StdEncoding.EncodeToString([]byte("reply")))

	// A channel made on A hands its key to a member connected to B.
	second := createGroupChannel(t, c.a.srv, alice, "second", bobID)
	bobWS.waitFor("channel_key", second)

	// Signing bob out through node A closes his socket on node B.
	if got := status(t, c.b, http.MethodGet, "/api/me", bob, nil); got != http.StatusOK {
		t.Fatalf("before logout: %d", got)
	}
	if got := status(t, c.a, http.MethodPost, "/api/logout", bob, nil); got >= 300 {
		t.Fatalf("logout: %d", got)
	}
	eventually(t, "bob's socket on node B to close", bobWS.closed.Load)
	eventually(t, "node B to refuse the token", func() bool {
		return status(t, c.b, http.MethodGet, "/api/me", bob, nil) == http.StatusUnauthorized
	})
	aliceWS.waitFor("presence", bobID, "offline")
}

func TestCluster_DevicesAndPasswordChange(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	first, _ := c.user(t, "alice", c.a)
	resp := mustDo(t, newJSONReq(t, http.MethodPost, c.b.srv.URL+"/api/login", "", jsonBody(t, map[string]string{"username": "alice", "password": clusterPassword})))
	var second struct {
		Token string `json:"token"`
	}
	decodeJSON(t, resp, &second)
	secondWS := c.b.connect(t, second.Token)
	// "Sign out the other devices" on A reaches the session created on B.
	if got := status(t, c.a, http.MethodPost, "/api/sessions/terminate-others", first, nil); got >= 300 {
		t.Fatalf("terminate other sessions: %d", got)
	}
	eventually(t, "the other device's socket to close", secondWS.closed.Load)
	eventually(t, "the other device to be signed out", func() bool {
		return status(t, c.b, http.MethodGet, "/api/me", second.Token, nil) == http.StatusUnauthorized
	})
	if got := status(t, c.b, http.MethodGet, "/api/me", first, nil); got != http.StatusOK {
		t.Fatalf("the current session must survive: %d", got)
	}
}

func TestCluster_LiveSettingsApplyOnEveryNode(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	owner, _ := c.user(t, "owner", c.a)

	patch := func(n *testNode, changes map[string]any, password string) int {
		return status(t, n, http.MethodPatch, "/api/admin/config", owner, map[string]any{"changes": changes, "password": password})
	}
	if got := patch(c.a, map[string]any{"registration.mode": "closed"}, ""); got != http.StatusOK {
		t.Fatalf("patch: %d", got)
	}
	eventually(t, "node B to close registration", func() bool { return c.b.settings.RegistrationMode() == "closed" })
	if got := status(t, c.b, http.MethodPost, "/api/register", "", map[string]string{"username": "late", "password": clusterPassword}); got != http.StatusForbidden {
		t.Fatalf("registration on node B: %d", got)
	}

	if got := patch(c.b, map[string]any{"retention.messages_days": 30}, clusterPassword); got != http.StatusOK {
		t.Fatalf("patch retention: %d", got)
	}
	eventually(t, "node A to apply retention", func() bool { return c.a.settings.RetentionDays() == 30 })
	if c.a.settings.RegistrationMode() != "closed" {
		t.Fatal("an earlier change must be kept")
	}

	// The panel on either node shows the value in force.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, c.a.srv.URL+"/api/admin/config", owner, nil))
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(body), `"closed"`) {
		t.Fatalf("config on node A does not show the change: %s", body)
	}

	// The overview says so, so that panels do not offer what is refused below.
	resp = mustDo(t, newJSONReq(t, http.MethodGet, c.a.srv.URL+"/api/admin/overview", owner, nil))
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(body), `"clustered":true`) {
		t.Fatalf("the overview does not say the server is clustered: %s", body)
	}

	// What needs a restart, or works on one server only, is refused.
	if got := patch(c.a, map[string]any{"server.http_port": 4001}, clusterPassword); got != http.StatusConflict {
		t.Fatalf("restart-required setting: %d", got)
	}
	for _, path := range []string{"/api/admin/restart", "/api/admin/reset", "/api/admin/delete", "/api/admin/restore", "/api/admin/update"} {
		if got := status(t, c.a, http.MethodPost, path, owner, map[string]string{"password": clusterPassword}); got != http.StatusConflict {
			t.Fatalf("%s: %d", path, got)
		}
	}
}

func TestCluster_ThrottlesAreShared(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	c.user(t, "victim", c.a)
	guess := func(n *testNode, password string) int {
		return status(t, n, http.MethodPost, "/api/login", "", map[string]string{"username": "victim", "password": password})
	}
	for i := range 20 {
		n := c.a
		if i%2 == 1 {
			n = c.b
		}
		if got := guess(n, "wrong"); got != http.StatusUnauthorized {
			t.Fatalf("guess %d: %d", i, got)
		}
	}
	for _, n := range []*testNode{c.a, c.b} {
		if got := guess(n, clusterPassword); got != http.StatusTooManyRequests {
			t.Fatalf("node %s must be locked: %d", n.id, got)
		}
	}
}

func (c *testCluster) channelWith(t *testing.T) (alice, aliceID, bob, bobID, channel string) {
	t.Helper()
	alice, aliceID = c.user(t, "alice", c.a)
	bob, bobID = c.user(t, "bob", c.b)
	befriend(t, c.store, aliceID, bobID)
	channel = createGroupChannel(t, c.a.srv, alice, "team", bobID)
	return
}

func TestCluster_CallJoinFromTheNonOwningNode(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID, bob, bobID, channel := c.channelWith(t)
	aliceWS, bobWS := c.a.connect(t, alice), c.b.connect(t, bob)
	join := map[string]any{"channel_id": channel}

	aliceWS.send("call_join", join)
	aliceWS.waitFor("call_joined", channel)
	// Everyone is told, on both nodes.
	bobWS.waitFor("voice_update", aliceID)

	bobWS.send("call_join", join)
	joined := bobWS.waitFor("call_joined", channel)
	if !bytes.Contains(joined.Payload, []byte(aliceID)) {
		t.Fatalf("bob's answer must list alice: %s", joined.Payload)
	}
	aliceWS.waitFor("call_participant_joined", bobID)
	if got := c.a.engine.ActiveRooms()[channel]; len(got) != 2 {
		t.Fatalf("both belong to the room on node A: %v", got)
	}
	if got := c.b.engine.ActiveRooms(); len(got) != 0 {
		t.Fatalf("node B must host nothing: %v", got)
	}

	// A new socket on B is told about the call hosted by A.
	late := c.b.connect(t, bob)
	late.waitFor("voice_update", channel, aliceID, bobID)

	// Signalling other than the join is relayed too.
	bobWS.send("call_leave", join)
	aliceWS.waitFor("call_participant_left", bobID)

	// Removing a member through node B ends their media on node A.
	bobWS.send("call_join", join)
	eventually(t, "bob to be back", func() bool { return len(c.a.engine.ActiveRooms()[channel]) == 2 })
	if got := status(t, c.b, http.MethodDelete, "/api/channels/"+channel+"/members/"+bobID, alice, nil); got >= 300 {
		t.Fatalf("kick: %d", got)
	}
	eventually(t, "the kicked user to leave the room", func() bool { return len(c.a.engine.ActiveRooms()[channel]) == 1 })

	// The owner dies: its lease expires, and the next join picks a node that is alive.
	bobWS.forget()
	if got := status(t, c.b, http.MethodPost, "/api/channels/"+channel+"/members", alice, map[string]any{"user_ids": []string{bobID}}); got >= 300 {
		t.Fatalf("add back: %d", got)
	}
	c.a.tap.setCut(true)
	eventually(t, "the dead owner's call to be cleared", func() bool {
		_, ok := bobWS.find("voice_update", channel, `"users":[]`)
		return ok
	})
	bobWS.send("call_join", join)
	bobWS.waitFor("call_joined", channel)
	if got := c.b.engine.ActiveRooms()[channel]; len(got) != 1 {
		t.Fatalf("node B must host the new room: %v", got)
	}
	// Back again, the old owner gives its stale room up.
	c.a.tap.setCut(false)
	eventually(t, "node A to drop its stale room", func() bool { return len(c.a.engine.ActiveRooms()) == 0 })
}

func TestCluster_RawUDPCallsAreRelayed(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "raw_udp")
	alice, aliceID, bob, bobID, channel := c.channelWith(t)
	aliceWS, bobWS := c.a.connect(t, alice), c.b.connect(t, bob)
	join := func(cl *client) {
		_, req, err := udpmedia.NewClientJoin()
		if err != nil {
			t.Fatal(err)
		}
		cl.send("call_join", map[string]any{"channel_id": channel, "media": req})
	}
	join(aliceWS)
	aliceWS.waitFor("call_joined", channel, "server_pub")
	join(bobWS)
	bobWS.waitFor("call_joined", channel, "server_pub", aliceID)
	aliceWS.waitFor("call_participant_joined", bobID)
	if len(c.a.engine.ActiveRooms()[channel]) != 2 || len(c.b.engine.ActiveRooms()) != 0 {
		t.Fatalf("rooms: A %v, B %v", c.a.engine.ActiveRooms(), c.b.engine.ActiveRooms())
	}
	// Closing the last socket of a user ends their part of the call on the owner.
	_ = bobWS.conn.Close(websocket.StatusNormalClosure, "bye")
	eventually(t, "bob to leave the room", func() bool { return len(c.a.engine.ActiveRooms()[channel]) == 1 })
}

func TestCluster_LeaderFailover(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	eventually(t, "a leader", func() bool { return c.a.leading.Load() || c.b.leading.Load() })
	time.Sleep(clusterTTL)
	if c.a.leading.Load() == c.b.leading.Load() {
		t.Fatal("exactly one node leads")
	}
	leader, other := c.a, c.b
	leaderToken, leaderUser, otherToken := alice, aliceID, bob
	if c.b.leading.Load() {
		leader, other = c.b, c.a
		leaderToken, leaderUser, otherToken = bob, bobID, alice
	}
	leader.connect(t, leaderToken)
	watching := other.connect(t, otherToken)
	eventually(t, "presence to be shared", func() bool { return other.hub.IsUserOnline(leaderUser) })
	watching.forget()

	leader.tap.setCut(true) // the leader dies as far as the cluster can tell
	eventually(t, "the other node to take over", other.leading.Load)
	// The new leader cleans up after the dead node.
	watching.waitFor("presence", leaderUser, "offline")
	eventually(t, "the old leader to stop its jobs", func() bool { return !leader.leading.Load() })
}

func readyz(t *testing.T, n *testNode) (int, string) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, n.srv.URL+"/readyz", "", nil))
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(body))
}

func TestCluster_RedisOutageAndRecovery(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, _, bob, _, channel := c.channelWith(t)
	bobOnA := c.a.connect(t, bob)
	aliceWS, bobWS := c.a.connect(t, alice), c.b.connect(t, bob)
	aliceWS.send("call_join", map[string]any{"channel_id": channel})
	aliceWS.waitFor("call_joined", channel)
	c.user(t, "victim", c.a)

	c.redis.Close()
	for _, n := range []*testNode{c.a, c.b} {
		eventually(t, "node "+n.id+" to be unready", func() bool {
			code, body := readyz(t, n)
			return code == http.StatusServiceUnavailable && body == "not ready: redis"
		})
	}
	send := func(cl *client, text string) {
		cl.send("message", map[string]any{"channel_id": channel, "ciphertext": []byte(text), "nonce": []byte("123456789012")})
	}
	// The node keeps serving its own connections.
	send(aliceWS, "during")
	bobOnA.waitFor("message", base64.StdEncoding.EncodeToString([]byte("during")))
	// The call it hosts goes on; a call cannot be started where another node might already have one.
	if len(c.a.engine.ActiveRooms()[channel]) != 1 {
		t.Fatal("the hosted call must survive the outage")
	}
	bobWS.send("call_join", map[string]any{"channel_id": channel})
	bobWS.waitFor("call_error", channel)
	// The login throttle still holds, per node.
	guess := func(password string) int {
		return status(t, c.b, http.MethodPost, "/api/login", "", map[string]string{"username": "victim", "password": password})
	}
	for range 20 {
		guess("wrong")
	}
	if got := guess(clusterPassword); got != http.StatusTooManyRequests {
		t.Fatalf("throttle during the outage: %d", got)
	}
	// A sign-out during the outage cannot be announced, but the database is the truth.
	if got := status(t, c.a, http.MethodPost, "/api/logout", alice, nil); got >= 300 {
		t.Fatalf("logout: %d", got)
	}
	eventually(t, "node B to refuse the signed-out token", func() bool {
		return status(t, c.b, http.MethodGet, "/api/me", alice, nil) == http.StatusUnauthorized
	})

	if err := c.redis.Restart(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*testNode{c.a, c.b} {
		eventually(t, "node "+n.id+" to recover", func() bool { code, _ := readyz(t, n); return code == http.StatusOK })
	}
	i := 0
	eventually(t, "messages to cross nodes again", func() bool {
		i++
		text := "after" + strings.Repeat(".", i)
		send(bobOnA, text)
		time.Sleep(100 * time.Millisecond)
		_, ok := bobWS.find("message", base64.StdEncoding.EncodeToString([]byte(text)))
		return ok
	})
}

// TestCluster_NoPlaintextOnTheRedisWire records everything the nodes exchange with Redis while the server handles
// the plaintext it does see (bot events), session tokens, channel keys and a whisper.
func TestCluster_NoPlaintextOnTheRedisWire(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID, bob, bobID, channel := c.channelWith(t)

	resp := mustDo(t, newJSONReq(t, http.MethodPost, c.a.srv.URL+"/api/bots", alice, jsonBody(t, map[string]any{"username": "helperbot"})))
	var made struct {
		Bot struct {
			ID string `json:"id"`
		} `json:"bot"`
		Token string `json:"token"`
	}
	decodeJSON(t, resp, &made)
	if made.Token == "" {
		t.Fatalf("create bot: %d", resp.StatusCode)
	}
	if got := status(t, c.a, http.MethodPut, "/api/channels/"+channel+"/bots/"+made.Bot.ID, alice, map[string]any{"scopes": []string{"messages.read"}}); got != http.StatusOK {
		t.Fatalf("install bot: %d", got)
	}

	// The bot connects to node B; the messages are sent on node A.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	gateway, _, err := websocket.Dial(ctx, "ws"+c.b.srv.URL[4:]+"/gateway/bot", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"Bot " + made.Token}},
	})
	if err != nil {
		t.Fatalf("gateway: %v", err)
	}
	defer func() { _ = gateway.CloseNow() }()
	gateway.SetReadLimit(1 << 20)
	events := make(chan string, 100)
	go func() {
		for {
			var raw json.RawMessage
			if err := wsjson.Read(context.Background(), gateway, &raw); err != nil {
				return
			}
			events <- string(raw)
		}
	}()
	eventually(t, "node A to see the bot online", func() bool { return c.a.handler.Bots.Online(made.Bot.ID) })

	aliceWS, bobWS := c.a.connect(t, alice), c.b.connect(t, bob)
	const secret = "PLAINTEXT-MARKER-8f31c6 the launch code"
	nonce, ct, err := bots.Seal(c.store, c.kek, channel, []byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	aliceWS.send("message", map[string]any{"channel_id": channel, "ciphertext": ct, "nonce": nonce})
	bobWS.waitFor("message", base64.StdEncoding.EncodeToString(ct))
	for found := false; !found; {
		select {
		case e := <-events:
			found = strings.Contains(e, secret)
		case <-ctx.Done():
			t.Fatal("the bot on node B never got the message")
		}
	}

	// Whisper between the nodes, in both directions.
	const whisperKey, whisperBody = "WHISPER-PUBKEY-5ad1", "WHISPER-CIPHERTEXT-77e0"
	aliceWS.send("whisper_init", map[string]any{"session_id": "w1", "target_user_id": bobID, "pub_key": whisperKey})
	bobWS.waitFor("whisper_init", whisperKey)
	bobWS.send("whisper_accept", map[string]any{"session_id": "w1", "pub_key": "bob-key"})
	aliceWS.waitFor("whisper_accept", "bob-key")
	aliceWS.send("whisper_msg", map[string]any{"session_id": "w1", "ciphertext": whisperBody, "nonce": "n"})
	bobWS.waitFor("whisper_msg", whisperBody, aliceID)
	bobWS.send("whisper_msg", map[string]any{"session_id": "w1", "ciphertext": "back", "nonce": "n"})
	aliceWS.waitFor("whisper_msg", "back")

	// Sign out, so session announcements cross too.
	if got := status(t, c.a, http.MethodPost, "/api/logout", bob, nil); got >= 300 {
		t.Fatalf("logout: %d", got)
	}
	eventually(t, "bob's socket to close", bobWS.closed.Load)
	// Closing a socket for good ends the whisper session on both nodes.
	_ = aliceWS.conn.Close(websocket.StatusNormalClosure, "bye")
	eventually(t, "alice to be offline", func() bool { return !c.b.hub.IsUserOnline(aliceID) })

	ch, err := c.store.GetChannel(channel)
	if err != nil {
		t.Fatal(err)
	}
	key, err := c.store.DecryptChannelKey(ch, c.kek)
	if err != nil {
		t.Fatal(err)
	}
	wire := append(c.a.tap.captured(), c.b.tap.captured()...)
	if len(wire) < 1000 {
		t.Fatalf("the tap saw only %d bytes", len(wire))
	}
	banned := map[string]string{
		"message text":       "PLAINTEXT-MARKER",
		"message ciphertext": base64.StdEncoding.EncodeToString(ct),
		"whisper key":        whisperKey,
		"whisper message":    whisperBody,
		"session token":      alice,
		"bot token":          made.Token,
		"channel key":        base64.StdEncoding.EncodeToString(key),
		"user name":          "helperbot",
	}
	for what, s := range banned {
		for _, form := range []string{s, base64.StdEncoding.EncodeToString([]byte(s))} {
			if bytes.Contains(wire, []byte(form)) {
				t.Errorf("%s is visible on the Redis wire", what)
			}
		}
	}
	// Whisper is publish/subscribe only: nothing of it is a key.
	for _, k := range c.redis.Keys() {
		if strings.Contains(k, "whisper") || strings.Contains(k, "w1") {
			t.Errorf("unexpected key %q", k)
		}
	}
}

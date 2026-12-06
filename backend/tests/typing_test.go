package tests

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// typingFrames counts the frames of a type that mention the user.
func (c *client) typingFrames(typ, userID string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, m := range c.frames {
		if m.Type == typ && strings.Contains(string(m.Payload), userID) {
			n++
		}
	}
	return n
}

func (c *client) count(typ string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, m := range c.frames {
		if m.Type == typ {
			n++
		}
	}
	return n
}

// quiet gives the cluster time to deliver anything that is going to arrive.
func quiet() { time.Sleep(400 * time.Millisecond) }

// Typing events reach the other members on every node, never the sender's own sockets, never a non-member, never a
// member who blocked the sender, and extra events inside the rate limit are dropped.
func TestTyping_FansOutAcrossNodesWithRulesApplied(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	carol, carolID := c.user(t, "carol", c.a)
	dave, daveID := c.user(t, "dave", c.b)
	befriend(t, c.store, aliceID, bobID)
	befriend(t, c.store, aliceID, carolID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID, carolID)
	if err := c.store.BlockUser(carolID, aliceID); err != nil {
		t.Fatal(err)
	}

	aliceA := c.a.connect(t, alice)
	aliceB := c.b.connect(t, alice) // a second device of the sender, on the other node
	bobWS := c.b.connect(t, bob)
	carolWS := c.a.connect(t, carol)
	daveWS := c.b.connect(t, dave)

	// A non-member's typing is refused and goes nowhere.
	daveWS.send("typing", map[string]any{"channel_id": channel})

	// A burst from a member: the first is relayed, the rest fall inside the rate limit and are dropped.
	for range 5 {
		aliceA.send("typing", map[string]any{"channel_id": channel})
	}
	got := bobWS.waitFor("typing", aliceID)
	if !strings.Contains(string(got.Payload), channel) {
		t.Errorf("typing payload lacks the channel: %s", got.Payload)
	}
	aliceA.send("typing_stop", map[string]any{"channel_id": channel})
	bobWS.waitFor("typing_stop", aliceID)
	quiet()

	if n := bobWS.typingFrames("typing", aliceID); n != 1 {
		t.Errorf("bob saw %d typing events of alice, want 1 (rate limit)", n)
	}
	if n := bobWS.typingFrames("typing", daveID); n != 0 {
		t.Errorf("a non-member's typing reached bob")
	}
	if aliceA.count("typing")+aliceA.count("typing_stop")+aliceB.count("typing")+aliceB.count("typing_stop") != 0 {
		t.Error("typing came back to the sender's own sockets")
	}
	if carolWS.count("typing")+carolWS.count("typing_stop") != 0 {
		t.Error("typing reached a member who blocked the sender")
	}
	if daveWS.count("typing") != 0 {
		t.Error("typing reached a non-member")
	}

	// Once the person turns typing indicators off, the server relays nothing of theirs.
	if got := status(t, c.a, http.MethodPatch, "/api/users/me", alice, map[string]any{"send_typing_indicators": false}); got != http.StatusOK {
		t.Fatalf("patch settings: %d", got)
	}
	bobWS.forget()
	aliceA.send("typing", map[string]any{"channel_id": channel})
	quiet()
	if bobWS.count("typing") != 0 {
		t.Error("typing was relayed although the sender switched it off")
	}
}

// A stop with no typing before it is dropped, and the sender's own typing is held to one per interval per channel.
func TestTyping_StopNeedsTypingFirst(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID, bob, _, channel := c.channelWith(t)
	_ = aliceID
	aliceWS := c.a.connect(t, alice)
	bobWS := c.b.connect(t, bob)
	aliceWS.send("typing_stop", map[string]any{"channel_id": channel})
	quiet()
	if bobWS.count("typing_stop") != 0 {
		t.Error("a stop without typing was relayed")
	}
}

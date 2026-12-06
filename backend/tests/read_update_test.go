package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"cove/backend/internal/api"
)

// memberReads returns last_read_at of every member the caller is shown on the member list of a chat.
func memberReads(t *testing.T, n *testNode, token, channel string) map[string]time.Time {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, n.srv.URL+"/api/channels/"+channel+"/members", token, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("members status = %d", resp.StatusCode)
	}
	var page api.UserPageResponse
	decodeJSON(t, resp, &page)
	out := map[string]time.Time{}
	for _, m := range page.Items {
		if m.LastReadAt != nil {
			out[m.ID] = *m.LastReadAt
		}
	}
	return out
}

// readUpdateAt is the last_read_at of the newest read_update frame about the reader that the client holds.
func (c *client) readUpdateAt(t *testing.T, readerID string) time.Time {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	var last time.Time
	for _, m := range c.frames {
		if m.Type != "read_update" {
			continue
		}
		var p struct {
			UserID     string    `json:"user_id"`
			LastReadAt time.Time `json:"last_read_at"`
		}
		if json.Unmarshal(m.Payload, &p) == nil && p.UserID == readerID {
			last = p.LastReadAt
		}
	}
	return last
}

// A read receipt in a small chat reaches the other members on every node, never the reader, never a member who
// blocked the reader; the burst is coalesced (first at once, the latest after the interval) and the member list
// carries last_read_at for whoever may see it.
func TestReadUpdate_FansOutCoalescedAcrossNodesWithBlocksApplied(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	carol, carolID := c.user(t, "carol", c.a)
	befriend(t, c.store, aliceID, bobID)
	befriend(t, c.store, aliceID, carolID)
	channel := createGroupChannel(t, c.a.srv, alice, "team", bobID, carolID)
	if err := c.store.BlockUser(carolID, aliceID); err != nil {
		t.Fatal(err)
	}

	aliceA := c.a.connect(t, alice)
	aliceB := c.b.connect(t, alice)
	bobWS := c.b.connect(t, bob)
	carolWS := c.a.connect(t, carol)

	for range 5 {
		aliceA.send("read_receipt", map[string]any{"channel_id": channel})
	}
	first := bobWS.waitFor("read_update", aliceID)
	var p struct {
		ChannelID  string    `json:"channel_id"`
		UserID     string    `json:"user_id"`
		LastReadAt time.Time `json:"last_read_at"`
	}
	if err := json.Unmarshal(first.Payload, &p); err != nil || p.ChannelID != channel || p.UserID != aliceID || p.LastReadAt.IsZero() {
		t.Fatalf("read_update payload = %s (%v)", first.Payload, err)
	}
	// Inside the interval nothing else is delivered; after it the latest read arrives as one more event.
	time.Sleep(500 * time.Millisecond)
	if n := bobWS.typingFrames("read_update", aliceID); n != 1 {
		t.Errorf("bob saw %d read_updates inside the interval, want 1", n)
	}
	eventually(t, "the coalesced read_update", func() bool { return bobWS.typingFrames("read_update", aliceID) == 2 })
	uc, err := c.store.GetUserChannel(aliceID, channel)
	if err != nil {
		t.Fatal(err)
	}
	if got := bobWS.readUpdateAt(t, aliceID); !got.Equal(uc.LastReadAt) {
		t.Errorf("the latest read_update carries %v, the stored last_read_at is %v", got, uc.LastReadAt)
	}
	time.Sleep(2500 * time.Millisecond)
	if n := bobWS.typingFrames("read_update", aliceID); n != 2 {
		t.Errorf("bob saw %d read_updates for one burst, want 2", n)
	}

	if aliceA.count("read_update")+aliceB.count("read_update") != 0 {
		t.Error("read_update came back to the reader's own sockets")
	}
	if carolWS.count("read_update") != 0 {
		t.Error("read_update reached a member who blocked the reader")
	}

	// The member list answers the same question on load: bob sees alice, carol (who blocked her) does not, and
	// nobody is shown their own.
	if got := memberReads(t, c.b, bob, channel); got[aliceID].IsZero() || !got[bobID].IsZero() {
		t.Errorf("bob's member list reads = %v, want alice only", got)
	}
	if got := memberReads(t, c.a, carol, channel); !got[aliceID].IsZero() {
		t.Errorf("a member who blocked alice is shown her read time: %v", got)
	}

	// The block works both ways: carol blocked alice, so carol's own reads are hidden from alice as well, while
	// bob, who has no block with her, still gets them.
	carolWS.send("read_receipt", map[string]any{"channel_id": channel})
	bobWS.waitFor("read_update", carolID)
	time.Sleep(300 * time.Millisecond)
	if aliceA.count("read_update")+aliceB.count("read_update") != 0 {
		t.Error("read_update about a member who blocked the reader reached the blocked user")
	}
	if got := memberReads(t, c.a, alice, channel); !got[carolID].IsZero() {
		t.Errorf("alice is shown the read time of carol, who blocked her: %v", got)
	}
}

// With read receipts off nothing is shared and nothing is seen, in both directions, on the socket and in the API.
func TestReadUpdate_PrivacyOffHidesBothDirections(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	bob, bobID := c.user(t, "bob", c.b)
	befriend(t, c.store, aliceID, bobID)
	channel := createGroupChannel(t, c.a.srv, alice, "pair", bobID)

	if got := status(t, c.a, http.MethodGet, "/api/me", alice, nil); got != http.StatusOK {
		t.Fatalf("me: %d", got)
	}
	aliceA := c.a.connect(t, alice)
	bobWS := c.b.connect(t, bob)

	// Bob reads while sharing: alice sees it. Then bob turns receipts off: alice no longer gets or can load it.
	bobWS.send("read_receipt", map[string]any{"channel_id": channel})
	aliceA.waitFor("read_update", bobID)
	if got := memberReads(t, c.a, alice, channel); got[bobID].IsZero() {
		t.Fatal("alice cannot see bob's read time although he shares it")
	}
	if got := status(t, c.b, http.MethodPatch, "/api/users/me", bob, map[string]any{"send_read_receipts": false}); got != http.StatusOK {
		t.Fatalf("patch: %d", got)
	}
	aliceA.forget()
	bobWS.send("read_receipt", map[string]any{"channel_id": channel})
	time.Sleep(2500 * time.Millisecond)
	if aliceA.count("read_update") != 0 {
		t.Error("a read_update was relayed for a reader who switched read receipts off")
	}
	if got := memberReads(t, c.a, alice, channel); len(got) != 0 {
		t.Errorf("alice is shown the read time of someone who switched it off: %v", got)
	}

	// Bob (off) sees nothing of alice either, although she shares.
	bobWS.forget()
	aliceA.send("read_receipt", map[string]any{"channel_id": channel})
	time.Sleep(700 * time.Millisecond)
	if bobWS.count("read_update") != 0 {
		t.Error("a member who switched read receipts off was sent a read_update")
	}
	if got := memberReads(t, c.b, bob, channel); len(got) != 0 {
		t.Errorf("a member who switched read receipts off is shown read times: %v", got)
	}

	// Turning it back on restores both.
	if got := status(t, c.b, http.MethodPatch, "/api/users/me", bob, map[string]any{"send_read_receipts": true}); got != http.StatusOK {
		t.Fatalf("patch: %d", got)
	}
	if got := memberReads(t, c.b, bob, channel); got[aliceID].IsZero() {
		t.Error("alice's read time is not shown after read receipts are back on")
	}
}

// The setting is reported on /api/me, defaults to on, and is changed through PATCH /api/users/me.
func TestReadUpdate_SettingOnMe(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, _ := c.user(t, "alice", c.a)
	read := func() bool {
		resp := mustDo(t, newJSONReq(t, http.MethodGet, c.b.srv.URL+"/api/me", alice, nil))
		var u api.UserResponse
		decodeJSON(t, resp, &u)
		if u.SendReadReceipts == nil {
			t.Fatal("send_read_receipts is missing from /api/me")
		}
		return *u.SendReadReceipts
	}
	if !read() {
		t.Error("read receipts are not on by default")
	}
	if got := status(t, c.a, http.MethodPatch, "/api/users/me", alice, map[string]any{"send_read_receipts": false}); got != http.StatusOK {
		t.Fatalf("patch: %d", got)
	}
	if read() {
		t.Error("the setting did not stick (read through the other node)")
	}
}

// Above models.MaxSeenMembers members "Seen" is off: no read_update and no last_read_at; at the limit it is on.
func TestReadUpdate_OnlyInSmallGroups(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID := c.user(t, "alice", c.a)
	var ids []string
	var tokens []string
	for i := range 20 {
		tok, id := c.user(t, fmt.Sprintf("m%02d", i), c.b)
		befriend(t, c.store, aliceID, id)
		ids = append(ids, id)
		tokens = append(tokens, tok)
	}
	// 1 + 19 = 20 members: on.
	small := createGroupChannel(t, c.a.srv, alice, "twenty", ids[:19]...)
	// 1 + 20 = 21 members: off.
	big := createGroupChannel(t, c.a.srv, alice, "twentyone", ids...)

	aliceA := c.a.connect(t, alice)
	memberWS := c.b.connect(t, tokens[0])

	aliceA.send("read_receipt", map[string]any{"channel_id": big})
	time.Sleep(700 * time.Millisecond)
	if memberWS.count("read_update") != 0 {
		t.Error("a read_update was sent in a group above the limit")
	}
	if got := memberReads(t, c.b, tokens[0], big); len(got) != 0 {
		t.Errorf("last_read_at is listed in a group above the limit: %v", got)
	}

	aliceA.send("read_receipt", map[string]any{"channel_id": small})
	memberWS.waitFor("read_update", aliceID, small)
	if got := memberReads(t, c.b, tokens[0], small); got[aliceID].IsZero() {
		t.Error("last_read_at is missing in a group at the limit")
	}
}

// The channel list carries the caller's own last_read_at (the read marker the "New messages" divider is placed from),
// moving forward with each read receipt and never exposing anyone else's.
func TestReadUpdate_ChannelListCarriesOwnMarker(t *testing.T) {
	t.Parallel()
	c := newTestCluster(t, "webrtc")
	alice, aliceID, bob, _, channel := c.channelWith(t)
	marker := func(token string) (time.Time, bool) {
		resp := mustDo(t, newJSONReq(t, http.MethodGet, c.a.srv.URL+"/api/channels", token, nil))
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		decodeJSON(t, resp, &page)
		for _, ch := range page.Items {
			if ch.ID == channel {
				if ch.LastReadAt == nil {
					return time.Time{}, false
				}
				return *ch.LastReadAt, true
			}
		}
		t.Fatalf("channel %s missing from the list", channel)
		return time.Time{}, false
	}
	before, _ := marker(alice)
	aliceWS := c.a.connect(t, alice)
	time.Sleep(20 * time.Millisecond)
	aliceWS.send("read_receipt", map[string]any{"channel_id": channel})
	eventually(t, "alice's marker to move", func() bool {
		got, ok := marker(alice)
		return ok && got.After(before)
	})
	uc, err := c.store.GetUserChannel(aliceID, channel)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := marker(alice); !got.Equal(uc.LastReadAt) {
		t.Errorf("list marker %v, stored %v", got, uc.LastReadAt)
	}
	// Bob never read: his own marker is not alice's.
	if got, ok := marker(bob); ok && got.Equal(uc.LastReadAt) {
		t.Error("bob's list shows alice's read marker")
	}
}

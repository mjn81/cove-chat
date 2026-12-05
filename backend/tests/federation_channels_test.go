package tests

// Federated group channels: one server is the channel's home, another holds a mirror of it for its member.
// Everything here runs two (or three) full servers on 127.0.0.1, like the direct-message tests.

import (
	"encoding/base64"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/ksuid"

	"cove/backend/internal/api"
	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// shareChannel is a home channel of from with to's member in it: from creates a group, looks the other up and
// invites them, and the test waits for the mirror to appear on the other server.
func shareChannel(t *testing.T, from, to *fedUser, name string, extra ...string) (homeID, mirrorID string) {
	t.Helper()
	members := []string{from.id}
	members = append(members, extra...)
	var ch api.ChannelResponse
	if code := from.do("POST", "/api/channels", map[string]any{"name": name, "members": members, "is_private": true}, &ch); code != 201 && code != 200 {
		t.Fatalf("create the home channel: %d", code)
	}
	from.invite(ch.ID, to)

	var mirror api.ChannelResponse
	eventually(t, "the mirror to arrive", func() bool {
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		to.do("GET", "/api/channels", nil, &page)
		for _, c := range page.Items {
			if c.FederatedDomain == from.node.domain && c.Name == name {
				mirror = c
				return true
			}
		}
		return false
	})
	to.ws.waitFor("channel_key", mirror.ID)
	return ch.ID, mirror.ID
}

// invite looks the other up by address and invites them into the channel, the way the member-add dialog does.
func (u *fedUser) invite(channelID string, other *fedUser) {
	t := u.node.t
	t.Helper()
	var found api.UserResponse
	if code := u.do("GET", "/api/federation/lookup?address="+other.name+"@"+other.node.domain, nil, &found); code != 200 {
		t.Fatalf("lookup %s: %d", other.name, code)
	}
	var added api.AddMembersResponse
	if code := u.do("POST", "/api/channels/"+channelID+"/members", map[string]any{"user_ids": []string{found.ID}}, &added); code != 200 {
		t.Fatalf("invite: %d", code)
	}
	if len(added.Added) != 1 || len(added.Skipped) != 0 {
		t.Fatalf("invite: %+v", added)
	}
}

func TestFederation_ChannelSharePostEditDelete(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	carol := a.user("carol") // a second local member, on the home server

	homeID, mirrorID := shareChannel(t, alice, bob, "observatory", carol.id)
	home, err := a.st.GetChannel(homeID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(home.FedDomains, []string{b.domain}) || home.FedConvID != home.ID {
		t.Fatalf("the home channel is not marked as shared: %+v", home)
	}
	if !a.keyEqual(homeID, b.key(mirrorID)) {
		t.Fatal("the two servers hold different channel keys")
	}
	mirror, err := b.st.GetChannel(mirrorID)
	if err != nil || mirror.FedDomain != a.domain || mirror.FedConvID != homeID || !mirror.IsPrivate {
		t.Fatalf("the mirror: %+v (%v)", mirror, err)
	}
	// The mirror knows the home side by name: its member plus one record per home member.
	var members struct {
		Items []api.UserResponse `json:"items"`
	}
	bob.do("GET", "/api/channels/"+mirrorID+"/members", nil, &members)
	if len(members.Items) != 3 {
		t.Fatalf("the mirror's members: %+v", members.Items)
	}
	shadowAlice, shadowCarol := store.RemoteUserID(a.domain, alice.id), store.RemoteUserID(a.domain, carol.id)
	for _, id := range []string{bob.id, shadowAlice, shadowCarol} {
		if !slices.ContainsFunc(members.Items, func(u api.UserResponse) bool { return u.ID == id }) {
			t.Fatalf("the mirror is missing member %s: %+v", id, members.Items)
		}
	}

	// The remote member posts; the home and its members see it, as the shadow of its author.
	fromBob := bob.send(mirrorID, "anyone at the telescope?")
	bob.ws.waitFor("message_delivery", fromBob.ID, `"delivery":"delivered"`)
	if state, _ := b.delivery(mirrorID, fromBob.ID); state != models.DeliveryDelivered {
		t.Fatalf("the home did not take the message: %q", state)
	}
	alice.ws.waitFor("message", fromBob.ID)
	stored, err := a.st.GetMessage(homeID, fromBob.ID)
	if err != nil || stored.SenderID != shadowBob(bob) {
		t.Fatalf("the home's copy: %+v (%v)", stored, err)
	}
	if got := a.texts(homeID); !slices.Equal(got, []string{"anyone at the telescope?"}) {
		t.Fatalf("alice reads %q", got)
	}

	// The home replies; the mirror takes it, and only when every server with a member has.
	fromAlice := alice.send(homeID, "setting up now")
	alice.ws.waitFor("message_delivery", fromAlice.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", fromAlice.ID)
	if got := b.texts(mirrorID); !slices.Equal(got, []string{"anyone at the telescope?", "setting up now"}) {
		t.Fatalf("bob reads %q", got)
	}
	if mirrored, err := b.st.GetMessage(mirrorID, fromAlice.ID); err != nil || mirrored.SenderID != shadowAlice {
		t.Fatalf("the mirror's copy: %+v (%v)", mirrored, err)
	}

	// Edits and deletes go both ways.
	bob.edit(mirrorID, fromBob.ID, "anyone still up there?")
	alice.ws.waitFor("message_update", fromBob.ID)
	alice.edit(homeID, fromAlice.ID, "setting up, one moment")
	bob.ws.waitFor("message_update", fromAlice.ID)
	if got := b.texts(mirrorID); !slices.Equal(got, []string{"anyone still up there?", "setting up, one moment"}) {
		t.Fatalf("after the edits bob reads %q", got)
	}
	bob.remove(mirrorID, fromBob.ID)
	alice.ws.waitFor("message_delete", fromBob.ID)
	alice.remove(homeID, fromAlice.ID)
	bob.ws.waitFor("message_delete", fromAlice.ID)
	eventually(t, "both copies to go", func() bool {
		return len(a.messages(homeID)) == 0 && len(b.messages(mirrorID)) == 0
	})

	// Nothing but envelopes crossed the wire: no message text and no channel key. (The channel's name does cross,
	// inside the invitation, just like a profile does.)
	for _, f := range []*fedNode{a, b} {
		f.wireMu.Lock()
		wire := f.wire.String()
		f.wireMu.Unlock()
		for _, plain := range []string{"telescope", base64.StdEncoding.EncodeToString(a.key(homeID))} {
			if strings.Contains(wire, plain) {
				t.Fatalf("%s received %q in the clear", f.domain, plain)
			}
		}
	}
	if !a.auditSoon("federation.channel_shared", b.domain) {
		t.Error("a has no audit entry for the channel it shared")
	}
	if !b.auditSoon("federation.channel_mirrored", a.domain) {
		t.Error("b has no audit entry for the mirror it made")
	}
}

func shadowBob(bob *fedUser) string { return store.RemoteUserID(bob.node.domain, bob.id) }

// TestFederation_ChannelFiles verifies the DM file exchange on a shared channel, both ways: a copy on every
// server it reaches, the message pointing at it, and the copy going with the message.
func TestFederation_ChannelFiles(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	homeID, mirrorID := shareChannel(t, alice, bob, "site reports")

	for _, dir := range []struct {
		from, to         *fedUser
		fromCh, toCh     string
		fromNode, toNode *fedNode
	}{{alice, bob, homeID, mirrorID, a, b}, {bob, alice, mirrorID, homeID, b, a}} {
		content := "the bytes of a report from " + dir.from.name
		fileID := uploadFile(t, dir.from.node.web, dir.from.token, dir.fromCh, content)
		sent := dir.from.sendTyped(dir.fromCh, "file", `{"file_id":"`+fileID+`","name":"report.txt","size":10}`)
		dir.from.ws.waitFor("message_delivery", sent.ID, `"delivery":"delivered"`)
		dir.to.ws.waitFor("message", sent.ID)
		got, err := dir.toNode.st.GetMessage(dir.toCh, sent.ID)
		if err != nil {
			t.Fatal(err)
		}
		copyID := fileOf(t, dir.toNode, dir.toCh, got)
		if copyID == fileID {
			t.Fatal("the received message still names the sender's file ID")
		}
		code, data := download(t, dir.to, copyID)
		if code != 200 || string(data) != content {
			t.Fatalf("download of the copy: %d %q", code, data)
		}
		if meta, err := dir.toNode.st.GetFile(copyID); err != nil || meta.ChannelID != dir.toCh || meta.MessageID != sent.ID {
			t.Fatalf("copied file record: %+v (%v)", meta, err)
		}
		// Deleting the message takes the copy with it.
		dir.from.remove(dir.fromCh, sent.ID)
		eventually(t, "the copy to go", func() bool { _, err := dir.toNode.st.GetFile(copyID); return err != nil })
	}
}

// TestFederation_ChannelFanOutThroughHome: with members on three servers, every post reaches the home, which
// orders it and hands it to each other server, in order and once.
func TestFederation_ChannelFanOutThroughHome(t *testing.T) {
	t.Parallel()
	n := newFedNetwork()
	a, b, c := n.node(t, "a.example.com"), n.node(t, "b.example.com"), n.node(t, "c.example.com")
	a.enable(b.domain, c.domain)
	b.enable(a.domain)
	c.enable(a.domain)
	alice, bob, carol := a.user("alice"), b.user("bob"), c.user("carol")

	homeID, bobMirror := shareChannel(t, alice, bob, "cross-server")
	alice.invite(homeID, carol)
	var carolMirror api.ChannelResponse
	eventually(t, "carol's mirror to arrive", func() bool {
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		carol.do("GET", "/api/channels", nil, &page)
		for _, ch := range page.Items {
			if ch.FederatedDomain == a.domain && ch.Name == "cross-server" {
				carolMirror = ch
				return true
			}
		}
		return false
	})
	carol.ws.waitFor("channel_key", carolMirror.ID)
	if !a.keyEqual(homeID, c.key(carolMirror.ID)) {
		t.Fatal("c holds a different channel key")
	}

	first := alice.send(homeID, "from the home")
	bob.ws.waitFor("message", first.ID)
	carol.ws.waitFor("message", first.ID)
	fromBob := bob.send(bobMirror, "from b")
	fromCarol := carol.send(carolMirror.ID, "from c")
	alice.ws.waitFor("message", fromBob.ID)
	alice.ws.waitFor("message", fromCarol.ID)
	bob.ws.waitFor("message", fromCarol.ID)
	carol.ws.waitFor("message", fromBob.ID)
	if got := a.texts(homeID); !slices.Equal(got, []string{"from the home", "from b", "from c"}) {
		t.Fatalf("the home reads %q", got)
	}
	// What the home forwards keeps the author and the order, on both mirrors.
	for _, viewer := range []struct {
		node *fedNode
		ch   string
	}{{b, bobMirror}, {c, carolMirror.ID}} {
		viewer.node.t.Helper()
		if got := viewer.node.texts(viewer.ch); !slices.Equal(got, []string{"from the home", "from b", "from c"}) {
			t.Fatalf("a mirror reads %q", got)
		}
	}
	// A post of one server is not sent back to the server it came from.
	b.wireMu.Lock()
	wire := b.wire.String()
	b.wireMu.Unlock()
	if strings.Contains(wire, fromBob.ID) {
		t.Fatal("b was sent its own member's message again")
	}

	// An edit by the author reaches every mirror; a delete too.
	bob.edit(bobMirror, fromBob.ID, "from b, corrected")
	carol.ws.waitFor("message_update", fromBob.ID)
	alice.ws.waitFor("message_update", fromBob.ID)
	alice.remove(homeID, first.ID)
	bob.ws.waitFor("message_delete", first.ID)
	carol.ws.waitFor("message_delete", first.ID)
	eventually(t, "the mirrors to catch up", func() bool {
		return len(b.messages(bobMirror)) == 2 && len(c.messages(carolMirror.ID)) == 2
	})
}

// TestFederation_ChannelPeerOfflineThenCatchesUp: a server that is down misses nothing, and its member's own
// posts wait for the home rather than blocking them.
func TestFederation_ChannelPeerOfflineThenCatchesUp(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	homeID, mirrorID := shareChannel(t, alice, bob, "slow news")

	b.offline.Store(true)
	var sent []*models.Message
	for _, text := range []string{"one", "two", "three"} {
		start := time.Now()
		sent = append(sent, alice.send(homeID, text))
		if time.Since(start) > 5*time.Second {
			t.Fatal("sending waited for the peer")
		}
	}
	alice.edit(homeID, sent[1].ID, "two, corrected")
	alice.remove(homeID, sent[2].ID)
	time.Sleep(200 * time.Millisecond)
	if state, _ := a.delivery(homeID, sent[0].ID); state != models.DeliveryPending {
		t.Fatalf("while the peer is down delivery = %q", state)
	}
	if a.queued(b.domain) == 0 {
		t.Fatal("nothing queued for the peer")
	}

	bob.ws.forget()
	b.offline.Store(false)
	// The home being reachable, the remote member posts for it directly; their words wait in the outbox like
	// everyone else's when the home then goes down.
	a.offline.Store(true)
	fromBob := bob.send(mirrorID, "still here")
	time.Sleep(200 * time.Millisecond)
	if b.queued(a.domain) == 0 {
		t.Fatal("nothing queued for the home")
	}

	a.offline.Store(false)
	eventually(t, "the queues to drain", func() bool {
		return a.queued(b.domain) == 0 && b.queued(a.domain) == 0
	})
	if got := b.texts(mirrorID); !slices.Equal(got, []string{"one", "two, corrected", "still here"}) {
		t.Fatalf("after catching up bob reads %q", got)
	}
	alice.ws.waitFor("message", fromBob.ID)
	if got := a.texts(homeID); !slices.Equal(got, []string{"one", "two, corrected", "still here"}) {
		t.Fatalf("the home reads %q", got)
	}
	eventually(t, "delivery state", func() bool {
		state, _ := a.delivery(homeID, sent[0].ID)
		return state == models.DeliveryDelivered
	})
}

// TestFederation_ChannelRetentionMirrors: the mirror keeps at most what the home keeps, and the home's purges
// are passed on.
func TestFederation_ChannelRetentionMirrors(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")

	// A home channel that keeps its messages for a month.
	var ch api.ChannelResponse
	alice.do("POST", "/api/channels", map[string]any{"name": "kept briefly", "members": []string{alice.id}, "is_private": true}, &ch)
	alice.do("PATCH", "/api/channels/"+ch.ID, map[string]any{"retention_days": 30}, nil)
	alice.invite(ch.ID, bob)
	var mirror api.ChannelResponse
	eventually(t, "the mirror to arrive", func() bool {
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		bob.do("GET", "/api/channels", nil, &page)
		for _, c := range page.Items {
			if c.FederatedDomain == a.domain && c.Name == "kept briefly" {
				mirror = c
				return true
			}
		}
		return false
	})
	if mirror.RetentionDays != 30 {
		t.Fatalf("the mirror keeps its messages %d days, want the home's 30", mirror.RetentionDays)
	}

	sent := alice.send(ch.ID, "the news of the day")
	alice.ws.waitFor("message_delivery", sent.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", sent.ID)

	// The purger on the home removes the message; the mirror hears of it.
	stored, err := a.st.GetMessage(ch.ID, sent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.st.DeleteMessage(ch.ID, sent.ID); err != nil {
		t.Fatal(err)
	}
	a.fed.PurgeDeleted(mustChannel(t, a, ch.ID), []*models.Message{stored})
	eventually(t, "the mirror copy to go", func() bool { return len(b.messages(mirror.ID)) == 0 })

	// The same for a message of the remote member: the home purging it takes the copy on the member's own server too.
	fromBob := bob.send(mirror.ID, "old news from afar")
	alice.ws.waitFor("message", fromBob.ID)
	stored, err = a.st.GetMessage(ch.ID, fromBob.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.st.DeleteMessage(ch.ID, fromBob.ID); err != nil {
		t.Fatal(err)
	}
	a.fed.PurgeDeleted(mustChannel(t, a, ch.ID), []*models.Message{stored})
	eventually(t, "the author's copy to go", func() bool { return len(b.messages(mirror.ID)) == 0 })
}

func mustChannel(t *testing.T, f *fedNode, id string) *models.Channel {
	t.Helper()
	ch, err := f.st.GetChannel(id)
	if err != nil {
		t.Fatal(err)
	}
	return ch
}

// TestFederation_ChannelCloseOnLeaveAndDelete: when the last remote member leaves, or the home deletes the
// channel, the mirror is closed and the member keeps their copy.
func TestFederation_ChannelCloseOnLeaveAndDelete(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	homeID, mirrorID := shareChannel(t, alice, bob, "short lived")
	kept := alice.send(homeID, "the message that stays on both")
	alice.ws.waitFor("message_delivery", kept.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", kept.ID)

	// Kicking the remote member closes their mirror.
	if code := alice.do("DELETE", "/api/channels/"+homeID+"/members/"+shadowBob(bob), nil, nil); code != 200 {
		t.Fatalf("kick: %d", code)
	}
	eventually(t, "the mirror to close", func() bool {
		uc, err := b.st.GetUserChannel(bob.id, mirrorID)
		return err != nil || uc.Status != models.StatusActive
	})
	// The member keeps their copy of the messages.
	if len(b.messages(mirrorID)) != 1 {
		t.Fatalf("the member's copy is gone: %d messages", len(b.messages(mirrorID)))
	}
	home, err := a.st.GetChannel(homeID)
	if err != nil || len(home.FedDomains) != 0 {
		t.Fatalf("the channel is still marked as shared: %+v (%v)", home, err)
	}
	if !a.auditSoon("federation.channel_unshared", b.domain) {
		t.Error("no audit entry for the channel that stopped being shared on a")
	}
	if !b.auditSoon("federation.channel_closed", a.domain) {
		t.Error("no audit entry for the closed mirror on b")
	}

	// Deleting the home channel closes every mirror it still has.
	homeID, mirrorID = shareChannel(t, alice, bob, "dissolved")
	alice.do("DELETE", "/api/channels/"+homeID, nil, nil)
	eventually(t, "the second mirror to close", func() bool {
		uc, err := b.st.GetUserChannel(bob.id, mirrorID)
		return err != nil || uc.Status != models.StatusActive
	})
}

// TestFederation_ChannelRefusals: a peer that is not allowed, a member of no shared channel, and a replayed or
// tampered delivery can none of them touch a channel.
func TestFederation_ChannelRefusals(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	homeID, mirrorID := shareChannel(t, alice, bob, "guarded")

	// A channel of the home that nobody on b is in.
	var club api.ChannelResponse
	alice.do("POST", "/api/channels", map[string]any{"name": "secret club", "members": []string{alice.id}, "is_private": true}, &club)
	clubMsg := alice.send(club.ID, "the club's own")

	post := func(from *fedNode, fromCh, conversation, text string, fromUser map[string]any) map[string]any {
		return event(store.FedMessageCreate, conversation, fromUser, "", newMessage(from, fromCh, "text", text))
	}

	// A server nobody allowed is refused at the door. It cannot know the channel key, so its message is sealed
	// with one of its own.
	outsider := a.net.node(t, "c.example.com")
	outsider.enable(a.domain) // it allows a; a does not allow it
	ownKey, err := crypto.GenerateAES256Key()
	if err != nil {
		t.Fatal(err)
	}
	nonce, ciphertext, err := crypto.SealGCM(ownKey, []byte("let me in"))
	if err != nil {
		t.Fatal(err)
	}
	strangersPost := event(store.FedMessageCreate, homeID, map[string]any{"id": "x1", "username": "x"}, "",
		map[string]any{"id": ksuid.New().String(), "type": "text", "ciphertext": ciphertext, "nonce": nonce,
			"compression": "none", "sent_at": time.Now().UTC()})
	if code, body := newForged(outsider, a, "POST", "/fed/v1/events", map[string]any{"events": []any{strangersPost}}).do(t, a); code != 403 {
		t.Fatalf("a server that is not allowed: %d %s", code, body)
	}

	// A peer that is allowed but has no member in a channel writes into nothing.
	got := deliver(t, b, a, post(b, mirrorID, club.ID, "from the outside", wireFrom(bob)))
	if got[0] != "rejected:refused" {
		t.Fatalf("a post into a channel with no member of the peer: %v", got)
	}
	if texts := a.texts(club.ID); !slices.Equal(texts, []string{"the club's own"}) {
		t.Fatalf("the club changed: %q", texts)
	}
	_ = clubMsg

	// A second try changes nothing either.
	got = deliver(t, b, a, post(b, mirrorID, club.ID, "again", wireFrom(bob)))
	if got[0] != "rejected:refused" {
		t.Fatalf("a second try: %v", got)
	}

	// A replayed or tampered delivery never opens the door.
	body := map[string]any{"events": []any{post(a, homeID, homeID, "from the home", wireFrom(alice))}}
	q := newForged(a, b, "POST", "/fed/v1/events", body)
	if code, _ := q.do(t, b); code != 200 {
		t.Fatalf("a good delivery: %d", code)
	}
	if code, rbody := q.do(t, b); code != 401 || !strings.Contains(rbody, "replayed") {
		t.Fatalf("a replay: %d %s", code, rbody)
	}
	tampered := newForged(a, b, "POST", "/fed/v1/events", body)
	tampered.tamper = func(r *http.Request) {
		changed := `{"events":[{}]}`
		r.Body, r.ContentLength = io.NopCloser(strings.NewReader(changed)), int64(len(changed))
		r.GetBody = nil
	}
	if code, rbody := tampered.do(t, b); code != 401 || !strings.Contains(rbody, "digest_mismatch") {
		t.Fatalf("a tampered body: %d %s", code, rbody)
	}
}

// keyEqual compares the channel's key with one already decrypted elsewhere.
func (f *fedNode) keyEqual(channelID string, other []byte) bool {
	return string(f.key(channelID)) == string(other)
}

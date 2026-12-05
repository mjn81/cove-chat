package tests

// An invitation to a shared channel that can no longer be delivered, for whatever reason, must not leave a ghost
// member at the home: the member is removed, the audit log says so and the channel's admins are told.

import (
	"io"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/federation"
	"cove/backend/internal/store"
)

// pendingInvite makes alice invite bob to a new channel while mutate has changed the world, and returns the channel.
// The lookup comes first, so the home knows bob's server before anything changes.
func pendingInvite(t *testing.T, alice, bob *fedUser, name string, mutate func()) string {
	t.Helper()
	var ch api.ChannelResponse
	if code := alice.do("POST", "/api/channels", map[string]any{"name": name, "members": []string{alice.id}, "is_private": true}, &ch); code != 201 && code != 200 {
		t.Fatalf("create: %d", code)
	}
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+bob.node.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	mutate()
	var added api.AddMembersResponse
	if code := alice.do("POST", "/api/channels/"+ch.ID+"/members", map[string]any{"user_ids": []string{found.ID}}, &added); code != 200 || len(added.Added) != 1 {
		t.Fatalf("invite: %d %+v", code, added)
	}
	return ch.ID
}

// expectInviteRefused waits for the home to forget the invited member and to say so.
func expectInviteRefused(t *testing.T, a, b *fedNode, alice, bob *fedUser, channelID string) {
	t.Helper()
	eventually(t, "the home to take the member out", func() bool {
		home, err := a.st.GetChannel(channelID)
		return err == nil && !a.active(shadowBob(bob), channelID) && len(home.FedDomains) == 0
	})
	eventually(t, "the audit entry", func() bool { return a.auditHas("federation.invite_refused", b.domain) })
	alice.ws.waitFor("channel_update", channelID, "invite_refused")
	eventually(t, "the queue to drain", func() bool { return a.queued(b.domain) == 0 })
	var page struct {
		Items []api.ChannelResponse `json:"items"`
	}
	bob.do("GET", "/api/channels", nil, &page)
	for _, c := range page.Items {
		if c.FederatedDomain != "" {
			t.Fatalf("something was created on b: %+v", c)
		}
	}
}

// b has federation off: it answers 404 federation_disabled, which is final.
func TestFederation_InviteRefusedWhenPeerFederationOff(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	id := pendingInvite(t, alice, bob, "b is off", func() {
		if err := b.fed.Apply(federation.Settings{Enabled: false}); err != nil {
			t.Fatal(err)
		}
	})
	expectInviteRefused(t, a, b, alice, bob, id)
}

// b no longer allows a: it answers 403 not_allowed, which is final.
func TestFederation_InviteRefusedWhenPeerNoLongerAllowsUs(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	id := pendingInvite(t, alice, bob, "b dropped a", func() {
		if err := b.fed.Apply(b.settings("elsewhere.example.com")); err != nil {
			t.Fatal(err)
		}
	})
	expectInviteRefused(t, a, b, alice, bob, id)
}

// a's own policy stops permitting b while the invitation waits (b was unreachable): the whole queue fails.
func TestFederation_InviteRefusedWhenOurPolicyDropsThePeer(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	id := pendingInvite(t, alice, bob, "a dropped b", func() { b.offline.Store(true) })
	if err := a.fed.Apply(a.settings("elsewhere.example.com")); err != nil {
		t.Fatal(err)
	}
	expectInviteRefused(t, a, b, alice, bob, id)
}

// An invitation that waited longer than the queue keeps events is given up, and told.
func TestFederation_InviteRefusedWhenExpired(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	id := pendingInvite(t, alice, bob, "waited too long", func() { b.offline.Store(true) })
	items, err := a.st.FederationOutbox(b.domain, 0)
	if err != nil || len(items) == 0 {
		t.Fatalf("outbox: %v %d", err, len(items))
	}
	for _, it := range items {
		it.QueuedAt = time.Now().Add(-8 * 24 * time.Hour).UTC()
		if err := a.st.EnqueueFederationEvent(it); err != nil {
			t.Fatal(err)
		}
	}
	expectInviteRefused(t, a, b, alice, bob, id)
}

// A 403 that is not final (b only paused a) keeps the invitation queued.
func TestFederation_InviteStaysQueuedWhilePeerOffline(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	id := pendingInvite(t, alice, bob, "b is away", func() { b.offline.Store(true) })
	time.Sleep(500 * time.Millisecond)
	if a.queued(b.domain) == 0 || !a.active(shadowBob(bob), id) {
		t.Fatal("an offline peer must not refuse the invitation")
	}
	b.offline.Store(false)
	bob.mirrorNamed(a, "b is away")
}

// The very first contact with b finds federation off there. b's discovery answers 404 federation_disabled, and the
// lookup that has to precede any invitation is refused synchronously (503 federation_unreachable): no shadow member
// and no outbox item can come out of it, so the outbox's first-contact branch is not reachable through an invitation.
func TestFederation_FirstContactWithPeerFederationOffIsRefusedAtLookup(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	if err := b.fed.Apply(federation.Settings{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.FederationPeer(b.domain); err == nil {
		t.Fatal("a must not know b yet")
	}
	res, err := b.peers.Client().Get(b.peers.URL + "/.well-known/cove/server")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != 404 || !strings.Contains(string(body), `"error":"federation_disabled"`) {
		t.Fatalf("discovery on b: %d %s", res.StatusCode, body)
	}
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+bob.node.domain, nil, &found); code != 503 {
		t.Fatalf("lookup of a peer with federation off: %d", code)
	}
	if p, err := a.st.FederationPeer(b.domain); err == nil && len(p.SigningKey) > 0 {
		t.Fatal("a pinned a peer that has federation off")
	}
	if a.queued(b.domain) != 0 {
		t.Fatal("nothing may be queued for b")
	}
}

// Same first contact, but a already holds a shadow member of b (looked up while b was on) and has lost its pin of b.
// The invitation is refused at the API (the member is skipped as unreachable), so nothing is added or queued.
func TestFederation_InviteWithoutPinnedPeerWhileFederationOffIsSkipped(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	var ch api.ChannelResponse
	if code := alice.do("POST", "/api/channels", map[string]any{"name": "never met b", "members": []string{alice.id}, "is_private": true}, &ch); code != 201 && code != 200 {
		t.Fatalf("create: %d", code)
	}
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+bob.node.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	if err := b.fed.Apply(federation.Settings{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.UpdateFederationPeer(b.domain, false, func(p *store.FederationPeer) error {
		p.SigningKey, p.BoxKey, p.KeyID, p.KeysCheckedAt = nil, nil, "", time.Time{}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var added api.AddMembersResponse
	if code := alice.do("POST", "/api/channels/"+ch.ID+"/members", map[string]any{"user_ids": []string{found.ID}}, &added); code != 200 {
		t.Fatalf("invite: %d", code)
	}
	if len(added.Added) != 0 || len(added.Skipped) != 1 || added.Skipped[0].Reason != "apiErrors.federation_unreachable" {
		t.Fatalf("invite: %+v", added)
	}
	if a.active(shadowBob(bob), ch.ID) || a.queued(b.domain) != 0 {
		t.Fatal("no member and no queue expected")
	}
}

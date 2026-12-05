package tests

// Membership of shared channels: several members per server, members of a third server, leaving, refused
// invitations and what a shared channel does not allow.

import (
	"slices"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// mirrorNamed waits until u's list holds the mirror of home's channel called name.
func (u *fedUser) mirrorNamed(home *fedNode, name string) api.ChannelResponse {
	t := u.node.t
	t.Helper()
	var found api.ChannelResponse
	eventually(t, u.name+"'s mirror of "+name, func() bool {
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		u.do("GET", "/api/channels", nil, &page)
		for _, c := range page.Items {
			if c.FederatedDomain == home.domain && c.Name == name {
				found = c
				return true
			}
		}
		return false
	})
	return found
}

func (u *fedUser) members(channelID string) map[string]api.UserResponse {
	var page struct {
		Items []api.UserResponse `json:"items"`
	}
	u.do("GET", "/api/channels/"+channelID+"/members", nil, &page)
	out := map[string]api.UserResponse{}
	for _, m := range page.Items {
		out[m.ID] = m
	}
	return out
}

func (f *fedNode) active(userID, channelID string) bool {
	uc, err := f.st.GetUserChannel(userID, channelID)
	return err == nil && uc.Status == models.StatusActive
}

// Two members of one server share one mirror: each appears once, and removing one leaves the other.
func TestFederation_ChannelTwoMembersOfOneServer(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob, beth := a.user("alice"), b.user("bob"), b.user("beth")
	homeID, mirrorID := shareChannel(t, alice, bob, "pair")
	alice.invite(homeID, beth)
	if got := beth.mirrorNamed(a, "pair"); got.ID != mirrorID {
		t.Fatalf("beth has a second mirror: %s and %s", got.ID, mirrorID)
	}
	shadowAlice := store.RemoteUserID(a.domain, alice.id)
	eventually(t, "the member list to settle", func() bool { return a.queued(b.domain) == 0 })
	got := bob.members(mirrorID)
	if len(got) != 3 || got[bob.id].ID == "" || got[beth.id].ID == "" || got[shadowAlice].ID == "" {
		t.Fatalf("the mirror's members: %+v", got)
	}

	// A message reaches the server once, whatever its number of members.
	first := alice.send(homeID, "to both of you")
	alice.ws.waitFor("message_delivery", first.ID, `"delivery":"delivered"`)
	bob.ws.waitFor("message", first.ID)
	beth.ws.waitFor("message", first.ID)

	if code := alice.do("DELETE", "/api/channels/"+homeID+"/members/"+shadowBob(bob), nil, nil); code != 200 {
		t.Fatalf("kick: %d", code)
	}
	eventually(t, "bob to be out", func() bool { return !b.active(bob.id, mirrorID) })
	eventually(t, "the queue to drain", func() bool { return a.queued(b.domain) == 0 })
	if !b.active(beth.id, mirrorID) {
		t.Fatal("kicking bob closed beth's mirror too")
	}
	fromBeth := beth.send(mirrorID, "still here")
	beth.ws.waitFor("message_delivery", fromBeth.ID, `"delivery":"delivered"`)
	second := alice.send(homeID, "good")
	beth.ws.waitFor("message", second.ID)
}

// A member from a third server is shown with their own server's name and is not mistaken for anyone of the home.
func TestFederation_ChannelThirdServerMember(t *testing.T) {
	t.Parallel()
	n := newFedNetwork()
	a, b, c := n.node(t, "a.example.com"), n.node(t, "b.example.com"), n.node(t, "c.example.com")
	a.enable(b.domain, c.domain)
	b.enable(a.domain)
	c.enable(a.domain)
	alice, bob, carol := a.user("alice"), b.user("bob"), c.user("carol")
	homeID, bobMirror := shareChannel(t, alice, bob, "three")
	alice.invite(homeID, carol)
	carolMirror := carol.mirrorNamed(a, "three")
	carol.ws.waitFor("channel_key", carolMirror.ID)

	fromCarol := carol.send(carolMirror.ID, "from c")
	bob.ws.waitFor("message", fromCarol.ID)
	msg, err := b.st.GetMessage(bobMirror, fromCarol.ID)
	if err != nil {
		t.Fatal(err)
	}
	author := bob.members(bobMirror)[msg.SenderID]
	if author.Username != "carol" || author.Domain != c.domain {
		t.Fatalf("carol on bob's server is shown as %s@%s", author.Username, author.Domain)
	}
	// The home vouches for her; that record never stands in for a real account anywhere.
	if code := bob.do("GET", "/api/federation/lookup?address=carol@"+a.domain, nil, nil); code != 404 {
		t.Fatalf("looking up carol@a: %d, want 404", code)
	}
	if code := bob.do("POST", "/api/channels", map[string]any{"name": "", "members": []string{msg.SenderID}, "is_private": true}, nil); code != 403 {
		t.Fatalf("a direct message with a vouched-for member: %d, want 403", code)
	}
	carol.edit(carolMirror.ID, fromCarol.ID, "from c, edited")
	bob.ws.waitFor("message_update", fromCarol.ID)
	carol.remove(carolMirror.ID, fromCarol.ID)
	bob.ws.waitFor("message_delete", fromCarol.ID)
}

// Creating a channel with a member of another server in it invites them, as adding one later does.
func TestFederation_ChannelCreatedWithRemoteMember(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+b.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	var ch api.ChannelResponse
	if code := alice.do("POST", "/api/channels", map[string]any{"name": "from the start", "members": []string{found.ID}, "is_private": true}, &ch); code != 201 {
		t.Fatalf("create: %d", code)
	}
	if !slices.Equal(ch.FederatedDomains, []string{b.domain}) || !slices.Contains(ch.Members, found.ID) {
		t.Fatalf("the new channel is not shared: %+v", ch)
	}
	bob.mirrorNamed(a, "from the start")
}

// A member of another server can leave, by either route a client uses, and the home forgets them.
func TestFederation_ChannelRemoteMemberLeaves(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	for _, route := range []struct{ name, suffix string }{{"delete the mirror", ""}, {"remove themselves", "/members/" + bob.id}} {
		homeID, mirrorID := shareChannel(t, alice, bob, route.name)
		if code := bob.do("DELETE", "/api/channels/"+mirrorID+route.suffix, nil, nil); code != 200 {
			t.Fatalf("%s: %d", route.name, code)
		}
		if b.active(bob.id, mirrorID) {
			t.Fatalf("%s: still a member of the mirror", route.name)
		}
		eventually(t, route.name+": the home to forget them", func() bool {
			ch, err := a.st.GetChannel(homeID)
			return err == nil && !a.active(shadowBob(bob), homeID) && len(ch.FedDomains) == 0
		})
		eventually(t, "the queues to drain", func() bool { return a.queued(b.domain) == 0 && b.queued(a.domain) == 0 })
		if b.active(bob.id, mirrorID) {
			t.Fatalf("%s: the mirror came back", route.name)
		}
	}
}

// A refused invitation leaves nobody behind at the home and creates nothing on the other server.
func TestFederation_ChannelRefusedInvitation(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	var ch api.ChannelResponse
	alice.do("POST", "/api/channels", map[string]any{"name": "unwanted", "members": []string{alice.id}, "is_private": true}, &ch)
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+b.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	// bob closes their account to strangers after alice found them: the invitation is refused where it arrives.
	record, err := b.st.GetUser(bob.id)
	if err != nil {
		t.Fatal(err)
	}
	record.DMPermission = "nobody"
	if err := b.st.UpdateUser(record); err != nil {
		t.Fatal(err)
	}
	var added api.AddMembersResponse
	if code := alice.do("POST", "/api/channels/"+ch.ID+"/members", map[string]any{"user_ids": []string{found.ID}}, &added); code != 200 || len(added.Added) != 1 {
		t.Fatalf("invite: %d %+v", code, added)
	}
	eventually(t, "the home to take the member out", func() bool {
		home, err := a.st.GetChannel(ch.ID)
		return err == nil && !a.active(shadowBob(bob), ch.ID) && len(home.FedDomains) == 0
	})
	if !a.auditSoon("federation.invite_refused", b.domain) {
		t.Error("no audit entry for the refused invitation")
	}
	alice.send(ch.ID, "just me now")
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

// Bots of one server may not read what people of another write.
func TestFederation_NoBotsInSharedChannels(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	bot := e.createBot(t, e.owner, "helper", nil)
	channelID := e.channel(t, "shared")
	ch, err := e.store.GetChannel(channelID)
	if err != nil {
		t.Fatal(err)
	}
	ch.AddFedDomain("b.example.com")
	if err := e.store.UpdateChannel(ch); err != nil {
		t.Fatal(err)
	}
	resp := e.do(t, "PUT", "/api/channels/"+channelID+"/bots/"+bot.ID, e.owner, map[string]any{"scopes": []string{"messages.read"}})
	wantStatus(t, resp, 403)
}

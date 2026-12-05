package tests

// Two (or three) full servers federating with each other: the behaviour of direct messages across servers.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

func download(t *testing.T, u *fedUser, fileID string) (int, []byte) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, "GET", u.node.web.URL+"/api/files/"+fileID, u.token, nil))
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func fileOf(t *testing.T, f *fedNode, channelID string, m *models.Message) string {
	t.Helper()
	plain, err := crypto.OpenGCM(f.key(channelID), m.Nonce, m.Ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		FileID string `json:"file_id"`
		Name   string `json:"name"`
	}
	if err := json.Unmarshal(plain, &body); err != nil || body.Name != "report.txt" {
		t.Fatalf("file message body: %s (%v)", plain, err)
	}
	return body.FileID
}

func TestFederation_DirectMessagesBothWays(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")

	chA := alice.openDM(bob)
	// Opening it again returns the same conversation.
	if again := alice.openDM(bob); again.ID != chA.ID {
		t.Fatalf("second open made another conversation: %s != %s", again.ID, chA.ID)
	}

	secret := "meet at the observatory"
	first := alice.send(chA.ID, secret)
	if first.Delivery != models.DeliveryPending {
		t.Fatalf("delivery of a new message = %q, want pending", first.Delivery)
	}
	alice.ws.waitFor("message_delivery", first.ID, `"delivery":"delivered"`)

	chB := bob.remoteChannel(alice)
	bob.ws.waitFor("channel_key", chB.ID)
	bob.ws.waitFor("message", first.ID)
	if got := b.texts(chB.ID); !slices.Equal(got, []string{secret}) {
		t.Fatalf("bob reads %q", got)
	}
	if !bytes.Equal(a.key(chA.ID), b.key(chB.ID)) {
		t.Fatal("the two servers hold different conversation keys")
	}
	received, err := b.st.GetMessage(chB.ID, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := b.st.GetUser(received.SenderID)
	if err != nil || !shadow.IsRemote() || shadow.Domain != a.domain || shadow.Username != "alice" || shadow.ID == alice.id ||
		len(shadow.PwdHash) != 0 || shadow.ServerRole != "" {
		t.Fatalf("remote account on b: %+v (%v)", shadow, err)
	}
	if received.Delivery != "" {
		t.Fatalf("a received message has delivery %q", received.Delivery)
	}
	var page struct {
		Items []api.ChannelResponse `json:"items"`
	}
	bob.do("GET", "/api/channels", nil, &page)
	if len(page.Items) == 0 || page.Items[0].UnreadCount != 1 {
		t.Fatalf("bob's unread count: %+v", page.Items)
	}

	// Reply the other way, over the conversation the other server opened.
	reply := bob.send(chB.ID, "on my way")
	alice.ws.waitFor("message", reply.ID)
	bob.ws.waitFor("message_delivery", reply.ID, `"delivery":"delivered"`)

	// Edit and delete, from both sides.
	alice.edit(chA.ID, first.ID, "meet at the library")
	bob.ws.waitFor("message_update", first.ID)
	if got := b.texts(chB.ID); !slices.Equal(got, []string{"meet at the library", "on my way"}) {
		t.Fatalf("after the edit bob reads %q", got)
	}
	bob.remove(chB.ID, reply.ID)
	alice.ws.waitFor("message_delete", reply.ID)
	eventually(t, "the delete to reach a", func() bool { return len(a.messages(chA.ID)) == 1 })
	alice.remove(chA.ID, first.ID)
	bob.ws.waitFor("message_delete", first.ID)
	eventually(t, "the delete to reach b", func() bool { return len(b.messages(chB.ID)) == 0 })

	// A file each way: the receiver gets its own copy and the message points at it.
	for _, dir := range []struct {
		from, to     *fedUser
		fromCh, toCh string
	}{{alice, bob, chA.ID, chB.ID}, {bob, alice, chB.ID, chA.ID}} {
		content := "ciphertext bytes of a file from " + dir.from.name
		fileID := uploadFile(t, dir.from.node.web, dir.from.token, dir.fromCh, content)
		sent := dir.from.sendTyped(dir.fromCh, "file", `{"file_id":"`+fileID+`","name":"report.txt","size":10}`)
		dir.from.ws.waitFor("message_delivery", sent.ID, `"delivery":"delivered"`)
		dir.to.ws.waitFor("message", sent.ID)
		got, err := dir.to.node.st.GetMessage(dir.toCh, sent.ID)
		if err != nil {
			t.Fatal(err)
		}
		copyID := fileOf(t, dir.to.node, dir.toCh, got)
		if copyID == fileID {
			t.Fatal("the received message still names the sender's file ID")
		}
		code, data := download(t, dir.to, copyID)
		if code != 200 || string(data) != content {
			t.Fatalf("download of the copy: %d %q", code, data)
		}
		meta, err := dir.to.node.st.GetFile(copyID)
		if err != nil || meta.ChannelID != dir.toCh || meta.MessageID != sent.ID {
			t.Fatalf("copied file record: %+v (%v)", meta, err)
		}
		// Deleting the message takes the copy with it.
		dir.from.remove(dir.fromCh, sent.ID)
		eventually(t, "the copy to go", func() bool { _, err := dir.to.node.st.GetFile(copyID); return err != nil })
	}

	// Nothing but envelopes crossed the wire: no message text and no conversation key.
	for _, f := range []*fedNode{a, b} {
		f.wireMu.Lock()
		wire := f.wire.String()
		f.wireMu.Unlock()
		if len(wire) == 0 {
			t.Fatalf("%s received nothing", f.domain)
		}
		for _, plain := range []string{"observatory", "library", "on my way", "report.txt",
			base64.StdEncoding.EncodeToString(a.key(chA.ID))} {
			if strings.Contains(wire, plain) {
				t.Fatalf("%s received %q in the clear", f.domain, plain)
			}
		}
	}
	// The private keys are sealed at rest.
	rec, err := a.st.FederationIdentity()
	if err != nil {
		t.Fatal(err)
	}
	priv := a.signingKey()
	if bytes.Contains(rec.SigningSealed, priv.Seed()) || len(rec.SigningSealed) <= len(priv.Seed()) {
		t.Fatal("the signing key is not sealed")
	}
	chRecord, err := b.st.GetChannel(chB.ID)
	if err != nil || bytes.Contains(chRecord.AESKeyEncrypted, a.key(chA.ID)) {
		t.Fatalf("the conversation key is not sealed (%v)", err)
	}
	for _, action := range []string{"federation.peer_added", "federation.dm_opened", "federation.user_lookup"} {
		if !a.auditSoon(action, b.domain) {
			t.Errorf("a has no audit entry %s", action)
		}
	}
	if !b.auditSoon("federation.dm_received", a.domain) {
		t.Error("b has no audit entry for the conversation it received")
	}
}

func TestFederation_PeerOfflineThenCatchesUpInOrder(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	chA := alice.openDM(bob)
	first := alice.send(chA.ID, "hello")
	alice.ws.waitFor("message_delivery", first.ID, "delivered")
	chB := bob.remoteChannel(alice)

	b.offline.Store(true)
	var sent []*models.Message
	for _, text := range []string{"one", "two", "three", "four"} {
		start := time.Now()
		sent = append(sent, alice.send(chA.ID, text))
		if time.Since(start) > 5*time.Second {
			t.Fatal("sending waited for the peer")
		}
	}
	alice.edit(chA.ID, sent[1].ID, "two, corrected")
	alice.remove(chA.ID, sent[2].ID)
	time.Sleep(200 * time.Millisecond)
	if state, _ := a.delivery(chA.ID, sent[0].ID); state != models.DeliveryPending {
		t.Fatalf("while the peer is down delivery = %q", state)
	}
	if a.queued(b.domain) == 0 {
		t.Fatal("nothing queued")
	}

	bob.ws.forget()
	b.offline.Store(false)
	eventually(t, "the queue to drain", func() bool { return a.queued(b.domain) == 0 })
	want := []string{"hello", "one", "two, corrected", "four"}
	if got := b.texts(chB.ID); !slices.Equal(got, want) {
		t.Fatalf("after catching up bob reads %q, want %q", got, want)
	}
	eventually(t, "delivery state", func() bool {
		state, _ := a.delivery(chA.ID, sent[3].ID)
		return state == models.DeliveryDelivered
	})
	// Order of arrival is the order of sending, each once.
	bob.ws.waitFor("message", sent[3].ID)
	bob.ws.mu.Lock()
	var order []string
	for _, f := range bob.ws.frames {
		if f.Type == "message" {
			var m models.Message
			_ = json.Unmarshal(f.Payload, &m)
			order = append(order, m.ID)
		}
	}
	bob.ws.mu.Unlock()
	if !slices.Equal(order, []string{sent[0].ID, sent[1].ID, sent[3].ID}) {
		t.Fatalf("arrival order %v", order)
	}
	b.wireMu.Lock()
	wire := b.wire.String()
	b.wireMu.Unlock()
	if strings.Count(wire, sent[2].ID) > 1 {
		t.Fatal("a message deleted before delivery was sent")
	}

	// Delivering an event a second time changes nothing.
	stored, err := a.st.GetMessage(chA.ID, sent[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.st.EnqueueFederationEvent(&store.FederationOutboxItem{
		Domain: b.domain, Type: store.FedMessageCreate, ChannelID: chA.ID, MessageID: stored.ID, SenderID: alice.id,
	}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the duplicate to be accepted", func() bool { return a.queued(b.domain) == 0 })
	if got := b.texts(chB.ID); !slices.Equal(got, want) {
		t.Fatalf("a redelivery changed bob's messages: %q", got)
	}
}

func TestFederation_PauseRemoveAndDenyTakeEffectAtOnce(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	chA := alice.openDM(bob)
	first := alice.send(chA.ID, "hello")
	alice.ws.waitFor("message_delivery", first.ID, "delivered")
	chB := bob.remoteChannel(alice)

	owner := &models.User{ID: "x", Username: "admin"}
	// Paused on the receiving side: refused at the door, and the message waits.
	if err := b.fed.SetPeerStatus(owner, a.domain, store.PeerPaused); err != nil {
		t.Fatal(err)
	}
	waiting := alice.send(chA.ID, "are you there")
	eventually(t, "b to refuse", func() bool { return b.auditHas("federation.request_rejected", "peer_paused") })
	if got := b.texts(chB.ID); len(got) != 1 {
		t.Fatalf("a paused peer got through: %q", got)
	}
	if state, _ := a.delivery(chA.ID, waiting.ID); state != models.DeliveryPending {
		t.Fatalf("delivery = %q", state)
	}
	// And b sends nothing to a paused peer.
	before := len(a.snapshotRequests())
	held := bob.send(chB.ID, "held back")
	time.Sleep(300 * time.Millisecond)
	if got := len(a.snapshotRequests()); got > before {
		t.Fatalf("b contacted a paused peer: %v", a.snapshotRequests()[before:])
	}
	if state, _ := b.delivery(chB.ID, held.ID); state != models.DeliveryPending {
		t.Fatalf("delivery to a paused peer = %q", state)
	}
	if err := b.fed.SetPeerStatus(owner, a.domain, store.PeerActive); err != nil {
		t.Fatal(err)
	}
	eventually(t, "both queues to drain", func() bool { return a.queued(b.domain) == 0 && b.queued(a.domain) == 0 })

	// Removed: what is queued fails, and new messages are refused.
	a.offline.Store(true)
	lost := bob.send(chB.ID, "never arrives")
	if err := b.fed.SetPeerStatus(owner, a.domain, store.PeerRemoved); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the message to fail", func() bool {
		state, reason := b.delivery(chB.ID, lost.ID)
		return state == models.DeliveryFailed && reason == "peer_removed"
	})
	nonce, ciphertext := b.seal(chB.ID, "after removal")
	bob.ws.send("message", map[string]any{"channel_id": chB.ID, "type": "text", "ciphertext": ciphertext, "nonce": nonce})
	bob.ws.waitFor("message_error", "federation_peer_removed")
	a.offline.Store(false)
	if code, body := newForged(a, b, "GET", "/fed/v1/users/bob", nil).do(t, b); code != 403 {
		t.Fatalf("removed peer: %d %s", code, body)
	}

	// Denied by configuration: both directions stop.
	denied := a.settings(b.domain)
	denied.Deny = []string{b.domain}
	if err := a.fed.Apply(denied); err != nil {
		t.Fatal(err)
	}
	dials := a.net.dialsTo(b.domain)
	if code := alice.do("GET", "/api/federation/lookup?address=carol@"+b.domain, nil, nil); code != 403 {
		t.Fatalf("lookup of a denied domain: %d", code)
	}
	if code, _ := newForged(b, a, "GET", "/fed/v1/users/alice", nil).do(t, a); code != 403 {
		t.Fatalf("request from a denied domain: %d", code)
	}
	if got := a.net.dialsTo(b.domain); got != dials {
		t.Fatalf("a contacted a denied domain (%d connections)", got-dials)
	}
}

func (f *fedNode) snapshotRequests() []string {
	f.wireMu.Lock()
	defer f.wireMu.Unlock()
	return slices.Clone(f.requests)
}

func TestFederation_BlockingAndPrivacyAcrossServers(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	chA := alice.openDM(bob)
	first := alice.send(chA.ID, "hello")
	alice.ws.waitFor("message_delivery", first.ID, "delivered")
	chB := bob.remoteChannel(alice)
	shadow := store.RemoteUserID(a.domain, alice.id)

	if code := bob.do("PUT", "/api/users/"+shadow+"/relationship", map[string]any{"action": "block"}, nil); code != 200 {
		t.Fatalf("block: %d", code)
	}
	blocked := alice.send(chA.ID, "let me in")
	alice.ws.waitFor("message_delivery", blocked.ID, "failed")
	if state, reason := a.delivery(chA.ID, blocked.ID); state != models.DeliveryFailed || reason != "refused" {
		t.Fatalf("delivery = %q %q", state, reason)
	}
	alice.edit(chA.ID, first.ID, "edited while blocked")
	alice.ws.waitFor("message_delivery", first.ID, "failed")
	if got := b.texts(chB.ID); !slices.Equal(got, []string{"hello"}) {
		t.Fatalf("a blocked sender changed bob's messages: %q", got)
	}

	// "nobody may write to me" holds against other servers too.
	bob.do("PUT", "/api/users/"+shadow+"/relationship", map[string]any{"action": "unblock"}, nil)
	if code := bob.do("PATCH", "/api/users/me", map[string]any{"dm_permission": "nobody"}, nil); code != 200 {
		t.Fatalf("dm_permission: %d", code)
	}
	refused := alice.send(chA.ID, "still there?")
	alice.ws.waitFor("message_delivery", refused.ID, "failed")

	// Someone who cannot be written to from another server is not described to it either (friendship does not cross
	// servers, so "friends" is as closed as "nobody").
	askAboutBob := func() int {
		code, _ := newForged(a, b, "GET", "/fed/v1/users/bob", nil).do(t, b)
		return code
	}
	for _, pref := range []string{"nobody", "friends"} {
		if code := bob.do("PATCH", "/api/users/me", map[string]any{"dm_permission": pref}, nil); code != 200 {
			t.Fatalf("dm_permission %s: %d", pref, code)
		}
		if code := askAboutBob(); code != 404 {
			t.Fatalf("with dm_permission %q the profile of bob was given to server a: %d", pref, code)
		}
	}
	if code := bob.do("PATCH", "/api/users/me", map[string]any{"dm_permission": "everyone"}, nil); code != 200 {
		t.Fatalf("dm_permission everyone: %d", code)
	}
	if code := askAboutBob(); code != 200 {
		t.Fatalf("bob accepts direct messages from everyone again, but his profile was not given to server a: %d", code)
	}
}

func TestFederation_RemoteAccountsCannotSignInOrHoldRoles(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice := a.user("alice") // first account of a: its owner
	bob := b.user("bob")
	var found api.UserResponse
	if code := alice.do("GET", "/api/federation/lookup?address=bob@"+b.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	for _, name := range []string{"bob", "bob:" + b.domain} {
		resp := mustDo(t, newJSONReq(t, "POST", a.web.URL+"/api/login", "", jsonBody(t, map[string]string{"username": name, "password": fedPassword})))
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("signing in as the remote account %q: %d", name, resp.StatusCode)
		}
	}
	if _, err := a.st.AuthenticateUser("bob", ""); err == nil {
		t.Fatal("authenticated a remote account")
	}
	if err := a.st.SetServerRole(found.ID, models.ServerRoleAdmin); err == nil {
		t.Fatal("a remote account was made admin")
	}
	if err := a.st.TransferOwnership(alice.id, found.ID); err == nil {
		t.Fatal("a remote account was made owner")
	}
	if code := alice.do("PUT", "/api/admin/admins/bob", map[string]any{"password": fedPassword}, nil); code == 200 {
		t.Fatal("the admin API made a remote account admin")
	}
	// A local bob is a different account, and the remote one is not in search results or the user count.
	local := a.user("bob")
	if local.id == found.ID {
		t.Fatal("local and remote accounts share an ID")
	}
	var search struct {
		Items []api.UserResponse `json:"items"`
	}
	alice.do("GET", "/api/users?q=bob", nil, &search)
	for _, u := range search.Items {
		if u.ID == found.ID {
			t.Fatal("search returned a remote account")
		}
	}
	// A remote account joins a group only by invitation, and is always a plain member of it.
	group := createGroupChannel(t, a.web, alice.token, "team")
	var added api.AddMembersResponse
	alice.do("POST", "/api/channels/"+group+"/members", map[string]any{"user_ids": []string{found.ID}}, &added)
	if len(added.Added) != 1 || len(added.Skipped) != 0 {
		t.Fatalf("inviting a remote account to a channel: %+v", added)
	}
	if uc, err := a.st.GetUserChannel(found.ID, group); err != nil || uc.Role != models.RoleMember {
		t.Fatalf("an invited remote account is not a plain member: %+v (%v)", uc, err)
	}
	if code := alice.do("PATCH", "/api/channels/"+group+"/members/"+found.ID, map[string]any{"role": 10}, nil); code != 403 {
		t.Fatalf("giving a remote member a role: %d", code)
	}
	_ = bob
}

func TestFederation_ConversationRules(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	chA := alice.openDM(bob)
	if code := alice.do("DELETE", "/api/channels/"+chA.ID+"?for_both=true", nil, nil); code != 403 {
		t.Fatalf("delete for both: %d", code)
	}
	if code := alice.do("DELETE", "/api/channels/"+chA.ID+"/members/"+alice.id, nil, nil); code != 403 {
		t.Fatalf("leaving: %d", code)
	}
	// Invitations and stickers point at records of one server.
	for _, kind := range []string{"invite", "sticker"} {
		nonce, ciphertext := a.seal(chA.ID, "{}")
		alice.ws.send("message", map[string]any{"channel_id": chA.ID, "type": kind, "ciphertext": ciphertext, "nonce": nonce})
		alice.ws.waitFor("message_error", "federation_unsupported_type")
	}
	// A new name with "@" is refused while federating (it separates name and server in an address); one with ":" is fine.
	register := func(name string) int {
		resp := mustDo(t, newJSONReq(t, "POST", a.web.URL+"/api/register", "", jsonBody(t, map[string]string{"username": name, "password": fedPassword})))
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if code := register("eve@x"); code != 400 {
		t.Fatalf("registering a name with an at sign: %d", code)
	}
	if code := register("eve:x"); code != 201 {
		t.Fatalf("registering a name with a colon, which is an ordinary character now: %d", code)
	}
	for address, want := range map[string]int{
		"bob": 400, "bob@127.0.0.1": 400, "bob@localhost": 400, "bob@" + a.domain: 400,
		"nobody-here@" + b.domain: 404,
		"bob:" + b.domain:         400, // the old notation
		"bo@b@" + b.domain:        400, // only the last "@" separates
		"@bob@" + b.domain:        200, // a leading "@" is tolerated
	} {
		if code := alice.do("GET", "/api/federation/lookup?address="+address, nil, nil); code != want {
			t.Errorf("lookup %q: %d, want %d", address, code, want)
		}
	}
	// A domain that is not allowed is never contacted.
	dials := a.net.totalDials()
	if code := alice.do("GET", "/api/federation/lookup?address=mallory@evil.example.com", nil, nil); code != 403 {
		t.Fatalf("lookup of a domain that is not allowed: %d", code)
	}
	if a.net.totalDials() != dials {
		t.Fatal("a connection was made for a domain that is not allowed")
	}
}

func TestFederation_AvatarIsCopied(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	alice, bob := a.user("alice"), b.user("bob")
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")
	avatar := uploadFile(t, b.web, bob.token, "", string(png))
	if code := bob.do("PATCH", "/api/users/me", map[string]any{"avatar_id": avatar}, nil); code != 200 {
		t.Fatalf("set avatar: %d", code)
	}
	var found api.UserResponse
	alice.do("GET", "/api/federation/lookup?address=bob@"+b.domain, nil, &found)
	if found.AvatarID == "" || found.AvatarID == avatar {
		t.Fatalf("avatar of the remote account: %q", found.AvatarID)
	}
	if code, data := download(t, alice, found.AvatarID); code != 200 || !bytes.Equal(data, png) {
		t.Fatalf("copied avatar: %d (%d bytes)", code, len(data))
	}
}

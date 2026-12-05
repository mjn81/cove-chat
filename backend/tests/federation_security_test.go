package tests

// What a hostile or broken peer, or an outsider, cannot do.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/segmentio/ksuid"

	"cove/backend/internal/api"
	"cove/backend/internal/cluster"
	"cove/backend/internal/db"
	"cove/backend/internal/federation"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// talking is a pair of servers with a conversation between alice (on a) and bob (on b) that has one message each way.
type talking struct {
	a, b       *fedNode
	alice, bob *fedUser
	chA, chB   string
	fromAlice  *models.Message
	fromBob    *models.Message
}

func startTalking(t *testing.T) talking {
	t.Helper()
	a, b := fedPair(t)
	s := talking{a: a, b: b, alice: a.user("alice"), bob: b.user("bob")}
	s.chA = s.alice.openDM(s.bob).ID
	s.fromAlice = s.alice.send(s.chA, "from alice")
	s.alice.ws.waitFor("message_delivery", s.fromAlice.ID, "delivered")
	s.chB = s.bob.remoteChannel(s.alice).ID
	s.fromBob = s.bob.send(s.chB, "from bob")
	s.bob.ws.waitFor("message_delivery", s.fromBob.ID, "delivered")
	return s
}

// wireFrom describes u the way their own server would.
func wireFrom(u *fedUser) map[string]any { return map[string]any{"id": u.id, "username": u.name} }

// event builds one event for the delivery endpoint, about a conversation between from and to.
func event(kind, conversation string, from map[string]any, to string, message map[string]any) map[string]any {
	return map[string]any{"id": ksuid.New().String(), "type": kind, "conversation": conversation, "from": from, "to": to, "message": message}
}

func newMessage(f *fedNode, channelID, kind, text string) map[string]any {
	nonce, ciphertext := f.seal(channelID, text)
	return map[string]any{"id": ksuid.New().String(), "type": kind, "ciphertext": ciphertext, "nonce": nonce,
		"compression": "none", "sent_at": time.Now().UTC()}
}

// deliver posts events from one server to another, correctly signed, and returns "status[:reason]" for each.
func deliver(t *testing.T, from, to *fedNode, events ...map[string]any) []string {
	t.Helper()
	code, body := newForged(from, to, "POST", "/fed/v1/events", map[string]any{"events": events}).do(t, to)
	if code != 200 {
		t.Fatalf("delivery: %d %s", code, body)
	}
	var out struct {
		Results []struct {
			Status, Reason string
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil || len(out.Results) != len(events) {
		t.Fatalf("answer: %v %s", err, body)
	}
	results := make([]string, len(out.Results))
	for i, r := range out.Results {
		results[i] = strings.TrimSuffix(r.Status+":"+r.Reason, ":")
	}
	return results
}

func TestFederationSecurity_Signatures(t *testing.T) {
	t.Parallel()
	a, b := fedPair(t)
	a.user("alice")
	b.user("bob")
	good := func() forged { return newForged(a, b, "GET", "/fed/v1/users/bob", nil) }
	expect := func(name string, q forged, status int, reason string) {
		t.Helper()
		code, body := q.do(t, b)
		if code != status || !strings.Contains(body, reason) {
			t.Errorf("%s: %d %s, want %d %s", name, code, body, status, reason)
		}
	}
	// The hand-written signature is accepted, so the rejections below are for what each case changes.
	expect("well signed", good(), 200, `"bob"`)

	replayed := good()
	expect("first use", replayed, 200, `"bob"`)
	expect("replay", replayed, 401, "replayed")

	q := good()
	q.tamper = func(r *http.Request) { r.Header.Set("Signature", "sig1=:"+strings.Repeat("A", 86)+"==:") }
	expect("tampered signature", q, 401, "signature_invalid")

	q = good()
	q.tamper = func(r *http.Request) { r.URL.Path = "/fed/v1/users/alice" }
	expect("tampered path", q, 401, "signature_invalid")

	q = good()
	q.tamper = func(r *http.Request) { r.URL.RawQuery = "extra=1" }
	expect("tampered query", q, 401, "signature_invalid")

	post := newForged(a, b, "POST", "/fed/v1/events", map[string]any{"events": []any{}})
	post.tamper = func(r *http.Request) {
		changed := `{"events":[{}]}`
		r.Body, r.ContentLength = io.NopCloser(strings.NewReader(changed)), int64(len(changed))
		r.GetBody = nil
	}
	expect("tampered body", post, 401, "digest_mismatch")

	q = good()
	q.tamper = func(r *http.Request) { r.Header.Del("Signature") }
	expect("unsigned", q, 401, "signature_missing")

	q = good()
	q.destination = "c.example.com"
	expect("meant for another server", q, 401, "wrong_destination")

	q = good()
	q.created = time.Now().Add(-6 * time.Minute)
	expect("too old", q, 401, "signature_expired")
	q = good()
	q.created = time.Now().Add(6 * time.Minute)
	expect("from the future", q, 401, "signature_expired")

	// A key the server does not know for that domain.
	other := a.net.node(t, "c.example.com")
	other.enable(b.domain)
	q = good()
	q.key = other.signingKey()
	expect("signed with another key", q, 401, "signature_invalid")

	if !b.auditSoon("federation.request_rejected", a.domain+" replayed") {
		t.Error("the rejected replay is not in the audit log")
	}
}

func TestFederationSecurity_PolicyAndSpoofedSenders(t *testing.T) {
	t.Parallel()
	s := startTalking(t)
	c := s.a.net.node(t, "c.example.com")
	c.enable(s.b.domain) // c allows b; b does not allow c
	dials := s.a.net.dialsTo(c.domain)
	code, body := newForged(c, s.b, "GET", "/fed/v1/users/bob", nil).do(t, s.b)
	if code != 403 || !strings.Contains(body, "not_allowed") {
		t.Fatalf("a server that is not on the list: %d %s", code, body)
	}
	if got := s.a.net.dialsTo(c.domain); got != dials {
		t.Fatalf("b contacted a domain that is not allowed (%d connections)", got-dials)
	}

	// Now c is allowed too, and may still speak for nobody but its own users.
	if err := s.b.fed.Apply(s.b.settings(s.a.domain, c.domain)); err != nil {
		t.Fatal(err)
	}
	// Claiming to be a while signing with c's key.
	q := newForged(c, s.b, "GET", "/fed/v1/users/bob", nil)
	q.origin = s.a.domain
	if code, body := q.do(t, s.b); code != 401 {
		t.Fatalf("signing as another domain: %d %s", code, body)
	}
	// Naming a's domain for the sender in an event c signed.
	spoofed := wireFrom(s.alice)
	spoofed["domain"] = s.a.domain
	got := deliver(t, c, s.b, event(store.FedMessageCreate, s.chA, spoofed, s.bob.id, newMessage(s.b, s.chB, "text", "it is me")))
	if got[0] != "rejected:spoofed_sender" {
		t.Fatalf("spoofed sender: %v", got)
	}
	// c aiming at the conversation between a and b: it is not c's, so nothing in it can be touched, even when c
	// claims alice's own ID.
	del := event(store.FedMessageDelete, s.chA, wireFrom(s.alice), s.bob.id, map[string]any{"id": s.fromAlice.ID})
	edit := newMessage(s.b, s.chB, "text", "rewritten by c")
	edit["id"], edit["edited_at"] = s.fromAlice.ID, time.Now().UTC()
	got = deliver(t, c, s.b, del, event(store.FedMessageEdit, s.chA, wireFrom(s.alice), s.bob.id, edit),
		event(store.FedMessageCreate, s.chA, wireFrom(s.alice), s.bob.id, newMessage(s.b, s.chB, "text", "slipped in")))
	if got[2] != "rejected:missing_key" {
		t.Fatalf("a third server's events: %v", got)
	}
	if texts := s.b.texts(s.chB); !slices.Equal(texts, []string{"from alice", "from bob"}) {
		t.Fatalf("a third server changed the conversation: %q", texts)
	}
}

func TestFederationSecurity_OnlyOwnUsersAndOwnMessages(t *testing.T) {
	t.Parallel()
	s := startTalking(t)
	group := createGroupChannel(t, s.b.web, s.bob.token, "team")
	s.bob.ws = (&testNode{srv: s.b.web}).connect(t, s.bob.token)
	inGroup := s.bob.send(group, "group secret")

	edit := func(conv, id string, from map[string]any) map[string]any {
		m := newMessage(s.b, s.chB, "text", "rewritten by a")
		m["id"], m["edited_at"] = id, time.Now().UTC()
		return event(store.FedMessageEdit, conv, from, s.bob.id, m)
	}
	remove := func(conv, id string, from map[string]any) map[string]any {
		return event(store.FedMessageDelete, conv, from, s.bob.id, map[string]any{"id": id})
	}
	// A message of a local user, in the conversation the peer takes part in.
	got := deliver(t, s.a, s.b, edit(s.chA, s.fromBob.ID, wireFrom(s.alice)), remove(s.chA, s.fromBob.ID, wireFrom(s.alice)))
	if got[0] != "rejected:not_your_message" || got[1] != "rejected:not_your_message" {
		t.Fatalf("changing a local user's message: %v", got)
	}
	// Claiming to be the local user: the peer's IDs never name local accounts.
	got = deliver(t, s.a, s.b, remove(s.chA, s.fromBob.ID, map[string]any{"id": s.bob.id, "username": "bob"}),
		event(store.FedMessageCreate, s.chA, map[string]any{"id": s.bob.id, "username": "bob"}, s.bob.id, newMessage(s.b, s.chB, "text", "as bob")))
	if got[0] != "rejected:refused" || got[1] != "rejected:refused" {
		t.Fatalf("acting as a local user: %v", got)
	}
	// A local group channel is no conversation of the peer.
	deliver(t, s.a, s.b, edit(group, inGroup.ID, wireFrom(s.alice)), remove(group, inGroup.ID, wireFrom(s.alice)))
	got = deliver(t, s.a, s.b, event(store.FedMessageCreate, group, wireFrom(s.alice), s.bob.id, newMessage(s.b, group, "text", "into the group")))
	if got[0] != "rejected:missing_key" {
		t.Fatalf("writing to a group channel: %v", got)
	}
	if texts := s.b.texts(group); !slices.Equal(texts, []string{"group secret"}) {
		t.Fatalf("the group changed: %q", texts)
	}
	if texts := s.b.texts(s.chB); !slices.Equal(texts, []string{"from alice", "from bob"}) {
		t.Fatalf("the conversation changed: %q", texts)
	}

	// An ID that is already taken by somebody else's message cannot be overwritten.
	clash := newMessage(s.b, s.chB, "text", "overwrite")
	bobSent, err := ksuid.Parse(s.fromBob.ID)
	if err != nil {
		t.Fatal(err)
	}
	clash["id"], clash["sent_at"] = s.fromBob.ID, bobSent.Time()
	if got := deliver(t, s.a, s.b, event(store.FedMessageCreate, s.chA, wireFrom(s.alice), s.bob.id, clash)); got[0] != "rejected:id_conflict" {
		t.Fatalf("reusing an ID: %v", got)
	}

	// A file address pointing anywhere but a file path on the sender is not followed.
	for _, address := range []string{"https://evil.example.com/x", "//evil.example.com/fed/v1/files/x", "/api/files/x", "/fed/v1/files/../../x"} {
		ev := event(store.FedMessageCreate, s.chA, wireFrom(s.alice), s.bob.id, newMessage(s.b, s.chB, "file", `{"file_id":"f1","name":"x"}`))
		ev["file"] = map[string]any{"id": "f1", "size": 1, "url": address}
		if got := deliver(t, s.a, s.b, ev); got[0] != "rejected:file_invalid" {
			t.Errorf("file address %q: %v", address, got)
		}
	}
	if s.a.net.dialsTo("evil.example.com") != 0 {
		t.Error("b connected to the host named in a file address")
	}
}

func TestFederationSecurity_Bounds(t *testing.T) {
	t.Parallel()
	s := startTalking(t)
	status := func(q forged) int {
		code, _ := q.do(t, s.b)
		return code
	}
	if code := status(newForged(s.a, s.b, "POST", "/fed/v1/events", map[string]any{"padding": strings.Repeat("x", 4<<20)})); code != 413 {
		t.Errorf("oversized body: %d", code)
	}
	many := make([]map[string]any, 51)
	for i := range many {
		many[i] = event(store.FedMessageDelete, s.chA, wireFrom(s.alice), s.bob.id, map[string]any{"id": ksuid.New().String()})
	}
	if code := status(newForged(s.a, s.b, "POST", "/fed/v1/events", map[string]any{"events": many})); code != 400 {
		t.Errorf("oversized batch: %d", code)
	}

	message := func() map[string]any { return newMessage(s.b, s.chB, "text", "x") }
	with := func(change func(ev, from, msg map[string]any)) map[string]any {
		from, msg := wireFrom(s.alice), message()
		ev := event(store.FedMessageCreate, s.chA, from, s.bob.id, msg)
		change(ev, from, msg)
		return ev
	}
	cases := []struct {
		name, want string
		ev         map[string]any
	}{
		{"long event id", "rejected:invalid_event", with(func(ev, _, _ map[string]any) { ev["id"] = strings.Repeat("e", 65) })},
		{"conversation with a path", "rejected:invalid_event", with(func(ev, _, _ map[string]any) { ev["conversation"] = "../x" })},
		{"long user id", "rejected:invalid_sender", with(func(_, from, _ map[string]any) { from["id"] = strings.Repeat("u", 65) })},
		{"user id with separator", "rejected:invalid_sender", with(func(_, from, _ map[string]any) { from["id"] = "a:b" })},
		{"long name", "rejected:invalid_sender", with(func(_, from, _ map[string]any) { from["username"] = strings.Repeat("n", 200) })},
		{"message id", "rejected:invalid_message_id", with(func(_, _, m map[string]any) { m["id"] = "msg-1" })},
		{"message id far from its time", "rejected:invalid_message_id", with(func(_, _, m map[string]any) { m["sent_at"] = time.Now().Add(-48 * time.Hour) })},
		{"sent in the future", "rejected:invalid_time", with(func(_, _, m map[string]any) { m["sent_at"] = time.Now().Add(time.Hour) })},
		{"unknown message type", "rejected:invalid_message", with(func(_, _, m map[string]any) { m["type"] = "invite" })},
		{"long nonce", "rejected:invalid_message", with(func(_, _, m map[string]any) { m["nonce"] = make([]byte, 65) })},
		{"long ciphertext", "rejected:invalid_message", with(func(_, _, m map[string]any) { m["ciphertext"] = make([]byte, 1<<20+1) })},
		{"unknown kind of event", "rejected:unknown_type", with(func(ev, _, _ map[string]any) { ev["type"] = "channel.delete" })},
	}
	for _, c := range cases {
		if got := deliver(t, s.a, s.b, c.ev); got[0] != c.want {
			t.Errorf("%s: %v, want %s", c.name, got, c.want)
		}
	}
	if texts := s.b.texts(s.chB); len(texts) != 2 {
		t.Fatalf("a rejected event was stored: %q", texts)
	}

	// A file larger than this server accepts is refused, and the sender learns why.
	s.b.maxFile.Store(1024)
	fileID := uploadFile(t, s.a.web, s.alice.token, s.chA, strings.Repeat("z", 200<<10))
	sent := s.alice.sendTyped(s.chA, "file", `{"file_id":"`+fileID+`","name":"big.bin","size":1}`)
	s.alice.ws.waitFor("message_delivery", sent.ID, "failed")
	if state, reason := s.a.delivery(s.chA, sent.ID); state != models.DeliveryFailed || reason != "file_too_large" {
		t.Errorf("oversized file: %q %q", state, reason)
	}
	if _, err := s.b.st.GetMessage(s.chB, sent.ID); err == nil {
		t.Error("the message with the refused file was stored")
	}

	// A peer cannot open conversation after conversation with the same person.
	var last string
	for range 6 {
		ev := event(store.FedMessageCreate, ksuid.New().String(), wireFrom(s.alice), s.bob.id, message())
		ev["key"] = map[string]any{"ephemeral": make([]byte, 32), "nonce": make([]byte, 12), "ciphertext": make([]byte, 48)}
		last = deliver(t, s.a, s.b, ev)[0]
	}
	if last != "retry:bad_key" {
		t.Errorf("unreadable key: %v", last)
	}

	// One peer cannot flood the server.
	limited := false
	for range 100 {
		if status(newForged(s.a, s.b, "GET", "/fed/v1/users/bob", nil)) == 429 {
			limited = true
			break
		}
	}
	if !limited {
		t.Error("100 requests in a row were all accepted")
	}
}

func TestFederationSecurity_ChangedKeyNeedsAnAdmin(t *testing.T) {
	t.Parallel()
	s := startTalking(t)
	owner := &models.User{ID: "x", Username: "admin"}
	oldKey := s.a.signingKey()
	// a loses its database: same name, new key.
	s.a.peers.Close()
	reborn := s.a.net.node(t, s.a.domain)
	reborn.enable(s.b.domain)
	expire := func() {
		t.Helper()
		if _, err := s.b.st.UpdateFederationPeer(s.a.domain, false, func(p *store.FederationPeer) error {
			p.KeysCheckedAt = time.Now().Add(-2 * time.Hour)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	expire()
	ask := func() (int, string) { return newForged(reborn, s.b, "GET", "/fed/v1/users/bob", nil).do(t, s.b) }
	if code, body := ask(); code != 403 || !strings.Contains(body, "key_changed") {
		t.Fatalf("a new key: %d %s", code, body)
	}
	if !s.b.auditSoon("federation.key_changed", s.a.domain) {
		t.Error("the key change is not in the audit log")
	}
	status, err := s.b.fed.Status()
	if err != nil || len(status.Peers) != 1 || status.Peers[0].Status != "key_changed" || status.Peers[0].PendingKeyID == "" {
		t.Fatalf("status: %+v (%v)", status, err)
	}
	// Nothing goes to the peer meanwhile, and the old key is not enough either.
	waiting := s.bob.send(s.chB, "who are you now")
	time.Sleep(300 * time.Millisecond)
	if state, _ := s.b.delivery(s.chB, waiting.ID); state != models.DeliveryPending {
		t.Fatalf("delivery to a peer with a changed key = %q", state)
	}
	q := newForged(reborn, s.b, "GET", "/fed/v1/users/bob", nil)
	q.key = oldKey
	if code, _ := q.do(t, s.b); code == 200 {
		t.Fatal("the old key was accepted while a new one is pending")
	}
	if err := s.b.fed.AcceptKey(owner, s.a.domain, "ed25519:something-else"); err == nil {
		t.Fatal("accepted a key nobody published")
	}
	if code, _ := ask(); code != 403 {
		t.Fatalf("still pending: %d", code)
	}
	if err := s.b.fed.AcceptKey(owner, s.a.domain, status.Peers[0].PendingKeyID); err != nil {
		t.Fatal(err)
	}
	if code, body := ask(); code != 200 {
		t.Fatalf("after accepting: %d %s", code, body)
	}
	q = newForged(reborn, s.b, "GET", "/fed/v1/users/bob", nil)
	q.key = oldKey
	if code, _ := q.do(t, s.b); code != 401 {
		t.Fatalf("the replaced key: %d", code)
	}
}

func TestFederationSecurity_FileAddresses(t *testing.T) {
	t.Parallel()
	s := startTalking(t)
	c := s.a.net.node(t, "c.example.com")
	c.enable(s.a.domain)
	if err := s.a.fed.Apply(s.a.settings(s.b.domain, c.domain)); err != nil {
		t.Fatal(err)
	}
	const content = "the sealed file"
	fileID := uploadFile(t, s.a.web, s.alice.token, s.chA, content)
	sent := s.alice.sendTyped(s.chA, "file", `{"file_id":"`+fileID+`","name":"report.txt","size":1}`)
	s.alice.ws.waitFor("message_delivery", sent.ID, "delivered")
	s.b.wireMu.Lock()
	wire := s.b.wire.String()
	s.b.wireMu.Unlock()
	raw := regexp.MustCompile(`"url":"(/fed/v1/files/[^"]+)"`).FindStringSubmatch(wire)
	if raw == nil {
		t.Fatal("no file address was sent")
	}
	var address string
	if err := json.Unmarshal([]byte(`"`+raw[1]+`"`), &address); err != nil {
		t.Fatal(err)
	}
	get := func(from *fedNode, address string) (int, string) {
		q := newForged(from, s.a, "GET", address, nil)
		q.created = q.created.Add(time.Duration(s.a.skew.Load()))
		return q.do(t, s.a)
	}
	if code, body := get(s.b, address); code != 200 || body != content {
		t.Fatalf("the address as sent: %d %q", code, body)
	}
	for name, changed := range map[string]string{
		"another file":         strings.Replace(address, fileID, fileID+"x", 1),
		"another conversation": strings.Replace(address, "c="+s.chA, "c="+s.chA+"x", 1),
		"later expiry":         regexp.MustCompile(`exp=\d+`).ReplaceAllString(address, "exp=9999999999"),
		"no signature":         regexp.MustCompile(`&sig=[^&]+`).ReplaceAllString(address, ""),
	} {
		if changed == address {
			t.Fatalf("%s: the case changes nothing", name)
		}
		if code, body := get(s.b, changed); code != 403 {
			t.Errorf("%s: %d %q", name, code, body)
		}
	}
	// Another server, even an allowed one, cannot use b's address.
	if code, body := get(c, address); code != 403 || !strings.Contains(body, "bad_file_url") {
		t.Errorf("another peer: %d %q", code, body)
	}
	// Nor can anyone without a signature.
	resp, err := s.a.peers.Client().Get(s.a.peers.URL + address)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Errorf("unsigned fetch: %d", resp.StatusCode)
	}
	// It expires.
	s.a.skew.Store(int64(20 * time.Minute))
	if code, body := get(s.b, address); code != 403 || !strings.Contains(body, "file_url_expired") {
		t.Errorf("expired address: %d %q", code, body)
	}
	s.a.skew.Store(0)
	// And it dies with the message.
	s.alice.remove(s.chA, sent.ID)
	eventually(t, "the file to stop being served", func() bool { code, _ := get(s.b, address); return code == 404 })
}

// Not parallel: it looks at the stacks of every goroutine in the process, so another test running a federation
// service at the same time would make it fail.
func TestFederationSecurity_DisabledExposesNothing(t *testing.T) {
	n := newFedNetwork()
	off := n.node(t, "a.example.com")
	alice := off.user("alice")

	answer := func(f *fedNode, method, path string) (int, string) {
		req, err := http.NewRequest(method, f.peers.URL+path, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := f.peers.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	check := func(when string) {
		t.Helper()
		for _, r := range [][2]string{
			{"GET", "/.well-known/cove/server"}, {"POST", "/fed/v1/events"}, {"GET", "/fed/v1/users/alice"},
			{"GET", "/fed/v1/avatars/x"}, {"GET", "/fed/v1/files/x"},
		} {
			// A federation route says federation is off (so a peer gives up at once); it serves nothing else.
			const wantBody = "{\"error\":\"federation_disabled\",\"code\":\"not_found\"}\n"
			if code, body := answer(off, r[0], r[1]); code != 404 || body != wantBody {
				t.Errorf("%s: %s %s answers %d %q, want 404 %q", when, r[0], r[1], code, body, wantBody)
			}
			// Every other path that never existed keeps the router's own answer.
			if code, body := answer(off, r[0], strings.Replace(strings.Replace(r[1], "/fed/", "/gone/", 1), "/.well-known/cove/", "/.well-known/gone/", 1)); code != 404 || body != "404 page not found\n" {
				t.Errorf("%s: an unknown path answers %d %q", when, code, body)
			}
		}
		for _, path := range []string{"/api/version", "/api/server-info"} {
			var raw map[string]any
			alice.do("GET", path, nil, &raw)
			text, _ := json.Marshal(raw)
			if strings.Contains(string(text), "federation") {
				t.Errorf("%s: %s mentions federation: %s", when, path, text)
			}
		}
		if code := alice.do("GET", "/api/federation/lookup?address=bob@b.example.com", nil, nil); code != 404 {
			t.Errorf("%s: lookup answers %d", when, code)
		}
		stacks := make([]byte, 1<<20)
		stacks = stacks[:runtime.Stack(stacks, true)]
		if strings.Contains(string(stacks), "internal/federation.(*Service).dispatch") {
			t.Errorf("%s: a federation goroutine is running", when)
		}
	}
	check("never enabled")
	if _, err := off.st.FederationIdentity(); err != db.ErrNotFound {
		t.Errorf("a key exists although federation was never on: %v", err)
	}
	if n.totalDials() != 0 {
		t.Errorf("%d outgoing connections", n.totalDials())
	}
	// Names with "@" stay as they were allowed before.
	registerAndLogin(t, off.web, "old@style", fedPassword)

	// Switched on, then off again: the routes and the goroutine go, and nothing is sent.
	b := n.node(t, "b.example.com")
	off.enable(b.domain)
	b.enable(off.domain)
	bob := b.user("bob")
	chA := alice.openDM(bob).ID
	first := alice.send(chA, "hello")
	alice.ws.waitFor("message_delivery", first.ID, "delivered")
	if err := off.fed.Apply(federation.Settings{}); err != nil {
		t.Fatal(err)
	}
	if err := b.fed.Apply(federation.Settings{}); err != nil {
		t.Fatal(err)
	}
	dials := n.totalDials()
	check("switched off")
	nonce, ciphertext := off.seal(chA, "while off")
	alice.ws.send("message", map[string]any{"channel_id": chA, "type": "text", "ciphertext": ciphertext, "nonce": nonce})
	alice.ws.waitFor("message_error", "federation_disabled")
	time.Sleep(200 * time.Millisecond)
	if n.totalDials() != dials {
		t.Errorf("connections were made while off")
	}
	// An ordinary channel carries none of the new fields.
	group := createGroupChannel(t, off.web, alice.token, "plain")
	alice.ws = (&testNode{srv: off.web}).connect(t, alice.token)
	msg := alice.send(group, "local")
	stored, err := off.st.GetMessage(group, msg.ID)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := json.Marshal(stored)
	if strings.Contains(string(text), "delivery") {
		t.Errorf("a local message carries delivery fields: %s", text)
	}
}

func TestFederation_AdminAPI(t *testing.T) {
	t.Parallel()
	n := newFedNetwork()
	b := n.node(t, "b.example.com")
	b.enable("a.example.com")

	e := newAdminEnv(t, "open")
	if err := os.WriteFile(e.configPath, []byte("[registration]\nmode = \"open\"\n\n[federation]\ndomain = \"a.example.com\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fed := federation.New(federation.Deps{Store: e.store, KEK: e.handler.KEK, Storage: e.handler.Storage, Options: federation.Options{Dial: n.dial, RootCAs: n.roots}})
	t.Cleanup(fed.Close)
	e.handler.Federation = fed
	owner, admin, member := e.seedRoles(t)

	call := func(method, path, token string, body any, want int) string {
		t.Helper()
		resp := e.do(t, method, path, token, body)
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want {
			t.Errorf("%s %s: %d %s, want %d", method, path, resp.StatusCode, raw, want)
		}
		return string(raw)
	}
	change := func(token, password string, changes map[string]any, want int) {
		t.Helper()
		call("PATCH", "/api/admin/config", token, map[string]any{"password": password, "changes": changes}, want)
	}
	on := map[string]any{"federation.enabled": true, "federation.allow": []string{b.domain}}
	change(admin, testPassword, on, 403)
	change(owner, "", on, 403)
	change(owner, testPassword, map[string]any{"federation.allow": []string{"127.0.0.1"}}, 400)
	change(owner, testPassword, map[string]any{"federation.mode": "anyone"}, 400)
	if fed.Enabled() {
		t.Fatal("a refused change switched federation on")
	}
	call("POST", "/api/admin/federation/peers", owner, map[string]any{"domain": b.domain}, 404)
	// Takes effect without a restart.
	change(owner, testPassword, on, 200)
	if !fed.Enabled() {
		t.Fatal("the saved setting was not applied")
	}

	call("GET", "/api/admin/federation", member, nil, 403)
	call("POST", "/api/admin/federation/peers", member, map[string]any{"domain": b.domain}, 403)
	call("POST", "/api/admin/federation/peers", admin, map[string]any{"domain": "evil.example.com"}, 403)
	call("POST", "/api/admin/federation/peers", admin, map[string]any{"domain": b.domain}, 200)
	var overview api.FederationOverviewResponse
	if err := json.Unmarshal([]byte(call("GET", "/api/admin/federation", admin, nil, 200)), &overview); err != nil {
		t.Fatal(err)
	}
	if !overview.Enabled || overview.Domain != "a.example.com" || len(overview.Peers) != 1 || overview.Peers[0].Status != "active" ||
		overview.Peers[0].KeyID == "" || overview.Peers[0].FirstSeen == nil || !slices.Equal(overview.Allow, []string{b.domain}) {
		t.Fatalf("overview: %+v", overview)
	}

	peer := "/api/admin/federation/peers/" + b.domain + "/"
	call("POST", peer+"pause", member, map[string]any{}, 403)
	call("POST", peer+"pause", admin, map[string]any{}, 200)
	call("POST", peer+"resume", admin, map[string]any{"password": testPassword}, 403)
	call("POST", peer+"resume", owner, map[string]any{}, 403)
	call("POST", peer+"accept-key", admin, map[string]any{"password": testPassword, "key_id": "x"}, 403)
	call("POST", peer+"accept-key", owner, map[string]any{"password": testPassword, "key_id": "x"}, 404)
	call("POST", peer+"resume", owner, map[string]any{"password": testPassword}, 200)
	call("POST", peer+"remove", admin, map[string]any{}, 200)
	call("POST", peer+"explode", admin, map[string]any{}, 404)
	entries, err := e.store.ListAudit(100)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"federation.peer_added", "federation.peer_paused", "federation.peer_resumed", "federation.peer_removed"} {
		if !slices.ContainsFunc(entries, func(a *models.AuditEntry) bool { return a.Action == action }) {
			t.Errorf("no audit entry %s", action)
		}
	}

	change(owner, testPassword, map[string]any{"federation.enabled": false}, 200)
	if fed.Enabled() {
		t.Fatal("federation stayed on")
	}
}

// Two servers behind one address are one peer: a request used once is refused by both, and only the leader delivers.
func TestFederation_Cluster(t *testing.T) {
	t.Parallel()
	m := miniredis.NewMiniRedis()
	if err := m.StartAddr("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)

	n := newFedNetwork()
	a, b := n.node(t, "a.example.com"), n.node(t, "b.example.com")
	connect := func(id string) *cluster.Node {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		node, err := cluster.Connect(ctx, cluster.Options{
			URL: "redis://" + m.Addr(), NodeID: id, Secret: a.kek, PingInterval: 50 * time.Millisecond, TTL: clusterTTL,
		})
		if err != nil {
			t.Fatalf("node %s: %v", id, err)
		}
		t.Cleanup(func() { _ = node.Close() })
		return node
	}
	second := federation.New(federation.Deps{
		Store: a.st, KEK: a.kek, Storage: a.storage, Hub: a.hub, Version: "test",
		Options: federation.Options{Dial: n.dial, RootCAs: n.roots, RetryMin: 30 * time.Millisecond, RetryMax: 200 * time.Millisecond},
	})
	a.fed.JoinCluster(connect("one"))
	second.JoinCluster(connect("two"))
	a.enable(b.domain)
	if err := second.Apply(a.settings(b.domain)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(second.Close)
	b.enable(a.domain)
	secondServer := httptest.NewTLSServer(second.Wrap(http.NotFoundHandler()))
	t.Cleanup(secondServer.Close)
	other := &fedNode{t: t, net: n, domain: a.domain, st: a.st, kek: a.kek, peers: secondServer}

	b.user("bob")
	q := newForged(b, a, "GET", "/fed/v1/users/bob", nil)
	if code, body := q.do(t, a); code != 404 {
		t.Fatalf("first server: %d %s", code, body)
	}
	if code, body := q.do(t, other); code != 401 || !strings.Contains(body, "replayed") {
		t.Fatalf("replay against the second server: %d %s", code, body)
	}

	alice := a.user("alice")
	bob := &fedUser{node: b, name: "bob"}
	bobID, err := b.st.GetUserByUsername("bob")
	if err != nil {
		t.Fatal(err)
	}
	bob.id = bobID.ID
	chA := alice.openDM(bob).ID
	sent := alice.send(chA, "queued on the first server")
	time.Sleep(300 * time.Millisecond)
	if state, _ := a.delivery(chA, sent.ID); state != models.DeliveryPending {
		t.Fatalf("delivered with no leader: %q", state)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { second.Lead(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	alice.ws.waitFor("message_delivery", sent.ID, "delivered")
	next := alice.send(chA, "sent while the second server leads")
	alice.ws.waitFor("message_delivery", next.ID, "delivered")
}

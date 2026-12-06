package push

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/hkdf"

	"cove/backend/internal/db"
	"cove/backend/internal/linkpreview"
	"cove/backend/internal/models"
)

// ---- fakes ----------------------------------------------------------------- //

type fakeStore struct {
	mu      sync.Mutex
	members map[string][]*models.UserChannel // channel -> members
	ucs     map[string]*models.UserChannel   // user|channel -> row with mute state
	subs    map[string]*models.PushSubscription
	deleted []string
	block   chan struct{} // when set, GetChannelMembers waits for it
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		members: map[string][]*models.UserChannel{}, ucs: map[string]*models.UserChannel{},
		subs: map[string]*models.PushSubscription{},
	}
}

func (f *fakeStore) addMember(ch, user string) *models.UserChannel {
	f.mu.Lock()
	defer f.mu.Unlock()
	uc := &models.UserChannel{UserID: user, ChannelID: ch, Status: models.StatusActive}
	f.members[ch] = append(f.members[ch], uc)
	f.ucs[user+"|"+ch] = uc
	return uc
}

func (f *fakeStore) addSub(user, session, endpoint string, notifyAll bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subs[user+"|"+session] = &models.PushSubscription{
		UserID: user, SessionID: session, Provider: models.PushProviderUnifiedPush, Endpoint: endpoint, NotifyAllInMuted: notifyAll,
	}
}

func (f *fakeStore) GetChannelMembers(ch string) ([]*models.UserChannel, error) {
	if f.block != nil {
		<-f.block
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*models.UserChannel(nil), f.members[ch]...), nil
}

func (f *fakeStore) GetUserChannel(user, ch string) (*models.UserChannel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if uc, ok := f.ucs[user+"|"+ch]; ok {
		cp := *uc
		return &cp, nil
	}
	return nil, db.ErrNotFound
}

func (f *fakeStore) ListPushSubscriptions(user string) ([]*models.PushSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*models.PushSubscription
	for _, s := range f.subs {
		if s.UserID == user {
			cp := *s
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SessionID < out[j].SessionID })
	return out, nil
}

func (f *fakeStore) ListAllPushSubscriptions() ([]*models.PushSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*models.PushSubscription
	for _, s := range f.subs {
		cp := *s
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeStore) DeletePushSubscription(user, session string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.subs, user+"|"+session)
	f.deleted = append(f.deleted, user+"|"+session)
	return nil
}

func (f *fakeStore) hasSub(user, session string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.subs[user+"|"+session]
	return ok
}

type sent struct {
	endpoint string
	payload  Payload
	raw      []byte
}

type fakeSender struct {
	mu      sync.Mutex
	calls   []sent
	status  func(call int, endpoint string) int
	nCalls  int
	failErr error
}

func (s *fakeSender) Send(_ context.Context, sub *models.PushSubscription, payload []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nCalls++
	var p Payload
	_ = json.Unmarshal(payload, &p)
	s.calls = append(s.calls, sent{endpoint: sub.Endpoint, payload: p, raw: append([]byte(nil), payload...)})
	if s.failErr != nil {
		return 0, s.failErr
	}
	if s.status != nil {
		return s.status(s.nCalls, sub.Endpoint), nil
	}
	return 201, nil
}

func (s *fakeSender) snapshot() []sent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]sent(nil), s.calls...)
}

type rig struct {
	st     *fakeStore
	sender *fakeSender
	d      *Dispatcher
	online map[string]bool
	alive  map[string]bool
	mu     sync.Mutex
}

func newRig(t *testing.T, window time.Duration) *rig {
	t.Helper()
	r := &rig{st: newFakeStore(), sender: &fakeSender{}, online: map[string]bool{}, alive: map[string]bool{}}
	r.d = New(Options{
		Storage: r.st, Sender: r.sender,
		Online: func(u string) bool { r.mu.Lock(); defer r.mu.Unlock(); return r.online[u] },
		Alive: func(s string) bool {
			r.mu.Lock()
			defer r.mu.Unlock()
			v, ok := r.alive[s]
			return !ok || v
		},
		Window: window, Backoff: []time.Duration{5 * time.Millisecond, 5 * time.Millisecond, 5 * time.Millisecond},
	})
	t.Cleanup(r.d.Close)
	return r
}

func (r *rig) setOnline(u string, v bool) { r.mu.Lock(); r.online[u] = v; r.mu.Unlock() }

func msg(id, ch, sender string) *models.Message {
	return &models.Message{ID: id, ChannelID: ch, SenderID: sender, Ciphertext: []byte("SECRET-CIPHERTEXT"), Nonce: []byte("n")}
}

func endpoints(c []sent) []string {
	var out []string
	for _, s := range c {
		out = append(out, s.endpoint)
	}
	sort.Strings(out)
	return out
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// ---- who is pushed --------------------------------------------------------- //

func TestOnlyOfflineMembersAreWoken(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	for _, u := range []string{"alice", "bob", "carol", "dave"} {
		r.st.addMember("c1", u)
		r.st.addSub(u, "s-"+u, "https://push.example/"+u, false)
	}
	r.st.addMember("c1", "erin") // member without a subscription
	r.setOnline("carol", true)

	r.d.MessageCreated(msg("m1", "c1", "alice"))
	r.d.Wait()

	got := endpoints(r.sender.snapshot())
	want := []string{"https://push.example/bob", "https://push.example/dave"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("pushed to %v, want %v (not the sender, not the online member, not the member without a subscription)", got, want)
	}
}

func TestMuteAndMentionRules(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.st.addMember("c1", "sender")
	for _, u := range []string{"muted", "mentioned", "everyone-on", "everyone-off", "open"} {
		uc := r.st.addMember("c1", u)
		if u != "open" {
			uc.MutedUntil = models.MuteForever
		}
	}
	r.st.addSub("muted", "s1", "https://p/muted", false)
	r.st.addSub("mentioned", "s2", "https://p/mentioned", false)
	r.st.addSub("everyone-on", "s3", "https://p/everyone-on", true)
	r.st.addSub("everyone-off", "s4", "https://p/everyone-off", false)
	r.st.addSub("open", "s5", "https://p/open", false)

	// A plain message: only the member who has not muted the chat hears about it.
	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if got := endpoints(r.sender.snapshot()); strings.Join(got, ",") != "https://p/open" {
		t.Fatalf("plain message pushed to %v, want only the unmuted member", got)
	}

	// A mention by name breaks through the mute; @everyone only for who enabled the switch.
	r2 := newRig(t, time.Minute)
	r2.st = r.st
	r2.d.Close()
	r2.sender = &fakeSender{}
	r2.d = New(Options{Storage: r.st, Sender: r2.sender, Online: func(string) bool { return false }, Window: time.Minute})
	t.Cleanup(r2.d.Close)
	m := msg("m2", "c1", "sender")
	m.Mentions = []string{"mentioned"}
	r2.d.MessageCreated(m)
	r2.d.Wait()
	got := endpoints(r2.sender.snapshot())
	if !contains(got, "https://p/mentioned") || contains(got, "https://p/muted") || contains(got, "https://p/everyone-on") {
		t.Fatalf("mention pushed to %v, want the mentioned member (and the unmuted one) only", got)
	}

	r3 := newRig(t, time.Minute)
	r3.d.Close()
	r3.sender = &fakeSender{}
	r3.d = New(Options{Storage: r.st, Sender: r3.sender, Online: func(string) bool { return false }, Window: time.Minute})
	t.Cleanup(r3.d.Close)
	e := msg("m3", "c1", "sender")
	e.MentionEveryone = true
	r3.d.MessageCreated(e)
	r3.d.Wait()
	got = endpoints(r3.sender.snapshot())
	if !contains(got, "https://p/everyone-on") || contains(got, "https://p/everyone-off") || contains(got, "https://p/muted") || !contains(got, "https://p/open") {
		t.Fatalf("@everyone pushed to %v, want everyone-on and open, not the muted ones without the switch", got)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestMutedChatDoesNotConsumeTheCoalescingWindow(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.st.addMember("c1", "sender")
	uc := r.st.addMember("c1", "bob")
	uc.MutedUntil = models.MuteForever
	r.st.addSub("bob", "s1", "https://p/bob", false)

	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if n := len(r.sender.snapshot()); n != 0 {
		t.Fatalf("muted chat pushed %d times", n)
	}
	m := msg("m2", "c1", "sender")
	m.Mentions = []string{"bob"}
	r.d.MessageCreated(m)
	r.d.Wait()
	if n := len(r.sender.snapshot()); n != 1 {
		t.Fatalf("mention after a muted message pushed %d times, want 1", n)
	}
}

// ---- coalescing ------------------------------------------------------------ //

func TestCoalescesPerUserAndChat(t *testing.T) {
	t.Parallel()
	r := newRig(t, 120*time.Millisecond)
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addMember("c2", "sender")
	r.st.addMember("c2", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)

	for i := 0; i < 5; i++ {
		r.d.MessageCreated(msg("m"+string(rune('a'+i)), "c1", "sender"))
	}
	r.d.MessageCreated(msg("other", "c2", "sender")) // another chat has its own window
	r.d.Wait()

	first := r.sender.snapshot()
	byChannel := map[string]int{}
	for _, s := range first {
		byChannel[s.payload.ChannelID]++
	}
	if byChannel["c1"] != 1 || byChannel["c2"] != 1 {
		t.Fatalf("immediately: pushes per chat = %v, want one each", byChannel)
	}

	// The tail of the burst arrives as one trailing wake-up when the window closes, covering the other four.
	eventually(t, "trailing wake-up", func() bool { return len(r.sender.snapshot()) >= 3 })
	r.d.Wait()
	time.Sleep(60 * time.Millisecond)
	all := r.sender.snapshot()
	if len(all) != 3 {
		t.Fatalf("total pushes = %d, want 3 (one per chat now, one trailing for c1)", len(all))
	}
	var trailing sent
	for _, s := range all[2:] {
		trailing = s
	}
	if trailing.payload.ChannelID != "c1" || trailing.payload.Unread != 4 || trailing.payload.MessageID != "me" {
		t.Fatalf("trailing = %+v, want c1, 4 unread, newest message me", trailing.payload)
	}
}

func TestTrailingWakeUpSkippedWhenUserCameOnline(t *testing.T) {
	t.Parallel()
	r := newRig(t, 100*time.Millisecond)
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)

	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	r.d.MessageCreated(msg("m2", "c1", "sender"))
	r.d.Wait()
	r.setOnline("bob", true)
	time.Sleep(250 * time.Millisecond)
	if n := len(r.sender.snapshot()); n != 1 {
		t.Fatalf("pushes = %d, want 1: the trailing one is dropped once the user is online", n)
	}
}

// ---- push service answers -------------------------------------------------- //

func TestGoneSubscriptionIsRemoved(t *testing.T) {
	t.Parallel()
	for _, status := range []int{404, 410} {
		r := newRig(t, time.Minute)
		r.sender.status = func(int, string) int { return status }
		r.st.addMember("c1", "sender")
		r.st.addMember("c1", "bob")
		r.st.addSub("bob", "s1", "https://p/bob", false)
		r.st.addSub("bob", "s2", "https://p/bob2", false)
		r.sender.status = func(_ int, ep string) int {
			if ep == "https://p/bob" {
				return status
			}
			return 201
		}
		r.d.MessageCreated(msg("m1", "c1", "sender"))
		r.d.Wait()
		if r.st.hasSub("bob", "s1") {
			t.Errorf("status %d: the dead subscription is still stored", status)
		}
		if !r.st.hasSub("bob", "s2") {
			t.Errorf("status %d: the healthy subscription was removed", status)
		}
	}
}

func TestClientErrorsDropWithoutRetryOrRemoval(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.sender.status = func(int, string) int { return 400 }
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)
	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	time.Sleep(50 * time.Millisecond)
	if n := len(r.sender.snapshot()); n != 1 {
		t.Fatalf("attempts = %d, want 1 (a 400 is not retried)", n)
	}
	if !r.st.hasSub("bob", "s1") {
		t.Fatal("a 400 must not remove the subscription")
	}
}

func TestServerErrorsAreRetriedWithBackoff(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.sender.status = func(call int, _ string) int {
		if call < 3 {
			return 503
		}
		return 201
	}
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)
	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if n := len(r.sender.snapshot()); n != 3 {
		t.Fatalf("attempts = %d, want 3 (two 503s then success)", n)
	}
	if !r.st.hasSub("bob", "s1") {
		t.Fatal("a 5xx must not remove the subscription")
	}
}

func TestRetriesGiveUp(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.sender.status = func(int, string) int { return 500 }
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)
	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if n := len(r.sender.snapshot()); n != maxAttempts {
		t.Fatalf("attempts = %d, want %d", n, maxAttempts)
	}
}

func TestBlockedAddressIsNotRetried(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.sender.failErr = linkpreview.ErrBlockedAddress
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "s1", "https://p/bob", false)
	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if n := len(r.sender.snapshot()); n != 1 {
		t.Fatalf("attempts = %d, want 1", n)
	}
}

func TestDeadSessionsAreCleanedUp(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.st.addMember("c1", "sender")
	r.st.addMember("c1", "bob")
	r.st.addSub("bob", "dead", "https://p/dead", false)
	r.st.addSub("bob", "live", "https://p/live", false)
	r.mu.Lock()
	r.alive["dead"] = false
	r.mu.Unlock()

	r.d.MessageCreated(msg("m1", "c1", "sender"))
	r.d.Wait()
	if got := endpoints(r.sender.snapshot()); strings.Join(got, ",") != "https://p/live" {
		t.Fatalf("pushed to %v, want only the live session", got)
	}
	if r.st.hasSub("bob", "dead") {
		t.Fatal("the subscription of the dead session is still stored")
	}

	r.st.addSub("bob", "dead2", "https://p/dead2", false)
	r.mu.Lock()
	r.alive["dead2"] = false
	r.mu.Unlock()
	if n := r.d.SweepDead(); n != 1 || r.st.hasSub("bob", "dead2") {
		t.Fatalf("SweepDead removed %d, want 1", n)
	}
}

// ---- hot path -------------------------------------------------------------- //

func TestMessageCreatedNeverBlocks(t *testing.T) {
	t.Parallel()
	r := newRig(t, time.Minute)
	r.st.block = make(chan struct{})
	defer close(r.st.block)
	done := make(chan struct{})
	go func() {
		for i := 0; i < planDepth*3; i++ {
			r.d.MessageCreated(msg("m", "c1", "sender"))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("MessageCreated blocked while the workers were stuck")
	}
	if r.d.DroppedCount() == 0 {
		t.Fatal("a full queue should drop wake-ups, not block")
	}
}

// ---- payload and encryption ------------------------------------------------ //

// decryptWebPush opens an RFC 8291 (aes128gcm) body for the receiver with the given private key and auth secret.
func decryptWebPush(t *testing.T, body []byte, uaPriv *ecdh.PrivateKey, authSecret []byte) []byte {
	t.Helper()
	if len(body) < 21 {
		t.Fatalf("body too short: %d", len(body))
	}
	salt := body[:16]
	idLen := int(body[20])
	asPubBytes := body[21 : 21+idLen]
	ciphertext := body[21+idLen:]
	asPub, err := ecdh.P256().NewPublicKey(asPubBytes)
	if err != nil {
		t.Fatalf("sender key: %v", err)
	}
	secret, err := uaPriv.ECDH(asPub)
	if err != nil {
		t.Fatal(err)
	}
	info := append([]byte("WebPush: info\x00"), uaPriv.PublicKey().Bytes()...)
	info = append(info, asPubBytes...)
	ikm := make([]byte, 32)
	if _, err := io.ReadFull(hkdf.New(sha256.New, secret, authSecret, info), ikm); err != nil {
		t.Fatal(err)
	}
	cek := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: aes128gcm\x00")), cek); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte("Content-Encoding: nonce\x00")), nonce); err != nil {
		t.Fatal(err)
	}
	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	for len(plain) > 0 && plain[len(plain)-1] == 0 {
		plain = plain[:len(plain)-1]
	}
	if len(plain) == 0 || plain[len(plain)-1] != 2 {
		t.Fatalf("missing padding delimiter")
	}
	_ = binary.BigEndian
	return plain[:len(plain)-1]
}

func TestPayloadIsAnEncryptedContentFreeWakeUp(t *testing.T) {
	t.Parallel()
	type hit struct {
		body    []byte
		headers http.Header
	}
	var mu sync.Mutex
	var hits []hit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		hits = append(hits, hit{b, r.Header.Clone()})
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	uaPriv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)

	st := newFakeStore()
	st.addMember("chan-1", "alice")
	st.addMember("chan-1", "bob")
	st.subs["bob|s1"] = &models.PushSubscription{
		UserID: "bob", SessionID: "s1", Provider: models.PushProviderWebPush, Endpoint: srv.URL + "/push/abc",
		P256dh: base64.RawURLEncoding.EncodeToString(uaPriv.PublicKey().Bytes()), Auth: base64.RawURLEncoding.EncodeToString(authSecret),
	}
	pub, priv, err := generateForTest()
	if err != nil {
		t.Fatal(err)
	}
	d := New(Options{
		Storage: st, Sender: NewSender("mailto:ops@example.org", pub, priv, true),
		Online: func(string) bool { return false }, Window: time.Minute,
	})
	defer d.Close()
	m := msg("m-42", "chan-1", "alice")
	m.Type = models.MessageTypeText
	d.MessageCreated(m)
	d.Wait()

	mu.Lock()
	defer mu.Unlock()
	if len(hits) != 1 {
		t.Fatalf("push service got %d requests, want 1", len(hits))
	}
	h := hits[0]
	if got := h.headers.Get("Content-Encoding"); got != "aes128gcm" {
		t.Errorf("Content-Encoding = %q, want aes128gcm (RFC 8291)", got)
	}
	if !strings.HasPrefix(h.headers.Get("Authorization"), "vapid ") {
		t.Errorf("Authorization = %q, want a VAPID header", h.headers.Get("Authorization"))
	}
	if strings.Contains(string(h.body), "chan-1") || strings.Contains(string(h.body), "SECRET") {
		t.Error("the push body is not encrypted")
	}
	plain := decryptWebPush(t, h.body, uaPriv, authSecret)

	// The exact keys, nothing else.
	var generic map[string]any
	if err := json.Unmarshal(plain, &generic); err != nil {
		t.Fatalf("payload is not JSON: %v (%s)", err, plain)
	}
	keys := make([]string, 0, len(generic))
	for k := range generic {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "channel_id,message_id,type,unread" {
		t.Fatalf("payload keys = %v, want exactly channel_id, message_id, type, unread (%s)", keys, plain)
	}
	if generic["type"] != "message" || generic["channel_id"] != "chan-1" || generic["message_id"] != "m-42" || generic["unread"] != float64(1) {
		t.Fatalf("payload = %s", plain)
	}
	for _, leak := range []string{"SECRET", "alice", "ciphertext", "nonce", "sender", "text", "name"} {
		if strings.Contains(string(plain), leak) {
			t.Errorf("payload leaks %q: %s", leak, plain)
		}
	}
}

func TestUnifiedPushWithoutKeysGetsPlainJSON(t *testing.T) {
	t.Parallel()
	var got []byte
	var ct string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = io.ReadAll(r.Body)
		ct = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	s := NewSender("mailto:ops@example.org", "", "", true)
	status, err := s.Send(context.Background(), &models.PushSubscription{Provider: models.PushProviderUnifiedPush, Endpoint: srv.URL},
		encodePayload(Payload{Type: "message", ChannelID: "c", MessageID: "m", Unread: 2}))
	if err != nil || status != 202 {
		t.Fatalf("status %d err %v", status, err)
	}
	if ct != "application/json" || string(got) != `{"type":"message","channel_id":"c","message_id":"m","unread":2}` {
		t.Fatalf("content-type %q body %s", ct, got)
	}
}

func TestErrorsNeverContainTheEndpoint(t *testing.T) {
	t.Parallel()
	s := NewSender("mailto:ops@example.org", "", "", true)
	// A port nobody listens on: the connection fails, and the error must not echo the URL (which is a secret).
	_, err := s.Send(context.Background(), &models.PushSubscription{Provider: models.PushProviderUnifiedPush, Endpoint: "http://127.0.0.1:1/secret-token-123"},
		[]byte(`{}`))
	if err == nil {
		t.Fatal("expected a connection error")
	}
	if strings.Contains(err.Error(), "secret-token-123") {
		t.Fatalf("error leaks the endpoint: %v", err)
	}
}

// ---- SSRF ------------------------------------------------------------------ //

func TestValidateEndpoint(t *testing.T) {
	t.Parallel()
	good := []string{
		"https://fcm.googleapis.com/fcm/send/abc",
		"https://updates.push.services.mozilla.com/wpush/v2/xyz",
		"https://ntfy.example.org:8443/upabc?up=1",
		"https://93.184.216.34/push",
	}
	for _, u := range good {
		if _, err := ValidateEndpoint(u, false); err != nil {
			t.Errorf("ValidateEndpoint(%q) = %v, want ok", u, err)
		}
	}
	bad := map[string]string{
		"empty":            "",
		"http":             "http://push.example.org/x",
		"ftp":              "ftp://push.example.org/x",
		"javascript":       "javascript:alert(1)",
		"no host":          "https:///path",
		"userinfo":         "https://user:pw@push.example.org/x",
		"loopback v4":      "https://127.0.0.1/x",
		"loopback v6":      "https://[::1]/x",
		"localhost":        "https://localhost/x",
		"sub localhost":    "https://foo.localhost/x",
		"private 10":       "https://10.0.0.5/x",
		"private 172":      "https://172.16.3.4/x",
		"private 192":      "https://192.168.1.1/x",
		"metadata":         "https://169.254.169.254/latest/meta-data/",
		"link-local v6":    "https://[fe80::1]/x",
		"unique local v6":  "https://[fd00::1]/x",
		"unspecified":      "https://0.0.0.0/x",
		"mapped loopback":  "https://[::ffff:127.0.0.1]/x",
		"cgnat":            "https://100.64.0.1/x",
		"internal suffix":  "https://metadata.google.internal/computeMetadata",
		"mdns suffix":      "https://printer.local/x",
		"too long":         "https://example.org/" + strings.Repeat("a", MaxEndpointLength),
		"decimal ip is ok": "", // placeholder removed below
	}
	delete(bad, "decimal ip is ok")
	for name, u := range bad {
		if _, err := ValidateEndpoint(u, false); !errors.Is(err, ErrBadEndpoint) {
			t.Errorf("%s: ValidateEndpoint(%q) = %v, want ErrBadEndpoint", name, u, err)
		}
	}
	// The admin opt-in for a distributor on the local network.
	for _, u := range []string{"http://192.168.1.10:8080/up", "https://localhost:8443/up", "http://127.0.0.1:9/x"} {
		if _, err := ValidateEndpoint(u, true); err != nil {
			t.Errorf("allowPrivate: ValidateEndpoint(%q) = %v, want ok", u, err)
		}
	}
	// Even then: no credentials, no odd schemes.
	if _, err := ValidateEndpoint("https://u:p@192.168.1.10/x", true); err == nil {
		t.Error("allowPrivate must still refuse credentials in the URL")
	}
	if _, err := ValidateEndpoint("file:///etc/passwd", true); err == nil {
		t.Error("allowPrivate must still refuse file:")
	}
}

func TestGuardedClientBlocksInternalAddressesAtDialTime(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(201)
	}))
	defer srv.Close()

	s := NewSender("mailto:ops@example.org", "", "", false)
	_, err := s.Send(context.Background(), &models.PushSubscription{Provider: models.PushProviderUnifiedPush, Endpoint: srv.URL + "/x"}, []byte(`{}`))
	if !errors.Is(err, linkpreview.ErrBlockedAddress) {
		t.Fatalf("loopback endpoint: err = %v, want ErrBlockedAddress", err)
	}
	if hits.Load() != 0 {
		t.Fatal("the loopback server was contacted")
	}

	// A public-looking name that resolves to an internal address (DNS rebinding) is stopped at the dial.
	client := newHTTPClient(false, func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("10.1.2.3")}, nil
	})
	req, _ := http.NewRequest(http.MethodPost, "https://push.evil.example/x", strings.NewReader("{}"))
	if _, err := client.Do(req); !errors.Is(err, linkpreview.ErrBlockedAddress) {
		t.Fatalf("rebinding: err = %v, want ErrBlockedAddress", err)
	}
	client = newHTTPClient(false, func(context.Context, string) ([]net.IP, error) {
		return []net.IP{net.ParseIP("169.254.169.254")}, nil
	})
	if _, err := client.Do(req.Clone(context.Background())); !errors.Is(err, linkpreview.ErrBlockedAddress) {
		t.Fatalf("metadata: err = %v, want ErrBlockedAddress", err)
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	t.Parallel()
	var target atomic.Int32
	internal := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { target.Add(1) }))
	defer internal.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, internal.URL, http.StatusFound)
	}))
	defer redirector.Close()
	s := NewSender("mailto:ops@example.org", "", "", true)
	status, err := s.Send(context.Background(), &models.PushSubscription{Provider: models.PushProviderUnifiedPush, Endpoint: redirector.URL}, []byte(`{}`))
	if err != nil || status != http.StatusFound {
		t.Fatalf("status %d err %v, want the 302 returned as is", status, err)
	}
	if target.Load() != 0 {
		t.Fatal("the redirect was followed")
	}
}

// ---- VAPID ----------------------------------------------------------------- //

type memVAPID struct {
	mu sync.Mutex
	v  *models.PushVAPID
}

func (m *memVAPID) GetPushVAPID() (*models.PushVAPID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.v == nil {
		return nil, db.ErrNotFound
	}
	return m.v, nil
}

func (m *memVAPID) CreatePushVAPID(v *models.PushVAPID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.v != nil {
		return db.ErrConflict
	}
	m.v = v
	return nil
}

func TestVAPIDKeysAreGeneratedOnceAndPersisted(t *testing.T) {
	t.Parallel()
	kek := make([]byte, 32)
	_, _ = rand.Read(kek)
	st := &memVAPID{}
	pub1, priv1, err := LoadOrCreateVAPID(st, kek, "", "")
	if err != nil || pub1 == "" || priv1 == "" {
		t.Fatalf("first start: %q %q %v", pub1, priv1, err)
	}
	if strings.Contains(string(st.v.PrivateSealed), priv1) {
		t.Fatal("the private key is stored in the clear")
	}
	pub2, priv2, err := LoadOrCreateVAPID(st, kek, "", "")
	if err != nil || pub2 != pub1 || priv2 != priv1 {
		t.Fatalf("second start returned a different pair: %v", err)
	}
	wrong := make([]byte, 32)
	if _, _, err := LoadOrCreateVAPID(st, wrong, "", ""); err == nil {
		t.Fatal("a stored key must not open with another server key")
	}
}

func TestVAPIDFromConfig(t *testing.T) {
	t.Parallel()
	st := &memVAPID{}
	pub, priv, err := LoadOrCreateVAPID(st, make([]byte, 32), "PUB", "PRIV")
	if err != nil || pub != "PUB" || priv != "PRIV" {
		t.Fatalf("config keys not used: %q %q %v", pub, priv, err)
	}
	if st.v != nil {
		t.Fatal("configured keys must not be written to the database")
	}
	if _, _, err := LoadOrCreateVAPID(st, make([]byte, 32), "PUB", ""); err == nil {
		t.Fatal("one half of a key pair must be an error")
	}
}

func TestVAPIDRaceAdoptsTheWinner(t *testing.T) {
	t.Parallel()
	kek := make([]byte, 32)
	_, _ = rand.Read(kek)
	st := &memVAPID{}
	var wg sync.WaitGroup
	pubs := make([]string, 8)
	for i := range pubs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, _, err := LoadOrCreateVAPID(st, kek, "", "")
			if err != nil {
				t.Error(err)
			}
			pubs[i] = p
		}()
	}
	wg.Wait()
	for _, p := range pubs {
		if p != pubs[0] {
			t.Fatalf("nodes ended up with different keys: %v", pubs)
		}
	}
}

package tests

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"cove/backend/internal/api"
	"cove/backend/internal/auth"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/models"
	"cove/backend/internal/push"
	"cove/backend/internal/storage"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

// pushRecordingSender collects what the dispatcher would send to a push service.
type pushRecordingSender struct {
	mu    sync.Mutex
	calls []pushCall
}

type pushCall struct {
	sub     models.PushSubscription
	payload []byte
}

func (s *pushRecordingSender) Send(_ context.Context, sub *models.PushSubscription, payload []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, pushCall{*sub, append([]byte(nil), payload...)})
	return 201, nil
}

func (s *pushRecordingSender) snapshot() []pushCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]pushCall(nil), s.calls...)
}

type pushRig struct {
	srv    *httptest.Server
	store  *store.Store
	hub    *ws.Hub
	sender *pushRecordingSender
	disp   *push.Dispatcher
}

// newPushRig starts a full server (router, hub, sessions) with push switched on, wired like cmd/server does, with a
// recording sender in place of the network.
func newPushRig(t *testing.T) *pushRig {
	t.Helper()
	dir := t.TempDir()
	kek := crypto.DeriveKEK("push-test-kek")
	database := dbtest.Open(t, dir, kek)
	dataStore := store.New(database)
	sessions := auth.NewSessionStore(24 * time.Hour)
	hub := ws.NewHub(dataStore, sessions, kek, true, "http://localhost:5173")
	sender := &pushRecordingSender{}
	disp := push.New(push.Options{
		Storage: dataStore, Sender: sender, Online: hub.IsUserOnline, Alive: sessions.Alive,
		Window: time.Minute,
	})
	hub.SetPushSink(disp)
	sessions.SetRemoveHook(func(userID, sessionID string) { _ = dataStore.DeletePushSubscription(userID, sessionID) })
	handler := &api.Handler{
		Store: dataStore, Sessions: sessions, Hub: hub, KEK: kek,
		Storage: &storage.FileSystemStorage{BaseDir: dir + "/uploads"}, TokenTTL: 24 * time.Hour, MaxFileSizeMB: 10, IsDev: true,
		Push: &api.PushService{VAPIDPublicKey: "test-vapid-public-key"},
	}
	mux := http.NewServeMux()
	mux.Handle("/ws", hub)
	mux.Handle("/", api.NewRouter(handler, 10000, 10000))
	srv := httptest.NewServer(mux)
	t.Cleanup(func() {
		dropWSConns(t)
		srv.Close()
		disp.Close()
		hub.Close()
		_ = database.Close()
		_ = os.RemoveAll(dir)
	})
	return &pushRig{srv: srv, store: dataStore, hub: hub, sender: sender, disp: disp}
}

// deviceKeys makes the key material a browser or the UnifiedPush connector would hand to the server.
func deviceKeys(t *testing.T) *api.PushKeys {
	t.Helper()
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)
	return &api.PushKeys{
		P256dh: base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(authSecret),
	}
}

func pushSubscribe(t *testing.T, base, token string, body api.PushSubscribeRequest) (int, api.PushSubscriptionStatus) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodPost, base+"/api/push/subscriptions", token, jsonBody(t, body)))
	var out api.PushSubscriptionStatus
	if resp.StatusCode == http.StatusOK {
		decodeJSON(t, resp, &out)
	} else {
		resp.Body.Close()
	}
	return resp.StatusCode, out
}

func pushStatus(t *testing.T, base, token string) api.PushSubscriptionStatus {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, base+"/api/push/subscriptions", token, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d", resp.StatusCode)
	}
	var out api.PushSubscriptionStatus
	decodeJSON(t, resp, &out)
	return out
}

func webPushBody(t *testing.T, endpoint string) api.PushSubscribeRequest {
	return api.PushSubscribeRequest{Provider: "webpush", Endpoint: endpoint, Keys: deviceKeys(t)}
}

func TestPushAPI_OffByDefault(t *testing.T) {
	t.Parallel()
	srv := testServer(t)
	defer srv.Close()
	token := registerAndLogin(t, srv, "pushoff", "Password123!")
	for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		resp := mustDo(t, newJSONReq(t, method, srv.URL+"/api/push/subscriptions", token, jsonBody(t, webPushBody(t, "https://push.example.org/x"))))
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s while off = %d, want 404", method, resp.StatusCode)
		}
	}
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/server-info", "", nil)), &info)
	if info.Push != nil {
		t.Errorf("server-info reports push %+v while it is off", info.Push)
	}
}

func TestPushAPI_RequiresSession(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
		resp := mustDo(t, newJSONReq(t, method, rig.srv.URL+"/api/push/subscriptions", "", jsonBody(t, webPushBody(t, "https://push.example.org/x"))))
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without a session = %d, want 401", method, resp.StatusCode)
		}
	}
}

func TestPushAPI_ServerInfoExposesTheVAPIDKey(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, rig.srv.URL+"/api/server-info", "", nil)), &info)
	if info.Push == nil || info.Push.VAPIDPublicKey != "test-vapid-public-key" || !info.Push.UnifiedPush {
		t.Fatalf("server-info push = %+v", info.Push)
	}
}

func TestPushAPI_SubscribeReplaceAndUnsubscribe(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	token := registerAndLogin(t, rig.srv, "pushcrud", "Password123!")
	me := getUser(t, rig.srv, token)

	if st := pushStatus(t, rig.srv.URL, token); st.Subscribed {
		t.Fatal("subscribed before subscribing")
	}
	code, st := pushSubscribe(t, rig.srv.URL, token, webPushBody(t, "https://push.example.org/one"))
	if code != http.StatusOK || !st.Subscribed || st.Provider != "webpush" {
		t.Fatalf("subscribe = %d %+v", code, st)
	}
	subs, _ := rig.store.ListPushSubscriptions(me.ID)
	if len(subs) != 1 || subs[0].Endpoint != "https://push.example.org/one" {
		t.Fatalf("stored = %+v", subs)
	}

	// Posting again from the same session replaces the subscription.
	body := webPushBody(t, "https://push.example.org/two")
	body.NotifyAllInMuted = true
	code, st = pushSubscribe(t, rig.srv.URL, token, body)
	if code != http.StatusOK || !st.NotifyAllInMuted {
		t.Fatalf("resubscribe = %d %+v", code, st)
	}
	subs, _ = rig.store.ListPushSubscriptions(me.ID)
	if len(subs) != 1 || subs[0].Endpoint != "https://push.example.org/two" || !subs[0].NotifyAllInMuted {
		t.Fatalf("after replace stored = %+v", subs)
	}

	// The endpoint is a capability: it never comes back over the API.
	resp := mustDo(t, newJSONReq(t, http.MethodGet, rig.srv.URL+"/api/push/subscriptions", token, nil))
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if strings.Contains(string(raw), "push.example.org") {
		t.Fatalf("GET leaks the endpoint: %s", raw)
	}

	// Another account sees nothing of it.
	other := registerAndLogin(t, rig.srv, "pushother", "Password123!")
	if pushStatus(t, rig.srv.URL, other).Subscribed {
		t.Fatal("a subscription is visible to another account")
	}

	for i := 0; i < 2; i++ { // idempotent
		resp := mustDo(t, newJSONReq(t, http.MethodDelete, rig.srv.URL+"/api/push/subscriptions", token, nil))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("DELETE = %d", resp.StatusCode)
		}
	}
	if subs, _ = rig.store.ListPushSubscriptions(me.ID); len(subs) != 0 {
		t.Fatalf("after unsubscribe stored = %+v", subs)
	}
}

func TestPushAPI_UnifiedPushKeysOptional(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	token := registerAndLogin(t, rig.srv, "pushup", "Password123!")
	code, st := pushSubscribe(t, rig.srv.URL, token, api.PushSubscribeRequest{Provider: "unifiedpush", Endpoint: "https://ntfy.example.org/upXYZ"})
	if code != http.StatusOK || st.Provider != "unifiedpush" {
		t.Fatalf("keyless unifiedpush = %d %+v", code, st)
	}
	code, _ = pushSubscribe(t, rig.srv.URL, token, api.PushSubscribeRequest{Provider: "unifiedpush", Endpoint: "https://ntfy.example.org/upXYZ", Keys: deviceKeys(t)})
	if code != http.StatusOK {
		t.Fatalf("unifiedpush with keys = %d", code)
	}
}

func TestPushAPI_RejectsBadSubscriptions(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	token := registerAndLogin(t, rig.srv, "pushbad", "Password123!")
	good := deviceKeys(t)

	cases := map[string]api.PushSubscribeRequest{
		"unknown provider":        {Provider: "fcm", Endpoint: "https://push.example.org/x", Keys: good},
		"empty provider":          {Endpoint: "https://push.example.org/x", Keys: good},
		"http endpoint":           {Provider: "webpush", Endpoint: "http://push.example.org/x", Keys: good},
		"loopback endpoint":       {Provider: "webpush", Endpoint: "https://127.0.0.1/x", Keys: good},
		"localhost endpoint":      {Provider: "unifiedpush", Endpoint: "https://localhost:8443/x"},
		"private endpoint":        {Provider: "unifiedpush", Endpoint: "https://192.168.1.20/x"},
		"metadata endpoint":       {Provider: "webpush", Endpoint: "https://169.254.169.254/latest/meta-data/", Keys: good},
		"credentials in endpoint": {Provider: "webpush", Endpoint: "https://u:p@push.example.org/x", Keys: good},
		"file endpoint":           {Provider: "webpush", Endpoint: "file:///etc/passwd", Keys: good},
		"no endpoint":             {Provider: "webpush", Keys: good},
		"webpush without keys":    {Provider: "webpush", Endpoint: "https://push.example.org/x"},
		"webpush half keys":       {Provider: "webpush", Endpoint: "https://push.example.org/x", Keys: &api.PushKeys{P256dh: good.P256dh}},
		"garbage keys":            {Provider: "webpush", Endpoint: "https://push.example.org/x", Keys: &api.PushKeys{P256dh: "!!!", Auth: "!!!"}},
		"point not on curve":      {Provider: "webpush", Endpoint: "https://push.example.org/x", Keys: &api.PushKeys{P256dh: base64.RawURLEncoding.EncodeToString(make([]byte, 65)), Auth: good.Auth}},
		"short auth secret":       {Provider: "webpush", Endpoint: "https://push.example.org/x", Keys: &api.PushKeys{P256dh: good.P256dh, Auth: base64.RawURLEncoding.EncodeToString([]byte("short"))}},
		"unifiedpush half keys":   {Provider: "unifiedpush", Endpoint: "https://push.example.org/x", Keys: &api.PushKeys{Auth: good.Auth}},
		"oversize endpoint":       {Provider: "webpush", Endpoint: "https://push.example.org/" + strings.Repeat("a", 3000), Keys: good},
	}
	for name, body := range cases {
		if code, _ := pushSubscribe(t, rig.srv.URL, token, body); code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, code)
		}
	}
	if pushStatus(t, rig.srv.URL, token).Subscribed {
		t.Fatal("a rejected request stored a subscription")
	}
}

func sessionIDs(t *testing.T, base, token string) (current string, others []string) {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodGet, base+"/api/sessions", token, nil))
	var list []api.SessionResponse
	decodeJSON(t, resp, &list)
	for _, s := range list {
		if s.Current {
			current = s.ID
		} else {
			others = append(others, s.ID)
		}
	}
	return current, others
}

func subscribedSessions(t *testing.T, st *store.Store, userID string) []string {
	t.Helper()
	subs, err := st.ListPushSubscriptions(userID)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range subs {
		out = append(out, s.SessionID)
	}
	sort.Strings(out)
	return out
}

func TestPushAPI_RemovedWithTheSession(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	tokPhone := registerAndLogin(t, rig.srv, "pushsess", "Password123!")
	tokLaptop := loginAs(t, rig.srv, "pushsess", "Password123!", map[string]string{"X-Cove-Device": "Laptop"})
	tokTablet := loginAs(t, rig.srv, "pushsess", "Password123!", map[string]string{"X-Cove-Device": "Tablet"})
	tokOld := loginAs(t, rig.srv, "pushsess", "Password123!", map[string]string{"X-Cove-Device": "Old phone"})
	me := getUser(t, rig.srv, tokPhone)

	for i, tok := range []string{tokPhone, tokLaptop, tokTablet, tokOld} {
		if code, _ := pushSubscribe(t, rig.srv.URL, tok, webPushBody(t, "https://push.example.org/dev"+string(rune('a'+i)))); code != http.StatusOK {
			t.Fatalf("subscribe %d = %d", i, code)
		}
	}
	if n := len(subscribedSessions(t, rig.store, me.ID)); n != 4 {
		t.Fatalf("subscriptions = %d, want 4", n)
	}

	// Logout removes that session's subscription only.
	laptopID, _ := sessionIDs(t, rig.srv.URL, tokLaptop)
	resp := mustDo(t, newJSONReq(t, http.MethodPost, rig.srv.URL+"/api/logout", tokLaptop, nil))
	resp.Body.Close()
	left := subscribedSessions(t, rig.store, me.ID)
	if len(left) != 3 || contains(left, laptopID) {
		t.Fatalf("after logout: %v (laptop session %s must be gone)", left, laptopID)
	}

	// Terminating a session from another device removes its subscription.
	tabletID, _ := sessionIDs(t, rig.srv.URL, tokTablet)
	resp = mustDo(t, newJSONReq(t, http.MethodDelete, rig.srv.URL+"/api/sessions/"+tabletID, tokPhone, nil))
	resp.Body.Close()
	if left = subscribedSessions(t, rig.store, me.ID); len(left) != 2 || contains(left, tabletID) {
		t.Fatalf("after terminate: %v", left)
	}

	// Terminate-others keeps only the caller's.
	phoneID, _ := sessionIDs(t, rig.srv.URL, tokPhone)
	resp = mustDo(t, newJSONReq(t, http.MethodPost, rig.srv.URL+"/api/sessions/terminate-others", tokPhone, nil))
	resp.Body.Close()
	if left = subscribedSessions(t, rig.store, me.ID); len(left) != 1 || left[0] != phoneID {
		t.Fatalf("after terminate-others: %v, want only %s", left, phoneID)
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

// A full path: a message sent over a live socket reaches the push dispatcher through the hub; only the member who is
// offline is woken, and what is sent carries no content.
func TestPush_EndToEndOnlyOfflineMembersAreWoken(t *testing.T) {
	t.Parallel()
	rig := newPushRig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tokA := registerAndLogin(t, rig.srv, "push_alice", "Password123!")
	tokB := registerAndLogin(t, rig.srv, "push_bob", "Password123!")
	tokC := registerAndLogin(t, rig.srv, "push_carol", "Password123!")
	bob, carol := getUser(t, rig.srv, tokB), getUser(t, rig.srv, tokC)
	chID := createGroupChannel(t, rig.srv, tokA, "pushroom", bob.ID, carol.ID)

	for name, tok := range map[string]string{"bob": tokB, "carol": tokC} {
		if code, _ := pushSubscribe(t, rig.srv.URL, tok, webPushBody(t, "https://push.example.org/"+name)); code != http.StatusOK {
			t.Fatalf("subscribe %s = %d", name, code)
		}
	}

	// Carol is online (a live socket); Bob is not.
	carolConn := dialWS(t, ctx, rig.srv.URL, tokC)
	defer carolConn.Close(websocket.StatusNormalClosure, "")
	aliceConn := dialWS(t, ctx, rig.srv.URL, tokA)
	defer aliceConn.Close(websocket.StatusNormalClosure, "")

	secret := []byte("the-secret-ciphertext-bytes")
	sendWS(t, ctx, aliceConn.Conn, "message", map[string]any{"channel_id": chID, "type": "text", "ciphertext": secret, "nonce": []byte("nonce-12bytes")})
	saved := waitForMessage(t, rig.store, chID, secret)
	if saved == nil {
		t.Fatal("message was not saved")
	}
	rig.disp.Wait()

	calls := rig.sender.snapshot()
	if len(calls) != 1 || calls[0].sub.Endpoint != "https://push.example.org/bob" {
		t.Fatalf("pushes = %+v, want exactly one, to Bob (Carol is online, Alice is the sender)", calls)
	}
	var generic map[string]any
	if err := json.Unmarshal(calls[0].payload, &generic); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(generic))
	for k := range generic {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "channel_id,message_id,type,unread" {
		t.Fatalf("payload keys = %v", keys)
	}
	if generic["channel_id"] != chID || generic["message_id"] != saved.ID || generic["type"] != "message" {
		t.Fatalf("payload = %s", calls[0].payload)
	}
	for _, leak := range []string{"push_alice", "pushroom", "the-secret", "ciphertext"} {
		if strings.Contains(string(calls[0].payload), leak) {
			t.Errorf("payload leaks %q: %s", leak, calls[0].payload)
		}
	}
}

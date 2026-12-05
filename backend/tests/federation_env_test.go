package tests

// A test network of full servers that federate with each other. Everything listens on 127.0.0.1. The servers know each
// other as a.example.com, b.example.com, ... (names the httptest certificate covers); an injected dialer takes those
// names to the right loopback port, which only the test-only federation.Options can do.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/auth"
	"cove/backend/internal/config"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/federation"
	"cove/backend/internal/models"
	"cove/backend/internal/storage"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

const fedPassword = "federation-test-password"

type fedNetwork struct {
	mu    sync.Mutex
	addrs map[string]string // domain -> loopback address of its peer-facing listener
	dials map[string]int    // domain -> connection attempts
	roots *x509.CertPool
}

type fedNode struct {
	t       *testing.T
	net     *fedNetwork
	domain  string
	st      *store.Store
	kek     []byte
	storage storage.BlobStorage
	handler *api.Handler
	hub     *ws.Hub
	fed     *federation.Service
	web     *httptest.Server // what this server's own users talk to
	peers   *httptest.Server // what other servers talk to (TLS)

	offline  atomic.Bool
	maxFile  atomic.Int64
	skew     atomic.Int64 // added to the server's clock for signing and file addresses
	wireMu   sync.Mutex
	wire     bytes.Buffer // request bodies received from other servers
	requests []string     // "METHOD path" received from other servers
}

func newFedNetwork() *fedNetwork {
	return &fedNetwork{addrs: map[string]string{}, dials: map[string]int{}, roots: x509.NewCertPool()}
}

func (n *fedNetwork) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	n.mu.Lock()
	n.dials[host]++
	target := n.addrs[host]
	n.mu.Unlock()
	if target == "" {
		return nil, fmt.Errorf("test network: no server %q", host)
	}
	return (&net.Dialer{}).DialContext(ctx, network, target)
}

func (n *fedNetwork) dialsTo(domain string) int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.dials[domain]
}

func (n *fedNetwork) totalDials() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	total := 0
	for _, c := range n.dials {
		total += c
	}
	return total
}

// node builds one server called domain. Federation is built but not switched on.
func (n *fedNetwork) node(t *testing.T, domain string) *fedNode {
	t.Helper()
	dir := t.TempDir()
	kek := crypto.DeriveKEK("master of " + domain)
	database := dbtest.Open(t, filepath.Join(dir, "db"), kek)
	t.Cleanup(func() { _ = database.Close() })
	f := &fedNode{t: t, net: n, domain: domain, st: store.New(database), kek: kek,
		storage: &storage.FileSystemStorage{BaseDir: filepath.Join(dir, "uploads")}}
	f.maxFile.Store(10 << 20)
	if _, err := f.st.EnsureSystemUser(); err != nil {
		t.Fatal(err)
	}
	sessions := auth.NewSessionStore(time.Hour, database)
	f.hub = ws.NewHub(f.st, sessions, kek, true, "")
	f.fed = federation.New(federation.Deps{
		Store: f.st, KEK: kek, Storage: f.storage, Hub: f.hub, Version: "test",
		MaxFileBytes: func() int64 { return f.maxFile.Load() },
		Options: federation.Options{Dial: n.dial, RootCAs: n.roots, RetryMin: 30 * time.Millisecond, RetryMax: 200 * time.Millisecond,
			Now: func() time.Time { return time.Now().Add(time.Duration(f.skew.Load())) }},
	})
	f.hub.SetFederation(f.fed)
	f.handler = &api.Handler{
		Store: f.st, Sessions: sessions, KEK: kek, Hub: f.hub, TokenTTL: time.Hour, IsDev: true, Storage: f.storage,
		MaxFileSizeMB: 10, ServerDomain: domain, Federation: f.fed,
	}
	router := api.NewRouter(f.handler, 10000, 10000)
	mux := http.NewServeMux()
	mux.Handle("/", router)
	mux.Handle("/ws", f.handler.WrapWS(f.hub))
	f.web = httptest.NewServer(f.fed.Wrap(mux))

	inner := f.fed.Wrap(mux)
	f.peers = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.offline.Load() {
			panic(http.ErrAbortHandler) // the connection drops, as if the server were down
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		r.Body = io.NopCloser(bytes.NewReader(body))
		f.wireMu.Lock()
		f.wire.Write(body)
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		f.wireMu.Unlock()
		inner.ServeHTTP(w, r)
	}))
	n.roots.AddCert(f.peers.Certificate())
	n.mu.Lock()
	n.addrs[domain] = f.peers.Listener.Addr().String()
	n.mu.Unlock()
	t.Cleanup(func() {
		f.fed.Close()
		f.hub.Close()
		f.web.Close()
		f.peers.Close()
	})
	return f
}

func (f *fedNode) settings(allow ...string) federation.Settings {
	return federation.Settings{Enabled: true, Mode: config.FederationAllowlist, Allow: allow, Domain: f.domain, APIURL: "https://" + f.domain}
}

func (f *fedNode) enable(allow ...string) {
	f.t.Helper()
	if err := f.fed.Apply(f.settings(allow...)); err != nil {
		f.t.Fatalf("%s: enable federation: %v", f.domain, err)
	}
}

// fedPair is two servers that allow each other.
func fedPair(t *testing.T) (*fedNode, *fedNode) {
	t.Helper()
	n := newFedNetwork()
	a, b := n.node(t, "a.example.com"), n.node(t, "b.example.com")
	a.enable(b.domain)
	b.enable(a.domain)
	return a, b
}

type fedUser struct {
	node      *fedNode
	name      string
	token, id string
	ws        *client
}

func (f *fedNode) user(name string) *fedUser {
	f.t.Helper()
	token := registerAndLogin(f.t, f.web, name, fedPassword)
	u := &fedUser{node: f, name: name, token: token, id: getUser(f.t, f.web, token).ID}
	u.ws = (&testNode{srv: f.web}).connect(f.t, token)
	return u
}

func (u *fedUser) do(method, path string, body any, out any) int {
	t := u.node.t
	t.Helper()
	var req *http.Request
	if body != nil {
		req = newJSONReq(t, method, u.node.web.URL+path, u.token, jsonBody(t, body))
	} else {
		req = newJSONReq(t, method, u.node.web.URL+path, u.token, nil)
	}
	resp := mustDo(t, req)
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode < 300 {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, raw)
		}
	}
	return resp.StatusCode
}

// openDM looks other up by address and opens the direct message with them.
func (u *fedUser) openDM(other *fedUser) api.ChannelResponse {
	t := u.node.t
	t.Helper()
	var found api.UserResponse
	if code := u.do("GET", "/api/federation/lookup?address="+other.name+"@"+other.node.domain, nil, &found); code != 200 {
		t.Fatalf("lookup: %d", code)
	}
	if !found.IsRemote || found.Username != other.name || found.Domain != other.node.domain {
		t.Fatalf("lookup result: %+v", found)
	}
	var ch api.ChannelResponse
	if code := u.do("POST", "/api/channels", map[string]any{"name": "", "members": []string{found.ID}, "is_private": true}, &ch); code != 201 && code != 200 {
		t.Fatalf("open DM: %d", code)
	}
	if ch.FederatedDomain != other.node.domain || !ch.MemberRemote[found.ID] {
		t.Fatalf("DM channel: %+v", ch)
	}
	return ch
}

func (f *fedNode) key(channelID string) []byte {
	f.t.Helper()
	ch, err := f.st.GetChannel(channelID)
	if err != nil {
		f.t.Fatalf("%s: channel %s: %v", f.domain, channelID, err)
	}
	key, err := f.st.DecryptChannelKey(ch, f.kek)
	if err != nil {
		f.t.Fatal(err)
	}
	return key
}

func (f *fedNode) seal(channelID, text string) (nonce, ciphertext []byte) {
	f.t.Helper()
	nonce, ciphertext, err := crypto.SealGCM(f.key(channelID), []byte(text))
	if err != nil {
		f.t.Fatal(err)
	}
	return nonce, ciphertext
}

func (f *fedNode) messages(channelID string) []*models.Message {
	f.t.Helper()
	list, err := f.st.ListMessages(channelID, "", 200)
	if err != nil {
		f.t.Fatal(err)
	}
	return list
}

// texts are the decrypted bodies of a conversation, oldest first.
func (f *fedNode) texts(channelID string) []string {
	f.t.Helper()
	msgs := f.messages(channelID)
	key := f.key(channelID)
	byID := map[string]string{}
	ids := []string{}
	for _, m := range msgs {
		plain, err := crypto.OpenGCM(key, m.Nonce, m.Ciphertext)
		if err != nil {
			f.t.Fatalf("%s: cannot read message %s: %v", f.domain, m.ID, err)
		}
		byID[m.ID] = string(plain)
		ids = append(ids, m.ID)
	}
	sort.Strings(ids)
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = byID[id]
	}
	return out
}

// send sends text over the user's socket and returns the stored message.
func (u *fedUser) send(channelID, text string) *models.Message {
	return u.sendTyped(channelID, "text", text)
}

func (u *fedUser) sendTyped(channelID, kind, text string) *models.Message {
	t := u.node.t
	t.Helper()
	nonce, ciphertext := u.node.seal(channelID, text)
	u.ws.send("message", map[string]any{"channel_id": channelID, "type": kind, "ciphertext": ciphertext, "nonce": nonce, "compression": "none"})
	frame := u.ws.waitFor("message", base64.StdEncoding.EncodeToString(ciphertext))
	var m models.Message
	if err := json.Unmarshal(frame.Payload, &m); err != nil {
		t.Fatal(err)
	}
	return &m
}

func (u *fedUser) edit(channelID, messageID, text string) {
	nonce, ciphertext := u.node.seal(channelID, text)
	u.ws.send("message_edit", map[string]any{"channel_id": channelID, "message_id": messageID, "ciphertext": ciphertext, "nonce": nonce})
	u.ws.waitFor("message_update", base64.StdEncoding.EncodeToString(ciphertext))
}

func (u *fedUser) remove(channelID, messageID string) {
	u.ws.send("message_delete", map[string]any{"channel_id": channelID, "message_id": messageID})
	u.ws.waitFor("message_delete", messageID)
}

// remoteChannel waits for the conversation with from to appear in u's list and returns it.
func (u *fedUser) remoteChannel(from *fedUser) api.ChannelResponse {
	t := u.node.t
	t.Helper()
	var found api.ChannelResponse
	eventually(t, "the conversation to arrive", func() bool {
		var page struct {
			Items []api.ChannelResponse `json:"items"`
		}
		u.do("GET", "/api/channels", nil, &page)
		for _, ch := range page.Items {
			if ch.FederatedDomain == from.node.domain {
				found = ch
				return true
			}
		}
		return false
	})
	return found
}

func (f *fedNode) delivery(channelID, messageID string) (string, string) {
	m, err := f.st.GetMessage(channelID, messageID)
	if err != nil {
		return "", ""
	}
	return m.Delivery, m.DeliveryError
}

func (f *fedNode) queued(domain string) int {
	items, err := f.st.FederationOutbox(domain, 0)
	if err != nil {
		f.t.Fatal(err)
	}
	return len(items)
}

func (f *fedNode) auditHas(action, contains string) bool {
	entries, err := f.st.ListAudit(500)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, e := range entries {
		if e.Action == action && strings.Contains(e.Target, contains) {
			return true
		}
	}
	return false
}

// auditSoon is auditHas for an entry the server writes just after the effect the test waited for (a mirror closing,
// a key changing): it looks for up to 3 seconds instead of once, and returns at once when the entry is there.
func (f *fedNode) auditSoon(action, contains string) bool {
	for deadline := time.Now().Add(3 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if f.auditHas(action, contains) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// ---- Signing requests by hand --------------------------------------------------- //

// signingKey opens a server's stored signing key, to act as that server (or as an attacker who has its key).
func (f *fedNode) signingKey() ed25519.PrivateKey {
	f.t.Helper()
	rec, err := f.st.FederationIdentity()
	if err != nil {
		f.t.Fatal(err)
	}
	seed, err := crypto.DecryptAES256GCM(f.kek, rec.SigningSealed)
	if err != nil {
		f.t.Fatal(err)
	}
	return ed25519.NewKeyFromSeed(seed)
}

// forged is a request to build and sign by hand. It is written from the specification (RFC 9421), not from the
// server's code, so it also checks the wire format.
type forged struct {
	method, path, query string
	body                []byte
	origin, destination string
	key                 ed25519.PrivateKey
	created             time.Time
	nonce               string
	// tamper changes the request after signing.
	tamper func(r *http.Request)
}

func newForged(from, to *fedNode, method, path string, body any) forged {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	query := ""
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path, query = path[:i], path[i+1:]
	}
	nonce := make([]byte, 18)
	_, _ = rand.Read(nonce)
	return forged{method: method, path: path, query: query, body: raw, origin: from.domain, destination: to.domain,
		key: from.signingKey(), created: time.Now(), nonce: base64.RawURLEncoding.EncodeToString(nonce)}
}

func (q forged) request(t *testing.T, to *fedNode) *http.Request {
	t.Helper()
	url := to.peers.URL + q.path
	if q.query != "" {
		url += "?" + q.query
	}
	r, err := http.NewRequest(q.method, url, bytes.NewReader(q.body))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(q.body)
	digest := "sha-256=:" + base64.StdEncoding.EncodeToString(sum[:]) + ":"
	date := q.created.UTC().Format(http.TimeFormat)
	pubSum := sha256.Sum256(q.key.Public().(ed25519.PublicKey))
	keyID := "ed25519:" + base64.RawURLEncoding.EncodeToString(pubSum[:])[:16]
	components := `("@method" "@path" "@query" "date" "content-digest" "cove-destination")`
	params := ";created=" + strconv.FormatInt(q.created.Unix(), 10) + `;keyid="` + q.origin + "#" + keyID + `";nonce="` + q.nonce +
		`";alg="ed25519";tag="cove-fed"`
	base := `"@method": ` + q.method + "\n" + `"@path": ` + q.path + "\n" + `"@query": ?` + q.query + "\n" +
		`"date": ` + date + "\n" + `"content-digest": ` + digest + "\n" + `"cove-destination": ` + q.destination + "\n" +
		`"@signature-params": ` + components + params
	r.Header.Set("Date", date)
	r.Header.Set("Content-Digest", digest)
	r.Header.Set("Cove-Destination", q.destination)
	r.Header.Set("Signature-Input", "sig1="+components+params)
	r.Header.Set("Signature", "sig1=:"+base64.StdEncoding.EncodeToString(ed25519.Sign(q.key, []byte(base)))+":")
	if q.tamper != nil {
		q.tamper(r)
	}
	return r
}

// do sends the request to the peer-facing side of to and returns the status and body.
func (q forged) do(t *testing.T, to *fedNode) (int, string) {
	t.Helper()
	resp, err := to.peers.Client().Do(q.request(t, to))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

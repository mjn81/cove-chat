package botrt

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
)

var (
	guestOnce sync.Once
	guestWasm []byte
	guestErr  error
)

// guest builds the misbehaving test bot once with the standard Go toolchain.
func guest(t *testing.T) []byte {
	t.Helper()
	guestOnce.Do(func() {
		dir, err := filepath.Abs(filepath.Join("testdata", "guest"))
		if err != nil {
			guestErr = err
			return
		}
		guestWasm, guestErr = botpkg.BuildWasm(context.Background(), dir)
	})
	if guestErr != nil {
		t.Fatalf("building the test guest: %v", guestErr)
	}
	return guestWasm
}

var testCache = NewCompilationCache()

type sent struct{ channel, text, replyTo string }

type fakeServices struct {
	mu   sync.Mutex
	sent []sent
}

func (f *fakeServices) Send(_, channelID, text, replyTo string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sent{channelID, text, replyTo})
	return "m1", nil
}
func (f *fakeServices) Edit(_, _, _, _ string) error          { return nil }
func (f *fakeServices) Delete(_, _, _ string) error           { return nil }
func (f *fakeServices) React(_, _, _, _ string, _ bool) error { return nil }
func (f *fakeServices) Pin(_, _, _ string, _ bool) error      { return nil }
func (f *fakeServices) CreateSubBot(_, _, _ string) (SubBot, error) {
	return SubBot{}, errors.New("no")
}

func (f *fakeServices) last(t *testing.T) string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("the bot sent nothing")
	}
	return f.sent[len(f.sent)-1].text
}

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func newTestInstance(t *testing.T, svc Services, client *http.Client, perm models.BotPermissions, limits models.BotLimits) *Instance {
	t.Helper()
	return newTestInstancePol(t, svc, client, perm, limits, nil)
}

// newTestInstancePol is newTestInstance under a given uploads policy (nil: the defaults).
func newTestInstancePol(t *testing.T, svc Services, client *http.Client, perm models.BotPermissions, limits models.BotLimits, pol *config.BotUploadsConfig) *Instance {
	t.Helper()
	if client == nil {
		client = &http.Client{Transport: newGuardedTransport()}
	}
	st := &hostState{botID: "b1", botName: "testbot", perm: perm, limits: limits, svc: svc, client: client, settings: map[string]any{}}
	if pol != nil {
		p := *pol
		st.policy = func() config.BotUploadsConfig { return p }
	}
	wasm := guest(t) // the first call compiles the guest with the Go toolchain, which must not eat the deadline below
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	inst, err := NewInstance(ctx, InstanceConfig{Wasm: wasm, Cache: testCache, State: st, InitTimeout: 60 * time.Second})
	if err != nil {
		t.Fatalf("instantiate: %v", err)
	}
	t.Cleanup(inst.Close)
	return inst
}

func cmdEvent(name, args string) []byte {
	return []byte(`{"v":1,"type":"command","bot":{"id":"b1","username":"testbot"},"channel_id":"c1","command":{"name":"` + name + `","args":` + quote(args) + `}}`)
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"` }

var sendPerm = models.BotPermissions{Events: []string{"commands"}, Actions: []string{"send_message"}}
var defaultLimits = models.BotLimits{CallMS: 2000, MemoryMB: 32, CallsPerMinute: 100, CPUSecPerMinute: 10, StorageKB: 64, HTTPPerMinute: 60}

func TestSandbox_BotRepliesThroughHostAPI(t *testing.T) {
	svc := &fakeServices{}
	inst := newTestInstance(t, svc, nil, sendPerm, defaultLimits)
	if _, err := inst.Call(context.Background(), cmdEvent("say", "hello there"), 2*time.Second); err != nil {
		t.Fatalf("call: %v", err)
	}
	if got := svc.last(t); got != "hello there" {
		t.Fatalf("reply = %q", got)
	}
}

func TestSandbox_InfiniteLoopIsKilledByTheTimeout(t *testing.T) {
	inst := newTestInstance(t, &fakeServices{}, nil, sendPerm, defaultLimits)
	start := time.Now()
	_, err := inst.Call(context.Background(), cmdEvent("spin", ""), 300*time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want a timeout", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("the loop was stopped after %v, want about 300ms", d)
	}
	if !inst.Closed() {
		t.Fatal("a killed instance must be closed")
	}
	if _, err := inst.Call(context.Background(), cmdEvent("say", "x"), time.Second); !errors.Is(err, ErrClosed) {
		t.Fatalf("a closed instance answered: %v", err)
	}
}

func TestSandbox_MemoryOverTheLimitTraps(t *testing.T) {
	limits := defaultLimits
	limits.MemoryMB = 16
	inst := newTestInstance(t, &fakeServices{}, nil, sendPerm, limits)
	_, err := inst.Call(context.Background(), cmdEvent("alloc", ""), 10*time.Second)
	if !errors.Is(err, ErrTrap) {
		t.Fatalf("err = %v, want a trap", err)
	}
	if pages := inst.MemoryPages(); pages != 0 {
		t.Fatalf("a crashed instance still holds %d pages", pages)
	}
}

func TestSandbox_PanicIsACrashNotAServerCrash(t *testing.T) {
	inst := newTestInstance(t, &fakeServices{}, nil, sendPerm, defaultLimits)
	_, err := inst.Call(context.Background(), cmdEvent("crash", ""), 2*time.Second)
	if !errors.Is(err, ErrTrap) {
		t.Fatalf("err = %v, want a trap", err)
	}
}

func TestSandbox_ActionWithoutPermissionIsRefused(t *testing.T) {
	svc := &fakeServices{}
	inst := newTestInstance(t, svc, nil, sendPerm, defaultLimits) // no "react" permission
	_, err := inst.Call(context.Background(), cmdEvent("deny", ""), 2*time.Second)
	if !errors.Is(err, ErrHandler) {
		t.Fatalf("err = %v, want the bot to report the refusal", err)
	}
}

func fetchReply(t *testing.T, client *http.Client, allow []string, url string) string {
	t.Helper()
	svc := &fakeServices{}
	perm := sendPerm
	perm.NetworkAllow = allow
	inst := newTestInstance(t, svc, client, perm, defaultLimits)
	if _, err := inst.Call(context.Background(), cmdEvent("fetch", url), 5*time.Second); err != nil {
		t.Fatalf("call: %v", err)
	}
	return svc.last(t)
}

func TestHTTPFetch_RefusesWhatIsNotAllowed(t *testing.T) {
	cases := []struct {
		name, url string
		allow     []string
		want      string
	}{
		{"private IP literal", "https://127.0.0.1/", []string{"localhost"}, "forbidden_host"},
		{"metadata address", "https://169.254.169.254/latest/meta-data", []string{"example.com"}, "forbidden_host"},
		{"private IPv6 literal", "https://[::1]/", []string{"example.com"}, "forbidden_host"},
		{"host not on the list", "https://evil.example.org/", []string{"api.example.com"}, "forbidden_host"},
		{"plain http", "http://api.example.com/", []string{"api.example.com"}, "forbidden_host"},
		{"other port", "https://api.example.com:8443/", []string{"api.example.com"}, "forbidden_host"},
		{"credentials in the url", "https://user:pw@api.example.com/", []string{"api.example.com"}, "invalid"},
		{"no network permission", "https://api.example.com/", nil, "permission_denied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := fetchReply(t, nil, c.allow, c.url)
			if !strings.HasPrefix(got, "error: ") || (c.want != "invalid" && !strings.Contains(got, c.want)) {
				t.Fatalf("reply = %q, want an error mentioning %q", got, c.want)
			}
		})
	}
}

func TestHTTPFetch_AllowedHostWorks(t *testing.T) {
	var gotURL, gotUA string
	client := &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		gotURL, gotUA = r.URL.String(), r.Header.Get("User-Agent")
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/plain"}}, Body: io.NopCloser(strings.NewReader("pong")), Request: r}, nil
	})}
	got := fetchReply(t, client, []string{"api.example.com"}, "https://api.example.com/ping")
	if got != "status 200 body pong" || gotURL != "https://api.example.com/ping" || !strings.Contains(gotUA, "testbot") {
		t.Fatalf("reply = %q url = %q ua = %q", got, gotURL, gotUA)
	}
}

func TestHTTPFetch_RedirectToAnotherHostIsRefused(t *testing.T) {
	client := &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		h := http.Header{"Location": {"https://evil.example.org/steal"}}
		return &http.Response{StatusCode: 302, Header: h, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})}
	got := fetchReply(t, client, []string{"api.example.com"}, "https://api.example.com/go")
	if !strings.HasPrefix(got, "error: ") {
		t.Fatalf("reply = %q, want a refused redirect", got)
	}
}

// The dial guard checks the address a connection is about to use, after DNS: a name that resolves to loopback is
// refused even though its host name is on the list.
func TestHTTPFetch_ResolvedPrivateAddressIsRefusedAtDialTime(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer srv.Close()
	port := srv.Listener.Addr().String()[strings.LastIndex(srv.Listener.Addr().String(), ":")+1:]
	client := &http.Client{Transport: newGuardedTransport(), Timeout: 5 * time.Second}
	_, err := client.Get("https://localhost:" + port + "/")
	if err == nil || !strings.Contains(err.Error(), errBlockedAddress.Error()) {
		t.Fatalf("a connection to loopback was not refused: %v", err)
	}
}

func TestBlockedIP(t *testing.T) {
	for ip, want := range map[string]bool{
		"127.0.0.1": true, "10.1.2.3": true, "172.16.0.1": true, "192.168.1.1": true, "169.254.169.254": true,
		"100.64.0.1": true, "0.0.0.0": true, "::1": true, "fe80::1": true, "fc00::1": true, "::ffff:127.0.0.1": true,
		"224.0.0.1": true, "64:ff9b::7f00:1": true, "8.8.8.8": false, "1.1.1.1": false, "2606:4700:4700::1111": false,
	} {
		if got := BlockedIP(netip.MustParseAddr(ip)); got != want {
			t.Errorf("BlockedIP(%s) = %v, want %v", ip, got, want)
		}
	}
}

func TestCheckModule(t *testing.T) {
	if _, err := CheckModule(context.Background(), testCache, guest(t)); err != nil {
		t.Fatalf("a valid bot was refused: %v", err)
	}
	// A module that is not WebAssembly, and one that imports something outside the host API.
	if _, err := CheckModule(context.Background(), nil, []byte("\x00asm\x01\x00\x00\x00garbage")); err == nil {
		t.Fatal("garbage was accepted")
	}
	wat := []byte{0, 'a', 's', 'm', 1, 0, 0, 0, // header
		1, 4, 1, 0x60, 0, 0, // type section: () -> ()
		2, 11, 1, 3, 'e', 'n', 'v', 3, 'f', 'o', 'o', 0, 0} // import env.foo
	if _, err := CheckModule(context.Background(), nil, wat); err == nil {
		t.Fatal("a module importing env was accepted")
	}
}

func TestGrantAndClamp(t *testing.T) {
	pol := config.DefaultBotUploads()
	got := Grant(&botpkg.Limits{CallMS: 999999, MemoryMB: 4}, models.BotPermissions{StorageKB: 999999}, pol)
	if got.CallMS != pol.MaxCallMS || got.MemoryMB != 4 || got.StorageKB != pol.MaxStorageKB || got.CallsPerMinute != pol.DefaultCallsPerMinute {
		t.Fatalf("Grant = %+v", got)
	}
	pol.MaxCallMS = 100
	if c := Clamp(got, &botpkg.Limits{CallMS: 999999, MemoryMB: 4}, models.BotPermissions{StorageKB: 999999}, pol); c.CallMS != 100 {
		t.Fatalf("Clamp = %+v", c)
	}
}

func TestSettingsAreSealed(t *testing.T) {
	kek := []byte("0123456789abcdef0123456789abcdef")
	sealed, err := SealSettings(kek, map[string]any{"token": "hunter2"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "hunter2") {
		t.Fatal("the secret is in the sealed bytes")
	}
	back, err := OpenSettings(kek, sealed)
	if err != nil || back["token"] != "hunter2" {
		t.Fatalf("round trip: %v %v", back, err)
	}
	if _, err := OpenSettings([]byte("another key another key another!"), sealed); err == nil {
		t.Fatal("opened with the wrong key")
	}
}

func TestMain(m *testing.M) {
	code := m.Run()
	_ = os.Stdout.Sync()
	os.Exit(code)
}

package botrt

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
)

// tlsClient reaches srv for any host name: the allow list and URL checks run as in production, only the address is
// the test server's.
func tlsClient(srv *httptest.Server) *http.Client {
	tr := srv.Client().Transport.(*http.Transport).Clone()
	addr := srv.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	return &http.Client{Transport: tr}
}

// The cert of httptest covers example.com.
const testURL = "https://example.com/"

var fetchPerm = models.BotPermissions{Events: []string{"commands"}, Actions: []string{"send_message"}, NetworkAllow: []string{"example.com"}}

func bigLimits() models.BotLimits {
	l := defaultLimits
	l.MemoryMB = 64
	return l
}

// A slow answer (an AI service thinking for 20 s) must not use up call_ms: the bot's own code ran for a few
// milliseconds.
func TestFetch_SlowAnswerDoesNotEatTheCallBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("takes 20 seconds")
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(20 * time.Second)
		_, _ = w.Write([]byte("slow answer"))
	}))
	defer srv.Close()
	svc := &fakeServices{}
	limits := bigLimits()
	limits.CallMS = 1000
	inst := newTestInstance(t, svc, tlsClient(srv), fetchPerm, limits)
	start := time.Now()
	guestTime, err := inst.CallWall(context.Background(), cmdEvent("fetch", testURL), time.Second, 60*time.Second)
	if err != nil {
		t.Fatalf("the event failed after %v: %v", time.Since(start), err)
	}
	if d := time.Since(start); d < 19*time.Second {
		t.Fatalf("the event took %v, the server should have kept it for 20 s", d)
	}
	if got := svc.last(t); got != "status 200 body slow answer" {
		t.Fatalf("reply = %q", got)
	}
	if guestTime > time.Second {
		t.Fatalf("the guest was charged %v of run time for waiting on the network", guestTime)
	}
}

// The total wall cap is what stops a bot that waits for ever.
func TestFetch_WallCapKillsAHungEvent(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	inst := newTestInstance(t, &fakeServices{}, tlsClient(srv), fetchPerm, bigLimits())
	start := time.Now()
	_, err := inst.CallWall(context.Background(), cmdEvent("fetch", testURL), time.Second, 2*time.Second)
	if !errors.Is(err, ErrTimeout) || !strings.Contains(err.Error(), "max_event_wall_sec") {
		t.Fatalf("err = %v, want a timeout from the wall cap", err)
	}
	if d := time.Since(start); d > 6*time.Second {
		t.Fatalf("the hung event was stopped after %v, want about 2 s", d)
	}
	if !inst.Closed() {
		t.Fatal("a killed instance must be closed")
	}
}

// The guest's own running time is still limited, also in an event that fetched first.
func TestFetch_GuestCodeStillHasItsBudgetAfterAFetch(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(500 * time.Millisecond)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	inst := newTestInstance(t, &fakeServices{}, tlsClient(srv), fetchPerm, bigLimits())
	if _, err := inst.CallWall(context.Background(), cmdEvent("fetch", testURL), 300*time.Millisecond, 30*time.Second); err != nil {
		t.Fatalf("a 0.5 s wait with a 0.3 s budget failed: %v", err)
	}
	// A loop is still killed by the budget, not by the wall.
	start := time.Now()
	_, err := inst.CallWall(context.Background(), cmdEvent("spin", ""), 300*time.Millisecond, 30*time.Second)
	if !errors.Is(err, ErrTimeout) || !strings.Contains(err.Error(), "call_ms") {
		t.Fatalf("err = %v, want a timeout from call_ms", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("the loop ran far too long")
	}
}

func TestExecBudget_StandsStillWhilePaused(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	b := newExecBudget(200*time.Millisecond, cancel)
	defer b.stop()
	resume := b.pause()
	time.Sleep(500 * time.Millisecond)
	if ctx.Err() != nil {
		t.Fatal("the budget ran out while paused")
	}
	resume()
	select {
	case <-ctx.Done():
		if !errors.Is(context.Cause(ctx), errGuestBudget) {
			t.Fatalf("cause = %v", context.Cause(ctx))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the budget never ran out after resuming")
	}
}

func bodyServer(n int) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, strings.Repeat("a", n))
	}))
}

func fetchInfo(t *testing.T, srv *httptest.Server, limits models.BotLimits, pol *config.BotUploadsConfig, arg string) string {
	t.Helper()
	svc := &fakeServices{}
	inst := newTestInstancePol(t, svc, tlsClient(srv), fetchPerm, limits, pol)
	if _, err := inst.CallWall(context.Background(), cmdEvent("fetchinfo", arg), 20*time.Second, 60*time.Second); err != nil {
		t.Fatalf("the event failed: %v", err)
	}
	return svc.last(t)
}

func TestFetch_FiveMegabyteAnswerGetsThrough(t *testing.T) {
	srv := bodyServer(5 << 20)
	defer srv.Close()
	got := fetchInfo(t, srv, bigLimits(), nil, testURL)
	if got != "status 200 len 5242880 b64 0 truncated false" {
		t.Fatalf("reply = %q", got)
	}
}

func TestFetch_AnswerOverTheServerCapIsCutCleanly(t *testing.T) {
	srv := bodyServer(3 << 20)
	defer srv.Close()
	pol := config.DefaultBotUploads()
	pol.MaxFetchResponseMB = 1
	got := fetchInfo(t, srv, bigLimits(), &pol, testURL)
	if got != "status 200 len 1048576 b64 0 truncated true" {
		t.Fatalf("reply = %q", got)
	}
}

// A bot with little memory is not handed an answer it cannot hold: it is cut to what fits and flagged, so the bot
// can read the rest in parts, and nothing crashes.
func TestFetch_AnswerIsCutToWhatTheBotsMemoryCanHold(t *testing.T) {
	srv := bodyServer(12 << 20)
	defer srv.Close()
	limits := bigLimits()
	limits.MemoryMB = 24 // holds 8 MB of answer
	got := fetchInfo(t, srv, limits, nil, testURL)
	if got != "status 200 len 8388608 b64 0 truncated true" {
		t.Fatalf("reply = %q", got)
	}
}

func TestFetch_MaxBytesLetsABotReadInParts(t *testing.T) {
	srv := bodyServer(100000)
	defer srv.Close()
	got := fetchInfo(t, srv, bigLimits(), nil, testURL+" 1000")
	if got != "status 200 len 1000 b64 0 truncated true" {
		t.Fatalf("reply = %q", got)
	}
}

func TestFetch_RequestBodyOverTheCapIsRefused(t *testing.T) {
	lim := fetchLimits{Timeout: time.Second, MaxResponse: 1 << 20, MaxRequest: 1 << 10}
	_, err := doFetch(context.Background(), &http.Client{}, []string{"example.com"}, "b", lim, fetchRequest{URL: testURL, Method: "POST", Body: strings.Repeat("x", 2<<10)})
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v", err)
	}
}

func TestFetch_RedirectToAWildcardHostIsFollowedAndOthersAreNot(t *testing.T) {
	var hosts []string
	client := &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
		hosts = append(hosts, r.URL.Host)
		if r.URL.Host == "docs.google.com" {
			h := http.Header{"Location": {"https://doc-0k-abc-docs.googleusercontent.com/file"}}
			return &http.Response{StatusCode: 302, Header: h, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("the file")), Request: r}, nil
	})}
	allow := []string{"docs.google.com", "*.googleusercontent.com"}
	if got := fetchReply(t, client, allow, "https://docs.google.com/uc?id=1"); got != "status 200 body the file" {
		t.Fatalf("reply = %q", got)
	}
	// Without the wildcard the same redirect is refused.
	if got := fetchReply(t, client, []string{"docs.google.com"}, "https://docs.google.com/uc?id=1"); !strings.HasPrefix(got, "error: ") {
		t.Fatalf("reply = %q, want a refused redirect", got)
	}
	// The wildcard does not cover the bare domain or another domain that merely ends the same way.
	for _, host := range []string{"googleusercontent.com", "evilgoogleusercontent.com", "googleusercontent.com.evil.org"} {
		if _, err := checkURL("https://"+host+"/", allow); err == nil {
			t.Errorf("%s was allowed by *.googleusercontent.com", host)
		}
	}
	if _, err := checkURL("https://lh3.googleusercontent.com/x", allow); err != nil {
		t.Errorf("a subdomain was refused: %v", err)
	}
}

func TestClamp_RaisedMaximumLiftsABotOnlyToWhatItAsked(t *testing.T) {
	old := config.DefaultBotUploads()
	old.MaxCallMS, old.MaxMemoryMB, old.MaxStorageKB, old.MaxCPUSecPerMinute, old.MaxHTTPPerMinute = 10000, 128, 10240, 30, 300
	asked := &botpkg.Limits{CallMS: 30000, MemoryMB: 64, CPUSecPerMinute: 25, HTTPPerMinute: 120}
	perm := models.BotPermissions{StorageKB: 40000}
	granted := Grant(asked, perm, old)
	if granted.CallMS != 10000 || granted.StorageKB != 10240 {
		t.Fatalf("setup: granted = %+v", granted)
	}
	// The maximums are raised (the new defaults): the bot gets what it asked for, not the new maximum.
	now := config.DefaultBotUploads()
	got := Clamp(granted, asked, perm, now)
	want := models.BotLimits{CallMS: 30000, MemoryMB: 64, CallsPerMinute: granted.CallsPerMinute, CPUSecPerMinute: 25, StorageKB: 40000, HTTPPerMinute: 120}
	if got != want {
		t.Fatalf("Clamp = %+v, want %+v", got, want)
	}
	// What it did not ask for keeps its value when the default or maximum goes up.
	if got.CallsPerMinute != old.DefaultCallsPerMinute {
		t.Fatalf("calls per minute changed to %d", got.CallsPerMinute)
	}
	now.MaxCallsPerMinute, now.DefaultCallsPerMinute = 6000, 5000
	if c := Clamp(granted, asked, perm, now); c.CallsPerMinute != granted.CallsPerMinute {
		t.Fatalf("an unasked limit rose to %d", c.CallsPerMinute)
	}
	// A bot is never raised past what it asked, however high the maximum is.
	now.MaxCallMS, now.MaxMemoryMB = 60000, 1024
	if c := Clamp(granted, asked, perm, now); c.CallMS != 30000 || c.MemoryMB != 64 {
		t.Fatalf("Clamp = %+v, raised past what was asked", c)
	}
	// Lowering a maximum still lowers an installed bot.
	now.MaxCallMS, now.MaxStorageKB = 5000, 2048
	if c := Clamp(granted, asked, perm, now); c.CallMS != 5000 || c.StorageKB != 2048 {
		t.Fatalf("Clamp = %+v, a lowered maximum did not apply", c)
	}
}

// The defaults are made for a real AI bot: they cover what the professor package asks for.
func TestDefaultsCoverAnAIBot(t *testing.T) {
	pol := config.DefaultBotUploads()
	asked := &botpkg.Limits{CallMS: 30000, MemoryMB: 64, CallsPerMinute: 240, CPUSecPerMinute: 25, HTTPPerMinute: 120}
	got := Grant(asked, models.BotPermissions{StorageKB: 10240}, pol)
	want := models.BotLimits{CallMS: 30000, MemoryMB: 64, CallsPerMinute: 240, CPUSecPerMinute: 25, StorageKB: 10240, HTTPPerMinute: 120}
	if got != want {
		t.Fatalf("Grant = %+v, want %+v", got, want)
	}
	if err := config.ValidateBotUploads(pol); err != nil {
		t.Fatal(err)
	}
}

func TestFailureRuleFollowsThePolicy(t *testing.T) {
	pol := config.DefaultBotUploads()
	m := NewManager(Deps{Policy: func() config.BotUploadsConfig { return pol }})
	defer m.Close()
	if n, w := m.failureRule(); n != 5 || w != 10*time.Minute {
		t.Fatalf("default rule = %d in %v", n, w)
	}
	pol.CrashLimit, pol.CrashWindowMin = 9, 30
	if n, w := m.failureRule(); n != 9 || w != 30*time.Minute {
		t.Fatalf("rule after a change = %d in %v", n, w)
	}
	m.FailureLimit = 2
	if n, _ := m.failureRule(); n != 2 {
		t.Fatalf("an override was ignored: %d", n)
	}
}

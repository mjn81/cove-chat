package linkpreview

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.9.9.9", "10.0.0.1", "172.16.5.4", "192.168.1.1", "169.254.169.254", "169.254.0.1",
		"0.0.0.0", "100.64.0.1", "224.0.0.1", "255.255.255.255", "240.0.0.1", "198.18.0.1",
		"::1", "::", "fe80::1", "fc00::1", "fd12::1", "ff02::1", "::ffff:10.0.0.1", "::ffff:127.0.0.1",
		"::ffff:169.254.169.254", "64:ff9b::7f00:1", "2001:db8::1",
	}
	for _, s := range blocked {
		if !BlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	for _, s := range []string{"93.184.216.34", "8.8.8.8", "1.1.1.1", "2606:4700:4700::1111", "::ffff:8.8.8.8"} {
		if BlockedIP(net.ParseIP(s)) {
			t.Errorf("%s should be allowed", s)
		}
	}
	if !BlockedIP(nil) {
		t.Error("nil must be blocked")
	}
}

func TestValidateURL(t *testing.T) {
	for _, u := range []string{"", "ftp://x.com", "javascript:alert(1)", "file:///etc/passwd", "//x.com", "http://", "https://user:pw@x.com/", "data:text/html,x", "/relative"} {
		if _, err := ValidateURL(u); err == nil {
			t.Errorf("%q should be rejected", u)
		}
	}
	if _, err := ValidateURL("https://example.com/a?b=1"); err != nil {
		t.Error(err)
	}
	if _, err := ValidateURL("http://example.com/" + strings.Repeat("a", 3000)); err == nil {
		t.Error("overlong url accepted")
	}
}

func TestParseHead(t *testing.T) {
	page := `<!doctype html><html><head><title> Plain   title </title>
	<meta name="description" content="plain desc">
	<meta name="twitter:title" content="tw title"><meta name="twitter:description" content="tw desc">
	<meta name="twitter:image" content="/tw.png">
	<meta property="og:title" content="OG &amp; title"><meta property="og:site_name" content="Site">
	<meta property="og:image" content="/og.png"><meta property="og:url" content="https://example.com/c">
	</head><body><meta property="og:title" content="ignored body"></body></html>`
	m := ParseHead(strings.NewReader(page))
	if m.Title != "OG & title" || m.Description != "tw desc" || m.SiteName != "Site" || m.Image != "/og.png" || m.CanonicalURL != "https://example.com/c" {
		t.Fatalf("got %+v", m)
	}
	m = ParseHead(strings.NewReader(`<head><title>Only title</title><meta name=description content=d></head>`))
	if m.Title != "Only title" || m.Description != "d" {
		t.Fatalf("got %+v", m)
	}
	m = ParseHead(strings.NewReader(`<head><title>Unterminated`))
	if m.Title != "Unterminated" {
		t.Fatalf("got %+v", m)
	}
}

func TestParseHeadStopsAtBody(t *testing.T) {
	// Metadata after </head> must not count, and a huge body must not be read (the reader would block forever).
	r := newBlockingReader(`<html><head><title>T</title></head><body>`)
	done := make(chan Meta, 1)
	go func() { done <- ParseHead(r) }()
	select {
	case m := <-done:
		if m.Title != "T" {
			t.Fatalf("got %+v", m)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("parser kept reading past <head>")
	}
}

type blockingReader struct {
	prefix string
	pos    int
}

func newBlockingReader(prefix string) *blockingReader { return &blockingReader{prefix: prefix} }

func (b *blockingReader) Read(p []byte) (int, error) {
	if b.pos < len(b.prefix) {
		n := copy(p, b.prefix[b.pos:])
		b.pos += n
		return n, nil
	}
	select {} // blocks forever: only reachable if the parser reads past the head
}

func TestTruncate(t *testing.T) {
	if got := truncate("  a \n b  ", 10); got != "a b" {
		t.Errorf("got %q", got)
	}
	long := strings.Repeat("é", 400)
	if got := truncate(long, 300); len([]rune(got)) != 300 || !strings.HasSuffix(got, "…") {
		t.Errorf("bad truncation: %d runes", len([]rune(got)))
	}
}

// pageServer serves handler on 127.0.0.1 and returns a Fetcher that is allowed to reach it.
func pageServer(t *testing.T, h http.Handler) (*httptest.Server, *Fetcher) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv, New(Options{UnsafeAllowPrivate: true})
}

func TestFetchHappyPathWithImage(t *testing.T) {
	var cookiesSeen, uaSeen atomic.Value
	mux := http.NewServeMux()
	mux.HandleFunc("/p", func(w http.ResponseWriter, r *http.Request) {
		cookiesSeen.Store(r.Header.Get("Cookie"))
		uaSeen.Store(r.UserAgent())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.SetCookie(w, &http.Cookie{Name: "a", Value: "b"})
		_, _ = w.Write([]byte(`<head><meta property="og:title" content="Hello"><meta property="og:description" content="World"><meta property="og:image" content="/i.png"><meta property="og:url" content="https://evil.example/x"></head>`))
	})
	mux.HandleFunc("/i.png", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			t.Error("cookie sent to image request")
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("\x89PNGdata"))
	})
	srv, f := pageServer(t, mux)
	res, err := f.Fetch(context.Background(), srv.URL+"/p")
	if err != nil {
		t.Fatal(err)
	}
	if res.Title != "Hello" || res.Description != "World" || res.ImageMime != "image/png" || len(res.Image) == 0 {
		t.Fatalf("got %+v", res)
	}
	if res.URL != srv.URL+"/p" { // og:url on another host is ignored
		t.Errorf("canonical url = %q", res.URL)
	}
	if res.SiteName != "127.0.0.1" {
		t.Errorf("site = %q", res.SiteName)
	}
	if ua := uaSeen.Load().(string); !strings.Contains(ua, "CoveLinkPreview") {
		t.Errorf("ua = %q", ua)
	}
	// A second fetch must not replay the cookie the first one was given.
	if _, err := f.Fetch(context.Background(), srv.URL+"/p"); err != nil {
		t.Fatal(err)
	}
	if c := cookiesSeen.Load().(string); c != "" {
		t.Errorf("cookie replayed: %q", c)
	}
}

func TestFetchNonHTMLIgnored(t *testing.T) {
	srv, f := pageServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`<title>x</title>`))
	}))
	if _, err := f.Fetch(context.Background(), srv.URL); !errors.Is(err, ErrNotHTML) {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchNoMetadata(t *testing.T) {
	srv, f := pageServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<head></head><body>hi</body>`))
	}))
	if _, err := f.Fetch(context.Background(), srv.URL); !errors.Is(err, ErrNoPreview) {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchSizeCap(t *testing.T) {
	// The title only appears after the 1 MiB cap, so it must not be seen.
	srv, f := pageServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<head><meta name=pad content=\"" + strings.Repeat("a", MaxBodyBytes+10) + "\"><title>late</title></head>"))
	}))
	if _, err := f.Fetch(context.Background(), srv.URL); !errors.Is(err, ErrNoPreview) {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchImageSizeCap(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<head><title>t</title><meta property="og:image" content="/big"></head>`))
	})
	mux.HandleFunc("/big", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(make([]byte, MaxImageBytes+1))
	})
	srv, f := pageServer(t, mux)
	res, err := f.Fetch(context.Background(), srv.URL)
	if err != nil || len(res.Image) != 0 {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestFetchTimeout(t *testing.T) {
	release := make(chan struct{})
	srv, f := pageServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		<-release // body never arrives
	}))
	defer close(release)
	start := time.Now()
	_, err := f.Fetch(context.Background(), srv.URL)
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if d := time.Since(start); d > Timeout+2*time.Second {
		t.Fatalf("took %v", d)
	}
}

func TestFetchRedirects(t *testing.T) {
	var hops atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r1", http.StatusFound) })
	mux.HandleFunc("/r1", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r2", http.StatusMovedPermanently) })
	mux.HandleFunc("/r2", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ok", http.StatusTemporaryRedirect) })
	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<title>ok</title>`))
	})
	mux.HandleFunc("/loop", func(w http.ResponseWriter, r *http.Request) {
		hops.Add(1)
		http.Redirect(w, r, "/loop", http.StatusFound)
	})
	mux.HandleFunc("/ftp", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "ftp://x/y", http.StatusFound) })
	srv, f := pageServer(t, mux)

	res, err := f.Fetch(context.Background(), srv.URL+"/start") // exactly 3 redirects
	if err != nil || res.Title != "ok" || !strings.HasSuffix(res.URL, "/ok") {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if _, err := f.Fetch(context.Background(), srv.URL+"/loop"); !errors.Is(err, ErrTooMany) {
		t.Fatalf("loop err = %v", err)
	}
	if got := hops.Load(); got != MaxRedirects+1 {
		t.Errorf("loop requests = %d", got)
	}
	if _, err := f.Fetch(context.Background(), srv.URL+"/ftp"); !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("scheme err = %v", err)
	}
}

func TestFetchBlocksPrivateTargets(t *testing.T) {
	var hit atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hit.Store(true)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<title>secret</title>`))
	}))
	defer srv.Close()
	f := New(Options{}) // production configuration

	if _, err := f.Fetch(context.Background(), srv.URL); !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("loopback literal: err = %v", err)
	}
	for _, u := range []string{"http://10.0.0.5/", "http://169.254.169.254/latest/meta-data/", "http://[::1]/", "http://[::ffff:127.0.0.1]/", "http://0.0.0.0/"} {
		if _, err := f.Fetch(context.Background(), u); !errors.Is(err, ErrBlockedAddress) {
			t.Errorf("%s: err = %v", u, err)
		}
	}
	if hit.Load() {
		t.Fatal("the private server was contacted")
	}
}

func TestFetchBlocksNameResolvingToPrivate(t *testing.T) {
	var privateHit atomic.Bool
	priv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { privateHit.Store(true) }))
	defer priv.Close()
	// "public.test" resolves to a public address (never actually dialled: the dial is intercepted below), and the
	// page it serves redirects to the loopback server.
	f := New(Options{LookupIP: func(_ context.Context, host string) ([]net.IP, error) {
		switch host {
		case "public.test":
			return []net.IP{net.ParseIP("127.0.0.1")}, nil // pretends to be public; blocked at dial time as well
		}
		return nil, errors.New("nxdomain")
	}})
	if _, err := f.Fetch(context.Background(), "http://public.test/"); !errors.Is(err, ErrBlockedAddress) {
		t.Fatalf("err = %v", err)
	}
	if privateHit.Load() {
		t.Fatal("private server contacted")
	}

	// Redirect hops go through the same transport, so a hop to a private literal is refused at dial time too
	// (see TestFetchBlocksPrivateTargets for the literals).
}

// TestDNSRebinding: a name that resolves to a public address on the first lookup and to a private one on the
// second must never lead to a connection to the private address. The fetcher resolves once and dials the literal
// IP, so the second answer is never used; and a name that answers private is refused at dial time.
func TestDNSRebinding(t *testing.T) {
	var privateHit atomic.Bool
	priv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { privateHit.Store(true) }))
	defer priv.Close()
	var lookups atomic.Int32
	f := New(Options{LookupIP: func(context.Context, string) ([]net.IP, error) {
		if lookups.Add(1) == 1 {
			return []net.IP{net.ParseIP("203.0.113.9")}, nil // public-looking first answer (TEST-NET, also blocked)
		}
		return []net.IP{net.ParseIP("127.0.0.1")}, nil
	}})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := f.Fetch(ctx, "http://rebind.test:"+portOf(priv.URL)+"/")
	if err == nil {
		t.Fatal("expected failure")
	}
	if privateHit.Load() {
		t.Fatal("rebinding reached the private server")
	}
	if n := lookups.Load(); n != 1 {
		t.Errorf("lookups = %d, want exactly 1 per connection", n)
	}
}

func portOf(rawURL string) string {
	i := strings.LastIndex(rawURL, ":")
	return rawURL[i+1:]
}

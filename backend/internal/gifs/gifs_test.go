package gifs_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cove/backend/internal/gifs"
	"cove/backend/internal/gifs/gifstest"
)

const testKey = "SECRET-KEY-123"

// mockService starts the mock provider on 127.0.0.1 and a Service pointed at it with the dev loopback switch on.
func mockService(t *testing.T, m *gifstest.Mock) *gifs.Service {
	t.Helper()
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	return gifs.NewConfiguredService(gifs.Config{APIKey: testKey, DevBaseURL: srv.URL, AllowLoopback: true})
}

func TestListTrendingSearchAndKey(t *testing.T) {
	m := &gifstest.Mock{APIKey: testKey}
	svc := mockService(t, m)
	ctx := context.Background()

	page, err := svc.List(ctx, "", "", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 || page.Next != "3" {
		t.Fatalf("trending: %d items, next %q", len(page.Items), page.Next)
	}
	if got, _ := m.LastKey.Load().(string); got != testKey {
		t.Fatalf("provider saw key %q", got)
	}
	page, err = svc.List(ctx, "cat", "", 10)
	if err != nil || len(page.Items) != 2 || page.Next != "" {
		t.Fatalf("search: %v %d next=%q", err, len(page.Items), page.Next)
	}
}

func TestWrongKeyErrorDoesNotLeakKey(t *testing.T) {
	m := &gifstest.Mock{APIKey: "other"}
	svc := mockService(t, m)
	_, err := svc.List(context.Background(), "", "", 5)
	if err == nil {
		t.Fatal("want error for rejected key")
	}
	if strings.Contains(err.Error(), testKey) {
		t.Fatalf("error leaks the key: %v", err)
	}
}

func TestUnreachableProviderErrorDoesNotLeakKey(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens any more
	svc := gifs.NewConfiguredService(gifs.Config{APIKey: testKey, DevBaseURL: url, AllowLoopback: true})
	_, err := svc.List(context.Background(), "x", "", 5)
	if err == nil || strings.Contains(err.Error(), testKey) || strings.Contains(err.Error(), "api_key") {
		t.Fatalf("error must exist and not carry the URL or key: %v", err)
	}
}

func TestListAndMediaAreCached(t *testing.T) {
	m := &gifstest.Mock{APIKey: testKey}
	svc := mockService(t, m)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := svc.List(ctx, "dog", "", 5); err != nil {
			t.Fatal(err)
		}
	}
	if n := m.APIHits.Load(); n != 1 {
		t.Fatalf("provider API hit %d times for 3 identical searches, want 1", n)
	}
	for i := 0; i < 3; i++ {
		med, err := svc.Fetch(ctx, "dog1", gifs.KindFull)
		if err != nil || med.Mime != "image/gif" || len(med.Data) == 0 {
			t.Fatalf("fetch: %v %q", err, med.Mime)
		}
	}
	if n := m.MediaHits.Load(); n != 1 {
		t.Fatalf("media fetched %d times, want 1", n)
	}
	// An id that was never listed is looked up at the provider.
	if _, err := svc.Fetch(ctx, "wow1", gifs.KindPreview); err != nil {
		t.Fatalf("lookup path: %v", err)
	}
}

func TestOffAllowListItemsAreDropped(t *testing.T) {
	evil := map[string]any{"id": "evil1", "title": "evil", "images": map[string]any{
		"fixed_width": map[string]any{"url": "https://evil.example.com/a.gif", "width": "200", "height": "100", "size": "10"},
	}}
	internal := map[string]any{"id": "intern", "title": "lan", "images": map[string]any{
		"fixed_width": map[string]any{"url": "http://169.254.169.254/latest/meta-data", "width": "200", "height": "100", "size": "10"},
	}}
	m := &gifstest.Mock{APIKey: testKey, Extra: []map[string]any{evil, internal}}
	svc := mockService(t, m)
	page, err := svc.List(context.Background(), "", "", 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range page.Items {
		if it.ID == "evil1" || it.ID == "intern" {
			t.Fatalf("item %q points off the provider's hosts and must be dropped", it.ID)
		}
	}
}

func TestClientRefusesNonProviderHost(t *testing.T) {
	c := gifs.NewClient(gifs.ClientOptions{Hosts: gifs.HostPolicy{Suffixes: []string{"giphy.com"}}})
	for _, u := range []string{
		"https://evil.example.com/x.gif", "https://giphy.com.evil.example/x.gif", "https://notgiphy.com/x.gif",
		"http://127.0.0.1/x", "http://169.254.169.254/", "file:///etc/passwd", "https://user:pw@media.giphy.com/x.gif",
	} {
		if _, _, err := c.Get(context.Background(), u, "*/*", 1000); !errors.Is(err, gifs.ErrHostNotAllowed) {
			t.Errorf("%s: err = %v, want ErrHostNotAllowed", u, err)
		}
	}
	for _, u := range []string{"https://media0.giphy.com/a.gif", "https://i.giphy.com/a.gif", "https://api.giphy.com/v1/gifs/trending"} {
		if _, err := c.CheckURL(u); err != nil {
			t.Errorf("%s should be allowed: %v", u, err)
		}
	}
}

func TestClientRefusesPrivateIPsAtDialTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hi")) }))
	defer srv.Close()
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))

	// Allow-listed host, but the address is loopback and the dev switch is off.
	c := gifs.NewClient(gifs.ClientOptions{Hosts: gifs.HostPolicy{Exact: []string{host}}})
	if _, _, err := c.Get(context.Background(), srv.URL, "*/*", 100); !errors.Is(err, gifs.ErrBlocked) {
		t.Fatalf("loopback without the dev switch: err = %v, want ErrBlocked", err)
	}
	// A provider-looking name that DNS points at private addresses (rebinding) never gets a connection.
	for _, ip := range []string{"10.0.0.5", "192.168.1.1", "169.254.169.254", "::1", "fd00::1"} {
		ip := ip
		c := gifs.NewClient(gifs.ClientOptions{
			Hosts:    gifs.HostPolicy{Suffixes: []string{"giphy.com"}},
			LookupIP: func(context.Context, string) ([]net.IP, error) { return []net.IP{net.ParseIP(ip)}, nil },
		})
		if _, _, err := c.Get(context.Background(), "http://media.giphy.com:"+port+"/a.gif", "*/*", 100); !errors.Is(err, gifs.ErrBlocked) {
			t.Errorf("%s: err = %v, want ErrBlocked", ip, err)
		}
	}
	// The dev switch allows loopback and nothing else.
	c = gifs.NewClient(gifs.ClientOptions{Hosts: gifs.HostPolicy{Exact: []string{host}}, AllowLoopback: true})
	if body, _, err := c.Get(context.Background(), srv.URL, "*/*", 100); err != nil || string(body) != "hi" {
		t.Fatalf("loopback with the dev switch: %v %q", err, body)
	}
	c = gifs.NewClient(gifs.ClientOptions{
		Hosts: gifs.HostPolicy{Exact: []string{"x.test"}}, AllowLoopback: true,
		LookupIP: func(context.Context, string) ([]net.IP, error) { return []net.IP{net.ParseIP("10.1.2.3")}, nil },
	})
	if _, _, err := c.Get(context.Background(), "http://x.test:"+port+"/", "*/*", 100); !errors.Is(err, gifs.ErrBlocked) {
		t.Fatalf("private address with the loopback switch: err = %v, want ErrBlocked", err)
	}
}

func TestClientDoesNotFollowRedirects(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer target.Close()
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redir.Close()
	host, _, _ := net.SplitHostPort(strings.TrimPrefix(redir.URL, "http://"))
	c := gifs.NewClient(gifs.ClientOptions{Hosts: gifs.HostPolicy{Exact: []string{host}}, AllowLoopback: true})
	if _, _, err := c.Get(context.Background(), redir.URL, "*/*", 100); !errors.Is(err, gifs.ErrUpstream) {
		t.Fatalf("redirect: err = %v, want ErrUpstream", err)
	}
}

func TestSizeLimitAndImageCheck(t *testing.T) {
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/gif")
		_, _ = w.Write(make([]byte, gifs.MaxMediaBytes+10))
	}))
	defer big.Close()
	host, _, _ := net.SplitHostPort(strings.TrimPrefix(big.URL, "http://"))
	c := gifs.NewClient(gifs.ClientOptions{Hosts: gifs.HostPolicy{Exact: []string{host}}, AllowLoopback: true})
	if _, _, err := c.Get(context.Background(), big.URL, "*/*", gifs.MaxMediaBytes); !errors.Is(err, gifs.ErrTooLarge) {
		t.Fatalf("oversize body: err = %v, want ErrTooLarge", err)
	}

	// Media that is not really an image is refused even with an image Content-Type.
	html := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/gifs/") {
			_, _ = w.Write([]byte(`{"data":{"id":"x1","images":{"fixed_width":{"url":"http://` + r.Host + `/m.gif","width":"1","height":"1","size":"20"}}}}`))
			return
		}
		w.Header().Set("Content-Type", "image/gif")
		_, _ = w.Write([]byte("<html><script>alert(1)</script></html>"))
	}))
	defer html.Close()
	svc := gifs.NewConfiguredService(gifs.Config{APIKey: testKey, DevBaseURL: html.URL, AllowLoopback: true})
	if _, err := svc.Fetch(context.Background(), "x1", gifs.KindFull); !errors.Is(err, gifs.ErrBadMedia) {
		t.Fatalf("html served as gif: err = %v, want ErrBadMedia", err)
	}
}

func TestRejectsBadIDsAndKinds(t *testing.T) {
	svc := mockService(t, &gifstest.Mock{})
	for _, id := range []string{"../../etc/passwd", "a/b", "", "x?y=1", strings.Repeat("a", 65)} {
		if _, err := svc.Fetch(context.Background(), id, gifs.KindFull); !errors.Is(err, gifs.ErrNotFound) {
			t.Errorf("id %q: err = %v, want ErrNotFound", id, err)
		}
	}
	if _, err := svc.Fetch(context.Background(), "cat1", "original"); !errors.Is(err, gifs.ErrNotFound) {
		t.Errorf("unknown kind accepted: %v", err)
	}
}

func TestPerUserRateLimit(t *testing.T) {
	svc := gifs.NewService(nil, nil, 5)
	for i := 0; i < 5; i++ {
		if !svc.AllowAPI("alice") {
			t.Fatalf("call %d refused inside the burst", i)
		}
	}
	if svc.AllowAPI("alice") {
		t.Error("6th call in a minute must be refused")
	}
	if !svc.AllowAPI("bob") {
		t.Error("another account has its own allowance")
	}
}

func TestNormalizeQuery(t *testing.T) {
	if got := gifs.NormalizeQuery("  hello \n  world  "); got != "hello world" {
		t.Errorf("got %q", got)
	}
	if got := gifs.NormalizeQuery(strings.Repeat("é", 80)); len([]rune(got)) != gifs.MaxQueryRunes {
		t.Errorf("not capped: %d runes", len([]rune(got)))
	}
}

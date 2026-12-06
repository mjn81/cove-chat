package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/gifs"
	"cove/backend/internal/gifs/gifstest"
)

const gifTestKey = "KEY-must-never-leak-123"

func gifServer(t *testing.T, enabled bool, perMinute int) (*httptest.Server, *gifstest.Mock) {
	t.Helper()
	mock := &gifstest.Mock{APIKey: gifTestKey}
	provider := httptest.NewServer(mock)
	t.Cleanup(provider.Close)
	srv := testServerWith(t, func(h *api.Handler) {
		if enabled {
			h.Gifs = gifs.NewConfiguredService(gifs.Config{APIKey: gifTestKey, DevBaseURL: provider.URL, AllowLoopback: true, RatePerMinute: perMinute})
		}
	})
	return srv, mock
}

func gifGet(t *testing.T, base, token, path string) *http.Response {
	t.Helper()
	return mustDo(t, newJSONReq(t, http.MethodGet, base+path, token, nil))
}

func TestGifs_OffByDefault(t *testing.T) {
	t.Parallel()
	srv, mock := gifServer(t, false, 0)
	token := registerAndLogin(t, srv, "alice", "password123!")
	for _, p := range []string{"/api/gifs/trending", "/api/gifs/search?q=cat", "/api/gifs/cat1/media?kind=full"} {
		resp := gifGet(t, srv.URL, token, p)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404 while disabled", p, resp.StatusCode)
		}
	}
	var info map[string]any
	decodeJSON(t, gifGet(t, srv.URL, "", "/api/server-info"), &info)
	if _, ok := info["gifs"]; ok {
		t.Error("server-info must not advertise gifs while off")
	}
	if mock.APIHits.Load() != 0 {
		t.Error("provider contacted while disabled")
	}
}

func TestGifs_RequiresSession(t *testing.T) {
	t.Parallel()
	srv, _ := gifServer(t, true, 0)
	for _, p := range []string{"/api/gifs/trending", "/api/gifs/cat1/media"} {
		resp := gifGet(t, srv.URL, "", p)
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", p, resp.StatusCode)
		}
	}
}

func TestGifs_ListMediaAndKeyNeverExposed(t *testing.T) {
	t.Parallel()
	srv, mock := gifServer(t, true, 0)
	token := registerAndLogin(t, srv, "alice", "password123!")

	var info api.ServerInfoResponse
	decodeJSON(t, gifGet(t, srv.URL, "", "/api/server-info"), &info)
	if info.Gifs == nil || info.Gifs.Provider != "giphy" || info.Gifs.Attribution != "Powered by GIPHY" {
		t.Fatalf("server-info gifs = %+v", info.Gifs)
	}

	resp := gifGet(t, srv.URL, token, "/api/gifs/search?q=dog&limit=10")
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search status = %d: %s", resp.StatusCode, raw)
	}
	body := string(raw)
	for _, leak := range []string{gifTestKey, "127.0.0.1", "http://", "api_key"} {
		if strings.Contains(body, leak) {
			t.Fatalf("listing exposes %q: %s", leak, body)
		}
	}
	if !strings.Contains(body, `"dog1"`) || !strings.Contains(body, `"dog2"`) {
		t.Fatalf("unexpected results: %s", body)
	}

	media := gifGet(t, srv.URL, token, "/api/gifs/dog1/media?kind=full")
	data, _ := io.ReadAll(media.Body)
	media.Body.Close()
	if media.StatusCode != http.StatusOK || media.Header.Get("Content-Type") != "image/gif" || !strings.HasPrefix(string(data), "GIF8") {
		t.Fatalf("media: %d %q %d bytes", media.StatusCode, media.Header.Get("Content-Type"), len(data))
	}
	if media.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("media must be served with nosniff")
	}
	if got, _ := mock.LastKey.Load().(string); got != gifTestKey {
		t.Errorf("provider saw key %q", got)
	}

	for _, p := range []string{"/api/gifs/..%2f..%2fetc/media", "/api/gifs/nope/media", "/api/gifs/dog1/media?kind=bogus"} {
		resp := gifGet(t, srv.URL, token, p)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", p, resp.StatusCode)
		}
	}
}

func TestGifs_RateLimitedPerAccount(t *testing.T) {
	t.Parallel()
	srv, _ := gifServer(t, true, 3)
	alice := registerAndLogin(t, srv, "alice", "password123!")
	bob := registerAndLogin(t, srv, "bobby", "password123!")
	var last int
	for i := 0; i < 4; i++ {
		resp := gifGet(t, srv.URL, alice, "/api/gifs/trending")
		resp.Body.Close()
		last = resp.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("4th request status = %d, want 429", last)
	}
	resp := gifGet(t, srv.URL, bob, "/api/gifs/trending")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("another account must have its own budget, got %d", resp.StatusCode)
	}
}

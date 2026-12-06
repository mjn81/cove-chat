package tests

import (
	"context"
	"encoding/base64"
	"io"
	"time"

	"cove/backend/internal/models"

	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/linkpreview"
)

func previewServer(t *testing.T, fetcher *linkpreview.Fetcher, perMinute int) *httptest.Server {
	t.Helper()
	return testServerWith(t, func(h *api.Handler) {
		if fetcher != nil {
			h.LinkPreviews = api.NewLinkPreviewService(fetcher, perMinute)
		}
	})
}

func previewReq(t *testing.T, base, token, target string) *http.Response {
	t.Helper()
	return mustDo(t, newJSONReq(t, http.MethodPost, base+"/api/link-preview", token, jsonBody(t, api.LinkPreviewRequest{URL: target})))
}

func TestLinkPreview_OffByDefault(t *testing.T) {
	t.Parallel()
	srv := previewServer(t, nil, 0)
	token := registerAndLogin(t, srv, "alice", "password123!")
	resp := previewReq(t, srv.URL, token, "https://example.com/")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 while disabled", resp.StatusCode)
	}
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/server-info", "", nil)), &info)
	if info.LinkPreview {
		t.Error("server-info must report link_preview=false by default")
	}
}

func TestLinkPreview_RequiresSession(t *testing.T) {
	t.Parallel()
	srv := previewServer(t, linkpreview.New(linkpreview.Options{}), 0)
	resp := previewReq(t, srv.URL, "", "https://example.com/")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestLinkPreview_FetchCacheAndNonHTML(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if strings.HasPrefix(r.URL.Path, "/json") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<head><meta property="og:title" content="T"><meta property="og:description" content="D"></head>`))
	}))
	defer site.Close()
	srv := previewServer(t, linkpreview.New(linkpreview.Options{UnsafeAllowPrivate: true}), 0)
	token := registerAndLogin(t, srv, "alice", "password123!")

	var out api.LinkPreviewResponse
	resp := previewReq(t, srv.URL, token, site.URL+"/page")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	decodeJSON(t, resp, &out)
	if out.Title != "T" || out.Description != "D" {
		t.Fatalf("got %+v", out)
	}
	previewReq(t, srv.URL, token, site.URL+"/page").Body.Close()
	if hits.Load() != 1 {
		t.Errorf("origin hit %d times, want 1 (cached)", hits.Load())
	}

	resp = previewReq(t, srv.URL, token, site.URL+"/json")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("non-html status = %d, want 422", resp.StatusCode)
	}
}

func TestLinkPreview_RefusesPrivateTargetsAndBadURLs(t *testing.T) {
	t.Parallel()
	var hit atomic.Bool
	site := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	defer site.Close()
	srv := previewServer(t, linkpreview.New(linkpreview.Options{}), 1000)
	token := registerAndLogin(t, srv, "alice", "password123!")

	for _, target := range []string{site.URL, "http://127.0.0.1:1/", "http://169.254.169.254/latest/meta-data/", "http://[::1]/", "http://10.1.2.3/", "ftp://example.com/", "javascript:alert(1)", "", "https://u:p@example.com/"} {
		resp := previewReq(t, srv.URL, token, target)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400", target, resp.StatusCode)
		}
	}
	if hit.Load() {
		t.Fatal("a private target was contacted")
	}
}

func TestLinkPreview_RateLimitedPerAccount(t *testing.T) {
	t.Parallel()
	srv := previewServer(t, linkpreview.New(linkpreview.Options{}), 3)
	alice := registerAndLogin(t, srv, "alice", "password123!")
	bob := registerAndLogin(t, srv, "bobby", "password123!")
	var last int
	for i := 0; i < 4; i++ {
		resp := previewReq(t, srv.URL, alice, "http://127.0.0.1:1/")
		resp.Body.Close()
		last = resp.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("4th request status = %d, want 429", last)
	}
	resp := previewReq(t, srv.URL, bob, "http://127.0.0.1:1/")
	resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		t.Fatal("another account must have its own budget")
	}
}

func TestWS_Message_CarriesOpaquePreview(t *testing.T) {
	t.Parallel()
	srv, _, cleanup := setupWhisperTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	tokA := registerAndLogin(t, srv, "lp_alice", "Password123!")
	tokB := registerAndLogin(t, srv, "lp_bob", "Password123!")
	bob := getUser(t, srv, tokB)
	chID := createGroupChannel(t, srv, tokA, "room", bob.ID)
	ca, cb := wsDial(t, ctx, srv, tokA), wsDial(t, ctx, srv, tokB)
	wsSync(t, ctx, ca)
	wsSync(t, ctx, cb)

	blob := []byte("opaque-encrypted-preview-bytes")
	sendMentionMessage(t, ctx, ca, chID, map[string]any{"preview": blob})
	p := wsWait(t, ctx, cb, "message")
	if p["preview"] != base64.StdEncoding.EncodeToString(blob) {
		t.Fatalf("preview not relayed untouched: %v", p["preview"])
	}
	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels/"+chID+"/messages", tokB, nil))
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(raw), base64.StdEncoding.EncodeToString(blob)) {
		t.Fatalf("history lacks the preview: %s", raw)
	}

	// An oversize preview rejects the message; the next normal one still arrives and has no preview.
	sendMentionMessage(t, ctx, ca, chID, map[string]any{"preview": make([]byte, models.MaxPreviewBytes+1)})
	sendMentionMessage(t, ctx, ca, chID, nil)
	p = wsWait(t, ctx, cb, "message")
	if _, has := p["preview"]; has {
		t.Fatalf("oversize preview was stored or the wrong message arrived: %v", p)
	}
}

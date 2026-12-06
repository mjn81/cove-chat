package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"cove/desktop/internal/linkpreview"
)

func TestFetchPreviewBinding(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<head><title>Fallback</title><meta property="og:title" content="Hi"><meta property="og:description" content="There"></head>`))
	}))
	defer site.Close()

	res, err := fetchPreview(linkpreview.New(linkpreview.Options{UnsafeAllowPrivate: true}), site.URL)
	if err != nil || res.Title != "Hi" || res.Description != "There" || res.URL != site.URL {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if res.Image != "" {
		t.Errorf("no image expected, got %q", res.Image)
	}
}

func TestFetchLinkPreviewRefusesLocalTargets(t *testing.T) {
	var hit atomic.Bool
	site := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit.Store(true) }))
	defer site.Close()
	app := &App{}
	for _, u := range []string{site.URL, "http://169.254.169.254/", "http://[::1]/", "file:///etc/passwd", "ftp://example.com/"} {
		if _, err := app.FetchLinkPreview(u); err == nil {
			t.Errorf("%s: expected an error", u)
		}
	}
	if hit.Load() {
		t.Fatal("the loopback server was contacted")
	}
}

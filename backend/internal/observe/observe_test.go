package observe

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, s *Server, path, auth string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	s.Register(mux)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHealthzAlwaysOK(t *testing.T) {
	s := New(Options{})
	s.SetShuttingDown()
	if rec := get(t, s, "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz = %d", rec.Code)
	}
}

func TestReadyzFlipsDuringShutdown(t *testing.T) {
	s := New(Options{DBCheck: func() error { return nil }, StorageCheck: func() error { return nil }})
	if rec := get(t, s, "/readyz", ""); rec.Code != 200 {
		t.Fatalf("readyz = %d", rec.Code)
	}
	s.SetShuttingDown()
	if rec := get(t, s, "/readyz", ""); rec.Code != 503 {
		t.Fatalf("readyz during shutdown = %d", rec.Code)
	}
}

func TestReadyzFailsWhenAChecksFails(t *testing.T) {
	boom := errors.New("secret detail")
	for name, o := range map[string]Options{
		"database": {DBCheck: func() error { return boom }},
		"storage":  {StorageCheck: func() error { return boom }},
	} {
		rec := get(t, New(o), "/readyz", "")
		if rec.Code != 503 || !strings.Contains(rec.Body.String(), name) {
			t.Errorf("%s: %d %q", name, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: error detail leaked", name)
		}
	}
}

func TestMetricsDisabledIs404(t *testing.T) {
	if rec := get(t, New(Options{}), "/metrics", ""); rec.Code != 404 {
		t.Fatalf("metrics = %d", rec.Code)
	}
}

func TestMetricsTokenCheck(t *testing.T) {
	s := New(Options{MetricsEnabled: true, MetricsToken: "s3cret"})
	for _, auth := range []string{"", "Bearer wrong", "s3cret", "Basic s3cret"} {
		if rec := get(t, s, "/metrics", auth); rec.Code != 401 {
			t.Errorf("auth %q = %d, want 401", auth, rec.Code)
		}
	}
	if rec := get(t, s, "/metrics", "Bearer s3cret"); rec.Code != 200 {
		t.Fatalf("with token = %d", rec.Code)
	}
}

func TestMetricsContents(t *testing.T) {
	s := New(Options{
		MetricsEnabled: true,
		Connections:    func() int { return 3 },
		MessagesSent:   func() uint64 { return 42 },
	})
	rec := get(t, s, "/metrics", "")
	if rec.Code != 200 {
		t.Fatalf("metrics = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"cove_ws_connections 3", "cove_messages_sent_total 42", "go_goroutines"} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output lacks %q", want)
		}
	}
}

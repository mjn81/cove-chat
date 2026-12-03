package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseBytesAndSum(t *testing.T) {
	for in, want := range map[string]int64{"0B": 0, "512KiB": 512 << 10, "12.5MiB": 13107200, "1GiB": 1 << 30, "3MB": 3000000} {
		if got, err := ParseBytes(in); err != nil || got != want {
			t.Errorf("ParseBytes(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "MiB", "12", "1.2XB"} {
		if _, err := ParseBytes(bad); err == nil {
			t.Errorf("ParseBytes(%q) should fail", bad)
		}
	}
	got, err := SumMemUsage("10MiB / 7.6GiB\n20MiB / 7.6GiB\n\n")
	if err != nil || got != 30<<20 {
		t.Errorf("SumMemUsage = %d, %v", got, err)
	}
	if _, err := SumMemUsage("  \n"); err == nil {
		t.Error("empty stats should fail")
	}
}

func TestWaitHealthy(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case 2:
			_, _ = w.Write([]byte(`{"installed":false}`))
		default:
			_, _ = w.Write([]byte(`{"installed":true}`))
		}
	}))
	defer srv.Close()
	if err := WaitHealthy(context.Background(), srv.URL, `"installed":true`, 5*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Errorf("polled %d times, want 3", calls.Load())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := WaitHealthy(ctx, srv.URL, "never-present", 5*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "last answer") {
		t.Errorf("expected a timeout naming the last answer, got %v", err)
	}
}

func TestWriteResults(t *testing.T) {
	results := []Result{
		{Product: "a", OK: true, ImageBytes: 100 << 20, ColdStart: 2500 * time.Millisecond, IdleMemBytes: 30 << 20},
		{Product: "b", Error: "pull: denied | x"},
	}
	var b bytes.Buffer
	WriteMarkdown(&b, time.Minute, results)
	if !strings.Contains(b.String(), "| a | ok | 100.0 | 2.5 | 30.0 |") || !strings.Contains(b.String(), "| b | failed: pull: denied / x |") {
		t.Errorf("markdown:\n%s", b.String())
	}
	dir := t.TempDir()
	if err := WriteResults(dir, "2026-01-02", time.Minute, results); err != nil {
		t.Fatal(err)
	}
	csv, _ := os.ReadFile(filepath.Join(dir, "2026-01-02.csv"))
	if strings.Count(string(csv), "\n") != 3 || !strings.Contains(string(csv), "a,ok,104857600,2.5,31457280,") {
		t.Errorf("csv:\n%s", csv)
	}
}

func TestProductsAreComplete(t *testing.T) {
	names := map[string]bool{}
	for _, p := range Products {
		names[p.Name] = true
		if _, err := os.Stat(filepath.Join("..", p.Compose)); err != nil {
			t.Errorf("%s: %v", p.Name, err)
		}
		if !strings.HasPrefix(p.Health, "http://127.0.0.1:") {
			t.Errorf("%s health URL must be loopback: %s", p.Name, p.Health)
		}
	}
	for _, want := range []string{"cove", "mattermost", "rocketchat", "synapse", "nextcloud-talk"} {
		if !names[want] {
			t.Errorf("missing product %s", want)
		}
	}
}

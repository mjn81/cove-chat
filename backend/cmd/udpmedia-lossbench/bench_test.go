package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestQuick is the -quick mode as a test, so CI keeps the harness working. It checks plumbing, not performance.
func TestQuick(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	sc := quickScenario()
	results, err := sweep(ctx, sc, []float64{0, 0.1})
	if err != nil {
		t.Fatal(err)
	}
	clean, lossy := results[0], results[1]
	if clean.FramesDelivered != clean.FramesSent || clean.ProxyDropped != 0 || clean.LostPackets != 0 {
		t.Errorf("clean run should deliver everything: %+v", clean)
	}
	// On loopback a frame can arrive within one clock tick (Windows timers are coarse), so a median of 0 ms is valid.
	if clean.MedianMs < 0 || clean.P95Ms < clean.MedianMs {
		t.Errorf("latency not measured: %+v", clean)
	}
	if lossy.ProxyDropped == 0 || lossy.NackItems == 0 {
		t.Errorf("10%% loss should drop packets and trigger NACKs: %+v", lossy)
	}
	if lossy.FramesDelivered == 0 {
		t.Errorf("nothing delivered at 10%% loss: %+v", lossy)
	}

	dir := t.TempDir()
	if err := writeFiles(dir, sc, results); err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(dir, "results.md"))
	csv, _ := os.ReadFile(filepath.Join(dir, "results.csv"))
	if !strings.Contains(string(md), "| loss_pct |") || strings.Count(string(csv), "\n") != 3 {
		t.Errorf("unexpected output:\n%s\n%s", md, csv)
	}
}

func TestPercentileAndLosses(t *testing.T) {
	v := []float64{5, 1, 3, 2, 4}
	if percentile(v, 50) != 3 || percentile(v, 95) != 5 || percentile(nil, 50) != 0 {
		t.Errorf("percentile wrong")
	}
	got, err := parseLosses("0, 2,10")
	if err != nil || len(got) != 3 || got[2] != 0.1 {
		t.Errorf("parseLosses = %v %v", got, err)
	}
	if _, err := parseLosses("x"); err == nil {
		t.Error("expected error")
	}
	var b bytes.Buffer
	if err := WriteCSV(&b, []Result{{LossPct: 2}}); err != nil || !strings.HasPrefix(b.String(), "loss_pct,") {
		t.Errorf("csv: %v %q", err, b.String())
	}
}

func TestProxyDropsAboutTheConfiguredShare(t *testing.T) {
	p := &lossProxy{imp: Impairment{Loss: 0.5}, rng: newRand(7)}
	drops := 0
	for i := 0; i < 2000; i++ {
		if d, _ := p.plan(); d {
			drops++
		}
	}
	if drops < 900 || drops > 1100 {
		t.Errorf("dropped %d of 2000 at 50%%", drops)
	}
}

// Command udpmedia-lossbench measures how the encrypted UDP media path (docs/udp-media.md) copes with packet loss.
//
// It runs the media router in-process, puts a UDP proxy with configurable loss, delay, jitter and reordering on one
// subscriber's downlink, publishes synthetic video frames and reports, per loss rate, how many frames arrived, how
// many packets were recovered through NACK and the median and 95th percentile frame latency. Everything listens on
// 127.0.0.1. Results go to stdout and, with -out, to results.md and results.csv in that directory; nothing is written
// unless asked. For real devices see README.md and netem.sh.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// forceKey is set when the subscriber asked for a keyframe; the sender loop honours it on its next frame.
var forceKey atomic.Bool

func parseLosses(s string) ([]float64, error) {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || v < 0 || v > 100 {
			return nil, fmt.Errorf("bad loss %q", p)
		}
		out = append(out, v/100)
	}
	return out, nil
}

// sweep runs the scenario once per loss rate.
func sweep(ctx context.Context, base Scenario, losses []float64) ([]Result, error) {
	var results []Result
	for i, l := range losses {
		sc := base
		sc.Imp.Loss = l
		sc.Seed = base.Seed + int64(i)
		forceKey.Store(false)
		r, err := Run(ctx, sc)
		if err != nil {
			return results, fmt.Errorf("loss %.0f%%: %w", l*100, err)
		}
		results = append(results, r)
	}
	return results, nil
}

func main() {
	var (
		losses     = flag.String("loss", "0,2,5,10", "comma separated loss percentages")
		frames     = flag.Int("frames", 300, "frames per run")
		fps        = flag.Int("fps", 30, "frames per second")
		frameBytes = flag.Int("frame-bytes", 3000, "encoded frame size in bytes")
		keyEvery   = flag.Int("key-every", 30, "keyframe interval in frames")
		delay      = flag.Duration("delay", 0, "one-way downlink delay")
		jitter     = flag.Duration("jitter", 0, "downlink jitter (+/-)")
		reorder    = flag.Float64("reorder", 0, "probability 0..1 that a datagram is reordered")
		seed       = flag.Int64("seed", 1, "random seed of the loss pattern")
		out        = flag.String("out", "", "directory for results.md and results.csv (stdout only when empty)")
		quick      = flag.Bool("quick", false, "short run (2 loss rates, 40 frames) for a smoke check")
	)
	flag.Parse()
	ls, err := parseLosses(*losses)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	sc := Scenario{Imp: Impairment{Delay: *delay, Jitter: *jitter, Reorder: *reorder}, Frames: *frames, FPS: *fps, FrameBytes: *frameBytes, KeyEvery: *keyEvery, Settle: time.Second, Seed: *seed}
	if *quick {
		sc, ls = quickScenario(), []float64{0, 0.1}
	}
	results, err := sweep(context.Background(), sc, ls)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := WriteMarkdown(os.Stdout, sc, results); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *out != "" {
		if err := writeFiles(*out, sc, results); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

// quickScenario is the short run used by -quick and the Go test.
func quickScenario() Scenario {
	return Scenario{Frames: 40, FPS: 60, FrameBytes: 3000, KeyEvery: 10, Settle: 500 * time.Millisecond, Seed: 1}
}

func writeFiles(dir string, sc Scenario, results []Result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	md, err := os.Create(filepath.Join(dir, "results.md"))
	if err != nil {
		return err
	}
	defer md.Close()
	if err := WriteMarkdown(md, sc, results); err != nil {
		return err
	}
	cf, err := os.Create(filepath.Join(dir, "results.csv"))
	if err != nil {
		return err
	}
	defer cf.Close()
	return WriteCSV(cf, results)
}

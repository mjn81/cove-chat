// Command runner brings each product's docker compose stack up on its own and measures what a small team would
// notice: total image size, cold start (time from `docker compose up` until the health URL answers) and idle memory
// (`docker stats` after an idle period). It writes results/<date>.md and results/<date>.csv and prints them.
//
// Nothing is estimated: a product whose image cannot be pulled or whose stack never becomes healthy is reported as
// failed with the reason, never with a made-up number. See bench/README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Product is one stack to measure.
type Product struct {
	Name    string
	Compose string // path relative to bench/
	Health  string // URL polled until it answers 200
	Expect  string // optional substring the health body must contain
}

// Products lists every stack, in the order they are measured.
var Products = []Product{
	{"cove", "compose/cove.yml", "http://127.0.0.1:" + envOr("COVE_BENCH_PORT", "4000") + "/healthz", ""},
	{"cove-postgres", "compose/cove-postgres.yml", "http://127.0.0.1:" + envOr("COVE_BENCH_PORT", "4000") + "/healthz", ""},
	{"mattermost", "compose/mattermost.yml", "http://127.0.0.1:8065/api/v4/system/ping", ""},
	{"rocketchat", "compose/rocketchat.yml", "http://127.0.0.1:3000/api/info", ""},
	{"synapse", "compose/synapse.yml", "http://127.0.0.1:8008/health", ""},
	{"nextcloud-talk", "compose/nextcloud.yml", "http://127.0.0.1:" + envOr("NEXTCLOUD_BENCH_PORT", "8080") + "/status.php", `"installed":true`},
}

// envOr returns the environment variable, or def when it is unset. The compose file of that product reads the same variable.
func envOr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// docker runs the docker CLI and returns its combined output.
func docker(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func compose(ctx context.Context, p Product, args ...string) (string, error) {
	return docker(ctx, append([]string{"compose", "-f", p.Compose}, args...)...)
}

// measure runs one product end to end and always tears the stack down again.
func measure(ctx context.Context, p Product, idle, startTimeout time.Duration, noPull bool) Result {
	r := Result{Product: p.Name}
	defer func() {
		dctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		_, _ = compose(dctx, p, "down", "-v", "--remove-orphans")
	}()

	// Fetch or build images first, so cold start does not include the download.
	if !noPull {
		if out, err := compose(ctx, p, "pull", "--ignore-buildable"); err != nil {
			return r.fail("pull: " + lastLine(out, err))
		}
	}
	if out, err := compose(ctx, p, "build"); err != nil {
		return r.fail("build: " + lastLine(out, err))
	}
	imgs, err := compose(ctx, p, "config", "--images")
	if err != nil {
		return r.fail("config: " + lastLine(imgs, err))
	}
	if r.ImageBytes, err = imageBytes(ctx, strings.Fields(imgs)); err != nil {
		return r.fail("image size: " + err.Error())
	}

	start := time.Now()
	if out, err := compose(ctx, p, "up", "-d"); err != nil {
		return r.fail("up: " + lastLine(out, err))
	}
	hctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	if err := WaitHealthy(hctx, p.Health, p.Expect, 500*time.Millisecond); err != nil {
		return r.fail("never became healthy: " + err.Error())
	}
	r.ColdStart = time.Since(start)

	select {
	case <-time.After(idle):
	case <-ctx.Done():
		return r.fail("cancelled")
	}
	ids, err := compose(ctx, p, "ps", "-q")
	if err != nil {
		return r.fail("ps: " + lastLine(ids, err))
	}
	out, err := docker(ctx, append([]string{"stats", "--no-stream", "--format", "{{.MemUsage}}"}, strings.Fields(ids)...)...)
	if err != nil {
		return r.fail("stats: " + lastLine(out, err))
	}
	if r.IdleMemBytes, err = SumMemUsage(out); err != nil {
		return r.fail("stats: " + err.Error())
	}
	r.OK = true
	return r
}

func imageBytes(ctx context.Context, images []string) (int64, error) {
	var total int64
	for _, img := range images {
		out, err := docker(ctx, "image", "inspect", "--format", "{{.Size}}", img)
		if err != nil {
			return 0, fmt.Errorf("%s: %s", img, out)
		}
		var n int64
		if _, err := fmt.Sscan(out, &n); err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

func lastLine(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
		return l
	}
	return err.Error()
}

func main() {
	var (
		only    = flag.String("only", "", "comma separated product names (default: all)")
		idle    = flag.Duration("idle", 60*time.Second, "idle time before memory is sampled")
		timeout = flag.Duration("start-timeout", 10*time.Minute, "give up waiting for a stack to become healthy")
		out     = flag.String("out", "results", "output directory")
		noPull  = flag.Bool("no-pull", false, "do not pull images (use what is already local)")
		date    = flag.String("date", time.Now().Format("2006-01-02"), "date used in the file names")
	)
	flag.Parse()
	if err := os.Chdir(benchDir()); err != nil {
		fatal(err)
	}
	if _, err := docker(context.Background(), "version", "--format", "{{.Server.Version}}"); err != nil {
		fatal(fmt.Errorf("docker is not reachable (is the daemon running?)"))
	}
	selected := map[string]bool{}
	for _, n := range strings.Split(*only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			selected[n] = true
		}
	}
	var results []Result
	for _, p := range Products {
		if len(selected) > 0 && !selected[p.Name] {
			continue
		}
		fmt.Fprintf(os.Stderr, "measuring %s...\n", p.Name)
		results = append(results, measure(context.Background(), p, *idle, *timeout, *noPull))
	}
	if err := WriteResults(*out, *date, *idle, results); err != nil {
		fatal(err)
	}
	WriteMarkdown(os.Stdout, *idle, results)
}

// benchDir is the bench/ directory: the working directory when it holds compose/, else the executable's parent.
func benchDir() string {
	if _, err := os.Stat("compose"); err == nil {
		return "."
	}
	if _, err := os.Stat(filepath.Join("bench", "compose")); err == nil {
		return "bench"
	}
	return "."
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

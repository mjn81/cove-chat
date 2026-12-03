package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Result is what one product measured. When OK is false only Product and Error are meaningful, plus whatever was
// measured before the failure.
type Result struct {
	Product      string
	OK           bool
	Error        string
	ImageBytes   int64
	ColdStart    time.Duration
	IdleMemBytes int64
}

func (r Result) fail(msg string) Result {
	r.OK, r.Error = false, msg
	return r
}

// WaitHealthy polls url until it answers 200 (and its body contains expect, when set) or ctx ends.
func WaitHealthy(ctx context.Context, url, expect string, every time.Duration) error {
	client := &http.Client{Timeout: 3 * time.Second}
	var last string
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK && (expect == "" || strings.Contains(string(body), expect)) {
				return nil
			}
			last = resp.Status
		} else {
			last = err.Error()
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s (last answer: %s)", ctx.Err(), last)
		case <-time.After(every):
		}
	}
}

var memUnits = map[string]float64{
	"B": 1, "kB": 1e3, "KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12,
	"KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40,
}

// ParseBytes parses a docker size such as "12.5MiB" or "1.2GiB".
func ParseBytes(s string) (int64, error) {
	s = strings.TrimSpace(s)
	i := strings.IndexFunc(s, func(r rune) bool { return (r < '0' || r > '9') && r != '.' })
	if i <= 0 {
		return 0, fmt.Errorf("bad size %q", s)
	}
	n, err := strconv.ParseFloat(s[:i], 64)
	mult, ok := memUnits[s[i:]]
	if err != nil || !ok {
		return 0, fmt.Errorf("bad size %q", s)
	}
	return int64(n * mult), nil
}

// SumMemUsage adds up `docker stats --format {{.MemUsage}}` lines such as "45.2MiB / 7.6GiB", one per container.
func SumMemUsage(out string) (int64, error) {
	var total int64
	lines := 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		used, _, _ := strings.Cut(line, "/")
		n, err := ParseBytes(used)
		if err != nil {
			return 0, err
		}
		total += n
		lines++
	}
	if lines == 0 {
		return 0, fmt.Errorf("no containers reported")
	}
	return total, nil
}

func mib(b int64) string { return strconv.FormatFloat(float64(b)/(1<<20), 'f', 1, 64) }

// WriteMarkdown prints the results as a table.
func WriteMarkdown(w io.Writer, idle time.Duration, results []Result) {
	fmt.Fprintf(w, "# Benchmark results\n\nEach stack was started alone. Cold start is the time from `docker compose up -d` until the health URL answered, with images already local. Idle memory is the sum of `docker stats` memory usage of the stack's containers after %s idle (cgroup usage, which includes page cache). Image size is the sum of the stack's images.\n\n", idle)
	fmt.Fprintln(w, "| product | status | image size (MiB) | cold start (s) | idle memory (MiB) |")
	fmt.Fprintln(w, "| --- | --- | ---: | ---: | ---: |")
	for _, r := range results {
		if r.OK {
			fmt.Fprintf(w, "| %s | ok | %s | %.1f | %s |\n", r.Product, mib(r.ImageBytes), r.ColdStart.Seconds(), mib(r.IdleMemBytes))
			continue
		}
		fmt.Fprintf(w, "| %s | failed: %s | | | |\n", r.Product, strings.ReplaceAll(r.Error, "|", "/"))
	}
}

// WriteResults writes <dir>/<date>.md and <dir>/<date>.csv.
func WriteResults(dir, date string, idle time.Duration, results []Result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	md, err := os.Create(filepath.Join(dir, date+".md"))
	if err != nil {
		return err
	}
	defer md.Close()
	WriteMarkdown(md, idle, results)
	cf, err := os.Create(filepath.Join(dir, date+".csv"))
	if err != nil {
		return err
	}
	defer cf.Close()
	cw := csv.NewWriter(cf)
	_ = cw.Write([]string{"product", "status", "image_bytes", "cold_start_seconds", "idle_mem_bytes", "error"})
	for _, r := range results {
		status := "failed"
		if r.OK {
			status = "ok"
		}
		_ = cw.Write([]string{r.Product, status, strconv.FormatInt(r.ImageBytes, 10), strconv.FormatFloat(r.ColdStart.Seconds(), 'f', 1, 64), strconv.FormatInt(r.IdleMemBytes, 10), r.Error})
	}
	cw.Flush()
	return cw.Error()
}

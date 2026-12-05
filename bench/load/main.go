// Command load drives a running chat stack the way a busy room does: every user is connected through the product's own
// live channel, messages are offered at a fixed rate spread over all users, and the tool times how long each message
// takes to reach each connected user. It does the same thing to every product; only the protocol differs.
//
// It never estimates: a step reports what was sent, what arrived and how long it took.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"runtime/metrics"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Chat is the part of a product the load test needs.
type Chat interface {
	// Setup creates n users and one room they are all members of.
	Setup(ctx context.Context, n int) error
	// Listen connects user i to the live channel and reports every received frame until ctx ends. It returns once
	// the connection is ready to receive.
	Listen(ctx context.Context, i int, got func(frame []byte)) error
	// Send posts text to the room as user i. For request/response products it returns when the server has accepted
	// the message.
	Send(ctx context.Context, i int, text string) error
}

// marker is how a message is recognised in whatever frame a product delivers it in.
var marker = regexp.MustCompile(`bm-(\d{9})-`)

// drain is how long a step waits after the last send for deliveries still on their way (-drain).
var drain = 10 * time.Second

// Step is the outcome of offering one message rate.
type Step struct {
	OfferedRate  float64 `json:"offered_per_s"`
	AchievedRate float64 `json:"accepted_per_s"`
	Sent         int64   `json:"sent"`
	SendErrors   int64   `json:"send_errors"`
	Delivered    float64 `json:"delivered_fraction"`
	P50ms        float64 `json:"delivery_p50_ms"`
	P95ms        float64 `json:"delivery_p95_ms"`
	P99ms        float64 `json:"delivery_p99_ms"`
	GenCPU       float64 `json:"generator_cpu_percent"` // this tool itself, to see when it is the limit
	CPUPercent   float64 `json:"cpu_percent_mean"` // 100 = one logical CPU
	MemPeakBytes int64   `json:"mem_peak_bytes"`
	Sustained    bool    `json:"sustained"`
	FirstError   string  `json:"first_error,omitempty"`
}

// Report is one product's run.
type Report struct {
	Product      string  `json:"product"`
	Users        int     `json:"users"`
	Connected    int     `json:"connected"`
	SetupSeconds float64 `json:"setup_seconds"`
	IdleMemBytes int64   `json:"mem_connected_idle_bytes"`
	MessageBytes int     `json:"message_bytes"`
	StepSeconds  float64 `json:"step_seconds"`
	Steps        []Step  `json:"steps"`
	Error        string  `json:"error,omitempty"`
}

// tracker holds the send time of every message and the set of (user, message) deliveries.
type tracker struct {
	mu        sync.Mutex
	sentAt    map[int]time.Time
	failed    map[int]bool
	seen      map[int64]bool
	got       []delivery
	firstSeq  int
	errText   string
}

type delivery struct {
	seq int
	ms  float64
}

// latencies returns the sorted delivery times of messages whose send did not fail: a send that timed out may still
// arrive, and must not count towards the messages that were accepted.
func (t *tracker) latencies() []float64 {
	var out []float64
	for _, d := range t.got {
		if !t.failed[d.seq] {
			out = append(out, d.ms)
		}
	}
	sort.Float64s(out)
	return out
}

func (t *tracker) fail(seq int, reason string) {
	t.mu.Lock()
	t.failed[seq] = true
	if t.errText == "" {
		t.errText = reason
	}
	t.mu.Unlock()
}

// busySeconds is the processor time this tool has used, as the Go runtime estimates it.
func busySeconds() float64 {
	runtime.GC() // the estimates are refreshed at each collection
	s := []metrics.Sample{{Name: "/cpu/classes/total:cpu-seconds"}, {Name: "/cpu/classes/idle:cpu-seconds"}}
	metrics.Read(s)
	return s[0].Value.Float64() - s[1].Value.Float64()
}

func (t *tracker) deliver(user int, frame []byte) {
	now := time.Now()
	for _, m := range marker.FindAllSubmatch(frame, -1) {
		seq, err := strconv.Atoi(string(m[1]))
		if err != nil {
			continue
		}
		key := int64(seq)<<20 | int64(user)
		t.mu.Lock()
		if at, ok := t.sentAt[seq]; ok && seq >= t.firstSeq && !t.seen[key] {
			t.seen[key] = true
			t.got = append(t.got, delivery{seq, float64(now.Sub(at).Microseconds()) / 1000})
		}
		t.mu.Unlock()
	}
}

func (t *tracker) noteError(s string) {
	t.mu.Lock()
	if t.errText == "" {
		t.errText = s
	}
	t.mu.Unlock()
}

// percentile of sorted values (nearest rank).
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(p*float64(len(sorted))+0.5) - 1
	return sorted[min(max(i, 0), len(sorted)-1)]
}

// sustained is the bar a step must clear: the offered rate was accepted, almost nothing failed or went missing, and
// 95 % of deliveries arrived within two seconds.
func sustained(s Step) bool {
	return s.Sent > 0 && s.AchievedRate >= 0.95*s.OfferedRate && float64(s.SendErrors) <= 0.01*float64(s.Sent) &&
		s.Delivered >= 0.99 && s.P95ms <= 2000
}

func runStep(ctx context.Context, c Chat, t *tracker, seq *int, users, connected int, rate float64, dur time.Duration, size int, project string) Step {
	t.mu.Lock()
	t.seen, t.got, t.firstSeq, t.errText = map[int64]bool{}, nil, *seq, ""
	t.sentAt, t.failed = map[int]time.Time{}, map[int]bool{}
	t.mu.Unlock()

	statsCtx, stopStats := context.WithCancel(ctx)
	var cpu []float64
	var peak int64
	statsDone := make(chan struct{})
	go func() {
		defer close(statsDone)
		for statsCtx.Err() == nil {
			pct, mem, err := stats(statsCtx, project)
			if err == nil && statsCtx.Err() == nil {
				cpu, peak = append(cpu, pct), max(peak, mem)
			}
		}
	}()

	var sent, errs, inflight atomic.Int64
	var wg sync.WaitGroup
	busy := busySeconds()
	start := time.Now()
	total := max(int(rate*dur.Seconds()), 1)
	for n := 0; n < total; {
		due := min(int(time.Since(start).Seconds()*rate)+1, total)
		for ; n < due; n++ {
			sent.Add(1)
			if inflight.Load() >= 2000 { // the server is hopelessly behind; do not pile up without limit
				errs.Add(1)
				t.noteError("more than 2000 sends in flight")
				continue
			}
			id := *seq
			*seq++
			text := fmt.Sprintf("bm-%09d-", id)
			text += strings.Repeat("x", max(size-len(text), 0))
			t.mu.Lock()
			t.sentAt[id] = time.Now()
			t.mu.Unlock()
			inflight.Add(1)
			wg.Add(1)
			go func(user int) {
				defer wg.Done()
				defer inflight.Add(-1)
				sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()
				if err := c.Send(sctx, user, text); err != nil {
					errs.Add(1)
					t.fail(id, err.Error())
				}
			}(id % users)
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Acceptance rate counts the time until the last send returned, so a server that queues requests is not credited.
	wg.Wait()
	elapsed := max(time.Since(start), dur)
	stopStats()
	genCPU := 100 * (busySeconds() - busy) / time.Since(start).Seconds()

	ok := sent.Load() - errs.Load()
	want := int(ok) * connected
	deadline := time.Now().Add(drain)
	for time.Now().Before(deadline) {
		t.mu.Lock()
		got := len(t.latencies())
		t.mu.Unlock()
		if got >= want {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	<-statsDone

	t.mu.Lock()
	defer t.mu.Unlock()
	lat := t.latencies()
	s := Step{
		OfferedRate: rate, AchievedRate: float64(ok) / elapsed.Seconds(), Sent: sent.Load(), SendErrors: errs.Load(),
		P50ms: percentile(lat, 0.50), P95ms: percentile(lat, 0.95), P99ms: percentile(lat, 0.99), GenCPU: genCPU,
		MemPeakBytes: peak, FirstError: t.errText,
	}
	if want > 0 {
		s.Delivered = float64(len(lat)) / float64(want)
	}
	for _, v := range cpu {
		s.CPUPercent += v / float64(len(cpu))
	}
	s.Sustained = sustained(s)
	return s
}

// stats sums CPU and memory of a compose project's running containers.
func stats(ctx context.Context, project string) (cpu float64, mem int64, err error) {
	ids, err := exec.CommandContext(ctx, "docker", "ps", "-q", "--filter", "label=com.docker.compose.project="+project).Output()
	if err != nil || len(strings.Fields(string(ids))) == 0 {
		return 0, 0, fmt.Errorf("no containers for %s: %v", project, err)
	}
	out, err := exec.CommandContext(ctx, "docker", append([]string{"stats", "--no-stream", "--format", "{{.CPUPerc}}|{{.MemUsage}}"},
		strings.Fields(string(ids))...)...).Output()
	if err != nil {
		return 0, 0, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		c, m, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(c), "%"), 64)
		if err != nil {
			return 0, 0, err
		}
		used, _, _ := strings.Cut(m, "/")
		b, err := parseBytes(used)
		if err != nil {
			return 0, 0, err
		}
		cpu, mem = cpu+v, mem+b
	}
	return cpu, mem, nil
}

func parseBytes(s string) (int64, error) {
	s = strings.TrimSpace(s)
	for _, u := range []struct {
		suffix string
		mult   float64
	}{{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"GB", 1e9}, {"MB", 1e6}, {"kB", 1e3}, {"B", 1}} {
		if rest, ok := strings.CutSuffix(s, u.suffix); ok {
			v, err := strconv.ParseFloat(strings.TrimSpace(rest), 64)
			return int64(v * u.mult), err
		}
	}
	return 0, fmt.Errorf("unknown size %q", s)
}

func run(ctx context.Context, c Chat, r *Report, rates []float64, dur time.Duration, project string, log func(string)) error {
	started := time.Now()
	if err := c.Setup(ctx, r.Users); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	r.SetupSeconds = time.Since(started).Seconds()
	log(fmt.Sprintf("setup done in %.1fs", r.SetupSeconds))

	t := &tracker{sentAt: map[int]time.Time{}, seen: map[int64]bool{}, failed: map[int]bool{}}
	lctx, stop := context.WithCancel(ctx)
	defer stop()
	for i := range r.Users {
		if err := c.Listen(lctx, i, func(f []byte) { t.deliver(i, f) }); err != nil {
			log(fmt.Sprintf("user %d could not connect: %v", i, err))
			break
		}
		r.Connected++
	}
	if r.Connected == 0 {
		return fmt.Errorf("no user could connect")
	}
	log(fmt.Sprintf("%d of %d users connected", r.Connected, r.Users))
	time.Sleep(10 * time.Second)
	if _, mem, err := stats(ctx, project); err == nil {
		r.IdleMemBytes = mem
	}

	seq := 1
	for _, rate := range rates {
		s := runStep(ctx, c, t, &seq, r.Users, r.Connected, rate, dur, r.MessageBytes, project)
		r.Steps = append(r.Steps, s)
		line, _ := json.Marshal(s)
		log(string(line))
		if !s.Sustained {
			break
		}
		time.Sleep(5 * time.Second)
	}
	return nil
}

func main() {
	var (
		product = flag.String("product", "", "cove, mattermost, rocketchat, synapse or nextcloud-talk")
		url     = flag.String("url", "", "base URL (default: the compose file's published address)")
		project = flag.String("project", "", "compose project whose containers are measured")
		users   = flag.Int("users", 100, "users, all connected, all in one room")
		rates   = flag.String("rates", "1,5,20,50,100,250,500,1000", "message rates to offer, per second, in order")
		dur     = flag.Duration("duration", 30*time.Second, "length of one rate step")
		size    = flag.Int("size", 200, "message length in bytes")
		setupTO = flag.Duration("timeout", 30*time.Minute, "give up on the whole run")
		out     = flag.String("out", "", "write the report as JSON to this file")
	)
	flag.DurationVar(&drain, "drain", drain, "how long to wait for late deliveries after the last send")
	flag.Parse()
	c, defURL, defProject, err := newChat(*product)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *url == "" {
		*url = defURL
	}
	if *project == "" {
		*project = defProject
	}
	c.base(*url)
	var list []float64
	for _, s := range strings.Split(*rates, ",") {
		v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || v <= 0 {
			fmt.Fprintln(os.Stderr, "bad rate:", s)
			os.Exit(2)
		}
		list = append(list, v)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *setupTO)
	defer cancel()
	r := &Report{Product: *product, Users: *users, MessageBytes: *size, StepSeconds: dur.Seconds()}
	err = run(ctx, c, r, list, *dur, *project, func(s string) { fmt.Fprintf(os.Stderr, "[%s] %s\n", *product, s) })
	if err != nil {
		r.Error = err.Error()
	}
	data, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(data))
	if *out != "" {
		if werr := os.WriteFile(*out, data, 0o644); werr != nil {
			fmt.Fprintln(os.Stderr, werr)
			os.Exit(1)
		}
	}
	if err != nil {
		os.Exit(1)
	}
}

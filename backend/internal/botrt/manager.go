package botrt

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/tetratelabs/wazero"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/cluster"
	"cove/backend/internal/config"
	"cove/backend/internal/crypto"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/storage"
	"cove/backend/internal/store"
)

// Bus is the part of the cluster bus the manager uses. *cluster.Node and the in-memory test bus implement it.
type Bus interface {
	Publish(topic string, data []byte)
	Subscribe(topic string, handler func(cluster.Message))
}

const (
	topicEvent      = "botpkg_event"
	topicInvalidate = "botpkg_invalidate"
)

// Deps wires a Manager. Store, KEK, Storage and Services are required.
type Deps struct {
	Store    *store.Store
	KEK      []byte
	Storage  storage.BlobStorage
	Services Services
	// Bus carries events from the node where they happen to the node that runs the bots. Nil on a single server.
	Bus Bus
	// Policy is the live uploads policy. Nil means the defaults.
	Policy func() config.BotUploadsConfig
	// Enabled is the Bot API switch (bots.enabled), read live. Nil means enabled.
	Enabled func() bool
	// Notify tells the server's admins something (a bot was switched off). Nil does nothing.
	Notify func(text string)
	// Now is the clock; nil uses time.Now.
	Now func() time.Time
	// HTTPTransport replaces the guarded transport of http_fetch. Tests only: it lets a test reach a local server.
	// The address and allow-list policy still applies to every request.
	HTTPTransport http.RoundTripper
	// Cache is the compiled-module cache; nil makes one.
	Cache wazero.CompilationCache

	// Tuning, all optional.
	FailureLimit  int           // crashes within FailureWindow that switch a bot off; 0 uses bots.uploads.crash_limit
	FailureWindow time.Duration // 0 uses bots.uploads.crash_window_min
	IdleAfter     time.Duration // an instance with no events for this long is closed (default 10 minutes)
	TimerTick     time.Duration // how often timers are looked at (default 2 s)
	UsageFlush    time.Duration // how often usage is saved (default 30 s)
	QueueSize     int           // events waiting per bot (default 64)
}

// Manager runs the code bots of this server. It is active on one node only: with a cluster, the one that holds the
// leader lease (Run is started from the leader jobs); events that happen on other nodes are sent to it over the bus.
type Manager struct {
	Deps

	cache  wazero.CompilationCache
	client *http.Client
	sem    chan struct{}

	active atomic.Bool

	mu      sync.Mutex
	runners map[string]*runner
	closed  bool
}

// NewManager builds a manager. Call Run to make this node the one that runs the bots, and Close when done.
func NewManager(d Deps) *Manager {
	m := &Manager{Deps: d, runners: map[string]*runner{}}
	if d.IdleAfter <= 0 {
		m.IdleAfter = 10 * time.Minute
	}
	if d.TimerTick <= 0 {
		m.TimerTick = 2 * time.Second
	}
	if d.UsageFlush <= 0 {
		m.UsageFlush = 30 * time.Second
	}
	if d.QueueSize <= 0 {
		m.QueueSize = 64
	}
	m.cache = d.Cache
	if m.cache == nil {
		m.cache = NewCompilationCache()
	}
	rt := d.HTTPTransport
	if rt == nil {
		rt = newGuardedTransport()
	}
	m.client = &http.Client{Transport: rt}
	m.sem = make(chan struct{}, max(2, runtime.NumCPU()))
	if d.Bus != nil {
		d.Bus.Subscribe(topicEvent, m.onBusEvent)
		d.Bus.Subscribe(topicInvalidate, func(msg cluster.Message) { m.invalidateLocal(string(msg.Data)) })
	}
	return m
}

// failureRule is the auto-disable rule: this many crashes within this long switch a bot off. Read live from the
// policy unless the Deps override it (tests).
func (m *Manager) failureRule() (int, time.Duration) {
	pol := m.policy()
	limit, window := pol.CrashLimit, time.Duration(pol.CrashWindowMin)*time.Minute
	if m.FailureLimit > 0 {
		limit = m.FailureLimit
	}
	if m.FailureWindow > 0 {
		window = m.FailureWindow
	}
	return max(limit, 1), max(window, time.Minute)
}

func (m *Manager) now() time.Time {
	if m.Now != nil {
		return m.Now()
	}
	return time.Now()
}

func (m *Manager) policy() config.BotUploadsConfig {
	if m.Policy != nil {
		return m.Policy()
	}
	return config.DefaultBotUploads()
}

func (m *Manager) enabled() bool {
	return (m.Enabled == nil || m.Enabled()) && m.policy().Enabled
}

// Active reports whether this node runs the bots.
func (m *Manager) Active() bool { return m.active.Load() }

// SetActive makes this node run the bots (or stop). Run does it for the leader's lifetime; tests call it directly.
func (m *Manager) SetActive(on bool) {
	m.active.Store(on)
	if !on {
		m.stopAll()
	}
}

// Run makes this node the one that runs the bots until ctx ends: it fires timers and saves usage. Start it from the
// leader jobs, so a cluster runs it on one node at a time.
func (m *Manager) Run(ctx context.Context) {
	m.SetActive(true)
	defer m.SetActive(false)
	timers := time.NewTicker(m.TimerTick)
	flush := time.NewTicker(m.UsageFlush)
	defer timers.Stop()
	defer flush.Stop()
	for {
		select {
		case <-ctx.Done():
			m.flushAll()
			return
		case <-timers.C:
			m.fireTimers()
		case <-flush.C:
			m.flushAll()
		}
	}
}

// Close stops every bot. The manager cannot be used afterwards.
func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	m.SetActive(false)
	_ = m.cache.Close(context.Background())
}

// ---- Events ------------------------------------------------------------------------------------------------------- //

type busEvent struct {
	Bot     string          `json:"bot"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Handle takes a bot event from the dispatcher. It reports whether the bot is an uploaded package, in which case the
// runtime took the event (or deliberately ignored it). On the node that runs the bots it is queued for the bot; on
// another node it is sent to that node. A package with rules also has its rules run by the marketplace engine.
func (m *Manager) Handle(botID, eventType string, payload any) bool {
	b, err := m.Store.GetBot(botID)
	if err != nil || b.PackageID == "" {
		return false
	}
	if !m.enabled() || b.Disabled {
		return true
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return true
	}
	if m.active.Load() {
		if p, err := m.Store.GetBotPackage(botID); err == nil && p.HasCode() {
			m.dispatch(botID, eventType, raw)
		}
		return true
	}
	if m.Bus != nil {
		body, _ := json.Marshal(busEvent{Bot: botID, Type: eventType, Payload: raw})
		m.Bus.Publish(topicEvent, body)
	}
	return true
}

func (m *Manager) onBusEvent(msg cluster.Message) {
	if !m.active.Load() {
		return
	}
	var e busEvent
	if json.Unmarshal(msg.Data, &e) != nil {
		return
	}
	if b, err := m.Store.GetBot(e.Bot); err != nil || b.PackageID == "" || b.Disabled || !m.enabled() {
		return
	}
	if p, err := m.Store.GetBotPackage(e.Bot); err == nil && p.HasCode() {
		m.dispatch(e.Bot, e.Type, e.Payload)
	}
}

// dispatch queues an event for the bot's runner, starting it when needed.
func (m *Manager) dispatch(botID, eventType string, raw json.RawMessage) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	r := m.runners[botID]
	if r == nil {
		r = newRunner(m, botID)
		m.runners[botID] = r
		go r.loop()
	}
	m.mu.Unlock()
	select {
	case r.q <- queued{eventType: eventType, payload: raw}:
	default:
		r.dropped()
	}
}

// Invalidate makes the bot reload its package, settings and limits and start from a fresh instance (after an update,
// a settings change, a switch on or off). It reaches every node.
func (m *Manager) Invalidate(botID string) {
	m.invalidateLocal(botID)
	if m.Bus != nil {
		m.Bus.Publish(topicInvalidate, []byte(botID))
	}
}

// Wake restarts the bot with its current package and settings and tells it it just started (the "start" event). The
// API calls it after an install, an update, a switch on and a settings change.
func (m *Manager) Wake(botID string) {
	m.Invalidate(botID)
	m.Handle(botID, EventStart, struct{}{})
}

func (m *Manager) invalidateLocal(botID string) {
	m.mu.Lock()
	r := m.runners[botID]
	delete(m.runners, botID)
	m.mu.Unlock()
	if r != nil {
		r.stop()
	}
}

func (m *Manager) stopAll() {
	m.mu.Lock()
	rs := make([]*runner, 0, len(m.runners))
	for id, r := range m.runners {
		rs = append(rs, r)
		delete(m.runners, id)
	}
	m.mu.Unlock()
	for _, r := range rs {
		r.stop()
	}
}

func (m *Manager) flushAll() {
	m.mu.Lock()
	rs := make([]*runner, 0, len(m.runners))
	for _, r := range m.runners {
		rs = append(rs, r)
	}
	m.mu.Unlock()
	for _, r := range rs {
		r.flush()
	}
}

// Usage returns what the bot's runner measured: live when the bot runs on this node, else what was last saved.
func (m *Manager) Usage(botID string) models.BotUsage {
	m.mu.Lock()
	r := m.runners[botID]
	m.mu.Unlock()
	if r != nil {
		return r.snapshot()
	}
	return m.Store.GetBotUsage(botID)
}

// ---- Timers ------------------------------------------------------------------------------------------------------- //

func (m *Manager) fireTimers() {
	timers, err := m.Store.ListBotTimers()
	if err != nil {
		logger.Warnf("botrt: could not list timers: %v", err)
		return
	}
	now := m.now().UTC()
	for _, t := range timers {
		if t.At.After(now) {
			continue
		}
		if t.EveryMS > 0 {
			t.At = now.Add(time.Duration(t.EveryMS) * time.Millisecond)
			if err := m.Store.SetBotTimer(t); err != nil {
				continue
			}
		} else if err := m.Store.DeleteBotTimer(t.BotID, t.Name); err != nil {
			continue
		}
		b, err := m.Store.GetBot(t.BotID)
		if err != nil || b.PackageID == "" || b.Disabled || !m.enabled() {
			continue
		}
		raw, _ := json.Marshal(Timer{Name: t.Name, Payload: t.Payload})
		m.dispatch(t.BotID, EventSchedule, raw)
	}
}

// ---- Settings ----------------------------------------------------------------------------------------------------- //

func settingsKey(kek []byte) []byte {
	h := sha256.Sum256(append(append([]byte{}, kek...), "cove:botpkg:settings:v1"...))
	return h[:]
}

// SealSettings encrypts a package's settings with a key derived from the server key.
func SealSettings(kek []byte, settings map[string]any) ([]byte, error) {
	if settings == nil {
		settings = map[string]any{}
	}
	plain, err := json.Marshal(settings)
	if err != nil {
		return nil, err
	}
	return crypto.EncryptAES256GCM(settingsKey(kek), plain)
}

// OpenSettings decrypts what SealSettings made. An empty input is an empty map.
func OpenSettings(kek, sealed []byte) (map[string]any, error) {
	out := map[string]any{}
	if len(sealed) == 0 {
		return out, nil
	}
	plain, err := crypto.DecryptAES256GCM(settingsKey(kek), sealed)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(plain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ---- Logging ------------------------------------------------------------------------------------------------------ //

const maxLogRunes = 500

func (m *Manager) logLine(botID, level, msg string) {
	if utf8.RuneCountInString(msg) > maxLogRunes {
		msg = string([]rune(msg)[:maxLogRunes]) + "..."
	}
	if err := m.Store.AppendBotLog(botID, models.BotLogLine{At: m.now().UTC(), Level: level, Message: msg}); err != nil {
		logger.Debugf("botrt: could not write a log line of bot %s: %v", botID, err)
	}
}

// ---- Auto-disable ------------------------------------------------------------------------------------------------- //

// disable switches a misbehaving bot off, says why in its log and tells the admins.
func (m *Manager) disable(botID, reason string) {
	b, err := m.Store.GetBot(botID)
	if err != nil || b.Disabled {
		return
	}
	b.Disabled = true
	if err := m.Store.SaveBot(b); err != nil {
		logger.Warnf("botrt: could not disable bot %s: %v", botID, err)
		return
	}
	name := botID
	if u, err := m.Store.GetUser(botID); err == nil {
		name = u.Username
	}
	if p, err := m.Store.GetBotPackage(botID); err == nil {
		p.DisabledReason = reason
		_ = m.Store.SaveBotPackage(p)
	}
	m.logLine(botID, "system", "Switched off by the server: "+reasonText(reason))
	if m.Notify != nil {
		m.Notify(fmt.Sprintf("The bot @%s was switched off because %s. Open Settings → Admin → Bots to look at its log and switch it back on.", name, reasonText(reason)))
	}
	m.invalidateLocal(botID)
	if m.Bus != nil {
		m.Bus.Publish(topicInvalidate, []byte(botID))
	}
}

func reasonText(reason string) string {
	switch reason {
	case "crashes":
		return "it kept crashing"
	case "timeouts":
		return "it kept running out of time"
	}
	return reason
}

// ---- Loading ------------------------------------------------------------------------------------------------------ //

// loaded is what a runner needs about its bot, read once per (re)load.
type loaded struct {
	pkg      *models.BotPackage
	manifest *botpkg.Manifest
	wasm     []byte
	settings map[string]any
	username string
	limits   models.BotLimits
}

func (m *Manager) load(botID string) (*loaded, error) {
	p, err := m.Store.GetBotPackage(botID)
	if err != nil {
		return nil, err
	}
	if !p.HasCode() || p.WasmPath == "" {
		return nil, errors.New("the package has no code")
	}
	mf, err := botpkg.ParseManifest(p.Manifest)
	if err != nil {
		return nil, fmt.Errorf("the stored manifest is unreadable: %w", err)
	}
	rc, err := m.Storage.Open(p.WasmPath)
	if err != nil {
		return nil, fmt.Errorf("the code is missing from storage: %w", err)
	}
	defer func() { _ = rc.Close() }()
	wasm, err := io.ReadAll(io.LimitReader(rc, 64<<20))
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(wasm); fmt.Sprintf("%x", sum) != p.WasmSHA256 {
		return nil, errors.New("the stored code does not match its checksum")
	}
	settings, err := OpenSettings(m.KEK, p.SettingsSealed)
	if err != nil {
		return nil, errors.New("the settings cannot be read")
	}
	username := botID
	if u, err := m.Store.GetUser(botID); err == nil {
		username = u.Username
	}
	return &loaded{pkg: p, manifest: mf, wasm: wasm, settings: settings, username: username, limits: Clamp(p.Limits, mf.Limits, p.Approved, m.policy())}, nil
}

// ---- Runner ------------------------------------------------------------------------------------------------------- //

type queued struct {
	eventType string
	payload   json.RawMessage
}

// runner owns one bot: its event queue, its instance and its budgets. One goroutine, so a bot handles one event at a
// time and a slow bot never delays another.
type runner struct {
	m     *Manager
	botID string
	q     chan queued
	quit  chan struct{}
	once  sync.Once
	done  chan struct{}

	ld   *loaded
	tr   *translator
	inst *Instance

	mu    sync.Mutex // guards usage and the windows below
	usage models.BotUsage

	winStart   time.Time
	winCalls   int
	winCPU     time.Duration
	winHTTP    int
	winWarned  bool
	failures   []time.Time
	logTokens  float64
	logTokenAt time.Time
}

func newRunner(m *Manager, botID string) *runner {
	return &runner{
		m: m, botID: botID, q: make(chan queued, m.QueueSize), quit: make(chan struct{}), done: make(chan struct{}),
		usage: m.Store.GetBotUsage(botID), logTokens: 40,
	}
}

func (r *runner) stop() {
	r.once.Do(func() { close(r.quit) })
	<-r.done
}

func (r *runner) dropped() {
	r.mu.Lock()
	r.usage.Dropped++
	r.mu.Unlock()
}

func (r *runner) snapshot() models.BotUsage {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := r.usage
	if r.inst != nil {
		u.MemoryPages = r.inst.MemoryPages()
	}
	return u
}

func (r *runner) flush() {
	u := r.snapshot()
	if bytes, _, err := r.m.Store.BotKVUsage(r.botID); err == nil {
		u.StorageBytes = bytes
	}
	if err := r.m.Store.SaveBotUsage(r.botID, u); err != nil {
		logger.Debugf("botrt: could not save usage of bot %s: %v", r.botID, err)
	}
}

func (r *runner) loop() {
	defer close(r.done)
	idle := time.NewTimer(r.m.IdleAfter)
	defer idle.Stop()
	defer func() {
		if r.inst != nil {
			r.inst.Close()
		}
		r.flush()
	}()
	for {
		select {
		case <-r.quit:
			return
		case <-idle.C:
			// Nothing happened for a while: give the memory back. The runner starts again with the next event.
			r.m.mu.Lock()
			if r.m.runners[r.botID] == r && len(r.q) == 0 {
				delete(r.m.runners, r.botID)
				r.m.mu.Unlock()
				return
			}
			r.m.mu.Unlock()
			idle.Reset(r.m.IdleAfter)
		case ev := <-r.q:
			r.handle(ev)
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			idle.Reset(r.m.IdleAfter)
		}
	}
}

// guestLog is the log function of the guest: rate limited, so a chatty bot cannot fill the database.
func (r *runner) guestLog(level, msg string) {
	r.mu.Lock()
	now := time.Now()
	r.logTokens = min(40, r.logTokens+now.Sub(r.logTokenAt).Seconds()*20)
	r.logTokenAt = now
	ok := r.logTokens >= 1
	if ok {
		r.logTokens--
	}
	r.mu.Unlock()
	if ok {
		r.m.logLine(r.botID, level, msg)
	}
}

func (r *runner) httpAllowed() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rollWindow()
	if r.winHTTP >= r.ld.limits.HTTPPerMinute {
		return false
	}
	r.winHTTP++
	r.usage.HTTPCalls++
	return true
}

// rollWindow starts a new one-minute budget window when the last one is over. Callers hold r.mu.
func (r *runner) rollWindow() {
	now := r.m.now()
	if r.winStart.IsZero() || now.Sub(r.winStart) >= time.Minute {
		r.winStart, r.winCalls, r.winCPU, r.winHTTP, r.winWarned = now, 0, 0, 0, false
	}
}

func (r *runner) reload() error {
	ld, err := r.m.load(r.botID)
	if err != nil {
		return err
	}
	r.ld = ld
	r.tr = newTranslator(r.botID, ld.username, ld.pkg.Approved, ld.manifest)
	if r.inst != nil {
		r.inst.Close()
		r.inst = nil
	}
	return nil
}

func (r *runner) ensureInstance() error {
	if r.ld == nil {
		if err := r.reload(); err != nil {
			return err
		}
	}
	if r.inst != nil && !r.inst.Closed() {
		return nil
	}
	st := &hostState{
		botID: r.botID, botName: r.ld.username, perm: r.ld.pkg.Approved, limits: r.ld.limits, settings: r.ld.settings,
		svc: r.m.Services, store: r.m.Store, client: r.m.client,
		logf: r.guestLog, httpAllowed: r.httpAllowed, policy: r.m.policy,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	inst, err := NewInstance(ctx, InstanceConfig{Wasm: r.ld.wasm, Cache: r.m.cache, State: st, InitTimeout: time.Duration(r.ld.limits.CallMS) * time.Millisecond})
	if err != nil {
		return err
	}
	r.inst = inst
	return nil
}

func (r *runner) handle(q queued) {
	if b, err := r.m.Store.GetBot(r.botID); err != nil || b.Disabled || !r.m.enabled() {
		return
	}
	if r.ld == nil {
		if err := r.reload(); err != nil {
			r.fail(fmt.Errorf("%w: %s", ErrTrap, err.Error()), false)
			return
		}
	}
	ev, ok := r.tr.translate(q.eventType, q.payload)
	if !ok {
		return
	}
	// Budgets: calls and CPU time per minute. An event over budget is dropped, once per minute with a log line.
	r.mu.Lock()
	r.rollWindow()
	over := r.winCalls >= r.ld.limits.CallsPerMinute || r.winCPU >= time.Duration(r.ld.limits.CPUSecPerMinute)*time.Second
	if over {
		r.usage.Dropped++
	} else {
		r.winCalls++
	}
	warn := over && !r.winWarned
	if warn {
		r.winWarned = true
	}
	r.mu.Unlock()
	if over {
		if warn {
			r.m.logLine(r.botID, "system", "Over its budget for this minute: events are dropped until the minute is over.")
		}
		return
	}
	if err := r.ensureInstance(); err != nil {
		r.fail(err, false)
		return
	}
	// The semaphore keeps the number of events that run code at once to the number of CPUs. An event waiting for the
	// network does not hold a slot: it gives it up for the wait and takes one again after.
	r.m.sem <- struct{}{}
	holding := true
	r.inst.st.yield = func(release bool) {
		if release != holding {
			return // not a change
		}
		if release {
			<-r.m.sem
			holding = false
		} else {
			r.m.sem <- struct{}{}
			holding = true
		}
	}
	wall := time.Duration(r.m.policy().MaxEventWallSec) * time.Second
	guest, err := r.inst.CallWall(context.Background(), ev, time.Duration(r.ld.limits.CallMS)*time.Millisecond, wall)
	if holding {
		<-r.m.sem
	}

	now := r.m.now()
	r.mu.Lock()
	r.usage.Calls++
	r.usage.CPUMillis += guest.Milliseconds()
	r.winCPU += guest
	t := now
	r.usage.LastCallAt = &t
	r.mu.Unlock()
	if err != nil {
		r.fail(err, errors.Is(err, ErrTimeout))
	}
}

// fail records a failed call: the usage counters, a log line, and the crash counter that switches the bot off.
func (r *runner) fail(err error, timeout bool) {
	now := r.m.now()
	msg := err.Error()
	r.mu.Lock()
	r.usage.Errors++
	if timeout {
		r.usage.Timeouts++
	}
	r.usage.LastError, r.usage.LastErrorAt = msg, &now
	handlerErr := errors.Is(err, ErrHandler)
	if !handlerErr { // the bot reporting an error itself is not a crash
		r.failures = append(r.failures, now)
	}
	failureLimit, failureWindow := r.m.failureRule()
	cutoff := now.Add(-failureWindow)
	keep := r.failures[:0]
	for _, f := range r.failures {
		if f.After(cutoff) {
			keep = append(keep, f)
		}
	}
	r.failures = keep
	tooMany := len(r.failures) >= failureLimit
	r.mu.Unlock()
	r.m.logLine(r.botID, "error", msg)
	if tooMany {
		reason := "crashes"
		if timeout {
			reason = "timeouts"
		}
		r.flush()
		go r.m.disable(r.botID, reason)
	}
}

// Compile checks that wasm is a bot module (see CheckModule) using the manager's compiled-module cache.
func (m *Manager) Compile(ctx context.Context, wasm []byte) (*ModuleInfo, error) {
	return CheckModule(ctx, m.cache, wasm)
}

// Check is used by the install flow to make sure a package's code starts: it instantiates the module with the host API
// and no settings or storage, then closes it. It does not deliver an event.
func (m *Manager) Check(ctx context.Context, wasm []byte, limits models.BotLimits) error {
	st := &hostState{botID: "check", botName: "check", limits: limits, svc: m.Services, store: m.Store, client: m.client, policy: m.policy}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	inst, err := NewInstance(ctx, InstanceConfig{Wasm: wasm, Cache: m.cache, State: st, InitTimeout: 5 * time.Second})
	if err != nil {
		return err
	}
	inst.Close()
	return nil
}

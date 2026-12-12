package botrt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
)

const wasmPage = 65536

// Failures of a call, told apart because the Manager counts them differently.
var (
	// ErrTimeout means the call ran past its time limit (the bot's own running time, or the total time of the event)
	// and the instance was killed.
	ErrTimeout = errors.New("botrt: the call timed out")
	// ErrTrap means the guest crashed: a trap, an exit, or running out of its memory.
	ErrTrap = errors.New("botrt: the bot crashed")
	// ErrHandler means the guest's handler returned a non-zero status (a failure it reports itself).
	ErrHandler = errors.New("botrt: the bot reported an error")
	// ErrClosed means the instance was already killed by an earlier failure; make a new one.
	ErrClosed = errors.New("botrt: the instance is closed")
)

// NewCompilationCache returns the compiled-module cache bots share: a module is compiled once per distinct code, not
// once per instance. Close it when the server stops.
func NewCompilationCache() wazero.CompilationCache { return wazero.NewCompilationCache() }

// Exports a bot module must have.
const (
	exportMemory  = "memory"
	exportAlloc   = "cove_alloc"
	exportFree    = "cove_free"
	exportEvent   = "cove_on_event"
	exportInit    = "cove_init"
	exportReactor = "_initialize"
	exportCommand = "_start"
)

// ModuleInfo is what CheckModule learns about a module.
type ModuleInfo struct {
	Exports []string
	Imports []string
}

// CheckModule compiles wasm and checks it is a bot: only the two allowed import modules, a reactor (not a command
// with _start), and the exports the runtime needs. It runs nothing.
func CheckModule(ctx context.Context, cache wazero.CompilationCache, wasm []byte) (*ModuleInfo, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, newRuntimeConfig(cache, 64))
	defer func() { _ = rt.Close(ctx) }()
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, fmt.Errorf("the module does not compile: %w", err)
	}
	return checkCompiled(compiled)
}

func checkCompiled(c wazero.CompiledModule) (*ModuleInfo, error) {
	info := &ModuleInfo{}
	for _, f := range c.ImportedFunctions() {
		mod, name, _ := f.Import()
		info.Imports = append(info.Imports, mod+"."+name)
		if mod != HostModule && mod != wasi_snapshot_preview1.ModuleName {
			return nil, fmt.Errorf("the module imports %s.%s; only %s and %s are available", mod, name, HostModule, wasi_snapshot_preview1.ModuleName)
		}
	}
	if len(c.ImportedMemories()) > 0 {
		return nil, errors.New("the module imports its memory; it must define and export its own")
	}
	exp := c.ExportedFunctions()
	for name := range exp {
		info.Exports = append(info.Exports, name)
	}
	for name := range c.ExportedMemories() {
		info.Exports = append(info.Exports, name)
	}
	sort.Strings(info.Exports)
	if _, ok := exp[exportCommand]; ok {
		return nil, errors.New("the module is a command (_start), not a reactor; build it as a reactor with _initialize")
	}
	for _, need := range []string{exportEvent, exportAlloc} {
		if _, ok := exp[need]; !ok {
			return nil, fmt.Errorf("the module must export %s", need)
		}
	}
	if _, ok := c.ExportedMemories()[exportMemory]; !ok {
		return nil, errors.New(`the module must export its memory as "memory"`)
	}
	return info, nil
}

func newRuntimeConfig(cache wazero.CompilationCache, memoryPages uint32) wazero.RuntimeConfig {
	cfg := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(memoryPages)
	if cache != nil {
		cfg = cfg.WithCompilationCache(cache)
	}
	return cfg
}

// InstanceConfig is what one bot instance needs.
type InstanceConfig struct {
	Wasm  []byte
	Cache wazero.CompilationCache
	State *hostState
	// InitTimeout bounds instantiation and cove_init.
	InitTimeout time.Duration
}

// Instance is one bot's module. It is never shared: a bot has one instance, with its own memory, and one call runs
// at a time.
type Instance struct {
	rt  wazero.Runtime
	mod api.Module
	st  *hostState

	alloc, free, onEvent api.Function

	mu     sync.Mutex
	closed bool
}

// NewInstance compiles (or fetches from the cache), links the host API and WASI (with no filesystem, no environment,
// no arguments and no sockets) and starts the module.
func NewInstance(ctx context.Context, cfg InstanceConfig) (*Instance, error) {
	pages := uint32(max(cfg.State.limits.MemoryMB, 1)) * (1 << 20) / wasmPage
	rt := wazero.NewRuntimeWithConfig(ctx, newRuntimeConfig(cfg.Cache, pages))
	fail := func(err error) (*Instance, error) {
		_ = rt.Close(context.Background())
		return nil, err
	}
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return fail(err)
	}
	if err := register(ctx, rt, cfg.State); err != nil {
		return fail(err)
	}
	compiled, err := rt.CompileModule(ctx, cfg.Wasm)
	if err != nil {
		return fail(fmt.Errorf("compile: %w", err))
	}
	if _, err := checkCompiled(compiled); err != nil {
		return fail(err)
	}
	// Guest output goes to the bot's log, not to the server's console.
	out := &logWriter{log: cfg.State.logf}
	mcfg := wazero.NewModuleConfig().
		WithName("").
		WithStdout(out).WithStderr(out).
		WithStdin(bytes.NewReader(nil))
	if _, ok := compiled.ExportedFunctions()[exportReactor]; ok {
		mcfg = mcfg.WithStartFunctions(exportReactor)
	} else {
		mcfg = mcfg.WithStartFunctions()
	}
	// Starting a module (the Go runtime inside it initialises) can be slow on a busy or cold machine, and the
	// bot's per-event limit is far too small for it, so starting gets at least this much.
	timeout := max(cfg.InitTimeout, 10*time.Second)
	ictx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cfg.State.ctx = ictx
	mod, err := rt.InstantiateModule(ictx, compiled, mcfg)
	if err != nil {
		return fail(classifyCallErr(ictx, err))
	}
	in := &Instance{rt: rt, mod: mod, st: cfg.State}
	in.alloc = mod.ExportedFunction(exportAlloc)
	in.onEvent = mod.ExportedFunction(exportEvent)
	in.free = mod.ExportedFunction(exportFree)
	if init := mod.ExportedFunction(exportInit); init != nil {
		if _, err := init.Call(ictx); err != nil {
			_ = rt.Close(context.Background())
			return nil, classifyCallErr(ictx, err)
		}
	}
	return in, nil
}

// classifyCallErr maps what wazero returned to ErrTimeout or ErrTrap.
func classifyCallErr(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w (%v)", ErrTimeout, context.Cause(ctx))
	}
	var ee *sys.ExitError
	if errors.As(err, &ee) {
		return fmt.Errorf("%w: exit code %d", ErrTrap, ee.ExitCode())
	}
	msg := err.Error()
	if i := strings.IndexByte(msg, '\n'); i > 0 { // drop the wasm stack trace
		msg = msg[:i]
	}
	return fmt.Errorf("%w: %s", ErrTrap, msg)
}

// defaultEventWall bounds an event that is called without an explicit total limit.
const defaultEventWall = 2 * time.Minute

// Call delivers one event with budget as the time its own code may run, and returns how long the guest itself ran.
// See CallWall.
func (in *Instance) Call(ctx context.Context, event []byte, budget time.Duration) (guest time.Duration, err error) {
	return in.CallWall(ctx, event, budget, defaultEventWall)
}

// CallWall delivers one event and returns how long the guest itself ran (the call's wall time minus the time spent
// in host functions: waiting on the network is not CPU).
//
// Two limits apply. budget (call_ms) is the time the guest executes: it does not run while the guest waits for an
// http_fetch answer. wall is the most the whole event may take, waits included; it is never less than budget. Either
// one makes the call fail with ErrTimeout and closes the instance.
func (in *Instance) CallWall(ctx context.Context, event []byte, budget, wall time.Duration) (guest time.Duration, err error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return 0, ErrClosed
	}
	wctx, wcancel := context.WithTimeoutCause(ctx, max(wall, budget), errWallCap)
	defer wcancel()
	cctx, ccancel := context.WithCancelCause(wctx)
	defer ccancel(nil)
	bud := newExecBudget(budget, ccancel)
	defer bud.stop()
	in.st.ctx, in.st.hostTime, in.st.budget = cctx, 0, bud
	start := time.Now()
	defer func() {
		guest = max(time.Since(start)-in.st.hostTime, 0)
		if err != nil && !errors.Is(err, ErrHandler) {
			in.closeLocked() // after a crash or a kill the guest's memory cannot be trusted: start fresh next time
		}
	}()
	res, err := in.alloc.Call(cctx, uint64(len(event)))
	if err != nil {
		return 0, classifyCallErr(cctx, err)
	}
	ptr := uint32(res[0])
	if !in.mod.Memory().Write(ptr, event) {
		return 0, fmt.Errorf("%w: cove_alloc returned a bad pointer", ErrTrap)
	}
	res, err = in.onEvent.Call(cctx, uint64(ptr), uint64(len(event)))
	if err != nil {
		return 0, classifyCallErr(cctx, err)
	}
	if in.free != nil {
		if _, err := in.free.Call(cctx, uint64(ptr)); err != nil {
			return 0, classifyCallErr(cctx, err)
		}
	}
	if len(res) > 0 && int32(res[0]) != 0 {
		return 0, fmt.Errorf("%w: status %d", ErrHandler, int32(res[0]))
	}
	return 0, nil
}

// MemoryPages is how many 64 KiB pages the guest holds now.
func (in *Instance) MemoryPages() int {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed || in.mod == nil {
		return 0
	}
	if m := in.mod.Memory(); m != nil {
		return int(m.Size() / wasmPage)
	}
	return 0
}

// Closed reports whether the instance can no longer be called.
func (in *Instance) Closed() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.closed
}

func (in *Instance) closeLocked() {
	if in.closed {
		return
	}
	in.closed = true
	_ = in.rt.Close(context.Background())
}

// Close frees the instance's memory. It waits for a running call to finish or be killed by its timeout.
func (in *Instance) Close() {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.closeLocked()
}

// logWriter turns what the guest prints into log lines.
type logWriter struct {
	log func(level, msg string)
	buf []byte
}

var _ io.Writer = (*logWriter)(nil)

func (w *logWriter) Write(p []byte) (int, error) {
	n := len(p)
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(w.buf[:i]), "\r")
		w.buf = w.buf[i+1:]
		if line != "" && w.log != nil {
			w.log("debug", line)
		}
	}
	if len(w.buf) > 4096 {
		if w.log != nil {
			w.log("debug", string(w.buf))
		}
		w.buf = w.buf[:0]
	}
	return n, nil
}

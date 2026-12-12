package botrt

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Why an event was stopped. They are the cause of the call's context, so the error says which limit was hit.
var (
	errGuestBudget = errors.New("the bot used up its time limit for one event (call_ms)")
	errWallCap     = errors.New("the event took longer than the total time allowed for one event (max_event_wall_sec)")
)

// execBudget is the per-event time limit call_ms: the time the bot's own code runs. It is a stopwatch that runs while
// the guest executes and stands still while the guest is blocked in a host call that waits on the network
// (http_fetch), so a bot that waits 20 seconds for an AI answer is not killed by a limit of one second. When the time
// is used up the event's context is cancelled, which makes wazero stop the guest at its next check. The total time of
// the event, waits included, is bounded separately by a wall-clock deadline (errWallCap).
type execBudget struct {
	mu        sync.Mutex
	remaining time.Duration
	since     time.Time // when the stopwatch last started running; zero while paused
	timer     *time.Timer
	cancel    context.CancelCauseFunc
	done      bool
}

// newExecBudget starts the stopwatch with limit on it. cancel is called when it runs out.
func newExecBudget(limit time.Duration, cancel context.CancelCauseFunc) *execBudget {
	b := &execBudget{remaining: limit, cancel: cancel}
	b.start()
	return b
}

// start runs the stopwatch. b.mu must be held, or the budget not yet shared.
func (b *execBudget) start() {
	b.since = time.Now()
	b.timer = time.AfterFunc(b.remaining, func() { b.cancel(errGuestBudget) })
}

// pause stops the stopwatch and returns the function that starts it again. With a nil budget (a test that builds a
// host state without a call) both do nothing.
func (b *execBudget) pause() (resume func()) {
	if b == nil {
		return func() {}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.done || b.since.IsZero() {
		return func() {}
	}
	b.timer.Stop()
	b.remaining -= time.Since(b.since)
	b.since = time.Time{}
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.done || !b.since.IsZero() {
			return
		}
		if b.remaining <= 0 {
			b.cancel(errGuestBudget)
			return
		}
		b.start()
	}
}

// stop ends the stopwatch for good (the event is over).
func (b *execBudget) stop() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.done = true
	if b.timer != nil {
		b.timer.Stop()
	}
}

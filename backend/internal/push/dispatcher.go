// Package push sends content-free wake-ups to the devices of members who are offline when a message arrives (Web
// Push for browsers, UnifiedPush for Android). The server never puts message text, sender names or chat names in a
// push: it only says "chat X has something new" (see Payload). The device wakes up, fetches the message over its
// normal API, decrypts it with the channel key it holds and notifies locally.
package push

import (
	"context"
	"errors"
	"hash/fnv"
	"sync"
	"sync/atomic"
	"time"

	"cove/backend/internal/linkpreview"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Defaults of the dispatcher.
const (
	// DefaultWindow is the coalescing window: at most one push per user per chat in it.
	DefaultWindow = 10 * time.Second

	planWorkers  = 2
	planDepth    = 256
	sendWorkers  = 8
	sendDepth    = 1024
	maxAttempts  = 4
	sweepEvery   = time.Hour
	sendDeadline = 30 * time.Second
)

// DefaultBackoff is the wait before each retry of a delivery that failed with a transient error.
var DefaultBackoff = []time.Duration{2 * time.Second, 8 * time.Second, 30 * time.Second}

// Storage is what the dispatcher needs from the store.
type Storage interface {
	GetChannelMembers(channelID string) ([]*models.UserChannel, error)
	GetUserChannel(userID, channelID string) (*models.UserChannel, error)
	ListPushSubscriptions(userID string) ([]*models.PushSubscription, error)
	ListAllPushSubscriptions() ([]*models.PushSubscription, error)
	DeletePushSubscription(userID, sessionID string) error
}

// Options configure a Dispatcher. Storage, Sender and Online are required.
type Options struct {
	Storage Storage
	Sender  Sender
	// Online reports whether the user has a live socket on any node; online users are not pushed.
	Online func(userID string) bool
	// Alive reports whether a session still exists. Subscriptions of dead sessions are removed. Nil means "alive".
	Alive func(sessionID string) bool
	// Window overrides DefaultWindow; Backoff overrides DefaultBackoff.
	Window  time.Duration
	Backoff []time.Duration
	// Now overrides the clock (tests).
	Now func() time.Time
}

// Dispatcher turns new messages into wake-ups, off the message hot path: MessageCreated only enqueues, a few planner
// workers decide who is notified, and a pool of sender workers delivers.
type Dispatcher struct {
	o Options

	// plan holds one queue per planner worker. A chat always uses the same one, so its messages are planned in the
	// order they arrived (the trailing wake-up names the newest message).
	plan []chan *models.Message
	send chan sendJob

	mu    sync.Mutex
	coal  map[string]*coalesceState
	stop  chan struct{}
	once  sync.Once
	inflight atomic.Int64 // queued and in-flight jobs
	bg    sync.WaitGroup // goroutines
	timer map[*time.Timer]struct{}

	// Dropped counts wake-ups dropped because a queue was full (best effort: a push is only a nudge).
	dropMu  sync.Mutex
	dropped int
}

type sendJob struct {
	sub     *models.PushSubscription
	payload []byte
	attempt int
}

type coalesceState struct {
	userID, channelID string
	last              time.Time
	pending           *models.Message
	count             int
}

// New starts a Dispatcher. Call Close to stop it.
func New(o Options) *Dispatcher {
	if o.Window <= 0 {
		o.Window = DefaultWindow
	}
	if o.Backoff == nil {
		o.Backoff = DefaultBackoff
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	d := &Dispatcher{
		o:     o,
		plan:  make([]chan *models.Message, planWorkers),
		send:  make(chan sendJob, sendDepth),
		coal:  make(map[string]*coalesceState),
		stop:  make(chan struct{}),
		timer: make(map[*time.Timer]struct{}),
	}
	for i := 0; i < planWorkers; i++ {
		q := make(chan *models.Message, planDepth)
		d.plan[i] = q
		d.bg.Add(1)
		go func() {
			defer d.bg.Done()
			for {
				select {
				case m := <-q:
					d.planMessage(m)
					d.inflight.Add(-1)
				case <-d.stop:
					return
				}
			}
		}()
	}
	for i := 0; i < sendWorkers; i++ {
		d.bg.Add(1)
		go func() {
			defer d.bg.Done()
			for {
				select {
				case j := <-d.send:
					d.deliver(j)
					d.inflight.Add(-1)
				case <-d.stop:
					return
				}
			}
		}()
	}
	d.bg.Add(1)
	go d.sweepLoop()
	return d
}

// Close stops the workers. Jobs still queued are dropped.
func (d *Dispatcher) Close() {
	d.once.Do(func() {
		close(d.stop)
		d.mu.Lock()
		for t := range d.timer {
			t.Stop()
		}
		d.mu.Unlock()
		d.bg.Wait()
	})
}

// Wait blocks until every queued job has been processed (not the coalescing windows still open). Tests use it.
func (d *Dispatcher) Wait() {
	for d.inflight.Load() > 0 {
		time.Sleep(time.Millisecond)
	}
}

// DroppedCount reports how many wake-ups were dropped because a queue was full.
func (d *Dispatcher) DroppedCount() int {
	d.dropMu.Lock()
	defer d.dropMu.Unlock()
	return d.dropped
}

func (d *Dispatcher) drop() {
	d.dropMu.Lock()
	d.dropped++
	n := d.dropped
	d.dropMu.Unlock()
	if n == 1 || n%100 == 0 {
		logger.Warnf("push: queue full, %d wake-ups dropped so far", n)
	}
}

// MessageCreated is told about every new message after it was saved and broadcast. It never blocks the caller: when
// the queue is full the wake-up is dropped (the device still sees the message when it next connects).
func (d *Dispatcher) MessageCreated(msg *models.Message) {
	if msg == nil {
		return
	}
	d.inflight.Add(1)
	h := fnv.New32a()
	_, _ = h.Write([]byte(msg.ChannelID))
	select {
	case d.plan[int(h.Sum32()%planWorkers)] <- msg:
	default:
		d.inflight.Add(-1)
		d.drop()
	}
}

// planMessage decides who gets a wake-up for msg.
func (d *Dispatcher) planMessage(msg *models.Message) {
	members, err := d.o.Storage.GetChannelMembers(msg.ChannelID)
	if err != nil {
		logger.Warnf("push: list members of %s: %v", msg.ChannelID, err)
		return
	}
	for _, m := range members {
		if m.UserID == msg.SenderID {
			continue
		}
		// Cheapest checks first: most members have no push subscription at all.
		subs, serr := d.o.Storage.ListPushSubscriptions(m.UserID)
		if serr != nil || len(subs) == 0 {
			continue
		}
		if d.o.Online(m.UserID) {
			continue
		}
		d.offer(m.UserID, msg)
	}
}

// eligible returns the subscriptions of the user that should hear about msg: the mute and mention rules of the chat
// (store.ShouldNotifyMention), with the per-device "@everyone in muted chats" switch, and only live sessions.
func (d *Dispatcher) eligible(userID string, msg *models.Message) []*models.PushSubscription {
	subs, err := d.o.Storage.ListPushSubscriptions(userID)
	if err != nil || len(subs) == 0 {
		return nil
	}
	uc, err := d.o.Storage.GetUserChannel(userID, msg.ChannelID)
	if err != nil {
		return nil
	}
	kind := store.MentionKindFor(msg, userID)
	now := d.o.Now()
	var out []*models.PushSubscription
	for _, s := range subs {
		if d.o.Alive != nil && !d.o.Alive(s.SessionID) {
			_ = d.o.Storage.DeletePushSubscription(s.UserID, s.SessionID)
			continue
		}
		if store.ShouldNotifyMention(uc, kind, s.NotifyAllInMuted, now) {
			out = append(out, s)
		}
	}
	return out
}

func coalesceKey(userID, channelID string) string { return userID + "|" + channelID }

// offer wakes the user's devices for msg now, or, when a wake-up for the chat went out less than a window ago,
// remembers it and sends one trailing wake-up when the window closes (so the tail of a burst is never lost).
func (d *Dispatcher) offer(userID string, msg *models.Message) {
	targets := d.eligible(userID, msg)
	if len(targets) == 0 {
		return
	}
	key := coalesceKey(userID, msg.ChannelID)
	now := d.o.Now()
	d.mu.Lock()
	st := d.coal[key]
	if st != nil {
		st.pending = msg
		st.count++
		d.mu.Unlock()
		return
	}
	d.coal[key] = &coalesceState{userID: userID, channelID: msg.ChannelID, last: now}
	d.armLocked(key)
	d.mu.Unlock()
	d.enqueue(targets, msg, 1)
}

// armLocked schedules the end of the window of key. d.mu must be held.
func (d *Dispatcher) armLocked(key string) {
	var t *time.Timer
	t = time.AfterFunc(d.o.Window, func() {
		d.mu.Lock()
		delete(d.timer, t)
		d.mu.Unlock()
		d.windowClosed(key)
	})
	d.timer[t] = struct{}{}
}

func (d *Dispatcher) windowClosed(key string) {
	select {
	case <-d.stop:
		return
	default:
	}
	d.mu.Lock()
	st := d.coal[key]
	if st == nil {
		d.mu.Unlock()
		return
	}
	msg, n := st.pending, st.count
	if msg == nil {
		delete(d.coal, key)
		d.mu.Unlock()
		return
	}
	st.pending, st.count, st.last = nil, 0, d.o.Now()
	d.armLocked(key) // the trailing wake-up opens a new window
	userID := st.userID
	d.mu.Unlock()

	if d.o.Online(userID) { // came online meanwhile: the socket delivers it
		return
	}
	if targets := d.eligible(userID, msg); len(targets) > 0 {
		d.enqueue(targets, msg, n)
	}
}

func (d *Dispatcher) enqueue(targets []*models.PushSubscription, msg *models.Message, unread int) {
	payload := encodePayload(Payload{Type: PayloadTypeMessage, ChannelID: msg.ChannelID, MessageID: msg.ID, Unread: unread})
	for _, s := range targets {
		d.queueSend(sendJob{sub: s, payload: payload})
	}
}

func (d *Dispatcher) queueSend(j sendJob) {
	d.inflight.Add(1)
	select {
	case d.send <- j:
	default:
		d.inflight.Add(-1)
		d.drop()
	}
}

// deliver sends one wake-up and reacts to the answer: a gone subscription (404, 410) is deleted, a transient failure
// (network error, 429, 5xx) is retried with backoff, anything else is dropped. It never logs the endpoint.
func (d *Dispatcher) deliver(j sendJob) {
	ctx, cancel := context.WithTimeout(context.Background(), sendDeadline)
	defer cancel()
	status, err := d.o.Sender.Send(ctx, j.sub, j.payload)
	switch {
	case err == nil && status >= 200 && status < 300:
		return
	case err == nil && (status == 404 || status == 410):
		_ = d.o.Storage.DeletePushSubscription(j.sub.UserID, j.sub.SessionID)
		return
	case err != nil && errors.Is(err, linkpreview.ErrBlockedAddress):
		return
	case err == nil && status >= 400 && status < 500 && status != 429 && status != 408:
		logger.Warnf("push: %s push service answered %d, dropping the wake-up", j.sub.Provider, status)
		return
	}
	// Transient: network error, timeout, 408, 429 or 5xx.
	if j.attempt >= maxAttempts-1 || j.attempt >= len(d.o.Backoff) {
		logger.Warnf("push: giving up on a %s wake-up after %d attempts", j.sub.Provider, j.attempt+1)
		return
	}
	wait := d.o.Backoff[j.attempt]
	j.attempt++
	d.inflight.Add(1) // held while the retry timer is pending so Wait covers it
	var t *time.Timer
	t = time.AfterFunc(wait, func() {
		d.mu.Lock()
		delete(d.timer, t)
		d.mu.Unlock()
		defer d.inflight.Add(-1)
		select {
		case <-d.stop:
		default:
			d.queueSend(j)
		}
	})
	d.mu.Lock()
	d.timer[t] = struct{}{}
	d.mu.Unlock()
}

func (d *Dispatcher) sweepLoop() {
	defer d.bg.Done()
	t := time.NewTicker(sweepEvery)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			d.SweepDead()
		case <-d.stop:
			return
		}
	}
}

// SweepDead deletes the subscriptions whose session no longer exists (expired, revoked on another node) and returns
// how many it removed.
func (d *Dispatcher) SweepDead() int {
	if d.o.Alive == nil {
		return 0
	}
	subs, err := d.o.Storage.ListAllPushSubscriptions()
	if err != nil {
		return 0
	}
	n := 0
	for _, s := range subs {
		if !d.o.Alive(s.SessionID) {
			if d.o.Storage.DeletePushSubscription(s.UserID, s.SessionID) == nil {
				n++
			}
		}
	}
	return n
}

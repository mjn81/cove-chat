package ws

// Overload slows senders down instead of losing events:
//
//   - A connection sending faster than its allowance is read more slowly (ratelimit.go).
//   - When most of a channel's readers are behind, the dispatcher pauses, so the broadcast queue fills, the senders'
//     handlers wait in enqueue and their connections stop being read.
//   - A reader too far behind to be given another event is disconnected. It reconnects and reloads history, which
//     unlike a silently skipped event leaves no gap.

import (
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

const (
	// sendBuffer is how many events may wait for one connection. They are shared pointers, so a place costs little.
	sendBuffer = 512
	// maxPause bounds how long one event waits for readers to catch up, so slow readers cannot stop the server.
	maxPause = 200 * time.Millisecond
	// minBehind is how many readers must be behind before anyone waits for them: a few slow connections never slow
	// the others down.
	minBehind = 4
	// stalledAfter is how long without a completed write before a reader counts as stuck rather than busy. Waiting
	// for a stuck one would help nobody.
	stalledAfter = 500 * time.Millisecond
	// pingTimeout allows for a pong that is queued behind events the server has not read yet.
	pingTimeout = 20 * time.Second
)

// deliver queues an event that must not be silently lost, cutting off a connection that has no room for it.
func (c *Client) deliver(e *envelope) {
	if c.tooSlow.Load() {
		return
	}
	select {
	case c.send <- e:
	default:
		if c.tooSlow.CompareAndSwap(false, true) {
			logger.Warnf("ws: user %s is not keeping up, disconnecting", c.UserID)
			// No closing handshake: the peer is the one not taking data, so a close frame would only queue behind it.
			go func() { _ = c.conn.CloseNow() }()
		}
	}
}

// behind reports a connection that is more than half full and still draining.
func (c *Client) behind(now time.Time) bool {
	return !c.tooSlow.Load() && len(c.send) > cap(c.send)/2 && now.UnixNano()-c.lastWrite.Load() < int64(stalledAfter)
}

// pace waits, for at most maxPause, while most of the members' connections are behind.
func (h *Hub) pace(members []*models.UserChannel) {
	deadline := time.Now().Add(maxPause)
	for h.backedUp(members) && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
}

func (h *Hub) backedUp(members []*models.UserChannel) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	now := time.Now()
	total, behind := 0, 0
	for _, m := range members {
		for _, c := range h.clients[m.UserID] {
			total++
			if c.behind(now) {
				behind++
			}
		}
	}
	return behind >= minBehind && behind*2 > total
}

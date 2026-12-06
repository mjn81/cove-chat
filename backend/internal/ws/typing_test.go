package ws

import (
	"sync"
	"testing"
	"time"

	"cove/backend/internal/models"
)

func TestAllowTyping_RateLimitPerUserAndChannel(t *testing.T) {
	t.Parallel()
	h := &Hub{}
	now := time.Now()
	if !h.allowTyping("u1", "c1", now) {
		t.Fatal("the first event must pass")
	}
	if h.allowTyping("u1", "c1", now.Add(typingMinInterval-time.Millisecond)) {
		t.Error("an event inside the interval must be dropped")
	}
	if !h.allowTyping("u1", "c2", now) || !h.allowTyping("u2", "c1", now) {
		t.Error("another channel or user has its own allowance")
	}
	if !h.allowTyping("u1", "c1", now.Add(typingMinInterval)) {
		t.Error("an event after the interval must pass")
	}
}

func TestAllowTypingStop_OnlyAfterTyping(t *testing.T) {
	t.Parallel()
	h := &Hub{}
	now := time.Now()
	if h.allowTypingStop("u1", "c1", now) {
		t.Error("a stop with no typing before it must be dropped")
	}
	h.allowTyping("u1", "c1", now)
	if !h.allowTypingStop("u1", "c1", now.Add(time.Second)) {
		t.Error("a stop right after typing must pass")
	}
	if h.allowTypingStop("u1", "c1", now.Add(time.Second)) {
		t.Error("a second stop must be dropped")
	}
	if !h.allowTyping("u1", "c1", now.Add(time.Second)) {
		t.Error("typing right after a stop must pass at once")
	}
}

// Delivering typing events while sockets connect and disconnect must never send on a channel unregister closed
// (run with -race; delivering from a copied client list outside the lock panicked).
func TestDeliverTyping_ConcurrentWithDisconnects(t *testing.T) {
	t.Parallel()
	h := &Hub{clients: map[string][]*Client{}, whisperSessions: map[string]*WhisperSession{}}
	env := &envelope{msg: &models.WSMessage{Type: "typing"}}
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				h.deliverTyping([]string{"u1", "u2"}, env)
			}
		}
	}()
	for range 2000 {
		c := &Client{UserID: "u1", send: make(chan *envelope, 1), hub: h}
		h.mu.Lock()
		h.clients["u1"] = append(h.clients["u1"], c)
		h.mu.Unlock()
		h.unregister(c)
	}
	close(stop)
	wg.Wait()
}

package ws

import (
	"fmt"
	"testing"
	"time"

	"cove/backend/internal/models"
)

// The dispatcher waits only when most readers are behind and still draining.
func TestBackedUp(t *testing.T) {
	for _, c := range []struct {
		name                      string
		caughtUp, behind, stalled int
		want                      bool
	}{
		{name: "everyone keeping up", caughtUp: 20},
		{name: "most behind", caughtUp: 3, behind: 7, want: true},
		{name: "a few behind", caughtUp: 20, behind: 6},
		{name: "too few to wait for", behind: minBehind - 1},
		{name: "stuck, not busy", caughtUp: 1, stalled: 10},
	} {
		h := &Hub{clients: map[string][]*Client{}}
		var members []*models.UserChannel
		add := func(n, queued int, lastWrite time.Time) {
			for range n {
				cl := &Client{send: make(chan *envelope, 8)}
				for range queued {
					cl.send <- &envelope{}
				}
				cl.lastWrite.Store(lastWrite.UnixNano())
				id := fmt.Sprint(len(members))
				h.clients[id] = []*Client{cl}
				members = append(members, &models.UserChannel{UserID: id})
			}
		}
		add(c.caughtUp, 0, time.Now())
		add(c.behind, 6, time.Now())
		add(c.stalled, 6, time.Now().Add(-2*stalledAfter))
		if got := h.backedUp(members); got != c.want {
			t.Errorf("%s: backedUp = %v, want %v", c.name, got, c.want)
		}
	}
}

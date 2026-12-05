package store

import (
	"encoding/binary"
	"sync"
	"sync/atomic"
	"time"

	"github.com/segmentio/ksuid"
)

var (
	messageIDMu   sync.Mutex
	lastMessageID ksuid.KSUID
	// crossNodeIDs is set when several servers issue IDs into the same channels.
	crossNodeIDs atomic.Bool
)

// OrderMessageIDsAcrossNodes makes message IDs from different servers sort by the millisecond they were made, not
// only by the second. It relies on the servers' clocks being synchronised. Call before serving.
func OrderMessageIDsAcrossNodes() { crossNodeIDs.Store(true) }

// newID is a new KSUID; with several servers its payload starts with the millisecond within the KSUID's second.
func newID() ksuid.KSUID {
	if !crossNodeIDs.Load() {
		return ksuid.New()
	}
	now := time.Now()
	id, err := ksuid.NewRandomWithTime(now)
	if err != nil {
		return ksuid.New()
	}
	payload := append([]byte(nil), id.Payload()...)
	binary.BigEndian.PutUint16(payload, uint16(now.Nanosecond()/int(time.Millisecond)))
	ordered, err := ksuid.FromParts(id.Time(), payload)
	if err != nil {
		return id
	}
	return ordered
}

// NewMessageID returns a time-sortable message ID that is strictly greater than every ID this process issued before.
// A plain KSUID only orders by whole seconds, so two messages sent in the same second would sort in random order
// in the channel (message keys are ordered by ID). Bumping to the next KSUID in sort order keeps send order.
// The state is in memory because it only needs to cover the current process: after a restart the clock has moved on.
func NewMessageID() string {
	messageIDMu.Lock()
	defer messageIDMu.Unlock()
	id := newID()
	if ksuid.Compare(id, lastMessageID) <= 0 {
		id = lastMessageID.Next()
	}
	lastMessageID = id
	return id.String()
}

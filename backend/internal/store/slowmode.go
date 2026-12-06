package store

import (
	"time"

	"cove/backend/internal/models"
)

// Slow mode (Channel.SlowModeSeconds): a plain member may send one message per interval in a group channel. The
// last-send time of every member lives in the database (internal/db/slowmode.go), not in a map of this process, so the
// rule holds across the servers of a cluster.

// SlowModeExempt reports whether the membership is exempt from slow mode: the channel's owner and admins.
func SlowModeExempt(uc *models.UserChannel) bool { return uc != nil && uc.Role >= models.RoleAdmin }

// SlowModeSlot is a member's turn to send, taken by TakeSlowModeSlot.
type SlowModeSlot struct {
	channelID, userID string
	taken, prev       time.Time
	active            bool
}

// TakeSlowModeSlot lets the member send now when the channel is in slow mode and they are not exempt and their last
// message is old enough: it records now as their last send and returns a slot (give it to ReleaseSlowModeSlot if the
// message then fails to be stored). Otherwise, wait is how long they still have to wait. A channel without slow mode,
// an exempt member, and a direct chat all pass with an empty slot. The check and the record are one database
// transaction, so concurrent sends, also on different servers, cannot both pass.
func (s *Store) TakeSlowModeSlot(ch *models.Channel, uc *models.UserChannel, now time.Time) (slot SlowModeSlot, wait time.Duration, err error) {
	if ch == nil || ch.SlowModeSeconds <= 0 || SlowModeExempt(uc) {
		return SlowModeSlot{}, 0, nil
	}
	wait, prev, err := s.db.TakeSlowModeSlot(ch.ID, uc.UserID, now, time.Duration(ch.SlowModeSeconds)*time.Second)
	if err != nil || wait > 0 {
		return SlowModeSlot{}, wait, err
	}
	return SlowModeSlot{channelID: ch.ID, userID: uc.UserID, taken: now, prev: prev, active: true}, 0, nil
}

// ReleaseSlowModeSlot gives the turn back after the message was not stored, so the member is not made to wait for a
// message that never went out.
func (s *Store) ReleaseSlowModeSlot(slot SlowModeSlot) {
	if slot.active {
		_ = s.db.ReleaseSlowModeSlot(slot.channelID, slot.userID, slot.taken, slot.prev)
	}
}

// SlowModeNextAllowed returns when the member may next send in the channel (the zero time when now, or when the
// channel has no slow mode or the member is exempt). Used by clients' hints through the API.
func (s *Store) SlowModeNextAllowed(ch *models.Channel, uc *models.UserChannel) (time.Time, error) {
	if ch == nil || ch.SlowModeSeconds <= 0 || SlowModeExempt(uc) {
		return time.Time{}, nil
	}
	last, err := s.db.SlowModeLast(ch.ID, uc.UserID)
	if err != nil || last.IsZero() {
		return time.Time{}, err
	}
	next := last.Add(time.Duration(ch.SlowModeSeconds) * time.Second)
	if !next.After(time.Now()) {
		return time.Time{}, nil
	}
	return next, nil
}

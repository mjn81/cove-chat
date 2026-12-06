package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// Errors of the scheduled message store, re-exported for callers.
var (
	ErrScheduledLimit = db.ErrScheduledLimit
	ErrScheduledBusy  = db.ErrScheduledBusy
)

// ScheduledClaimTTL is how long a sender's claim on a scheduled message holds. A sender that died mid-way leaves the
// message claimed; after this long another sender takes it over (the message id was fixed at the first claim, so
// nothing is posted twice).
const ScheduledClaimTTL = 2 * time.Minute

// ChannelKeyID is a short fingerprint of the channel's current key. A scheduled message remembers it, so a key that
// changes before the message is due (which would leave the channel unable to read it) is noticed.
func (s *Store) ChannelKeyID(ch *models.Channel, kek []byte) (string, error) {
	key, err := s.DecryptChannelKey(ch, kek)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append([]byte("cove-sched-key-v1"), key...))
	return hex.EncodeToString(sum[:8]), nil
}

// CreateScheduled stores a scheduled message, assigning its id and timestamps. It fails with ErrScheduledLimit when the
// author has the maximum pending.
func (s *Store) CreateScheduled(sm *models.ScheduledMessage) error {
	now := time.Now().UTC()
	sm.ID = NewMessageID()
	sm.CreatedAt, sm.UpdatedAt = now, now
	sm.SendAt = sm.SendAt.UTC()
	return s.db.CreateScheduled(sm, models.MaxScheduledPerUser)
}

// GetScheduled returns one of the user's scheduled messages.
func (s *Store) GetScheduled(userID, id string) (*models.ScheduledMessage, error) {
	return s.db.GetScheduled(userID, id)
}

// ListScheduled returns the user's pending scheduled messages, soonest first; channelID "" means every channel.
func (s *Store) ListScheduled(userID, channelID string) ([]*models.ScheduledMessage, error) {
	return s.db.ListScheduled(userID, channelID)
}

// UpdateScheduled changes a pending scheduled message with fn (see db.UpdateScheduled).
func (s *Store) UpdateScheduled(userID, id string, fn func(sm *models.ScheduledMessage) error) (*models.ScheduledMessage, error) {
	return s.db.UpdateScheduled(userID, id, time.Now(), ScheduledClaimTTL, func(sm *models.ScheduledMessage) error {
		if err := fn(sm); err != nil {
			return err
		}
		sm.SendAt = sm.SendAt.UTC()
		sm.UpdatedAt = time.Now().UTC()
		return nil
	})
}

// DeleteScheduled cancels a pending scheduled message and returns it.
func (s *Store) DeleteScheduled(userID, id string) (*models.ScheduledMessage, error) {
	return s.db.DeleteScheduled(userID, id, time.Now(), ScheduledClaimTTL)
}

// FinishScheduled removes a scheduled message the caller has sent or dropped.
func (s *Store) FinishScheduled(userID, id string) error { return s.db.FinishScheduled(userID, id) }

// ClaimScheduled takes a scheduled message for sending (see db.ClaimScheduled). ErrScheduledBusy means someone else has
// it.
func (s *Store) ClaimScheduled(userID, id string, now time.Time, onlyDue bool) (*models.ScheduledMessage, error) {
	return s.db.ClaimScheduled(userID, id, now, ScheduledClaimTTL, onlyDue, NewMessageID)
}

// DueScheduled lists up to limit scheduled messages due at now that nobody is sending, as (user id, id) pairs.
func (s *Store) DueScheduled(now time.Time, limit int) ([][2]string, error) {
	return s.db.DueScheduled(now, ScheduledClaimTTL, limit)
}

// DeleteUserScheduled removes all the scheduled messages of a user.
func (s *Store) DeleteUserScheduled(userID string) error { return s.db.DeleteUserScheduled(userID) }

// IsScheduledNotFound reports whether err means the scheduled message does not exist.
func IsScheduledNotFound(err error) bool { return errors.Is(err, db.ErrNotFound) }

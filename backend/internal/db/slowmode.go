package db

import (
	"encoding/binary"
	"errors"
	"time"

	"cove/backend/internal/db/engine"
)

// Slow mode keeps one key per (channel, member): slow:{channel}:{user}, the time of the member's last message there
// as 8 bytes of unix milliseconds. Checking and taking the slot is one read-modify-write transaction, so the rule
// holds between the servers of a cluster that share the database, and two messages sent at the same instant cannot
// both pass.

const prefixSlowMode = "slow:"

func slowModeKey(channelID, userID string) string { return prefixSlowMode + channelID + ":" + userID }

// TakeSlowModeSlot lets the member send now unless they sent less than interval ago, in which case it returns how
// long they still have to wait (and changes nothing). Otherwise it records now as their last send and returns the
// previous record (zero time when there was none), which ReleaseSlowModeSlot can restore if the message then fails to
// be stored.
func (d *DB) TakeSlowModeSlot(channelID, userID string, now time.Time, interval time.Duration) (wait time.Duration, prev time.Time, err error) {
	key := []byte(slowModeKey(channelID, userID))
	err = d.eng.Update(func(txn engine.Txn) error {
		wait, prev = 0, time.Time{}
		switch val, gerr := txn.Get(key); {
		case gerr == nil:
			if len(val) == 8 {
				prev = time.UnixMilli(int64(binary.BigEndian.Uint64(val)))
			}
		case !errors.Is(gerr, engine.ErrNotFound):
			return gerr
		}
		if !prev.IsZero() {
			if left := interval - now.Sub(prev); left > 0 {
				wait = left
				return nil
			}
		}
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], uint64(now.UnixMilli()))
		return txn.Set(key, buf[:])
	})
	return wait, prev, err
}

// ReleaseSlowModeSlot undoes TakeSlowModeSlot when the message was not stored: it puts prev back, but only if the
// slot still holds the time it took (a later message of the same member keeps its own record).
func (d *DB) ReleaseSlowModeSlot(channelID, userID string, taken, prev time.Time) error {
	key := []byte(slowModeKey(channelID, userID))
	return d.eng.Update(func(txn engine.Txn) error {
		val, err := txn.Get(key)
		if errors.Is(err, engine.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if len(val) != 8 || int64(binary.BigEndian.Uint64(val)) != taken.UnixMilli() {
			return nil
		}
		if prev.IsZero() {
			return txn.Delete(key)
		}
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], uint64(prev.UnixMilli()))
		return txn.Set(key, buf[:])
	})
}

// SlowModeLast returns the member's last send time in the channel (zero when none is recorded).
func (d *DB) SlowModeLast(channelID, userID string) (time.Time, error) {
	val, err := d.eng.Get([]byte(slowModeKey(channelID, userID)))
	if errors.Is(err, engine.ErrNotFound) || (err == nil && len(val) != 8) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(int64(binary.BigEndian.Uint64(val))), nil
}

// slowModePrefix is the prefix of all the slow mode keys of a channel, for its deletion.
func slowModePrefix(channelID string) []byte { return []byte(prefixSlowMode + channelID + ":") }

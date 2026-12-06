package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Scheduled messages (see models.ScheduledMessage) are stored under two kinds of key:
//
//	sm:{user_id}:{id}                       the record (JSON), one per pending message
//	smd:{send_at unix ms, 20 digits}:{id}   the due index: value is the author's user id
//
// Listing a user's messages and counting them against the cap scan the first kind (at most the cap, so a few
// dozen small records); the sender scans the second, which is ordered by time, up to "now". A record and its index
// entry are always written in one transaction. Claiming a message (a sender taking it to send) is a read-modify-write
// of the record in one transaction too, so with several senders racing (a cluster during a leader change, or
// "send now" against the timer) exactly one gets it; the record is deleted only after the message was stored.

const (
	prefixScheduled    = "sm:"
	prefixScheduledDue = "smd:"
)

var (
	// ErrScheduledLimit means the user already has the most scheduled messages allowed.
	ErrScheduledLimit = errors.New("db: too many scheduled messages")
	// ErrScheduledBusy means a sender is already sending the message, so it can no longer be changed or sent again.
	ErrScheduledBusy = errors.New("db: scheduled message is being sent")
)

func scheduledKey(userID, id string) string { return prefixScheduled + userID + ":" + id }

func scheduledDueKey(at time.Time, id string) string {
	return fmt.Sprintf("%s%020d:%s", prefixScheduledDue, at.UTC().UnixMilli(), id)
}

func readScheduled(txn engine.Txn, userID, id string) (*models.ScheduledMessage, error) {
	val, err := txn.Get([]byte(scheduledKey(userID, id)))
	if err != nil {
		return nil, err
	}
	var sm models.ScheduledMessage
	if err := json.Unmarshal(val, &sm); err != nil {
		return nil, err
	}
	return &sm, nil
}

func writeScheduled(txn engine.Txn, sm *models.ScheduledMessage) error {
	data, err := json.Marshal(sm)
	if err != nil {
		return err
	}
	if err := txn.Set([]byte(scheduledKey(sm.UserID, sm.ID)), data); err != nil {
		return err
	}
	return txn.Set([]byte(scheduledDueKey(sm.SendAt, sm.ID)), []byte(sm.UserID))
}

func deleteScheduledTxn(txn engine.Txn, sm *models.ScheduledMessage) error {
	if err := txn.Delete([]byte(scheduledKey(sm.UserID, sm.ID))); err != nil {
		return err
	}
	return txn.Delete([]byte(scheduledDueKey(sm.SendAt, sm.ID)))
}

// CreateScheduled stores a new scheduled message unless the user already has limit of them.
func (d *DB) CreateScheduled(sm *models.ScheduledMessage, limit int) error {
	return d.eng.Update(func(txn engine.Txn) error {
		n := 0
		err := txn.Scan([]byte(prefixScheduled+sm.UserID+":"), engine.ScanOpts{KeysOnly: true}, func(_, _ []byte) error {
			n++
			return nil
		})
		if err != nil {
			return err
		}
		if n >= limit {
			return ErrScheduledLimit
		}
		return writeScheduled(txn, sm)
	})
}

// GetScheduled returns one of the user's scheduled messages, or ErrNotFound.
func (d *DB) GetScheduled(userID, id string) (*models.ScheduledMessage, error) {
	var sm models.ScheduledMessage
	if err := d.get(scheduledKey(userID, id), &sm); err != nil {
		return nil, err
	}
	return &sm, nil
}

// ListScheduled returns the user's scheduled messages, soonest first, optionally only those of one channel.
func (d *DB) ListScheduled(userID, channelID string) ([]*models.ScheduledMessage, error) {
	all, err := listAs[models.ScheduledMessage](d.eng, prefixScheduled+userID+":")
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, sm := range all {
		if channelID == "" || sm.ChannelID == channelID {
			out = append(out, sm)
		}
	}
	slices.SortFunc(out, func(a, b *models.ScheduledMessage) int {
		if c := a.SendAt.Compare(b.SendAt); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

// UpdateScheduled applies fn to a scheduled message in one transaction and stores the result, moving its due index
// entry when SendAt changed. fn returning an error aborts the change. A message a sender is sending right now is
// ErrScheduledBusy: it is on its way out, so the edit cannot be honoured.
func (d *DB) UpdateScheduled(userID, id string, now time.Time, claimTTL time.Duration, fn func(sm *models.ScheduledMessage) error) (*models.ScheduledMessage, error) {
	var out *models.ScheduledMessage
	err := d.eng.Update(func(txn engine.Txn) error {
		sm, err := readScheduled(txn, userID, id)
		if err != nil {
			return err
		}
		if claimedNow(sm, now, claimTTL) {
			return ErrScheduledBusy
		}
		oldAt := sm.SendAt
		if err := fn(sm); err != nil {
			return err
		}
		if !sm.SendAt.Equal(oldAt) {
			if err := txn.Delete([]byte(scheduledDueKey(oldAt, sm.ID))); err != nil {
				return err
			}
		}
		out = sm
		return writeScheduled(txn, sm)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteScheduled removes a scheduled message and returns it. A message a sender is sending right now is
// ErrScheduledBusy.
func (d *DB) DeleteScheduled(userID, id string, now time.Time, claimTTL time.Duration) (*models.ScheduledMessage, error) {
	var out *models.ScheduledMessage
	err := d.eng.Update(func(txn engine.Txn) error {
		sm, err := readScheduled(txn, userID, id)
		if err != nil {
			return err
		}
		if claimedNow(sm, now, claimTTL) {
			return ErrScheduledBusy
		}
		out = sm
		return deleteScheduledTxn(txn, sm)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FinishScheduled removes a scheduled message once it was sent or dropped. Unlike DeleteScheduled it ignores a claim:
// it is called by the sender that holds it. A missing message is not an error.
func (d *DB) FinishScheduled(userID, id string) error {
	return d.eng.Update(func(txn engine.Txn) error {
		sm, err := readScheduled(txn, userID, id)
		if errors.Is(err, engine.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return deleteScheduledTxn(txn, sm)
	})
}

func claimedNow(sm *models.ScheduledMessage, now time.Time, ttl time.Duration) bool {
	return !sm.ClaimedAt.IsZero() && now.Sub(sm.ClaimedAt) < ttl
}

// ClaimScheduled takes one message for sending: it stamps ClaimedAt, counts the attempt and fixes the id the sent
// message will have (newID is called only the first time, so a retry reuses it). Only one caller can hold a claim at
// a time: a message claimed less than claimTTL ago is ErrScheduledBusy. With onlyDue the message must also be due at
// now (the timer); without it any pending message can be claimed ("send now").
func (d *DB) ClaimScheduled(userID, id string, now time.Time, claimTTL time.Duration, onlyDue bool, newID func() string) (*models.ScheduledMessage, error) {
	var out *models.ScheduledMessage
	err := d.eng.Update(func(txn engine.Txn) error {
		sm, err := readScheduled(txn, userID, id)
		if err != nil {
			return err
		}
		if onlyDue && sm.SendAt.After(now) {
			return ErrNotFound
		}
		if claimedNow(sm, now, claimTTL) {
			return ErrScheduledBusy
		}
		if sm.MessageID == "" {
			sm.MessageID = newID()
		}
		sm.ClaimedAt = now.UTC()
		sm.Attempts++
		out = sm
		return writeScheduled(txn, sm)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DueScheduled lists up to limit messages due at now (oldest first) as (user id, message id) pairs. Index entries
// whose record is gone are removed on the way. Messages claimed within claimTTL are skipped: someone is sending them.
func (d *DB) DueScheduled(now time.Time, claimTTL time.Duration, limit int) ([][2]string, error) {
	type due struct{ key, user, id string }
	var found []due
	end := scheduledDueKey(now, "\xff")
	err := d.eng.Scan([]byte(prefixScheduledDue), engine.ScanOpts{Limit: limit * 4}, func(k, v []byte) error {
		if string(k) > end {
			return engine.ErrStopScan
		}
		found = append(found, due{key: string(k), user: string(v), id: string(k[len(prefixScheduledDue)+21:])})
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out [][2]string
	for _, f := range found {
		if len(out) >= limit {
			break
		}
		sm, err := d.GetScheduled(f.user, f.id)
		switch {
		case errors.Is(err, ErrNotFound):
			_ = d.eng.Delete([]byte(f.key)) // stale index entry
			continue
		case err != nil:
			return nil, err
		}
		if scheduledDueKey(sm.SendAt, sm.ID) != f.key || claimedNow(sm, now, claimTTL) {
			continue
		}
		out = append(out, [2]string{f.user, f.id})
	}
	return out, nil
}

// DeleteUserScheduled removes every scheduled message of a user (an account being deleted).
func (d *DB) DeleteUserScheduled(userID string) error {
	list, err := d.ListScheduled(userID, "")
	if err != nil {
		return err
	}
	for _, sm := range list {
		if err := d.FinishScheduled(sm.UserID, sm.ID); err != nil {
			return err
		}
	}
	return nil
}

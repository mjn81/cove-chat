package db

import (
	"encoding/json"
	"errors"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Drafts (see models.Draft) are stored as dr:{user_id}:{channel_id}, one record (JSON) per user and chat, so a
// user's drafts are one prefix scan and counting them against the cap is a keys-only scan of at most that many keys.

const prefixDraft = "dr:"

// ErrDraftLimit means the user already has the most drafts allowed.
var ErrDraftLimit = errors.New("db: too many drafts")

func draftKey(userID, channelID string) string { return prefixDraft + userID + ":" + channelID }

// PutDraft stores the user's draft for a chat when it is not older than the one there (last writer wins on
// UpdatedAt; an equal time replaces too, so a retry is harmless). It returns the draft that is stored afterwards and
// whether dr was written: a stale write leaves the stored one untouched and returns it. A new draft beyond limit is
// ErrDraftLimit.
func (d *DB) PutDraft(dr *models.Draft, limit int) (stored *models.Draft, written bool, err error) {
	err = d.eng.Update(func(txn engine.Txn) error {
		stored, written = nil, false // the transaction may be retried
		key := []byte(draftKey(dr.UserID, dr.ChannelID))
		val, gerr := txn.Get(key)
		switch {
		case gerr == nil:
			var cur models.Draft
			if err := json.Unmarshal(val, &cur); err == nil && cur.UpdatedAt.After(dr.UpdatedAt) {
				stored = &cur
				return nil
			}
		case errors.Is(gerr, engine.ErrNotFound):
			n := 0
			if err := txn.Scan([]byte(prefixDraft+dr.UserID+":"), engine.ScanOpts{KeysOnly: true}, func(_, _ []byte) error {
				n++
				return nil
			}); err != nil {
				return err
			}
			if n >= limit {
				return ErrDraftLimit
			}
		default:
			return gerr
		}
		data, merr := json.Marshal(dr)
		if merr != nil {
			return merr
		}
		stored, written = dr, true
		return txn.Set(key, data)
	})
	if err != nil {
		return nil, false, err
	}
	return stored, written, nil
}

// ListDrafts returns the user's drafts.
func (d *DB) ListDrafts(userID string) ([]*models.Draft, error) {
	return listAs[models.Draft](d.eng, prefixDraft+userID+":")
}

// DeleteDraft removes the user's draft for a chat and reports whether there was one.
func (d *DB) DeleteDraft(userID, channelID string) (bool, error) {
	existed := false
	err := d.eng.Update(func(txn engine.Txn) error {
		existed = false
		key := []byte(draftKey(userID, channelID))
		if _, err := txn.Get(key); err != nil {
			if errors.Is(err, engine.ErrNotFound) {
				return nil
			}
			return err
		}
		existed = true
		return txn.Delete(key)
	})
	return existed, err
}

// DeleteUserDrafts removes every draft of a user (an account being deleted).
func (d *DB) DeleteUserDrafts(userID string) error {
	list, err := d.ListDrafts(userID)
	if err != nil {
		return err
	}
	for _, dr := range list {
		if err := d.eng.Delete([]byte(draftKey(userID, dr.ChannelID))); err != nil {
			return err
		}
	}
	return nil
}

package db

import (
	"encoding/json"
	"errors"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// EnsureSavedChannel creates a user's "Saved Messages" chat unless it exists already, in ONE transaction, and returns
// the stored channel, the membership rows whose pin state changed (the new chat's own and every pinned chat it pushed down, for the caller to publish as channel_prefs) and whether this call created it. ch must carry the user's deterministic saved-chat ID; the
// caller prepares the key, so a call that finds the chat discards it. Racing callers see exactly one created=true:
// the engine retries a conflicting transaction, and the retry finds the chat.
//
// A new chat is pinned to the top of the user's list (every other pinned chat moves one place down) unless the user
// already has the maximum number of pinned chats, in which case it is simply not pinned. An existing chat is never
// touched again, so a user who unpinned it keeps it unpinned. If the channel row exists but the owner's membership
// does not (an interrupted earlier call), the membership is restored.
func (d *DB) EnsureSavedChannel(ch *models.Channel, now time.Time) (*models.Channel, []*models.UserChannel, bool, error) {
	var out *models.Channel
	var changed []*models.UserChannel
	created := false
	err := d.eng.Update(func(txn engine.Txn) error {
		out, created, changed = nil, false, nil
		raw, err := txn.Get([]byte(channelKey(ch.ID)))
		switch {
		case err == nil:
			var existing models.Channel
			if err := json.Unmarshal(raw, &existing); err != nil {
				return err
			}
			out = &existing
			if _, err := txn.Get([]byte(ucKey(ch.CreatorID, ch.ID))); err == nil {
				return nil
			} else if !errors.Is(err, engine.ErrNotFound) {
				return err
			}
		case errors.Is(err, engine.ErrNotFound):
			data, merr := json.Marshal(ch)
			if merr != nil {
				return merr
			}
			if err := txn.Set([]byte(channelKey(ch.ID)), data); err != nil {
				return err
			}
			out, created = ch, true
		default:
			return err
		}

		uc := &models.UserChannel{
			UserID: ch.CreatorID, ChannelID: ch.ID, Role: models.RoleOwner, Status: models.StatusActive, JoinedAt: now,
		}
		pins, err := pinnedRows(txn, ch.CreatorID, ch.ID)
		if err != nil {
			return err
		}
		if len(pins) < models.MaxPinnedChats {
			for _, p := range pins {
				p.UserID = ch.CreatorID
				p.PinOrder++
				changed = append(changed, p)
				pd, err := json.Marshal(p)
				if err != nil {
					return err
				}
				if err := txn.Set([]byte(ucKey(ch.CreatorID, p.ChannelID)), pd); err != nil {
					return err
				}
			}
			uc.Pinned, uc.PinOrder = true, 1
		}
		data, err := json.Marshal(uc)
		if err != nil {
			return err
		}
		if err := txn.Set([]byte(ucKey(uc.UserID, uc.ChannelID)), data); err != nil {
			return err
		}
		changed = append(changed, uc)
		if err := indexMember(txn, uc); err != nil {
			return err
		}
		return indexArchived(txn, uc)
	})
	if err != nil {
		return nil, nil, false, err
	}
	return out, changed, created, nil
}

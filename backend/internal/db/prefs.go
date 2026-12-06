package db

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Per-user chat preferences (mute, pin, archive) live on the uc row itself, so they work the same on every engine and
// for mirrored (federated) channels, whose members all have a local uc row. The archive flag also has a small index,
//
//	ar:{channel_id}:{user_id}   "1"   one entry per ARCHIVED active membership
//
// so a new message finds the members whose archived chat it should bring back with one prefix scan that is empty for
// almost every channel, instead of reading every member's row on every message. Like the cm: entry it is written in
// the same transaction as the uc row (SetUserChannel / ApplyChannelPrefs / DeleteUserChannel), so they cannot disagree.

var (
	// ErrPinLimit means pinning would pass models.MaxPinnedChats.
	ErrPinLimit = errors.New("db: too many pinned chats")
	// ErrPinInvalid means the pin request makes no sense: an order for a chat that is not pinned, a pinned archived
	// chat, or an order below 1.
	ErrPinInvalid = errors.New("db: invalid pin request")
)

func archivedKey(channelID, userID string) string {
	return prefixArchived + channelID + ":" + userID
}

// indexArchived makes the ar entry for uc match the row: present exactly when the membership is active and archived.
func indexArchived(txn engine.Txn, uc *models.UserChannel) error {
	if uc.Status == models.StatusActive && uc.Archived {
		return txn.Set([]byte(archivedKey(uc.ChannelID, uc.UserID)), []byte("1"))
	}
	return txn.Delete([]byte(archivedKey(uc.ChannelID, uc.UserID)))
}

// PrefsPatch is a partial change of one user's preferences for one channel; a nil / false field is left alone.
type PrefsPatch struct {
	// SetMute applies MutedUntil (a zero time unmutes).
	SetMute    bool
	MutedUntil time.Time
	Pinned     *bool
	PinOrder   *int
	Archived   *bool
}

// pinnedRows returns the user's active pinned memberships other than skipChannel, in the order they are shown.
func pinnedRows(r engine.Reader, userID, skipChannel string) ([]*models.UserChannel, error) {
	var out []*models.UserChannel
	err := scanAs(r, prefixUserChannel+userID+":", engine.ScanOpts{}, func(_ string, uc *models.UserChannel) (bool, error) {
		if uc.Status == models.StatusActive && uc.Pinned && uc.ChannelID != skipChannel {
			out = append(out, uc)
		}
		return true, nil
	})
	sortPins(out)
	return out, err
}

func sortPins(rows []*models.UserChannel) {
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].PinOrder != rows[j].PinOrder {
			return rows[i].PinOrder < rows[j].PinOrder
		}
		return rows[i].ChannelID < rows[j].ChannelID
	})
}

// ApplyChannelPrefs applies p to the user's membership of the channel in one transaction and returns the new row.
// A missing or inactive membership is ErrNotFound. Archiving a pinned chat unpins it; pinning an archived chat is
// ErrPinInvalid; the 11th pin is ErrPinLimit. A chat pinned without an order goes to the end of the pinned ones.
func (d *DB) ApplyChannelPrefs(userID, channelID string, p PrefsPatch) (*models.UserChannel, error) {
	var out models.UserChannel
	err := d.eng.Update(func(txn engine.Txn) error {
		out = models.UserChannel{}
		val, err := txn.Get([]byte(ucKey(userID, channelID)))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(val, &out); err != nil {
			return err
		}
		out.UserID, out.ChannelID = userID, channelID
		if out.Status != models.StatusActive {
			return engine.ErrNotFound
		}
		if p.SetMute {
			out.MutedUntil = p.MutedUntil
		}
		if p.Archived != nil {
			out.Archived = *p.Archived
			if out.Archived {
				out.Pinned, out.PinOrder = false, 0
			}
		}
		if p.Pinned != nil {
			if *p.Pinned {
				if out.Archived {
					return ErrPinInvalid
				}
				if !out.Pinned {
					others, err := pinnedRows(txn, userID, channelID)
					if err != nil {
						return err
					}
					if len(others) >= models.MaxPinnedChats {
						return ErrPinLimit
					}
					out.Pinned = true
					out.PinOrder = 1
					if n := len(others); n > 0 {
						out.PinOrder = others[n-1].PinOrder + 1
					}
				}
			} else {
				out.Pinned, out.PinOrder = false, 0
			}
		}
		if p.PinOrder != nil {
			if !out.Pinned || *p.PinOrder < 1 {
				return ErrPinInvalid
			}
			out.PinOrder = *p.PinOrder
		}
		data, err := json.Marshal(&out)
		if err != nil {
			return err
		}
		if err := txn.Set([]byte(ucKey(userID, channelID)), data); err != nil {
			return err
		}
		return indexArchived(txn, &out)
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ReorderPins puts the listed pinned chats in the given order (1, 2, ...), ahead of any pinned chat that is not
// listed, which keeps its relative order after them. It returns the rows whose order changed. An id that is not one
// of the user's pinned chats is ErrPinInvalid.
func (d *DB) ReorderPins(userID string, channelIDs []string) ([]*models.UserChannel, error) {
	var changed []*models.UserChannel
	err := d.eng.Update(func(txn engine.Txn) error {
		changed = nil
		rows, err := pinnedRows(txn, userID, "")
		if err != nil {
			return err
		}
		byID := make(map[string]*models.UserChannel, len(rows))
		for _, r := range rows {
			byID[r.ChannelID] = r
		}
		ordered := make([]*models.UserChannel, 0, len(rows))
		seen := make(map[string]bool, len(channelIDs))
		for _, id := range channelIDs {
			r, ok := byID[id]
			if !ok || seen[id] {
				return ErrPinInvalid
			}
			seen[id] = true
			ordered = append(ordered, r)
		}
		for _, r := range rows {
			if !seen[r.ChannelID] {
				ordered = append(ordered, r)
			}
		}
		for i, r := range ordered {
			if r.PinOrder == i+1 {
				continue
			}
			r.PinOrder = i + 1
			r.UserID = userID
			data, err := json.Marshal(r)
			if err != nil {
				return err
			}
			if err := txn.Set([]byte(ucKey(userID, r.ChannelID)), data); err != nil {
				return err
			}
			changed = append(changed, r)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return changed, nil
}

// UnarchiveOnMessage brings back, for every member who archived this channel and has not muted it at `now`, the
// archived chat (a new message in a muted archived chat leaves it archived). It returns the users it changed so the
// caller can tell their devices.
func (d *DB) UnarchiveOnMessage(channelID string, now time.Time) ([]string, error) {
	prefix := archivedKey(channelID, "")
	var users []string
	if err := d.eng.Scan([]byte(prefix), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
		users = append(users, strings.TrimPrefix(string(k), prefix))
		return nil
	}); err != nil {
		return nil, err
	}
	var changed []string
	for _, uid := range users {
		var did bool
		err := d.eng.Update(func(txn engine.Txn) error {
			did = false
			val, err := txn.Get([]byte(ucKey(uid, channelID)))
			if errors.Is(err, engine.ErrNotFound) {
				return txn.Delete([]byte(archivedKey(channelID, uid))) // stale entry
			}
			if err != nil {
				return err
			}
			var uc models.UserChannel
			if err := json.Unmarshal(val, &uc); err != nil {
				return err
			}
			uc.UserID, uc.ChannelID = uid, channelID
			if !uc.Archived || uc.IsMuted(now) {
				return nil
			}
			uc.Archived = false
			data, err := json.Marshal(&uc)
			if err != nil {
				return err
			}
			if err := txn.Set([]byte(ucKey(uid, channelID)), data); err != nil {
				return err
			}
			did = true
			return indexArchived(txn, &uc)
		})
		if err != nil {
			return changed, err
		}
		if did {
			changed = append(changed, uid)
		}
	}
	return changed, nil
}

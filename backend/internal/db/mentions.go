package db

import (
	"encoding/json"
	"errors"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Unread mention counters live on the membership row (models.UserChannel.UnreadMentions), next to LastReadAt, so
// they work the same on every engine and for mirrored channels. A new message raises the counter of the members it
// mentions (AddUnreadMentions); a read receipt resets it (UpdateUserChannelReadTime).

// mentionChunk is how many membership rows one AddUnreadMentions transaction updates: big enough that an @everyone
// in a channel of thousands costs tens of commits, small enough to stay far below Badger's transaction size limit.
const mentionChunk = 100

// AddUnreadMentions raises the unread mention counter of each listed user's ACTIVE membership of the channel by one
// and returns the updated rows. Users without an active membership are skipped. The rows are updated in chunks of
// mentionChunk per transaction. A chunk that conflicts with a concurrent write (a read receipt resetting a counter,
// a preference change) is retried by the engine and re-reads its rows, so no concurrent change is overwritten.
//
// sentAt is when the mentioning message was sent. Counting is asynchronous, so a member can read the chat before the
// count of an earlier message runs; that message is already read (sentAt is not after LastReadAt) and is skipped,
// inside the same transaction that reads LastReadAt, so a late count never resurrects the badge. A zero sentAt
// counts unconditionally.
func (d *DB) AddUnreadMentions(channelID string, userIDs []string, sentAt time.Time) ([]*models.UserChannel, error) {
	out := make([]*models.UserChannel, 0, len(userIDs))
	for from := 0; from < len(userIDs); from += mentionChunk {
		chunk := userIDs[from:min(from+mentionChunk, len(userIDs))]
		var rows []*models.UserChannel
		err := d.eng.Update(func(txn engine.Txn) error {
			rows = rows[:0] // a retried attempt starts over
			for _, uid := range chunk {
				key := []byte(ucKey(uid, channelID))
				val, err := txn.Get(key)
				if errors.Is(err, engine.ErrNotFound) {
					continue
				}
				if err != nil {
					return err
				}
				var uc models.UserChannel
				if err := json.Unmarshal(val, &uc); err != nil {
					return err
				}
				if uc.Status != models.StatusActive {
					continue
				}
				if !sentAt.IsZero() && !sentAt.After(uc.LastReadAt) {
					continue // read already
				}
				uc.UnreadMentions++
				data, err := json.Marshal(&uc)
				if err != nil {
					return err
				}
				if err := txn.Set(key, data); err != nil {
					return err
				}
				uc.UserID, uc.ChannelID = uid, channelID
				rows = append(rows, &uc)
			}
			return nil
		})
		if err != nil {
			return out, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// MentionScanLimit is how many of a channel's newest messages ListMentions looks through.
const MentionScanLimit = 5000

// ListMentions returns the ids of up to limit of the newest messages in the channel that mention the user (and were
// not sent by them), newest first. Looking only at the newest MentionScanLimit messages keeps it cheap.
func (d *DB) ListMentions(channelID, userID string, limit int) ([]string, error) {
	var ids []string
	if limit <= 0 {
		return ids, nil
	}
	scanned := 0
	before := ""
	for scanned < MentionScanLimit {
		page, err := d.ListMessages(channelID, before, 200)
		if err != nil {
			return ids, err
		}
		if len(page) == 0 {
			break
		}
		for _, m := range page {
			if m.SenderID != userID && m.MentionsUser(userID) {
				ids = append(ids, m.ID)
				if len(ids) >= limit {
					return ids, nil
				}
			}
		}
		scanned += len(page)
		before = page[len(page)-1].ID
	}
	return ids, nil
}

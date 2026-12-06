package db

import (
	"errors"

	"cove/backend/internal/models"
)

// Unread mention counters live on the membership row (models.UserChannel.UnreadMentions), next to LastReadAt, so
// they work the same on every engine and for mirrored channels. A new message raises the counter of the members it
// mentions (AddUnreadMentions); a read receipt resets it (UpdateUserChannelReadTime).

// AddUnreadMentions raises the unread mention counter of each listed user's ACTIVE membership of the channel by one
// and returns the updated rows. Users without an active membership are skipped. Each row is updated in its own
// transaction, so a concurrent read receipt or preference change is never overwritten.
func (d *DB) AddUnreadMentions(channelID string, userIDs []string) ([]*models.UserChannel, error) {
	var out []*models.UserChannel
	for _, uid := range userIDs {
		var uc models.UserChannel
		err := d.update(ucKey(uid, channelID), &uc, func() error {
			if uc.Status != models.StatusActive {
				return ErrNotFound
			}
			uc.UnreadMentions++
			return nil
		})
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return out, err
		}
		uc.UserID, uc.ChannelID = uid, channelID
		row := uc
		out = append(out, &row)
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

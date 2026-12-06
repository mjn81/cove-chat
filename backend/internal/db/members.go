package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// The members-by-channel index.
//
//	uc:{user_id}:{channel_id}   models.UserChannel   the membership row, the source of truth
//	cm:{channel_id}:{user_id}   memberEntry          one entry per ACTIVE member, so a channel's members are one prefix scan
//
// Every write of a uc row goes through SetUserChannel / DeleteUserChannel, which update the cm entry in the SAME
// transaction, so the two never disagree: an entry exists exactly when the row is active, and it is rebuilt from that
// same row value. The entry carries what a member list needs (role, joined-at) and nothing that changes often:
// read receipts and "clear history" rewrite only the uc row's own fields, so the index would otherwise need a second
// write for every receipt. A list of members therefore costs one scan of one channel's entries, with no second read
// per member, which matters most on PostgreSQL where every read is a round trip.
const (
	prefixChannelMember = "cm:"
	// keyMemberIndexBuilt marks that every uc row was indexed. Absent on a database written before the index existed.
	keyMemberIndexBuilt = "sys:member_index"
)

func memberKey(channelID, userID string) string {
	return prefixChannelMember + channelID + ":" + userID
}

func memberPrefix(channelID string) string { return prefixChannelMember + channelID + ":" }

// memberEntry is the value of a cm: key.
type memberEntry struct {
	UserID   string    `json:"user_id"`
	Role     int       `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// indexMember makes the cm entry for uc match the row: present and current when the member is active, absent otherwise.
func indexMember(txn engine.Txn, uc *models.UserChannel) error {
	if uc.Status != models.StatusActive {
		return txn.Delete([]byte(memberKey(uc.ChannelID, uc.UserID)))
	}
	data, err := json.Marshal(memberEntry{UserID: uc.UserID, Role: uc.Role, JoinedAt: uc.JoinedAt})
	if err != nil {
		return err
	}
	return txn.Set([]byte(memberKey(uc.ChannelID, uc.UserID)), data)
}

// ListChannelMembers returns the ACTIVE members of a channel from the members index: one prefix scan of that channel
// only. The returned rows carry the user, channel, role, status and join time; the per-user fields that change on
// their own (LastReadAt, ClearedAt, KeepListed, mute, pin, archive) are not part of the index, read them with GetUserChannel.
func (d *DB) ListChannelMembers(channelID string) ([]*models.UserChannel, error) {
	var members []*models.UserChannel
	err := scanAs(d.eng, memberPrefix(channelID), engine.ScanOpts{}, func(_ string, e *memberEntry) (bool, error) {
		members = append(members, &models.UserChannel{
			UserID: e.UserID, ChannelID: channelID, Role: e.Role, Status: models.StatusActive, JoinedAt: e.JoinedAt,
		})
		return true, nil
	})
	return members, err
}

// EnsureMemberIndex builds the members index of a database written before it existed, once. It is safe to call on
// every start, from several servers at once, and to interrupt: the marker is written last, each batch is its own
// transaction that re-reads the row it indexes, and a repeated run only repeats idempotent writes.
func (d *DB) EnsureMemberIndex() error {
	if _, err := d.eng.Get([]byte(keyMemberIndexBuilt)); err == nil {
		return nil
	} else if !errors.Is(err, engine.ErrNotFound) {
		return err
	}
	return d.RebuildMemberIndex()
}

// RebuildMemberIndex re-derives every cm entry from the uc rows (also dropping entries whose row is gone or not
// active) and then sets the marker. Restoring a backup calls it, since the backup may predate the index.
func (d *DB) RebuildMemberIndex() error {
	// The pairs to look at: every membership row and every existing entry. Only keys are read here; each pair is
	// re-read inside the transaction that fixes it, so a concurrent change is never overwritten with a stale value.
	type pair struct{ uid, cid string }
	seen := make(map[pair]struct{})
	var pairs []pair
	add := func(uid, cid string) {
		p := pair{uid, cid}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			pairs = append(pairs, p)
		}
	}
	keys := engine.ScanOpts{KeysOnly: true}
	if err := d.eng.Scan([]byte(prefixUserChannel), keys, func(k, _ []byte) error {
		if uid, cid, ok := strings.Cut(strings.TrimPrefix(string(k), prefixUserChannel), ":"); ok {
			add(uid, cid)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("db: index members: %w", err)
	}
	if err := d.eng.Scan([]byte(prefixChannelMember), keys, func(k, _ []byte) error {
		if cid, uid, ok := strings.Cut(strings.TrimPrefix(string(k), prefixChannelMember), ":"); ok {
			add(uid, cid)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("db: index members: %w", err)
	}

	if err := d.eng.Scan([]byte(prefixArchived), keys, func(k, _ []byte) error {
		if cid, uid, ok := strings.Cut(strings.TrimPrefix(string(k), prefixArchived), ":"); ok {
			add(uid, cid)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("db: index members: %w", err)
	}

	const batch = 200
	for start := 0; start < len(pairs); start += batch {
		part := pairs[start:min(start+batch, len(pairs))]
		err := d.eng.Update(func(txn engine.Txn) error {
			for _, p := range part {
				val, err := txn.Get([]byte(ucKey(p.uid, p.cid)))
				if errors.Is(err, engine.ErrNotFound) {
					if err := txn.Delete([]byte(memberKey(p.cid, p.uid))); err != nil {
						return err
					}
					if err := txn.Delete([]byte(archivedKey(p.cid, p.uid))); err != nil {
						return err
					}
					continue
				}
				if err != nil {
					return err
				}
				var uc models.UserChannel
				if err := json.Unmarshal(val, &uc); err != nil {
					return err
				}
				uc.UserID, uc.ChannelID = p.uid, p.cid
				if err := indexMember(txn, &uc); err != nil {
					return err
				}
				if err := indexArchived(txn, &uc); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("db: index members: %w", err)
		}
	}
	return d.set(keyMemberIndexBuilt, time.Now().UTC())
}

// ListBotIDs returns the id of every bot, from the keys alone (bots are few and their records are not read). A bot
// is created and deleted through the database, so on a cluster every node sees the same answer.
func (d *DB) ListBotIDs() ([]string, error) {
	var ids []string
	err := d.eng.Scan([]byte(prefixBot), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
		ids = append(ids, strings.TrimPrefix(string(k), prefixBot))
		return nil
	})
	return ids, err
}

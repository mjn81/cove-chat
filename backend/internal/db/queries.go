package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"cove/backend/internal/models"
	"github.com/segmentio/ksuid"

	"cove/backend/internal/db/engine"
)

// ============================================================
//  Users
// ============================================================

// SetUser writes a User record to BadgerDB.
func (d *DB) SetUser(u *models.User) error {
	return d.set(userKey(u.ID), u)
}

// GetUser retrieves a User by ID.
func (d *DB) GetUser(id string) (*models.User, error) {
	var u models.User
	if err := d.get(userKey(id), &u); err != nil {
		return nil, err
	}
	return &u, nil
}

// ListUsers returns every user stored in the database.
// This is a full scan — add a username→id index if the user count grows large.
//
//	Channels
func (d *DB) ListUsers() ([]*models.User, error) {
	return listAs[models.User](d.eng, prefixUser)
}

// ============================================================
//  Channels
// ============================================================

// SetChannel writes a Channel record to BadgerDB.
func (d *DB) SetChannel(ch *models.Channel) error {
	return d.set(channelKey(ch.ID), ch)
}

// GetChannel retrieves a Channel by ID.
func (d *DB) GetChannel(id string) (*models.Channel, error) {
	var ch models.Channel
	if err := d.get(channelKey(id), &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// ListAllChannels scans and returns all channels in the database.
func (d *DB) ListAllChannels() ([]*models.Channel, error) {
	return listAs[models.Channel](d.eng, prefixChannel)
}

// DeleteChannel removes a Channel record from BadgerDB.
func (d *DB) DeleteChannel(id string) error {
	return d.delete(channelKey(id))
}

// SetUserChannel writes the junction index entry for a user↔channel mapping.
func (d *DB) SetUserChannel(uc *models.UserChannel) error {
	if uc.JoinedAt.IsZero() {
		uc.JoinedAt = time.Now().UTC()
	}
	data, err := json.Marshal(uc)
	if err != nil {
		return fmt.Errorf("db: marshal error for key %q: %w", ucKey(uc.UserID, uc.ChannelID), err)
	}
	// The members index entry changes in the same transaction, so the two cannot disagree (see members.go).
	return d.eng.Update(func(txn engine.Txn) error {
		if err := txn.Set([]byte(ucKey(uc.UserID, uc.ChannelID)), data); err != nil {
			return err
		}
		if err := indexMember(txn, uc); err != nil {
			return err
		}
		return indexArchived(txn, uc)
	})
}

// GetUserChannel retrieves a junction entry.
func (d *DB) GetUserChannel(userID, channelID string) (*models.UserChannel, error) {
	var uc models.UserChannel
	if err := d.get(ucKey(userID, channelID), &uc); err != nil {
		return nil, err
	}
	// Migration/Safety: Ensure IDs are set
	if uc.UserID == "" {
		uc.UserID = userID
	}
	if uc.ChannelID == "" {
		uc.ChannelID = channelID
	}
	return &uc, nil
}

// DeleteUserChannel removes the junction index entry for a user↔channel mapping.
func (d *DB) DeleteUserChannel(userID, channelID string) error {
	return d.eng.Update(func(txn engine.Txn) error {
		if err := txn.Delete([]byte(ucKey(userID, channelID))); err != nil {
			return err
		}
		if err := txn.Delete([]byte(archivedKey(channelID, userID))); err != nil {
			return err
		}
		return txn.Delete([]byte(memberKey(channelID, userID)))
	})
}

// UpdateUserChannelReadTime updates the last read timestamp for a user in a channel. It only ever touches an
// existing ACTIVE membership: creating one here would let any authenticated user join any channel just by
// sending a read receipt, so a missing or inactive membership is ErrNotFound.
func (d *DB) UpdateUserChannelReadTime(userID, channelID string, t time.Time) error {
	_, err := d.MarkUserChannelRead(userID, channelID, t)
	return err
}

// MarkUserChannelRead is UpdateUserChannelReadTime that also returns how many unread mentions the same transaction
// reset, so the caller knows (without racing a concurrent mention count) whether the member's devices need telling.
func (d *DB) MarkUserChannelRead(userID, channelID string, t time.Time) (resetMentions int, err error) {
	// One transaction, so a kick or a leave that lands in between is not undone by writing the old row back. Only
	// LastReadAt changes, which the members index does not carry.
	var uc models.UserChannel
	err = d.update(ucKey(userID, channelID), &uc, func() error {
		if uc.Status != models.StatusActive {
			return ErrNotFound
		}
		resetMentions = uc.UnreadMentions
		uc.LastReadAt = t
		uc.UnreadMentions = 0 // reading the chat reads its mentions too
		return nil
	})
	return resetMentions, err
}

// CountUnreadMessages counts how many messages in a channel are strictly newer than the user's LastReadAt.
func (d *DB) CountUnreadMessages(userID, channelID string) (int, error) {
	var uc models.UserChannel
	if err := d.get(ucKey(userID, channelID), &uc); err != nil {
		return 0, nil
	}
	return d.CountUnreadSince(userID, channelID, uc.LastReadAt)
}

// CountUnreadSince is CountUnreadMessages for a caller that already holds the membership: it takes the member's
// LastReadAt instead of reading the membership row again.
func (d *DB) CountUnreadSince(userID, channelID string, lastReadAt time.Time) (int, error) {
	uc := models.UserChannel{LastReadAt: lastReadAt}
	count := 0
	prefix := fmt.Sprintf("%s%s:", prefixMessage, channelID)

	// Optimize: Create a KSUID with the last read timestamp to seek directly
	// to unread messages. Since KSUIDs are K-Sortable, this will skip most
	// read messages.
	//
	// KSUIDs only carry SECOND-granularity timestamps; ordering among
	// KSUIDs from the same second is decided by their random payload. Using
	// NewRandomWithTime here (a random payload) meant the seek key could
	// sort *after* a real unread message minted in the same wall-clock
	// second as LastReadAt, silently skipping it and undercounting. Seeking
	// from one second earlier with the all-zero (minimum) payload guarantees
	// the seek key sorts at or before every KSUID from LastReadAt's second,
	// so no same-second message can be skipped; the SentAt.After() filter
	// below still excludes anything actually already read.
	var from []byte
	if !uc.LastReadAt.IsZero() {
		k, err := ksuid.FromParts(uc.LastReadAt.Add(-time.Second), make([]byte, 16))
		if err == nil {
			from = []byte(fmt.Sprintf("%s%s:%s", prefixMessage, channelID, k.String()))
		}
	}

	err := d.eng.Scan([]byte(prefix), engine.ScanOpts{From: from}, func(_, val []byte) error {
		var m models.Message
		if err := json.Unmarshal(val, &m); err != nil {
			return nil // an unreadable message is not counted
		}
		if m.SenderID == userID {
			return nil
		}
		if m.SentAt.After(uc.LastReadAt) {
			count++
		}
		return nil
	})
	return count, err
}

// ListUserChannels fetches all channels a user belongs to and is active in.
func (d *DB) ListUserChannels(userID string) ([]*models.Channel, error) {
	prefix := prefixUserChannel + userID + ":"
	var channels []*models.Channel

	err := d.eng.View(func(txn engine.Reader) error {
		return scanAs(txn, prefix, engine.ScanOpts{}, func(_ string, uc *models.UserChannel) (bool, error) {
			// Only return channels where the user is active
			if uc.Status != models.StatusActive {
				return true, nil
			}
			val, err := txn.Get([]byte(channelKey(uc.ChannelID)))
			if errors.Is(err, engine.ErrNotFound) {
				return true, nil // Orphan index
			}
			if err != nil {
				return false, err
			}
			var ch models.Channel
			if err := json.Unmarshal(val, &ch); err != nil {
				return false, err
			}
			channels = append(channels, &ch)
			return true, nil
		})
	})
	return channels, err
}

// ListActiveMemberships returns the user's ACTIVE junction entries in one prefix scan (no channel lookups), so
// callers can page and enrich lazily instead of loading every channel up front.
func (d *DB) ListActiveMemberships(userID string) ([]*models.UserChannel, error) {
	prefix := prefixUserChannel + userID + ":"
	var out []*models.UserChannel
	err := scanAs(d.eng, prefix, engine.ScanOpts{}, func(_ string, uc *models.UserChannel) (bool, error) {
		if uc.Status == models.StatusActive {
			if uc.UserID == "" {
				uc.UserID = userID
			}
			out = append(out, uc)
		}
		return true, nil
	})
	return out, err
}

// CountActiveMembersByChannel returns the number of active members of every channel from a single scan of the
// members index (keys only, no values read). It replaces one listing per channel when many counts are needed at once.
func (d *DB) CountActiveMembersByChannel() (map[string]int, error) {
	counts := make(map[string]int)
	err := d.eng.Scan([]byte(prefixChannelMember), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
		if cid, _, ok := strings.Cut(strings.TrimPrefix(string(k), prefixChannelMember), ":"); ok {
			counts[cid]++
		}
		return nil
	})
	return counts, err
}

// ============================================================
//  Messages
// ============================================================

// GetMessage retrieves a single message by its channel ID and its formatted ID string.
func (d *DB) GetMessage(channelID string, messageID string) (*models.Message, error) {
	key := fmt.Sprintf("%s%s:%s", prefixMessage, channelID, messageID)
	var msg models.Message
	if err := d.get(key, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// DeleteMessage removes a single message record.
// Its reactions go with it, in the same transaction.
func (d *DB) DeleteMessage(channelID string, messageID string) error {
	return d.eng.Update(func(txn engine.Txn) error {
		if err := txn.Delete([]byte(messageKey(channelID, messageID))); err != nil {
			return err
		}
		if err := txn.Delete([]byte(reactionKey(channelID, messageID))); err != nil {
			return err
		}
		if err := txn.Delete([]byte(pollKey(channelID, messageID))); err != nil {
			return err
		}
		return removePinTxn(txn, channelID, messageID)
	})
}

// SetMessage writes a message record to BadgerDB using a time-ordered key.
func (d *DB) SetMessage(msg *models.Message) error {
	key := fmt.Sprintf("%s%s:%s", prefixMessage, msg.ChannelID, msg.ID)
	return d.set(key, msg)
}

// DeleteChannelMessages removes all messages for a specific channel. It deletes in batches: one transaction holding
// every message of a busy channel is more than the database accepts.
func (d *DB) DeleteChannelMessages(channelID string) error {
	var keys [][]byte
	// The messages and their reactions.
	for _, p := range []string{fmt.Sprintf("%s%s:", prefixMessage, channelID), reactionKey(channelID, ""), pollKey(channelID, ""), string(slowModePrefix(channelID))} {
		if err := d.eng.Scan([]byte(p), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
			keys = append(keys, k)
			return nil
		}); err != nil {
			return err
		}
	}
	keys = append(keys, []byte(pinKey(channelID))) // the chat's pins go with its messages
	for len(keys) > 0 {
		batch := keys[:min(len(keys), deleteBatch)]
		keys = keys[len(batch):]
		if err := d.eng.Update(func(txn engine.Txn) error {
			for _, k := range batch {
				if err := txn.Delete(k); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// deleteBatch is how many keys one transaction deletes.
const deleteBatch = 5000

// ListMessages returns up to `limit` messages for a channel, newest-first.
// If before is provided, it strictly returns messages older than that ID.
//
//	Presence
func (d *DB) ListMessages(channelID string, before string, limit int) ([]*models.Message, error) {
	if limit <= 0 {
		return nil, nil
	}
	prefix := []byte(fmt.Sprintf("%s%s:", prefixMessage, channelID))
	var msgs []*models.Message

	// Newest first: walk the channel's keys backwards, starting at the cursor when there is one.
	o := engine.ScanOpts{Reverse: true, Limit: limit}
	var cursor string
	if before != "" {
		cursor = fmt.Sprintf("%s%s:%s", prefixMessage, channelID, before)
		o.From = []byte(cursor)
		o.Limit = limit + 1 // the cursor itself comes back first and is skipped
	}
	err := scanAs(d.eng, string(prefix), o, func(key string, m *models.Message) (bool, error) {
		// A 'before' cursor is strictly exclusive: skip the message that matches it exactly.
		if before != "" && key == cursor {
			return true, nil
		}
		msgs = append(msgs, m)
		return len(msgs) < limit, nil
	})
	return msgs, err
}

// ============================================================
//  Presence
// ============================================================

// SetPresence writes a Presence record for a user.
func (d *DB) SetPresence(userID string, p *models.Presence) error {
	return d.set(presenceKey(userID), p)
}

// GetPresence retrieves a Presence record for a user.
func (d *DB) GetPresence(userID string) (*models.Presence, error) {
	var p models.Presence
	if err := d.get(presenceKey(userID), &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// DeletePresence deletes a Presence record.
//
//	Files
func (d *DB) DeletePresence(userID string) error {
	return d.delete(presenceKey(userID))
}

// ============================================================
//  Files
// ============================================================

// SetFile writes a File metadata record to BadgerDB.
// Files that belong to a channel are also listed in the channel index, so the Files tab and the retention purge can
// walk one channel's files in upload order.
func (d *DB) SetFile(f *models.File) error {
	return d.Tx(func(tx *Tx) error {
		// A writer holding an older copy (the video transcoder) must not erase the message link made meanwhile.
		var cur models.File
		if err := tx.Get(fileKey(f.ID), &cur); err == nil {
			if f.MessageID == "" {
				f.MessageID = cur.MessageID
			}
			// A changed channel or upload time moves the index entry.
			if cur.ChannelID != "" && FileChannelKey(&cur) != FileChannelKey(f) {
				if err := tx.Delete(FileChannelKey(&cur)); err != nil {
					return err
				}
			}
		}
		if err := tx.Set(fileKey(f.ID), f); err != nil {
			return err
		}
		if f.ChannelID == "" {
			return nil
		}
		return tx.Set(FileChannelKey(f), true)
	})
}

// FileChannelKey is the channel-index key of f: files of one channel sort by upload time.
func FileChannelKey(f *models.File) string {
	return fmt.Sprintf("%s%s:%019d:%s", prefixFileByChannel, f.ChannelID, f.UploadedAt.UnixNano(), f.ID)
}

// FileChannelIndexPrefix is the prefix shared by the index keys of one channel's files.
func FileChannelIndexPrefix(channelID string) string {
	return prefixFileByChannel + channelID + ":"
}

// ScanChannelFiles calls fn for each file of a channel, in upload order (newest first when newest is true). It starts
// after the index key `after` (exclusive; empty means from the start) and stops when fn returns stop or an error.
func (d *DB) ScanChannelFiles(channelID string, newest bool, after string, fn func(key string, f *models.File) (stop bool, err error)) error {
	prefix := []byte(FileChannelIndexPrefix(channelID))
	return d.eng.View(func(txn engine.Reader) error {
		o := engine.ScanOpts{Reverse: newest, KeysOnly: true}
		if after != "" {
			o.From = []byte(after) // inclusive; the key itself is skipped below
		}
		return txn.Scan(prefix, o, func(k, _ []byte) error {
			key := string(k)
			if key == after {
				return nil
			}
			id := key[strings.LastIndex(key, ":")+1:]
			val, err := txn.Get([]byte(fileKey(id)))
			if errors.Is(err, engine.ErrNotFound) {
				return nil // a stale index entry
			}
			if err != nil {
				return err
			}
			var f models.File
			if err := json.Unmarshal(val, &f); err != nil {
				return err
			}
			stop, err := fn(key, &f)
			if err != nil {
				return err
			}
			if stop {
				return engine.ErrStopScan
			}
			return nil
		})
	})
}

// FilesWithoutMessage returns every file that belongs to a channel and has no MessageID yet (for the backfill).
func (d *DB) FilesWithoutMessage() ([]*models.File, error) {
	items, err := d.listByPrefix(prefixFile, func() any { return &models.File{} })
	if err != nil {
		return nil, err
	}
	var out []*models.File
	for _, it := range items {
		if f := it.(*models.File); f.ChannelID != "" && f.MessageID == "" {
			out = append(out, f)
		}
	}
	return out, nil
}

// ExpiredMessages returns up to limit messages of a channel sent before cutoff, oldest first. Message IDs sort by
// send time, so the scan stops at the first message that is not expired.
func (d *DB) ExpiredMessages(channelID string, cutoff time.Time, limit int) ([]*models.Message, error) {
	prefix := fmt.Sprintf("%s%s:", prefixMessage, channelID)
	var out []*models.Message
	if limit <= 0 {
		return out, nil
	}
	err := scanAs(d.eng, prefix, engine.ScanOpts{Limit: limit}, func(_ string, m *models.Message) (bool, error) {
		if !m.SentAt.Before(cutoff) {
			return false, nil
		}
		out = append(out, m)
		return true, nil
	})
	return out, err
}

// GetFile retrieves a File metadata record by ID.
func (d *DB) GetFile(id string) (*models.File, error) {
	var f models.File
	if err := d.get(fileKey(id), &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// ============================================================
//  Sessions
// ============================================================

// SetSession writes a Session record to BadgerDB.
func (d *DB) SetSession(s *models.Session) error {
	return d.set(sessionKey(s.Token), s)
}

// GetSession retrieves a Session record by token.
func (d *DB) GetSession(token string) (*models.Session, error) {
	var s models.Session
	if err := d.get(sessionKey(token), &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// DeleteSession deletes a Session record by token.
func (d *DB) DeleteSession(token string) error {
	return d.delete(sessionKey(token))
}

// ListSessions returns all stored session records.
//
//	Relationships
func (d *DB) ListSessions() ([]*models.Session, error) {
	return listAs[models.Session](d.eng, prefixSession)
}

// ============================================================
//  Relationships (Friend / Block / Request)
// ============================================================

// SetRelationship writes a Relationship record to BadgerDB.
func (d *DB) SetRelationship(rel *models.Relationship) error {
	return d.set(relationshipKey(rel.FromUserID, rel.ToUserID), rel)
}

// GetRelationship retrieves a Relationship by fromID and toID.
func (d *DB) GetRelationship(fromID, toID string) (*models.Relationship, error) {
	var rel models.Relationship
	if err := d.get(relationshipKey(fromID, toID), &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

// DeleteRelationship removes a Relationship record.
func (d *DB) DeleteRelationship(fromID, toID string) error {
	return d.delete(relationshipKey(fromID, toID))
}

// ListRelationshipsByUser returns all outgoing relationships for a user (rel:fromID:*).
func (d *DB) ListRelationshipsByUser(userID string) ([]*models.Relationship, error) {
	return listAs[models.Relationship](d.eng, prefixRelationship+userID+":")
}

// SetRelationshipInbox writes to the incoming request index (reli:toID:fromID).
func (d *DB) SetRelationshipInbox(rel *models.Relationship) error {
	return d.set(relationshipInboxKey(rel.ToUserID, rel.FromUserID), rel)
}

// DeleteRelationshipInbox removes an incoming request from the inbox index.
func (d *DB) DeleteRelationshipInbox(toID, fromID string) error {
	return d.delete(relationshipInboxKey(toID, fromID))
}

// ListIncomingRequests returns all pending incoming requests for a user (reli:toUserID:*).
//
//	Server administration
func (d *DB) ListIncomingRequests(toUserID string) ([]*models.Relationship, error) {
	return listAs[models.Relationship](d.eng, prefixRelationshipInbox+toUserID+":")
}

// ============================================================
//  Server administration: owner, invites, audit
// ============================================================

// ClaimOwner records userID as the server owner if nobody has claimed it yet.
// The write is conditional, so concurrent first sign-ups produce exactly one owner.
func (d *DB) ClaimOwner(userID string) (bool, error) {
	err := d.setIfAbsent(keyOwner, userID)
	if errors.Is(err, ErrConflict) {
		return false, nil
	}
	return err == nil, err
}

// OwnerID returns the owner's user ID, or ErrNotFound if the server has none yet.
func (d *DB) OwnerID() (string, error) {
	var id string
	err := d.get(keyOwner, &id)
	return id, err
}

// SetOwnerID overwrites the owner record (ownership transfer).
func (d *DB) SetOwnerID(userID string) error { return d.set(keyOwner, userID) }

// CreateInvite stores a new invite; ErrConflict if the code exists.
func (d *DB) CreateInvite(inv *models.Invite) error { return d.setIfAbsent(prefixInvite+inv.Code, inv) }

// SetInvite overwrites an invite record.
func (d *DB) SetInvite(inv *models.Invite) error { return d.set(prefixInvite+inv.Code, inv) }

// GetInvite fetches one invite.
func (d *DB) GetInvite(code string) (*models.Invite, error) {
	var inv models.Invite
	if err := d.get(prefixInvite+code, &inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

// UpdateInvite applies fn to an invite atomically.
func (d *DB) UpdateInvite(code string, fn func(*models.Invite) error) (*models.Invite, error) {
	var inv models.Invite
	err := d.update(prefixInvite+code, &inv, func() error { return fn(&inv) })
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// ListInvites returns every invite, newest first.
func (d *DB) ListInvites() ([]*models.Invite, error) {
	items, err := d.listByPrefix(prefixInvite, func() any { return &models.Invite{} })
	if err != nil {
		return nil, err
	}
	out := make([]*models.Invite, 0, len(items))
	for _, it := range items {
		out = append(out, it.(*models.Invite))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// ListAudit returns the newest `limit` audit entries, newest first.
func (d *DB) ListAudit(limit int) ([]*models.AuditEntry, error) {
	var out []*models.AuditEntry
	if limit <= 0 {
		return out, nil
	}
	err := scanAs(d.eng, prefixAudit, engine.ScanOpts{Reverse: true, Limit: limit}, func(_ string, e *models.AuditEntry) (bool, error) {
		out = append(out, e)
		return true, nil
	})
	return out, err
}

// DeleteUserRecord removes a user record outright (used only to undo a sign-up that lost the owner race).
func (d *DB) DeleteUserRecord(id string) error { return d.delete(userKey(id)) }

// ---- Admin: backup / reset ------------------------------------------------ //

// Backup streams a consistent snapshot of every key to w: Badger's backup format on Badger, the portable format
// on PostgreSQL.
func (d *DB) Backup(w io.Writer) error { return d.eng.Backup(w) }

// Restore loads a snapshot produced by Backup into the (normally empty) database. A Postgres install reads and writes
// the portable backup format; a Badger install writes Badger's stream format and reads both.
func (d *DB) Restore(r io.Reader) error {
	if err := d.eng.Restore(r); err != nil {
		return err
	}
	// The backup may predate the members index (or carry entries the restored rows no longer match).
	return d.RebuildMemberIndex()
}

// ResetKeepUser deletes every key and then re-creates only the given account
// and the owner marker, so the owner can sign straight back in.
func (d *DB) ResetKeepUser(u *models.User) error {
	if err := d.eng.DropAll(); err != nil {
		return fmt.Errorf("db: drop all: %w", err)
	}
	if err := d.SetUser(u); err != nil {
		return err
	}
	return d.SetOwnerID(u.ID)
}

// DropAll removes every key.
func (d *DB) DropAll() error { return d.eng.DropAll() }

// ============================================================
//  Known devices (login notice throttling)
// ============================================================

// GetUpdateNotified returns the newest release version admins were already told about, or "" if none.
func (d *DB) GetUpdateNotified() (string, error) {
	var v string
	if err := d.get(keyUpdateNotified, &v); err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", nil
		}
		return "", err
	}
	return v, nil
}

// SetUpdateNotified records the release version admins were told about.
func (d *DB) SetUpdateNotified(version string) error { return d.set(keyUpdateNotified, version) }

// GetKnownDevices returns the device fingerprints a user has signed in from, oldest first.
func (d *DB) GetKnownDevices(userID string) ([]string, error) {
	var out []string
	if err := d.get(prefixKnownDevices+userID, &out); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return out, nil
}

// SetKnownDevices replaces a user's device fingerprint list.
func (d *DB) SetKnownDevices(userID string, devices []string) error {
	return d.set(prefixKnownDevices+userID, devices)
}

// UpdateSession writes a Session record only if one is stored under the same token, and reports whether it did.
func (d *DB) UpdateSession(s *models.Session) (bool, error) {
	found := false
	err := d.Tx(func(tx *Tx) error {
		ok, err := tx.Exists(sessionKey(s.Token))
		found = ok
		if err != nil || !ok {
			return err
		}
		return tx.Set(sessionKey(s.Token), s)
	})
	return found, err
}

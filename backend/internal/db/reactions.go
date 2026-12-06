package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

// Reactions are metadata about a message, stored unencrypted next to it (the message body stays ciphertext). One
// record per message that has any, under
//
//	rx:{channel_id}:{message_id}   {"r":[{"e":"👍","u":["user1","user2"]}, ...]}
//
// in the order the emoji were first used, with each emoji's reactors in the order they reacted. A single record means
// a toggle is one read-modify-write of one key: concurrent toggles of the same message conflict and the engine retries
// them (Badger on a write conflict, PostgreSQL on a serialization failure), so the limits are checked against the
// state the write is based on and two racing reactions can never both slip past a limit. A message with no reactions
// has no record, so listing a page of history only touches the few messages that have some.

const prefixReaction = "rx:"

// ErrReactionLimit means the message already has the maximum number of distinct emoji.
var ErrReactionLimit = errors.New("db: too many different reactions on this message")

type reactionEntry struct {
	Emoji string   `json:"e"`
	Users []string `json:"u"`
}

type reactionRecord struct {
	R []reactionEntry `json:"r"`
}

func reactionKey(channelID, messageID string) string {
	return prefixReaction + channelID + ":" + messageID
}

func messageKey(channelID, messageID string) string {
	return prefixMessage + channelID + ":" + messageID
}

// ReplacedReaction is a reaction a user dropped because they picked another emoji on the same message.
type ReplacedReaction struct {
	Emoji string
	// Count is how many users still react with Emoji after the user left it.
	Count int
}

// ReactionResult is the outcome of SetReaction.
type ReactionResult struct {
	// Changed is false when the request was already true (adding an emoji the user had, removing one they had not).
	Changed bool
	// Count is how many users now react with the emoji.
	Count int
	// Replaced lists the reactions the user had on the message before an add replaced them (a user has at most one
	// reaction per message, so this holds at most one entry unless old data predates that rule).
	Replaced []ReplacedReaction
}

// SetReaction sets (add) or removes the user's reaction with emoji on a message, in one transaction. A user has at
// most one reaction per message: adding an emoji replaces whatever the user had before, in the same transaction, so
// a reader never sees both and two racing requests from one user leave exactly one. A message that does not exist is
// ErrNotFound. Adding is refused with ErrReactionLimit when it would be the (maxEmoji+1)th distinct emoji on the
// message (an emoji the user's replaced reaction vacates counts as free). A request that changes nothing is not an
// error and reports Changed false.
func (d *DB) SetReaction(channelID, messageID, userID, emoji string, add bool, maxEmoji int) (ReactionResult, error) {
	var res ReactionResult
	err := d.eng.Update(func(txn engine.Txn) error {
		res = ReactionResult{}
		// Reading the message inside the transaction makes a concurrent delete conflict with this write, so a reaction
		// can never outlive its message.
		if _, err := txn.Get([]byte(messageKey(channelID, messageID))); err != nil {
			return err
		}
		var rec reactionRecord
		key := []byte(reactionKey(channelID, messageID))
		val, err := txn.Get(key)
		switch {
		case errors.Is(err, engine.ErrNotFound):
		case err != nil:
			return err
		default:
			if err := json.Unmarshal(val, &rec); err != nil {
				return err
			}
		}
		idx := slices.IndexFunc(rec.R, func(e reactionEntry) bool { return e.Emoji == emoji })
		has := idx >= 0 && slices.Contains(rec.R[idx].Users, userID)
		switch {
		case add && has, !add && !has:
			if idx >= 0 {
				res.Count = len(rec.R[idx].Users)
			}
			return nil
		case add:
			res.Replaced = dropUser(&rec, userID)
			idx = slices.IndexFunc(rec.R, func(e reactionEntry) bool { return e.Emoji == emoji })
			if idx < 0 && len(rec.R) >= maxEmoji {
				return ErrReactionLimit
			}
			if idx < 0 {
				rec.R = append(rec.R, reactionEntry{Emoji: emoji})
				idx = len(rec.R) - 1
			}
			rec.R[idx].Users = append(rec.R[idx].Users, userID)
		default:
			rec.R[idx].Users = slices.DeleteFunc(rec.R[idx].Users, func(u string) bool { return u == userID })
			if len(rec.R[idx].Users) == 0 {
				rec.R = slices.Delete(rec.R, idx, idx+1)
				idx = -1
			}
		}
		res.Changed = true
		if idx >= 0 {
			res.Count = len(rec.R[idx].Users)
		}
		if len(rec.R) == 0 {
			return txn.Delete(key)
		}
		data, err := json.Marshal(&rec)
		if err != nil {
			return err
		}
		return txn.Set(key, data)
	})
	if err != nil {
		return ReactionResult{}, err
	}
	return res, nil
}

// dropUser removes userID from every emoji of rec (deleting emoji nobody else uses) and reports each emoji they left.
func dropUser(rec *reactionRecord, userID string) []ReplacedReaction {
	var out []ReplacedReaction
	for i := 0; i < len(rec.R); {
		e := &rec.R[i]
		if !slices.Contains(e.Users, userID) {
			i++
			continue
		}
		e.Users = slices.DeleteFunc(e.Users, func(u string) bool { return u == userID })
		out = append(out, ReplacedReaction{Emoji: e.Emoji, Count: len(e.Users)})
		if len(e.Users) == 0 {
			rec.R = slices.Delete(rec.R, i, i+1)
			continue
		}
		i++
	}
	return out
}

// keyReactionsOnePerUser marks that MigrateReactionsOnePerUser has run.
const keyReactionsOnePerUser = "srv:reactions_one_per_user_v1"

// MigrateReactionsOnePerUser runs once, at start-up: databases written before the one-reaction-per-user rule may hold
// several reactions from one user on a message. Each user keeps one. A record stores no timestamps, only the order the
// emoji were first used, so "newest" is the user's reaction on the emoji used last (the one they reached for most
// recently among the emoji that were new at the time). It returns how many reactions were dropped. A marker key makes
// it a no-op afterwards; every message is rewritten in its own transaction so it is safe to interrupt and rerun.
func (d *DB) MigrateReactionsOnePerUser() (int, error) {
	var done bool
	if err := d.GetKey(keyReactionsOnePerUser, &done); err == nil && done {
		return 0, nil
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return 0, err
	}
	var keys [][]byte
	err := d.eng.Scan([]byte(prefixReaction), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
		keys = append(keys, k)
		return nil
	})
	if err != nil {
		return 0, err
	}
	dropped := 0
	for _, key := range keys {
		err := d.eng.Update(func(txn engine.Txn) error {
			val, err := txn.Get(key)
			if errors.Is(err, engine.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			var rec reactionRecord
			if err := json.Unmarshal(val, &rec); err != nil {
				return err
			}
			n := normalizeOnePerUser(&rec)
			if n == 0 {
				return nil
			}
			dropped += n
			data, err := json.Marshal(&rec)
			if err != nil {
				return err
			}
			return txn.Set(key, data)
		})
		if err != nil {
			return dropped, err
		}
	}
	return dropped, d.SetKey(keyReactionsOnePerUser, true)
}

// normalizeOnePerUser keeps each user only on the last emoji entry that lists them and returns how many were dropped.
func normalizeOnePerUser(rec *reactionRecord) int {
	dropped := 0
	for i := range rec.R {
		rec.R[i].Users = slices.DeleteFunc(rec.R[i].Users, func(u string) bool {
			for _, later := range rec.R[i+1:] {
				if slices.Contains(later.Users, u) {
					dropped++
					return true
				}
			}
			return false
		})
	}
	rec.R = slices.DeleteFunc(rec.R, func(e reactionEntry) bool { return len(e.Users) == 0 })
	return dropped
}

// ListReactions returns the reactions of the messages of one channel whose ids lie between oldestID and newestID
// (inclusive; message ids sort by time), aggregated for viewerID: per message the emoji in first-use order with the
// reactor count, whether the viewer is among them and the first maxUsers reactor ids. Messages without reactions are
// absent from the map.
func (d *DB) ListReactions(channelID, oldestID, newestID, viewerID string, maxUsers int) (map[string][]models.ReactionSummary, error) {
	out := make(map[string][]models.ReactionSummary)
	if oldestID == "" || newestID == "" {
		return out, nil
	}
	prefix := reactionKey(channelID, "")
	o := engine.ScanOpts{From: []byte(reactionKey(channelID, oldestID))}
	last := reactionKey(channelID, newestID)
	err := d.eng.Scan([]byte(prefix), o, func(k, v []byte) error {
		if string(k) > last {
			return engine.ErrStopScan
		}
		var rec reactionRecord
		if err := json.Unmarshal(v, &rec); err != nil {
			return fmt.Errorf("db: reactions %s: %w", k, err)
		}
		out[strings.TrimPrefix(string(k), prefix)] = summarize(rec, viewerID, maxUsers)
		return nil
	})
	return out, err
}

// GetReactions is ListReactions for a single message.
func (d *DB) GetReactions(channelID, messageID, viewerID string, maxUsers int) ([]models.ReactionSummary, error) {
	val, err := d.eng.Get([]byte(reactionKey(channelID, messageID)))
	if errors.Is(err, engine.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec reactionRecord
	if err := json.Unmarshal(val, &rec); err != nil {
		return nil, err
	}
	return summarize(rec, viewerID, maxUsers), nil
}

func summarize(rec reactionRecord, viewerID string, maxUsers int) []models.ReactionSummary {
	out := make([]models.ReactionSummary, 0, len(rec.R))
	for _, e := range rec.R {
		s := models.ReactionSummary{Emoji: e.Emoji, Count: len(e.Users), Me: slices.Contains(e.Users, viewerID)}
		s.UserIDs = slices.Clone(e.Users[:min(len(e.Users), maxUsers)])
		out = append(out, s)
	}
	return out
}

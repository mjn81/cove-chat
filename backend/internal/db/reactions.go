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

var (
	// ErrReactionLimit means the message already has the maximum number of distinct emoji.
	ErrReactionLimit = errors.New("db: too many different reactions on this message")
	// ErrReactionUserLimit means the user already used the maximum number of different emoji on this message.
	ErrReactionUserLimit = errors.New("db: too many reactions from this user on this message")
)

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

// ReactionResult is the outcome of SetReaction.
type ReactionResult struct {
	// Changed is false when the request was already true (adding an emoji the user had, removing one they had not).
	Changed bool
	// Count is how many users now react with the emoji.
	Count int
}

// SetReaction adds (add) or removes the user's reaction with emoji on a message, in one transaction. A message that
// does not exist is ErrNotFound. Adding is refused with ErrReactionLimit when it would be the (maxEmoji+1)th distinct
// emoji on the message and with ErrReactionUserLimit when the user already has maxPerUser of them. A request that
// changes nothing is not an error and reports Changed false.
func (d *DB) SetReaction(channelID, messageID, userID, emoji string, add bool, maxEmoji, maxPerUser int) (ReactionResult, error) {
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
			if idx < 0 && len(rec.R) >= maxEmoji {
				return ErrReactionLimit
			}
			mine := 0
			for _, e := range rec.R {
				if slices.Contains(e.Users, userID) {
					mine++
				}
			}
			if mine >= maxPerUser {
				return ErrReactionUserLimit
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

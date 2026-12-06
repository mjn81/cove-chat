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

// Poll votes are metadata about a poll message, stored unencrypted next to it. The poll's question and options are
// message content the server never reads, so votes refer to options by INDEX. One record per poll that has any vote
// or was closed early, under
//
//	pl:{channel_id}:{message_id}   {"v":[{"u":"user1","o":[0,2]}, ...],"c":true}
//
// v lists each voter's current selection in the order they first voted, c is set when the poll was closed early. A
// vote is one read-modify-write of this single key inside a transaction that also reads the message (its settings, and
// so that a concurrent delete conflicts): racing votes conflict and the engine retries them, so no vote is lost and a
// closed poll can never accept one that raced the close.
//
// The record stores who voted for what even for an anonymous poll: the server needs it to stop double voting and to
// move or retract a vote. Anonymity is toward every client (no API or event exposes voter ids of an anonymous poll,
// not even to its creator); the server operator with database access can read the record. See docs/api.md.

const prefixPoll = "pl:"

var (
	// ErrNotPoll means the message exists but is not a poll.
	ErrNotPoll = errors.New("db: message is not a poll")
	// ErrPollClosed means the poll is closed (early or by its close time) and takes no more votes.
	ErrPollClosed = errors.New("db: poll is closed")
	// ErrPollOption means a vote named an option that does not exist, named one twice, or named several options in a
	// single-choice poll.
	ErrPollOption = errors.New("db: invalid poll option")
	// ErrPollForbidden means the actor may not close the poll (only its creator or a channel admin may).
	ErrPollForbidden = errors.New("db: not allowed to close this poll")
)

type pollVoteEntry struct {
	User    string `json:"u"`
	Options []int  `json:"o"`
}

type pollRecord struct {
	Votes  []pollVoteEntry `json:"v"`
	Closed bool            `json:"c,omitempty"`
}

func pollKey(channelID, messageID string) string {
	return prefixPoll + channelID + ":" + messageID
}

// PollVoteResult is the outcome of SetPollVote.
type PollVoteResult struct {
	// Changed is false when the selection was already what the user asked for.
	Changed bool
	// MyVotes is the user's selection after the call.
	MyVotes []int
	// Settings and State describe the poll after the call. State carries no viewer-specific data (MyVotes empty)
	// and, for an anonymous poll, no voter ids.
	Settings models.PollSettings
	State    models.PollState
}

func loadPollMessage(txn engine.Txn, channelID, messageID string) (*models.Message, error) {
	val, err := txn.Get([]byte(messageKey(channelID, messageID)))
	if err != nil {
		return nil, err
	}
	var msg models.Message
	if err := json.Unmarshal(val, &msg); err != nil {
		return nil, err
	}
	if msg.Type != models.MessageTypePoll || msg.Poll == nil {
		return nil, ErrNotPoll
	}
	return &msg, nil
}

func loadPollRecord(txn engine.Txn, channelID, messageID string) (pollRecord, error) {
	var rec pollRecord
	val, err := txn.Get([]byte(pollKey(channelID, messageID)))
	switch {
	case errors.Is(err, engine.ErrNotFound):
		return rec, nil
	case err != nil:
		return rec, err
	}
	return rec, json.Unmarshal(val, &rec)
}

func savePollRecord(txn engine.Txn, channelID, messageID string, rec *pollRecord) error {
	if len(rec.Votes) == 0 && !rec.Closed {
		return txn.Delete([]byte(pollKey(channelID, messageID)))
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return txn.Set([]byte(pollKey(channelID, messageID)), data)
}

// pollClosed reports whether the poll no longer takes votes at now.
func pollClosed(s *models.PollSettings, rec *pollRecord, now time.Time) bool {
	return rec.Closed || (s.ClosesAt != nil && !now.Before(*s.ClosesAt))
}

// pollState tallies a record. voters (ids per option, capped at maxVoters, in voting order) is only built for a
// non-anonymous poll.
func pollState(s *models.PollSettings, rec *pollRecord, viewerID string, maxVoters int, now time.Time) models.PollState {
	st := models.PollState{Counts: make([]int, s.Options), MyVotes: []int{}, Closed: pollClosed(s, rec, now)}
	if !s.Anonymous {
		st.Voters = make([][]string, s.Options)
		for i := range st.Voters {
			st.Voters[i] = []string{}
		}
	}
	for _, v := range rec.Votes {
		if len(v.Options) == 0 {
			continue
		}
		st.TotalVoters++
		for _, o := range v.Options {
			if o < 0 || o >= s.Options {
				continue
			}
			st.Counts[o]++
			if st.Voters != nil && len(st.Voters[o]) < maxVoters {
				st.Voters[o] = append(st.Voters[o], v.User)
			}
		}
		if v.User == viewerID {
			st.MyVotes = slices.Clone(v.Options)
		}
	}
	return st
}

// SetPollVote sets the user's whole selection on a poll to options (option indexes; empty retracts the vote), in one
// transaction. Single-choice polls take at most one option. A message that does not exist is ErrNotFound, one that is
// not a poll ErrNotPoll, a closed poll ErrPollClosed (even for a retraction), an invalid selection ErrPollOption.
func (d *DB) SetPollVote(channelID, messageID, userID string, options []int, now time.Time) (PollVoteResult, error) {
	var res PollVoteResult
	err := d.eng.Update(func(txn engine.Txn) error {
		res = PollVoteResult{}
		msg, err := loadPollMessage(txn, channelID, messageID)
		if err != nil {
			return err
		}
		rec, err := loadPollRecord(txn, channelID, messageID)
		if err != nil {
			return err
		}
		s := msg.Poll
		if pollClosed(s, &rec, now) {
			return ErrPollClosed
		}
		if len(options) > s.Options || (!s.Multiple && len(options) > 1) {
			return ErrPollOption
		}
		sel := slices.Clone(options)
		slices.Sort(sel)
		for i, o := range sel {
			if o < 0 || o >= s.Options || (i > 0 && sel[i-1] == o) {
				return ErrPollOption
			}
		}
		if sel == nil {
			sel = []int{}
		}
		idx := slices.IndexFunc(rec.Votes, func(v pollVoteEntry) bool { return v.User == userID })
		var prev []int
		if idx >= 0 {
			prev = slices.Clone(rec.Votes[idx].Options)
			slices.Sort(prev)
		}
		res.Settings = *s
		res.MyVotes = sel
		if slices.Equal(prev, sel) || (len(prev) == 0 && len(sel) == 0) {
			res.State = pollState(s, &rec, "", 0, now)
			return nil
		}
		res.Changed = true
		switch {
		case len(sel) == 0:
			rec.Votes = slices.Delete(rec.Votes, idx, idx+1)
		case idx >= 0:
			rec.Votes[idx].Options = sel
		default:
			rec.Votes = append(rec.Votes, pollVoteEntry{User: userID, Options: sel})
		}
		res.State = pollState(s, &rec, "", 0, now)
		return savePollRecord(txn, channelID, messageID, &rec)
	})
	if err != nil {
		return PollVoteResult{}, err
	}
	return res, nil
}

// PollCloseResult is the outcome of ClosePoll.
type PollCloseResult struct {
	// Changed is false when the poll was already closed.
	Changed  bool
	Settings models.PollSettings
	State    models.PollState
}

// ClosePoll closes a poll early. Only its creator (the message sender) or, with actorIsAdmin, a channel admin may.
// Closing a poll that is already closed (early or by its close time) changes nothing.
func (d *DB) ClosePoll(channelID, messageID, actorID string, actorIsAdmin bool, now time.Time) (PollCloseResult, error) {
	var res PollCloseResult
	err := d.eng.Update(func(txn engine.Txn) error {
		res = PollCloseResult{}
		msg, err := loadPollMessage(txn, channelID, messageID)
		if err != nil {
			return err
		}
		if msg.SenderID != actorID && !actorIsAdmin {
			return ErrPollForbidden
		}
		rec, err := loadPollRecord(txn, channelID, messageID)
		if err != nil {
			return err
		}
		res.Settings = *msg.Poll
		if pollClosed(msg.Poll, &rec, now) {
			res.State = pollState(msg.Poll, &rec, "", 0, now)
			return nil
		}
		rec.Closed = true
		res.Changed = true
		res.State = pollState(msg.Poll, &rec, "", 0, now)
		return savePollRecord(txn, channelID, messageID, &rec)
	})
	if err != nil {
		return PollCloseResult{}, err
	}
	return res, nil
}

// AttachPolls fills in PollState (as seen by viewerID) of the poll messages among msgs, all of one channel. A poll
// without a record reads as all zeros.
func (d *DB) AttachPolls(channelID, viewerID string, msgs []*models.Message, maxVoters int, now time.Time) error {
	oldest, newest := "", ""
	for _, m := range msgs {
		if m.Type != models.MessageTypePoll || m.Poll == nil {
			continue
		}
		if oldest == "" || m.ID < oldest {
			oldest = m.ID
		}
		if m.ID > newest {
			newest = m.ID
		}
	}
	if oldest == "" {
		return nil
	}
	recs := make(map[string]pollRecord)
	prefix := pollKey(channelID, "")
	last := pollKey(channelID, newest)
	err := d.eng.Scan([]byte(prefix), engine.ScanOpts{From: []byte(pollKey(channelID, oldest))}, func(k, v []byte) error {
		if string(k) > last {
			return engine.ErrStopScan
		}
		var rec pollRecord
		if err := json.Unmarshal(v, &rec); err != nil {
			return fmt.Errorf("db: poll %s: %w", k, err)
		}
		recs[strings.TrimPrefix(string(k), prefix)] = rec
		return nil
	})
	if err != nil {
		return err
	}
	for _, m := range msgs {
		if m.Type != models.MessageTypePoll || m.Poll == nil {
			continue
		}
		rec := recs[m.ID]
		st := pollState(m.Poll, &rec, viewerID, maxVoters, now)
		m.PollState = &st
	}
	return nil
}

// GetPollState returns the state of one poll message as seen by viewerID.
func (d *DB) GetPollState(channelID, messageID, viewerID string, maxVoters int, now time.Time) (*models.PollState, error) {
	msg, err := d.GetMessage(channelID, messageID)
	if err != nil {
		return nil, err
	}
	if err := d.AttachPolls(channelID, viewerID, []*models.Message{msg}, maxVoters, now); err != nil {
		return nil, err
	}
	if msg.PollState == nil {
		return nil, ErrNotPoll
	}
	return msg.PollState, nil
}

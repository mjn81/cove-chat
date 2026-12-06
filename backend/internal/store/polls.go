package store

import (
	"errors"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// Poll errors, re-exported from the database for callers.
var (
	ErrNotPoll       = db.ErrNotPoll
	ErrPollClosed    = db.ErrPollClosed
	ErrPollOption    = db.ErrPollOption
	ErrPollForbidden = db.ErrPollForbidden
	// ErrPollSettings means a poll message's settings are missing or out of range.
	ErrPollSettings = errors.New("store: invalid poll settings")
)

// ValidatePollSettings checks the settings a sender attached to a new poll message: 2 to 10 options and, when given,
// a close time in the future and within MaxPollDuration. It returns a normalized copy (close time in UTC).
func ValidatePollSettings(p *models.PollSettings, now time.Time) (*models.PollSettings, error) {
	if p == nil || p.Options < models.MinPollOptions || p.Options > models.MaxPollOptions {
		return nil, ErrPollSettings
	}
	out := *p
	if p.ClosesAt != nil {
		t := p.ClosesAt.UTC()
		if !t.After(now) || t.After(now.Add(models.MaxPollDuration)) {
			return nil, ErrPollSettings
		}
		out.ClosesAt = &t
	}
	return &out, nil
}

// SetPollVote sets userID's whole selection on a poll (see db.SetPollVote). The caller has checked membership.
func (s *Store) SetPollVote(channelID, messageID, userID string, options []int) (db.PollVoteResult, error) {
	return s.db.SetPollVote(channelID, messageID, userID, options, time.Now().UTC())
}

// ClosePoll closes a poll early on behalf of actorID (see db.ClosePoll).
func (s *Store) ClosePoll(channelID, messageID, actorID string, actorIsAdmin bool) (db.PollCloseResult, error) {
	return s.db.ClosePoll(channelID, messageID, actorID, actorIsAdmin, time.Now().UTC())
}

// AttachPolls fills in the vote state of the poll messages among msgs (all of one channel) as seen by viewerID.
func (s *Store) AttachPolls(channelID, viewerID string, msgs []*models.Message) error {
	return s.db.AttachPolls(channelID, viewerID, msgs, models.PollVotersShown, time.Now().UTC())
}

// GetPollState returns the vote state of one poll message as seen by viewerID.
func (s *Store) GetPollState(channelID, messageID, viewerID string) (*models.PollState, error) {
	return s.db.GetPollState(channelID, messageID, viewerID, models.PollVotersShown, time.Now().UTC())
}

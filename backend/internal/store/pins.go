package store

import (
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// ErrMessagePinLimit is the database's pin cap error, re-exported for callers.
var ErrMessagePinLimit = db.ErrMessagePinLimit

// Pin is one pinned message of a chat: its id and who pinned it when.
type Pin = db.MessagePin

// CanPin reports whether a member may pin and unpin messages in ch: in a direct message and in Saved Messages every
// member can, in a group channel admins and the owner can, and plain members only when the channel's "members can
// pin" setting is on. memberCount is the number of members of the chat (it tells a direct message from a group).
func CanPin(ch *models.Channel, uc *models.UserChannel, memberCount int) bool {
	if ch == nil || uc == nil || uc.Status != models.StatusActive {
		return false
	}
	if ch.IsSaved() || ch.IsDM(memberCount) {
		return true
	}
	return uc.Role >= models.RoleAdmin || ch.MembersCanPin
}

// SetPin pins or unpins a message with the standard cap. The caller has already checked permission.
func (s *Store) SetPin(channelID, messageID, userID string, pin bool) (db.MessagePinResult, error) {
	return s.db.SetPin(channelID, messageID, userID, pin, models.MaxPinsPerChat, time.Now())
}

// ListPins returns the pins of a chat, newest-pinned first.
func (s *Store) ListPins(channelID string) ([]Pin, error) {
	return s.db.ListPins(channelID)
}

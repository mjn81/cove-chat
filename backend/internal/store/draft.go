package store

import (
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// ErrDraftLimit is returned when the user has the most drafts allowed.
var ErrDraftLimit = db.ErrDraftLimit

// PutDraft saves the user's draft of a chat if it is not older than the stored one (see db.PutDraft). A zero
// UpdatedAt means now.
func (s *Store) PutDraft(dr *models.Draft) (*models.Draft, bool, error) {
	if dr.UpdatedAt.IsZero() {
		dr.UpdatedAt = time.Now()
	}
	dr.UpdatedAt = dr.UpdatedAt.UTC()
	return s.db.PutDraft(dr, models.MaxDraftsPerUser)
}

// ListDrafts returns the user's drafts.
func (s *Store) ListDrafts(userID string) ([]*models.Draft, error) { return s.db.ListDrafts(userID) }

// DeleteDraft removes the user's draft of a chat and reports whether there was one.
func (s *Store) DeleteDraft(userID, channelID string) (bool, error) {
	return s.db.DeleteDraft(userID, channelID)
}

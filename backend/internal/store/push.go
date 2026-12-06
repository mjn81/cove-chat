package store

import "cove/backend/internal/models"

// Push subscription persistence (see db/push.go). The push dispatcher and the /api/push endpoints use these.

// SetPushSubscription stores or replaces the push subscription of a session.
func (s *Store) SetPushSubscription(sub *models.PushSubscription) error {
	return s.db.SetPushSubscription(sub)
}

// DeletePushSubscription removes the push subscription of a session; a missing one is not an error.
func (s *Store) DeletePushSubscription(userID, sessionID string) error {
	return s.db.DeletePushSubscription(userID, sessionID)
}

// ListPushSubscriptions returns the push subscriptions of a user, one per device.
func (s *Store) ListPushSubscriptions(userID string) ([]*models.PushSubscription, error) {
	return s.db.ListPushSubscriptions(userID)
}

// ListAllPushSubscriptions returns every push subscription on the server.
func (s *Store) ListAllPushSubscriptions() ([]*models.PushSubscription, error) {
	return s.db.ListAllPushSubscriptions()
}

// GetPushVAPID returns the stored VAPID key pair or db.ErrNotFound.
func (s *Store) GetPushVAPID() (*models.PushVAPID, error) { return s.db.GetPushVAPID() }

// CreatePushVAPID stores the VAPID key pair unless one exists (db.ErrConflict then).
func (s *Store) CreatePushVAPID(v *models.PushVAPID) error { return s.db.CreatePushVAPID(v) }

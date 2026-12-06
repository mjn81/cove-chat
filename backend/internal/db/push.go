package db

import (
	"time"

	"cove/backend/internal/models"
)

// Push subscriptions: one record per (user, session), pushsub:{user}:{session}. A device subscribing again replaces
// its record; ending the session deletes it. The VAPID key pair is a single server record.

const (
	prefixPushSub = "pushsub:"
	keyPushVAPID  = "srv:push_vapid"
)

func pushSubKey(userID, sessionID string) string {
	return prefixPushSub + userID + ":" + sessionID
}

// SetPushSubscription stores (or replaces) the subscription of a session.
func (d *DB) SetPushSubscription(s *models.PushSubscription) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	return d.set(pushSubKey(s.UserID, s.SessionID), s)
}

// GetPushSubscription returns the subscription of a session, or ErrNotFound.
func (d *DB) GetPushSubscription(userID, sessionID string) (*models.PushSubscription, error) {
	var s models.PushSubscription
	if err := d.get(pushSubKey(userID, sessionID), &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// DeletePushSubscription removes the subscription of a session. Removing a missing one is not an error.
func (d *DB) DeletePushSubscription(userID, sessionID string) error {
	return d.delete(pushSubKey(userID, sessionID))
}

// ListPushSubscriptions returns every subscription of a user (one per device).
func (d *DB) ListPushSubscriptions(userID string) ([]*models.PushSubscription, error) {
	return listAs[models.PushSubscription](d.eng, prefixPushSub+userID+":")
}

// ListAllPushSubscriptions returns every subscription on the server (the periodic clean-up uses it).
func (d *DB) ListAllPushSubscriptions() ([]*models.PushSubscription, error) {
	return listAs[models.PushSubscription](d.eng, prefixPushSub)
}

// GetPushVAPID returns the stored VAPID key pair, or ErrNotFound.
func (d *DB) GetPushVAPID() (*models.PushVAPID, error) {
	var v models.PushVAPID
	if err := d.get(keyPushVAPID, &v); err != nil {
		return nil, err
	}
	return &v, nil
}

// CreatePushVAPID stores the key pair unless one exists already (another node of a cluster may have won the race);
// it returns ErrConflict then.
func (d *DB) CreatePushVAPID(v *models.PushVAPID) error {
	return d.setIfAbsent(keyPushVAPID, v)
}

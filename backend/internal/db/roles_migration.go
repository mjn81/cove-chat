package db

import (
	"errors"

	"cove/backend/internal/models"
)

// keyRolesModerator marks that MigrateAdminsToModerators has run.
const keyRolesModerator = "srv:roles_moderator_v1"

// MigrateAdminsToModerators runs once per server, at start-up. Before the moderator role existed "admin" meant "may
// use the admin panel but not install code bots"; that is now the moderator role, and "admin" additionally installs
// every kind of bot. So every account that holds the old admin role becomes a moderator, and the owner promotes the
// people who should install bots. It returns the usernames changed.
//
// A marker key makes every later call a no-op, so an admin promoted afterwards is never demoted by a restart. The
// caller runs it under the cluster's start-up lock, so only one node does it. Each account is rewritten on its own, so
// an interrupted run can simply be repeated.
func (d *DB) MigrateAdminsToModerators() ([]string, error) {
	var done bool
	if err := d.GetKey(keyRolesModerator, &done); err == nil && done {
		return nil, nil
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	users, err := d.ListUsers()
	if err != nil {
		return nil, err
	}
	var changed []string
	for _, u := range users {
		if u.ServerRole != models.ServerRoleAdmin {
			continue
		}
		u.ServerRole = models.ServerRoleModerator
		if err := d.SetUser(u); err != nil {
			return changed, err
		}
		changed = append(changed, u.Username)
	}
	return changed, d.SetKey(keyRolesModerator, true)
}

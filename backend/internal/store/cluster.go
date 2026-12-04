package store

import "cove/backend/internal/auth"

// ClusterSettings returns the admin-panel settings stored for all servers of a cluster.
func (s *Store) ClusterSettings() (map[string]any, error) { return s.db.ClusterSettings() }

// MergeClusterSettings adds or replaces stored cluster settings.
func (s *Store) MergeClusterSettings(values map[string]any) error {
	return s.db.MergeClusterSettings(values)
}

// SharedSessions gives a session store access to the sessions in a database other servers also use.
func (s *Store) SharedSessions() auth.SharedSessions { return s.db }

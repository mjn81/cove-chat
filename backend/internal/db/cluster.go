package db

import "errors"

// keyClusterSettings holds the settings changed from the admin panel of a cluster, as {"section.key": value}.
const keyClusterSettings = "srv:cluster_settings"

// ClusterSettings returns the settings stored for all servers; an empty map when none were changed.
func (d *DB) ClusterSettings() (map[string]any, error) {
	out := map[string]any{}
	if err := d.get(keyClusterSettings, &out); err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	return out, nil
}

// MergeClusterSettings adds or replaces stored settings, keeping the others.
func (d *DB) MergeClusterSettings(values map[string]any) error {
	return d.Tx(func(tx *Tx) error {
		all := map[string]any{}
		if err := tx.Get(keyClusterSettings, &all); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		for k, v := range values {
			all[k] = v
		}
		return tx.Set(keyClusterSettings, all)
	})
}

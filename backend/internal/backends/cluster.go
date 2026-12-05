package backends

import (
	"errors"
	"fmt"

	"cove/backend/internal/cluster"
	"cove/backend/internal/config"
)

// ValidateCluster refuses a cluster configuration whose nodes could not share their state. It does nothing when
// cluster.redis_url is empty.
func ValidateCluster(c *config.Config) error {
	if !c.Cluster.Enabled() {
		return nil
	}
	if err := cluster.ValidateURL(c.Cluster.RedisURL); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if c.Database.Driver != config.DriverPostgres {
		return errors.New("config: cluster.redis_url is set, so all servers must share one database: set database.driver = \"postgres\" (or remove cluster.redis_url to run a single server)")
	}
	if c.ActiveStorageBackend() != config.StorageS3 {
		return errors.New("config: cluster.redis_url is set, so all servers must share one file store: set storage.backend = \"s3\" (or remove cluster.redis_url to run a single server)")
	}
	return nil
}

package backends

import (
	"strings"
	"testing"

	"cove/backend/internal/config"
)

func TestValidateCluster(t *testing.T) {
	base := func() *config.Config {
		c := &config.Config{}
		c.Cluster.RedisURL = "redis://127.0.0.1:6379/0"
		c.Database.Driver = config.DriverPostgres
		c.Storage.Backend = config.StorageS3
		return c
	}
	if err := ValidateCluster(&config.Config{}); err != nil {
		t.Fatalf("a single server needs nothing: %v", err)
	}
	if err := ValidateCluster(base()); err != nil {
		t.Fatal(err)
	}
	c := base()
	c.Database.Driver = config.DriverBadger
	if err := ValidateCluster(c); err == nil || !strings.Contains(err.Error(), "postgres") {
		t.Fatalf("badger: %v", err)
	}
	c = base()
	c.Storage.Backend = config.StorageLocal
	if err := ValidateCluster(c); err == nil || !strings.Contains(err.Error(), "s3") {
		t.Fatalf("local storage: %v", err)
	}
	c = base()
	c.Cluster.RedisURL = "http://user:" + strings.Repeat("hunter", 1) + "2" + "@nowhere"
	if err := ValidateCluster(c); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("bad URL: %v", err)
	}
}

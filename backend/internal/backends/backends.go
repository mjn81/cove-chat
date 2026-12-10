// Package backends turns the [database] and [storage] configuration into running backends, refuses start-ups that
// would hide existing data, and copies data between backends (the migrate-db and migrate-files commands).
package backends

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/db/engine"
	"cove/backend/internal/db/engine/postgres"
	"cove/backend/internal/logger"
	"cove/backend/internal/storage"
)

// PostgresConfig is the [database] section as the PostgreSQL engine wants it.
func PostgresConfig(c *config.Config) postgres.Config {
	return postgres.Config{DSN: c.Database.DSN, Schema: c.Database.Schema, MaxConns: c.Database.MaxConns}
}

// S3Config is the [storage.s3] section as the storage package wants it.
func S3Config(c *config.Config) storage.S3Config {
	s := c.Storage.S3
	if s == nil {
		s = &config.S3Config{}
	}
	return storage.S3Config{
		Endpoint: s.Endpoint, Bucket: s.Bucket, Region: s.Region, AccessKey: s.AccessKey, SecretKey: s.SecretKey,
		UseSSL: s.UseSSL, Prefix: s.Prefix, SSE: s.SSE, Addressing: s.Addressing, PublicEndpoint: s.PublicEndpoint,
	}
}

// ValidateConfig checks the database and storage settings the way start-up does, without connecting anywhere.
func ValidateConfig(c *config.Config) error {
	if c.Database.Driver == config.DriverPostgres {
		if err := postgres.ValidateConfig(PostgresConfig(c)); err != nil {
			return fmt.Errorf("config: %w", err)
		}
	}
	if c.ActiveStorageBackend() == config.StorageS3 {
		if err := storage.ValidateS3Config(S3Config(c)); err != nil {
			return fmt.Errorf("config: %w", err)
		}
	}
	return nil
}

// Describe names the backends in use for the log and the admin overview. It contains no secrets.
func Describe(c *config.Config) (database, files string) {
	database = c.Database.Driver
	files = c.ActiveStorageBackend()
	return
}

// OpenDatabase opens the configured database, repairing a damaged embedded one first when auto_repair is on, and runs
// the start-up guard.
func OpenDatabase(ctx context.Context, c *config.Config, kek []byte) (*db.DB, db.RepairReport, error) {
	var report db.RepairReport
	switch c.Database.Driver {
	case config.DriverPostgres:
		eng, err := postgres.Open(ctx, PostgresConfig(c), kek)
		if err != nil {
			return nil, report, fmt.Errorf("cannot use the PostgreSQL database: %w", err)
		}
		d := db.OpenEngine(eng)
		if err := guard(d, c, kek); err != nil {
			_ = d.Close()
			return nil, report, err
		}
		return d, report, nil
	default:
		metaPath := filepath.Join(c.Database.Path, "meta")
		mainPath := filepath.Join(c.Database.Path, "main")
		dek, err := db.BootstrapDEK(metaPath, kek)
		if err != nil {
			return nil, report, fmt.Errorf("DEK bootstrap failed: %w", err)
		}
		// A damaged table file would stop the server from starting at all, so repair it first and tell the admins once
		// the chat is up. Anything that fails here is left for Open to report.
		if c.Database.AutoRepair {
			var rerr error
			if report, rerr = db.Repair(mainPath); rerr != nil {
				report = db.RepairReport{}
				logger.Errorf("automatic database repair failed: %v", rerr)
			}
		}
		d, err := db.Open(mainPath, dek)
		if err != nil {
			return nil, report, err
		}
		if err := guard(d, c, kek); err != nil {
			_ = d.Close()
			return nil, report, err
		}
		return d, report, nil
	}
}

// guard refuses to continue when the configured database is empty but the other backend holds Cove data: starting
// would silently create a second, empty server beside the real one.
func guard(d *db.DB, c *config.Config, kek []byte) error {
	empty, err := engine.IsEmpty(d.Engine())
	if err != nil || !empty {
		return err
	}
	switch c.Database.Driver {
	case config.DriverPostgres:
		has, err := db.BadgerHasData(c.Database.Path, kek)
		if err != nil {
			return fmt.Errorf("the PostgreSQL database is empty and the embedded database in %s could not be inspected (%v); "+
				"stop any other Cove using it, then run: cove-server migrate-db --to postgres", c.Database.Path, err)
		}
		if has {
			return fmt.Errorf("the PostgreSQL database is empty, but an embedded BadgerDB with Cove data exists in %s. "+
				"Starting now would create a second, empty server. Copy the data across with:\n\n"+
				"    cove-server migrate-db --to postgres\n\n"+
				"or set database.driver back to \"badger\" to keep using the embedded database", c.Database.Path)
		}
	default:
		if strings.TrimSpace(c.Database.DSN) == "" {
			return nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if has, err := postgres.HasData(ctx, PostgresConfig(c)); err == nil && has {
			return errors.New("the embedded database is empty, but the PostgreSQL database in database.dsn holds Cove data. " +
				"Starting now would create a second, empty server. Either set database.driver = \"postgres\", or copy the data back with:\n\n" +
				"    cove-server migrate-db --to badger --path " + c.Database.Path)
		}
	}
	return nil
}

// OpenStorage builds the configured file storage and checks that it is usable.
func OpenStorage(c *config.Config) (storage.BlobStorage, error) {
	if c.ActiveStorageBackend() != config.StorageS3 {
		return &storage.FileSystemStorage{BaseDir: c.Storage.UploadDir}, nil
	}
	s, err := storage.NewS3(S3Config(c))
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := s.Check(); err != nil {
		return nil, err
	}
	if err := s.CheckWritable(); err != nil {
		return nil, err
	}
	return s, nil
}

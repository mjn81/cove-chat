package backends

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/db/engine"
	"cove/backend/internal/db/engine/postgres"
	"cove/backend/internal/storage"
)

// MigrateDBOptions says what migrate-db does.
type MigrateDBOptions struct {
	// To is the target driver: "postgres" or "badger". The source is the other one, read from the current config.
	To string
	// DSN overrides database.dsn for the PostgreSQL side; Path overrides database.path for the Badger side.
	DSN, Path string
	// Resume continues into a target that already holds part of the data (an interrupted run).
	Resume bool
	// Log receives progress lines. It never receives a DSN or any value.
	Log func(format string, args ...any)
}

// batchBytes bounds one target transaction (Badger refuses transactions beyond a few MB).
const batchBytes = 4 << 20

// MigrateDB copies every key and value from the other database into the target and proves the copy is complete by
// comparing the number of pairs and a SHA-256 over all pairs in key order. The source is only read. The copy is an
// upsert, so running it again, or resuming after a crash from the target's last key, is safe.
func MigrateDB(ctx context.Context, c *config.Config, kek []byte, o MigrateDBOptions) error {
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	var src, dst engine.Engine
	var err error
	cfg := *c // never change the caller's config
	switch o.To {
	case config.DriverPostgres:
		if o.DSN != "" {
			cfg.Database.DSN = o.DSN
		}
		if err := postgres.ValidateConfig(PostgresConfig(&cfg)); err != nil {
			return fmt.Errorf("target: %w", err)
		}
		if src, err = openBadger(cfg.Database.Path, kek, false); err != nil {
			return fmt.Errorf("source (BadgerDB in %s): %w", cfg.Database.Path, err)
		}
		defer func() { _ = src.Close() }()
		if dst, err = postgres.Open(ctx, PostgresConfig(&cfg), kek); err != nil {
			return fmt.Errorf("target (PostgreSQL): %w", err)
		}
		defer func() { _ = dst.Close() }()
	case config.DriverBadger:
		path := o.Path
		if path == "" {
			path = cfg.Database.Path
		}
		if err := postgres.ValidateConfig(PostgresConfig(&cfg)); err != nil {
			return fmt.Errorf("source: %w", err)
		}
		if src, err = postgres.Open(ctx, PostgresConfig(&cfg), kek); err != nil {
			return fmt.Errorf("source (PostgreSQL): %w", err)
		}
		defer func() { _ = src.Close() }()
		if dst, err = openBadger(path, kek, true); err != nil {
			return fmt.Errorf("target (BadgerDB in %s): %w", path, err)
		}
		defer func() { _ = dst.Close() }()
	default:
		return fmt.Errorf("--to must be %q or %q", config.DriverPostgres, config.DriverBadger)
	}

	srcEmpty, err := engine.IsEmpty(src)
	if err != nil {
		return err
	}
	if srcEmpty {
		return errors.New("the source database holds no data; nothing to migrate (check database.path / database.dsn)")
	}

	// Where to start: the beginning, or the target's last key when resuming.
	var from []byte
	dstEmpty, err := engine.IsEmpty(dst)
	if err != nil {
		return err
	}
	if !dstEmpty {
		if !o.Resume {
			return errors.New("the target database is not empty. If a previous migrate-db was interrupted, run it again with --resume; otherwise point it at an empty database")
		}
		if err := dst.Scan(nil, engine.ScanOpts{Reverse: true, Limit: 1, KeysOnly: true}, func(k, _ []byte) error {
			from = k
			return nil
		}); err != nil {
			return err
		}
		o.Log("resuming from the target's last key")
	}

	started := time.Now()
	var copied int64
	var batch []engine.KV
	var size int
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := dst.Update(func(tx engine.Txn) error {
			for _, kv := range batch {
				if err := tx.Set(kv.Key, kv.Value); err != nil {
					return err
				}
			}
			return nil
		})
		copied += int64(len(batch))
		batch, size = batch[:0], 0
		return err
	}
	err = src.View(func(r engine.Reader) error {
		return r.Scan(nil, engine.ScanOpts{From: from}, func(k, v []byte) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			batch = append(batch, engine.KV{Key: k, Value: v})
			size += len(k) + len(v)
			if size >= batchBytes || len(batch) >= 500 {
				if err := flush(); err != nil {
					return err
				}
				if copied%10000 < 500 {
					o.Log("copied %d keys", copied)
				}
			}
			return nil
		})
	})
	if err == nil {
		err = flush()
	}
	if err != nil {
		return fmt.Errorf("copy failed after %d keys (run again with --resume to continue): %w", copied, err)
	}
	o.Log("copied %d keys in %s; verifying", copied, time.Since(started).Round(time.Second))

	var ds, dd engine.Digest
	if err := src.View(func(r engine.Reader) (e error) { ds, e = engine.DigestOf(r); return }); err != nil {
		return err
	}
	if err := dst.View(func(r engine.Reader) (e error) { dd, e = engine.DigestOf(r); return }); err != nil {
		return err
	}
	if ds != dd {
		return fmt.Errorf("verification FAILED: source has %s, target has %s. The target was not changed any further; do not switch to it", ds, dd)
	}
	o.Log("verified: %s match in source and target", ds)
	return nil
}

// openBadger opens (creating, when create is set) the embedded database under dataDir with its own key.
func openBadger(dataDir string, kek []byte, create bool) (engine.Engine, error) {
	if !create {
		if has, err := db.BadgerHasData(dataDir, kek); err != nil {
			return nil, err
		} else if !has {
			return nil, errors.New("no BadgerDB data found there")
		}
	}
	dek, err := db.BootstrapDEK(filepath.Join(dataDir, "meta"), kek)
	if err != nil {
		return nil, err
	}
	d, err := db.Open(filepath.Join(dataDir, "main"), dek)
	if err != nil {
		return nil, err
	}
	return d.Engine(), nil
}

// ---- files ------------------------------------------------------------------------------------------------------ //

// MigrateFilesResult counts what migrate-files did.
type MigrateFilesResult struct {
	Copied, AlreadyThere int
	Bytes                int64
}

// MigrateFiles copies every blob from the other storage backend into the target ("s3" or "local") and verifies each
// copy by size and SHA-256. Nothing is deleted from the source. Blobs already present with the same content are
// skipped, so it is safe to run again. Records in the database keep working: blobs are found by their ID.
func MigrateFiles(c *config.Config, to string, log func(format string, args ...any)) (MigrateFilesResult, error) {
	var res MigrateFilesResult
	if log == nil {
		log = func(string, ...any) {}
	}
	local := &storage.FileSystemStorage{BaseDir: c.Storage.UploadDir}
	var s3 *storage.S3Storage
	if err := storage.ValidateS3Config(S3Config(c)); err != nil {
		return res, fmt.Errorf("config: %w", err)
	}
	s3, err := storage.NewS3(S3Config(c))
	if err != nil {
		return res, err
	}
	if err := s3.Check(); err != nil {
		return res, err
	}
	var src, dst storage.BlobStorage
	switch to {
	case config.StorageS3:
		src, dst = local, s3
	case config.StorageLocal:
		src, dst = s3, local
	default:
		return res, fmt.Errorf("--to must be %q or %q", config.StorageS3, config.StorageLocal)
	}

	err = src.List(func(id string, size int64) error {
		// A copy that is already there with the same size is compared by content; anything else is (re)copied.
		if info, err := dst.Stat(id); err == nil && info.Size == size {
			want, err := hashOf(src, id)
			if err != nil {
				return fmt.Errorf("read %s: %w", id, err)
			}
			if have, err := hashOf(dst, id); err == nil && have == want {
				res.AlreadyThere++
				return nil
			}
		}
		rc, err := src.Open(id)
		if err != nil {
			return fmt.Errorf("read %s: %w", id, err)
		}
		h := sha256.New() // the source is read once: the hash is taken on its way to the target
		_, n, err := dst.Save(id, io.TeeReader(rc, h))
		_ = rc.Close()
		if err != nil {
			return fmt.Errorf("copy %s: %w", id, err)
		}
		if n != size {
			return fmt.Errorf("verification failed for %s: %d bytes copied, %d in the source", id, n, size)
		}
		var sum [sha256.Size]byte
		copy(sum[:], h.Sum(nil))
		got, err := hashOf(dst, id)
		if err != nil || got != sum {
			return fmt.Errorf("verification failed for %s: the copy's SHA-256 does not match the source", id)
		}
		res.Copied++
		res.Bytes += size
		if res.Copied%100 == 0 {
			log("copied %d files", res.Copied)
		}
		return nil
	})
	return res, err
}

func hashOf(s storage.BlobStorage, id string) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	rc, err := s.Open(id)
	if err != nil {
		return sum, err
	}
	defer func() { _ = rc.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, rc); err != nil {
		return sum, err
	}
	copy(sum[:], h.Sum(nil))
	return sum, nil
}

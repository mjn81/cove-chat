package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/engine"
	badgerengine "cove/backend/internal/db/engine/badger"

	badger "github.com/dgraph-io/badger/v4"
)

// DB is Cove's data layer: JSON records under readable string keys, stored in an engine.Engine (BadgerDB by default,
// PostgreSQL when configured). Nothing outside this package sees the engine's types, except the commands that copy
// whole databases.
type DB struct {
	eng engine.Engine
}

// Sentinel errors for common not-found cases. ErrNotFound is the engine's own, so a missing key reads the same on
// every engine.
var (
	ErrNotFound = engine.ErrNotFound
	ErrConflict = errors.New("db: key already exists")
)

// Open initializes the BadgerDB at the given path using the supplied DEK for
// encryption at-rest (via BadgerDB's built-in EncryptionKey option).
// The DEK itself is derived via crypto.DeriveKEK and crypto.DecryptDEK.
func Open(path string, dek []byte) (*DB, error) {
	// Badger reads every table index in its own goroutines while opening, so a damaged file panics the whole
	// process there and cannot be recovered from here. Catch the one failure we know how to recognise up front.
	if err := checkTablesIntact(path); err != nil {
		return nil, err
	}
	eng, err := badgerengine.Open(path, dek)
	if err != nil {
		return nil, err
	}
	return &DB{eng: eng}, nil
}

// OpenEngine wraps an engine that is already open.
func OpenEngine(e engine.Engine) *DB { return &DB{eng: e} }

// Engine returns the underlying engine, for commands that copy a whole database (migrate-db) and for tests.
func (d *DB) Engine() engine.Engine { return d.eng }

// Driver is the engine's name: "badger" or "postgres".
func (d *DB) Driver() string { return d.eng.Name() }

// checkTablesIntact rejects a database directory that holds a table (.sst) file that is empty or filled with zeros.
// That is what NTFS leaves behind when the machine loses power or the process is killed after a file's size was
// committed but before its data reached the disk. Reading such a table makes Badger panic with
// "slice bounds out of range", so report it as an ordinary error that says how to recover instead.
func checkTablesIntact(dir string) error {
	tables, err := filepath.Glob(filepath.Join(dir, "*.sst"))
	if err != nil {
		return fmt.Errorf("db: list tables in %s: %w", dir, err)
	}
	for _, name := range tables {
		zero, err := isAllZero(name)
		if err != nil {
			return fmt.Errorf("db: inspect table %s: %w", name, err)
		}
		if zero {
			return fmt.Errorf("db: table file %s is damaged (it contains only zeros), which usually follows a power loss or a killed process; "+
				"run \"cove-server repair\" to drop it and keep the rest, restore a backup (\"cove-server restore <file>\"), or move %s aside to start empty",
				filepath.Base(name), dir)
		}
	}
	return nil
}

// isAllZero reports whether the file is empty or every byte is zero. It stops at the first non-zero byte, so a
// healthy table costs a single small read.
func isAllZero(name string) (bool, error) {
	f, err := os.Open(name)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, 64<<10)
	for {
		n, err := f.Read(buf)
		for _, b := range buf[:n] {
			if b != 0 {
				return false, nil
			}
		}
		if errors.Is(err, io.EOF) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
	}
}

// Close cleanly shuts down the database, flushing pending writes. Safe to call multiple times (idempotent).
func (d *DB) Close() error { return d.eng.Close() }

// Ping proves the database is open and answering, for the readiness probe. A missing key is success: it proves the
// database answers, not that any particular data exists.
func (d *DB) Ping() error { return d.eng.Ping() }

// RunGC does the engine's periodic upkeep: value-log garbage collection on Badger, nothing on PostgreSQL.
// Recommended to run periodically (e.g., every 5 minutes) in a background goroutine.
func (d *DB) RunGC() error { return d.eng.Maintenance() }

// ---- Generic Key-Value Helpers -------------------------------------------- //

// set marshals v to JSON and stores it at the given key.
func (d *DB) set(key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("db: marshal error for key %q: %w", key, err)
	}
	return d.eng.Set([]byte(key), data)
}

// setIfAbsent writes key only if it does not yet exist. Returns ErrConflict if
// the key is already present.
func (d *DB) setIfAbsent(key string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("db: marshal error for key %q: %w", key, err)
	}
	created, err := d.eng.SetIfAbsent([]byte(key), data)
	if err != nil {
		return err
	}
	if !created {
		return ErrConflict
	}
	return nil
}

// get fetches the key and unmarshals the JSON value into dst.
func (d *DB) get(key string, dst any) error {
	val, err := d.eng.Get([]byte(key))
	if errors.Is(err, engine.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("db: get error for key %q: %w", key, err)
	}
	return json.Unmarshal(val, dst)
}

// update runs a read-modify-write on one key inside a single transaction and
// retries on write conflicts, so concurrent callers (e.g. two sign-ups using
// the same invite) serialize instead of overwriting each other. fn returns
// the error to abort with; a nil error persists the mutated value.
func (d *DB) update(key string, dst any, fn func() error) error {
	return d.eng.Update(func(txn engine.Txn) error {
		// A retried attempt must not see what the previous one wrote into dst.
		reflect.ValueOf(dst).Elem().SetZero()
		val, err := txn.Get([]byte(key))
		if errors.Is(err, engine.ErrNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := json.Unmarshal(val, dst); err != nil {
			return err
		}
		if err := fn(); err != nil {
			return err
		}
		data, err := json.Marshal(dst)
		if err != nil {
			return err
		}
		return txn.Set([]byte(key), data)
	})
}

// delete removes a key from the store.
func (d *DB) delete(key string) error { return d.eng.Delete([]byte(key)) }

// listByPrefix scans all keys that start with prefix and decodes each value
// into a new element produced by newFn. Returns a slice of decoded items.
func (d *DB) listByPrefix(prefix string, newFn func() any) ([]any, error) {
	var results []any
	err := d.eng.Scan([]byte(prefix), engine.ScanOpts{}, func(_, val []byte) error {
		dst := newFn()
		if err := json.Unmarshal(val, dst); err != nil {
			return err
		}
		results = append(results, dst)
		return nil
	})
	return results, err
}

// scanAs decodes every value under prefix into a T, oldest key first, and passes it to fn; fn returns false to stop.
// A value that does not decode is an error.
func scanAs[T any](r engine.Reader, prefix string, o engine.ScanOpts, fn func(key string, v *T) (bool, error)) error {
	return r.Scan([]byte(prefix), o, func(k, val []byte) error {
		var v T
		if err := json.Unmarshal(val, &v); err != nil {
			return err
		}
		more, err := fn(string(k), &v)
		if err != nil {
			return err
		}
		if !more {
			return engine.ErrStopScan
		}
		return nil
	})
}

// listAs returns every value under prefix, decoded, in key order.
func listAs[T any](r engine.Reader, prefix string) ([]*T, error) {
	var out []*T
	err := scanAs(r, prefix, engine.ScanOpts{}, func(_ string, v *T) (bool, error) {
		out = append(out, v)
		return true, nil
	})
	return out, err
}

// ---- Domain Key Helpers ---------------------------------------------------- //

const (
	prefixUser              = "u:"
	prefixChannel           = "c:"
	prefixUserChannel       = "uc:"
	prefixArchived          = "ar:" // ar:{channel}:{user} for every ARCHIVED membership (see members.go)
	prefixMessage           = "m:"
	prefixPresence          = "p:"
	prefixFile              = "f:"
	prefixFileByChannel     = "fc:"
	prefixSession           = "s:"
	prefixRelationship      = "rel:"
	prefixRelationshipInbox = "reli:"
	prefixInvite            = "inv:"
	prefixAudit             = "aud:"
	prefixKnownDevices      = "kd:"
	keyOwner                = "srv:owner"
	keyUpdateNotified       = "srv:update_notified"
	keyDEK                  = "sys:dek"
)

func userKey(id string) string     { return prefixUser + id }
func channelKey(id string) string  { return prefixChannel + id }
func ucKey(uid, cid string) string { return prefixUserChannel + uid + ":" + cid }
func presenceKey(uid string) string  { return prefixPresence + uid }
func fileKey(id string) string       { return prefixFile + id }
func sessionKey(token string) string { return prefixSession + token }
func relationshipKey(fromID, toID string) string {
	return prefixRelationship + fromID + ":" + toID
}
func relationshipInboxKey(toID, fromID string) string {
	return prefixRelationshipInbox + toID + ":" + fromID
}

// ---- DEK Bootstrap -------------------------------------------------------- //

// BootstrapDEK handles the Data Encryption Key lifecycle on server start for the Badger engine:
//   - If a DEK blob already exists in the DB (unencrypted meta bucket), decrypt
//     it with the KEK and return the raw DEK.
//   - If no DEK exists yet, generate one, encrypt it with the KEK, persist it,
//     and return the raw DEK.
//
// The "meta" bucket used here is a separate unencrypted BadgerDB instance solely
// for storing the encrypted DEK; the main DB is opened with the raw DEK. The PostgreSQL engine keeps the same wrapped
// key in its cove_meta table instead (see internal/db/engine/postgres).
func BootstrapDEK(metaPath string, kek []byte) ([]byte, error) {
	metaOpts := badger.DefaultOptions(metaPath).WithLogger(nil)
	metaOpts, err := badgerengine.Tune(metaOpts)
	if err != nil {
		return nil, fmt.Errorf("db: failed to open meta store: %w", err)
	}
	metaDB, err := badger.Open(metaOpts)
	if err != nil {
		return nil, fmt.Errorf("db: failed to open meta store: %w", err)
	}
	defer func() { _ = metaDB.Close() }()

	var encryptedDEK []byte
	err = metaDB.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(keyDEK))
		if errors.Is(err, badger.ErrKeyNotFound) {
			return nil // Will generate below.
		}
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			encryptedDEK = make([]byte, len(val))
			copy(encryptedDEK, val)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}

	if encryptedDEK == nil {
		// First run — generate and persist a DEK.
		rawDEK, err := crypto.GenerateAES256Key()
		if err != nil {
			return nil, err
		}
		encryptedDEK, err = crypto.EncryptDEK(kek, rawDEK)
		if err != nil {
			return nil, err
		}
		if err := metaDB.Update(func(txn *badger.Txn) error {
			return txn.Set([]byte(keyDEK), encryptedDEK)
		}); err != nil {
			return nil, fmt.Errorf("db: failed to persist DEK: %w", err)
		}
		return rawDEK, nil
	}

	// Existing DEK — decrypt and return it.
	return crypto.DecryptDEK(kek, encryptedDEK)
}

// BadgerHasData reports whether an embedded database under dataDir (the configured database.path) exists and holds at
// least one key. It never creates anything and opens the database read-only. Used by the start-up guard, so a server
// switched to PostgreSQL does not quietly start empty beside its old data.
func BadgerHasData(dataDir string, kek []byte) (bool, error) {
	mainPath, metaPath := filepath.Join(dataDir, "main"), filepath.Join(dataDir, "meta")
	for _, p := range []string{mainPath, metaPath} {
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			return false, nil
		}
	}
	dek, err := BootstrapDEK(metaPath, kek) // the meta store exists, so this only reads the stored key
	if err != nil {
		return false, err
	}
	eng, err := badgerengine.OpenReadOnly(mainPath, dek)
	if err != nil {
		return false, err
	}
	defer func() { _ = eng.Close() }()
	empty, err := engine.IsEmpty(eng)
	return !empty, err
}

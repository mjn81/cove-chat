// Package engine defines the small ordered key-value contract Cove's database layer is built on, so the same
// application code runs on BadgerDB (the default, embedded) or PostgreSQL.
//
// Keys and values are plain byte strings. The engine does not interpret them: internal/db stores JSON values under
// readable string keys ("u:<id>", "m:<channel>:<id>", ...). An engine must keep keys in bytewise order, because the
// application relies on prefix scans returning keys sorted and on message IDs sorting by time.
//
// Encryption at rest is the engine's job and holds on every engine: Badger encrypts its files with the data key (DEK),
// the Postgres engine seals every value with AES-256-GCM using the same DEK. See each engine's package comment.
package engine

import (
	"bytes"
	"errors"
	"io"
)

var (
	// ErrNotFound is returned by Get when the key does not exist.
	ErrNotFound = errors.New("engine: key not found")
	// ErrStopScan, returned from a Scan callback, ends the scan early without being an error.
	ErrStopScan = errors.New("engine: stop scan")
	// ErrBadgerBackup is returned by a Restore that was handed a Badger-format backup but runs on an engine that cannot
	// read it (the Postgres engine).
	ErrBadgerBackup = errors.New("engine: this backup is not in the portable format. A BadgerDB-format backup cannot be read by this database: restore it on a Badger install and then run \"cove-server migrate-db --to postgres\"")
)

// ScanOpts tunes a Scan. The zero value scans every key under the prefix in ascending order and reads values.
type ScanOpts struct {
	// Reverse walks the keys in descending order.
	Reverse bool
	// From is the key to start at, inclusive: for a forward scan the first key >= From, for a reverse scan the last
	// key <= From. A From outside the prefix is clamped to the prefix range, so it never leaks keys of another prefix.
	// Nil starts at the beginning (forward) or the end (reverse) of the prefix.
	From []byte
	// Limit stops after that many keys; 0 means no limit.
	Limit int
	// KeysOnly skips reading values; the callback then receives a nil value. It is a hint that saves I/O.
	KeysOnly bool
}

// Reader is what both an Engine and an open transaction can do for reading.
type Reader interface {
	// Get returns a copy of the value, or ErrNotFound.
	Get(key []byte) ([]byte, error)
	// Scan calls fn for every key that starts with prefix, in key order (see ScanOpts). The slices passed to fn are
	// copies the callback may keep. A callback error stops the scan and is returned, except ErrStopScan, which stops
	// it and returns nil. Inside an Update transaction the callback may Get, Set and Delete but must not start a
	// second Scan.
	Scan(prefix []byte, o ScanOpts, fn func(k, v []byte) error) error
}

// Txn is one transaction. It sees its own writes.
type Txn interface {
	Reader
	Set(key, val []byte) error
	// Delete removes key; a missing key is not an error.
	Delete(key []byte) error
}

// Engine is a store of ordered byte keys and values.
type Engine interface {
	Reader
	// Set stores val under key, replacing any value.
	Set(key, val []byte) error
	// SetIfAbsent stores val only when key does not exist yet and reports whether it did. Concurrent callers racing
	// on one key see exactly one true.
	SetIfAbsent(key, val []byte) (bool, error)
	// Delete removes key; a missing key is not an error.
	Delete(key []byte) error
	// Update runs fn in a read-write transaction and commits when it returns nil; any error rolls everything back.
	// The engine retries fn when the transaction conflicts with a concurrent one, so fn must be safe to run again
	// and must not have side effects outside the transaction.
	Update(fn func(Txn) error) error
	// View runs fn against one consistent read-only snapshot.
	View(fn func(Reader) error) error
	// Backup writes every key and value to w. The format belongs to the engine (Badger's stream format, or the
	// portable format for Postgres); Restore of the same engine reads it back.
	Backup(w io.Writer) error
	// Restore loads a Backup into the database, normally an empty one.
	Restore(r io.Reader) error
	// DropAll removes every key.
	DropAll() error
	// Maintenance does periodic upkeep: Badger value-log garbage collection; a no-op where nothing is needed.
	Maintenance() error
	// Ping proves the database is reachable and answering.
	Ping() error
	// Name is the driver name: "badger" or "postgres".
	Name() string
	// Close releases the database. It is safe to call more than once.
	Close() error
}

// PrefixEnd returns the smallest key that is greater than every key starting with prefix, or nil when there is none
// (an empty prefix, or one made only of 0xFF bytes: every key from the prefix on belongs to it).
func PrefixEnd(prefix []byte) []byte {
	end := bytes.Clone(prefix)
	for i := len(end) - 1; i >= 0; i-- {
		if end[i] < 0xFF {
			end[i]++
			return end[:i+1]
		}
	}
	return nil
}

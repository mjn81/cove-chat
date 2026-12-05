// Package badger is the embedded engine: BadgerDB with its files encrypted at rest under the data key. It is the
// default and keeps today's on-disk format and backup stream format exactly.
package badger

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"sync"
	"time"

	"cove/backend/internal/db/engine"

	bgr "github.com/dgraph-io/badger/v4"
)

// Engine implements engine.Engine on BadgerDB.
type Engine struct {
	db       *bgr.DB
	once     sync.Once
	closeErr error
}

var _ engine.Engine = (*Engine)(nil)

// Open opens (or creates) the database at path, encrypting it with dek.
func Open(path string, dek []byte) (*Engine, error) {
	opts := bgr.DefaultOptions(path).
		WithLogger(nil). // suppress chatty default logger; use structured logs instead
		WithEncryptionKey(dek).
		WithIndexCacheSize(64 << 20) // 64MB index cache
	opts, err := Tune(opts)
	if err != nil {
		return nil, fmt.Errorf("db: failed to open BadgerDB at %s: %w", path, err)
	}
	db, err := bgr.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("db: failed to open BadgerDB at %s: %w", path, err)
	}
	return &Engine{db: db}, nil
}

// Name implements engine.Engine.
func (e *Engine) Name() string { return "badger" }

// Close flushes pending writes and releases the directory lock. Safe to call more than once.
func (e *Engine) Close() error {
	e.once.Do(func() { e.closeErr = e.db.Close() })
	return e.closeErr
}

// Ping runs a trivial read transaction. A missing key is success: it proves the database is open and answering.
func (e *Engine) Ping() error {
	return e.db.View(func(txn *bgr.Txn) error {
		_, err := txn.Get([]byte("health:ping"))
		if errors.Is(err, bgr.ErrKeyNotFound) {
			return nil
		}
		return err
	})
}

// Maintenance runs one value-log garbage collection cycle. "Nothing to rewrite" is not an error.
func (e *Engine) Maintenance() error {
	if err := e.db.RunValueLogGC(0.7); err != nil && !errors.Is(err, bgr.ErrNoRewrite) {
		return err
	}
	return nil
}

func get(txn *bgr.Txn, key []byte) ([]byte, error) {
	item, err := txn.Get(key)
	if errors.Is(err, bgr.ErrKeyNotFound) {
		return nil, engine.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return item.ValueCopy(nil)
}

// Get implements engine.Reader.
func (e *Engine) Get(key []byte) ([]byte, error) {
	var out []byte
	err := e.db.View(func(txn *bgr.Txn) (err error) {
		out, err = get(txn, key)
		return err
	})
	return out, err
}

// Set implements engine.Engine.
func (e *Engine) Set(key, val []byte) error {
	return e.Update(func(t engine.Txn) error { return t.Set(key, val) })
}

// SetIfAbsent implements engine.Engine. Badger detects the conflict between two racing transactions and the retry in
// Update then sees the key, so exactly one caller wins.
func (e *Engine) SetIfAbsent(key, val []byte) (bool, error) {
	created := false
	err := e.Update(func(t engine.Txn) error {
		created = false
		if _, err := t.Get(key); err == nil {
			return nil
		} else if !errors.Is(err, engine.ErrNotFound) {
			return err
		}
		created = true
		return t.Set(key, val)
	})
	return created && err == nil, err
}

// Delete implements engine.Engine.
func (e *Engine) Delete(key []byte) error {
	return e.Update(func(t engine.Txn) error { return t.Delete(key) })
}

// maxAttempts bounds how often a conflicting transaction is retried.
const maxAttempts = 200

// Update implements engine.Engine, retrying on write conflicts.
func (e *Engine) Update(fn func(engine.Txn) error) error {
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		err = e.db.Update(func(txn *bgr.Txn) error { return fn(&txnWrap{txn}) })
		if !errors.Is(err, bgr.ErrConflict) {
			return err
		}
		// Jittered backoff so racing writers stop colliding in lockstep.
		time.Sleep(time.Duration(rand.Intn(1+attempt)) * 100 * time.Microsecond)
	}
	return err
}

// View implements engine.Engine.
func (e *Engine) View(fn func(engine.Reader) error) error {
	return e.db.View(func(txn *bgr.Txn) error { return fn(&txnWrap{txn}) })
}

// Scan implements engine.Reader.
func (e *Engine) Scan(prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	return e.db.View(func(txn *bgr.Txn) error { return scan(txn, prefix, o, fn) })
}

type txnWrap struct{ txn *bgr.Txn }

func (t *txnWrap) Get(key []byte) ([]byte, error) { return get(t.txn, key) }
func (t *txnWrap) Set(key, val []byte) error      { return t.txn.Set(bytes.Clone(key), bytes.Clone(val)) }
func (t *txnWrap) Delete(key []byte) error        { return t.txn.Delete(bytes.Clone(key)) }
func (t *txnWrap) Scan(prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	return scan(t.txn, prefix, o, fn)
}

func scan(txn *bgr.Txn, prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	opts := bgr.DefaultIteratorOptions
	opts.PrefetchValues = !o.KeysOnly
	if o.Limit > 0 && o.Limit < opts.PrefetchSize {
		opts.PrefetchSize = o.Limit
	}
	var seek []byte
	if o.Reverse {
		opts.Reverse = true
		// Reverse seek lands on the last key <= seek, so start at the prefix's upper bound (nil: the very last key)
		// or at From when that is inside the prefix. A key equal to the bound belongs to another prefix and is skipped
		// below.
		end := engine.PrefixEnd(prefix)
		seek = end
		if o.From != nil && (end == nil || bytes.Compare(o.From, end) < 0) {
			seek = o.From
		}
	} else {
		opts.Prefix = prefix
		seek = prefix
		if o.From != nil && bytes.Compare(o.From, prefix) > 0 {
			seek = o.From
		}
	}
	it := txn.NewIterator(opts)
	defer it.Close()
	n := 0
	for it.Seek(seek); it.Valid(); it.Next() {
		item := it.Item()
		if !bytes.HasPrefix(item.Key(), prefix) {
			if o.Reverse && bytes.Compare(item.Key(), prefix) > 0 {
				continue // the upper bound itself (reverse) belongs to the next prefix
			}
			return nil
		}
		k := item.KeyCopy(nil)
		var v []byte
		if !o.KeysOnly {
			var err error
			if v, err = item.ValueCopy(nil); err != nil {
				return err
			}
		}
		if err := fn(k, v); err != nil {
			if errors.Is(err, engine.ErrStopScan) {
				return nil
			}
			return err
		}
		n++
		if o.Limit > 0 && n >= o.Limit {
			return nil
		}
	}
	return nil
}

// Backup streams a consistent snapshot of every key in Badger's backup format.
func (e *Engine) Backup(w io.Writer) error {
	_, err := e.db.Backup(w, 0)
	return err
}

// Restore loads a Badger-format backup. A portable backup (made on a Postgres install) is accepted too, so a backup
// can be carried from either engine to a Badger install.
func (e *Engine) Restore(r io.Reader) error {
	br := bufio.NewReaderSize(r, 1<<20)
	head, _ := br.Peek(len(engine.PortableMagic))
	if string(head) != engine.PortableMagic {
		return e.db.Load(br, 256)
	}
	wb := e.db.NewWriteBatch()
	defer wb.Cancel()
	err := engine.ReadPortable(br, func(batch []engine.KV) error {
		for _, kv := range batch {
			if err := wb.Set(kv.Key, kv.Value); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return wb.Flush()
}

// DropAll removes every key.
func (e *Engine) DropAll() error { return e.db.DropAll() }

// OpenReadOnly opens an existing database to look inside it (the start-up guard, migrate-db) without writing any
// record. Badger's own read-only mode is not available on Windows and refuses a database that was not closed cleanly,
// so the normal open is used; it only replays the log.
func OpenReadOnly(path string, dek []byte) (*Engine, error) {
	opts := bgr.DefaultOptions(path).WithLogger(nil).WithEncryptionKey(dek).WithIndexCacheSize(64 << 20)
	db, err := bgr.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("db: failed to open BadgerDB at %s read-only: %w", path, err)
	}
	return &Engine{db: db}, nil
}

package badger

import (
	"fmt"
	"path/filepath"

	bgr "github.com/dgraph-io/badger/v4"
)

// Compact makes databases opened afterwards use small buffers, for hosts with little memory. Set it at start-up.
// The on-disk format is the same either way.
var Compact bool

// Tune applies Compact to the options a database is about to be opened with.
//
// Badger replays a log left by an unclean shutdown into a buffer of the size it is opened with, and a log written with
// larger buffers would not fit. So a database with leftover logs is first opened and closed with the untouched options,
// which writes them out as tables.
func Tune(opts bgr.Options) (bgr.Options, error) {
	if smallFiles.Load() {
		opts = opts.WithValueLogFileSize(32 << 20) // test binaries only, see testtune.go
	}
	if !Compact {
		return opts, nil
	}
	logs, err := filepath.Glob(filepath.Join(opts.Dir, "*.mem"))
	if err != nil {
		return opts, fmt.Errorf("db: list logs in %s: %w", opts.Dir, err)
	}
	if len(logs) > 0 {
		db, err := bgr.Open(opts)
		if err != nil {
			return opts, err
		}
		if err := db.Close(); err != nil {
			return opts, err
		}
	}
	// Badger's defaults are 5 write buffers of 64 MiB and a 256 MiB block cache.
	return opts.
		WithMemTableSize(16 << 20).
		WithNumMemtables(2).
		WithNumCompactors(2).
		WithBlockCacheSize(16 << 20).
		WithIndexCacheSize(16 << 20), nil
}

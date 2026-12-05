package badger_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"cove/backend/internal/db/engine"
	"cove/backend/internal/db/engine/badger"
)

// A server that was killed with large buffers must still open, with all its data, once it runs with small ones.
func TestCompactOpensAnUncleanDatabase(t *testing.T) {
	t.Cleanup(func() { badger.Compact = false })
	dek := bytes.Repeat([]byte{7}, 32)
	dir := t.TempDir()
	large, err := badger.Open(dir, dek)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = large.Close() }()
	// More than one small buffer holds, and less than one large one, so it is all still in the log.
	const n = 3000
	val := bytes.Repeat([]byte("x"), 10<<10)
	for i := range n {
		if err := large.Set(fmt.Appendf(nil, "k:%05d", i), val); err != nil {
			t.Fatal(err)
		}
	}

	// Copying the files of the open database is what a kill leaves behind.
	killed := t.TempDir()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Name() == "LOCK" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(killed, f.Name()), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if logs, _ := filepath.Glob(filepath.Join(killed, "*.mem")); len(logs) == 0 {
		t.Fatal("no log left behind, the test proves nothing")
	}

	badger.Compact = true
	for attempt := range 2 {
		small, err := badger.Open(killed, dek)
		if err != nil {
			t.Fatalf("open %d: %v", attempt, err)
		}
		got := 0
		if err := small.Scan([]byte("k:"), engine.ScanOpts{KeysOnly: true}, func(_, _ []byte) error {
			got++
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if got != n {
			t.Fatalf("open %d: %d keys, want %d", attempt, got, n)
		}
		if err := small.Close(); err != nil {
			t.Fatal(err)
		}
		// A clean shutdown leaves no log, so later starts open once.
		if logs, _ := filepath.Glob(filepath.Join(killed, "*.mem")); len(logs) != 0 {
			t.Fatalf("logs left after a clean close: %v", logs)
		}
	}
}

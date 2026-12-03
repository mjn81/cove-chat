// Package enginetest is the conformance suite every engine.Engine must pass. An engine's test calls Run with a
// factory that returns a fresh, empty engine and closes it when the test ends.
package enginetest

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"cove/backend/internal/db/engine"
)

// Factory returns a new empty engine for t and registers its own cleanup.
type Factory func(t *testing.T) engine.Engine

// Run runs the whole suite.
func Run(t *testing.T, factory Factory) {
	tests := []struct {
		name string
		fn   func(*testing.T, engine.Engine)
	}{
		{"GetSetDelete", testGetSetDelete},
		{"PrefixBounds", testPrefixBounds},
		{"PrefixEndsInFF", testPrefixEndsInFF},
		{"OrderingAndReverse", testOrdering},
		{"FromIsInclusiveAndClamped", testFrom},
		{"LimitKeysOnlyStop", testLimitKeysOnlyStop},
		{"PagingOverManyKeys", testManyKeys},
		{"SetIfAbsentRace", testSetIfAbsentRace},
		{"UpdateIsolationUnderConcurrency", testUpdateConcurrency},
		{"UpdateRollbackOnError", testUpdateRollback},
		{"UpdateSeesOwnWritesAndMutatesWhileScanning", testUpdateOwnWrites},
		{"ViewSnapshot", testView},
		{"BackupRestoreRoundTrip", testBackupRestore},
		{"DropAll", testDropAll},
		{"LargeValues", testLargeValues},
		{"BinaryKeysAndValues", testBinary},
		{"PingAndMaintenance", testPingMaintenance},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { tc.fn(t, factory(t)) })
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func collect(t *testing.T, r engine.Reader, prefix string, o engine.ScanOpts) []string {
	t.Helper()
	var out []string
	must(t, r.Scan([]byte(prefix), o, func(k, _ []byte) error {
		out = append(out, string(k))
		return nil
	}))
	return out
}

func equal(t *testing.T, got, want []string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func put(t *testing.T, e engine.Engine, keys ...string) {
	t.Helper()
	for _, k := range keys {
		must(t, e.Set([]byte(k), []byte("v:"+k)))
	}
}

func testGetSetDelete(t *testing.T, e engine.Engine) {
	if _, err := e.Get([]byte("missing")); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("Get of a missing key: %v, want ErrNotFound", err)
	}
	must(t, e.Set([]byte("k"), []byte("one")))
	must(t, e.Set([]byte("k"), []byte("two")))
	got, err := e.Get([]byte("k"))
	must(t, err)
	if string(got) != "two" {
		t.Fatalf("got %q, want the overwritten value", got)
	}
	must(t, e.Set([]byte("empty"), nil))
	if v, err := e.Get([]byte("empty")); err != nil || len(v) != 0 {
		t.Fatalf("empty value: %q, %v", v, err)
	}
	must(t, e.Delete([]byte("k")))
	must(t, e.Delete([]byte("k"))) // deleting twice is fine
	if _, err := e.Get([]byte("k")); !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("deleted key still readable: %v", err)
	}
	// The returned slice is the caller's: changing it must not change the store.
	must(t, e.Set([]byte("c"), []byte("abc")))
	g, _ := e.Get([]byte("c"))
	g[0] = 'X'
	if g2, _ := e.Get([]byte("c")); string(g2) != "abc" {
		t.Fatalf("Get returned a slice that aliases the store: %q", g2)
	}
}

func testPrefixBounds(t *testing.T, e engine.Engine) {
	put(t, e, "a:1", "a:2", "a:", "ab:1", "a;1", "a9", "b:1", "a", "A:1", "b")
	equal(t, collect(t, e, "a:", engine.ScanOpts{}), []string{"a:", "a:1", "a:2"})
	equal(t, collect(t, e, "a:", engine.ScanOpts{Reverse: true}), []string{"a:2", "a:1", "a:"})
	equal(t, collect(t, e, "ab:", engine.ScanOpts{}), []string{"ab:1"})
	equal(t, collect(t, e, "zz", engine.ScanOpts{}), nil)
	all := collect(t, e, "", engine.ScanOpts{})
	if len(all) != 10 {
		t.Fatalf("empty prefix returned %d keys, want all 10", len(all))
	}
	// The key right after the prefix range must never come back from a reverse scan of that prefix.
	equal(t, collect(t, e, "a", engine.ScanOpts{Reverse: true, Limit: 1}), []string{"ab:1"})
}

func testPrefixEndsInFF(t *testing.T, e engine.Engine) {
	keys := [][]byte{
		{0x01}, {0x01, 0xFF}, {0x01, 0xFF, 0x00}, {0x01, 0xFF, 0xFF}, {0x02}, {0xFF}, {0xFF, 0x01}, {0xFF, 0xFF},
	}
	for _, k := range keys {
		must(t, e.Set(k, []byte("x")))
	}
	count := func(prefix []byte, rev bool) int {
		n := 0
		must(t, e.Scan(prefix, engine.ScanOpts{Reverse: rev}, func(_, _ []byte) error { n++; return nil }))
		return n
	}
	for _, rev := range []bool{false, true} {
		if n := count([]byte{0x01, 0xFF}, rev); n != 3 {
			t.Fatalf("prefix 01FF (reverse=%v) returned %d keys, want 3", rev, n)
		}
		if n := count([]byte{0xFF}, rev); n != 3 {
			t.Fatalf("prefix FF (reverse=%v) returned %d keys, want 3", rev, n)
		}
		if n := count([]byte{0xFF, 0xFF}, rev); n != 1 {
			t.Fatalf("prefix FFFF (reverse=%v) returned %d keys, want 1", rev, n)
		}
	}
}

func testOrdering(t *testing.T, e engine.Engine) {
	put(t, e, "m:c:3", "m:c:1", "m:c:2", "m:c:10", "m:d:1")
	equal(t, collect(t, e, "m:c:", engine.ScanOpts{}), []string{"m:c:1", "m:c:10", "m:c:2", "m:c:3"})
	equal(t, collect(t, e, "m:c:", engine.ScanOpts{Reverse: true}), []string{"m:c:3", "m:c:2", "m:c:10", "m:c:1"})
}

func testFrom(t *testing.T, e engine.Engine) {
	put(t, e, "p:1", "p:3", "p:5", "p:7", "q:1", "o:9")
	// Forward From is inclusive and may point between keys.
	equal(t, collect(t, e, "p:", engine.ScanOpts{From: []byte("p:3")}), []string{"p:3", "p:5", "p:7"})
	equal(t, collect(t, e, "p:", engine.ScanOpts{From: []byte("p:4")}), []string{"p:5", "p:7"})
	// Reverse From is inclusive too: the last key <= From.
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("p:5")}), []string{"p:5", "p:3", "p:1"})
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("p:4")}), []string{"p:3", "p:1"})
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("p:0")}), nil)
	// A From outside the prefix is clamped, never leaking the neighbouring prefixes.
	equal(t, collect(t, e, "p:", engine.ScanOpts{From: []byte("a")}), []string{"p:1", "p:3", "p:5", "p:7"})
	equal(t, collect(t, e, "p:", engine.ScanOpts{From: []byte("z")}), nil)
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("z")}), []string{"p:7", "p:5", "p:3", "p:1"})
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("a")}), nil)
	// Paging backwards like the message list does: the page before a cursor.
	equal(t, collect(t, e, "p:", engine.ScanOpts{Reverse: true, From: []byte("p:7"), Limit: 2}), []string{"p:7", "p:5"})
}

func testLimitKeysOnlyStop(t *testing.T, e engine.Engine) {
	put(t, e, "l:1", "l:2", "l:3", "l:4")
	equal(t, collect(t, e, "l:", engine.ScanOpts{Limit: 2}), []string{"l:1", "l:2"})
	equal(t, collect(t, e, "l:", engine.ScanOpts{Limit: 2, Reverse: true}), []string{"l:4", "l:3"})
	equal(t, collect(t, e, "l:", engine.ScanOpts{Limit: 100}), []string{"l:1", "l:2", "l:3", "l:4"})

	must(t, e.Scan([]byte("l:"), engine.ScanOpts{KeysOnly: true}, func(k, v []byte) error {
		if len(v) != 0 {
			t.Fatalf("KeysOnly passed a value for %s", k)
		}
		return nil
	}))
	// Values are the stored ones when not KeysOnly.
	must(t, e.Scan([]byte("l:"), engine.ScanOpts{}, func(k, v []byte) error {
		if string(v) != "v:"+string(k) {
			t.Fatalf("value of %s is %q", k, v)
		}
		return nil
	}))
	var seen []string
	err := e.Scan([]byte("l:"), engine.ScanOpts{}, func(k, _ []byte) error {
		seen = append(seen, string(k))
		if len(seen) == 2 {
			return engine.ErrStopScan
		}
		return nil
	})
	if err != nil || len(seen) != 2 {
		t.Fatalf("ErrStopScan: err=%v seen=%v", err, seen)
	}
	boom := errors.New("boom")
	if err := e.Scan([]byte("l:"), engine.ScanOpts{}, func(_, _ []byte) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("a callback error must come back, got %v", err)
	}
}

func testManyKeys(t *testing.T, e engine.Engine) {
	const n = 1300 // more than one internal page
	must(t, e.Update(func(tx engine.Txn) error {
		for i := 0; i < n; i++ {
			if err := tx.Set([]byte(fmt.Sprintf("big:%05d", i)), []byte("x")); err != nil {
				return err
			}
		}
		return nil
	}))
	put(t, e, "bih", "bij")
	fwd := collect(t, e, "big:", engine.ScanOpts{})
	if len(fwd) != n || fwd[0] != "big:00000" || fwd[n-1] != "big:01299" {
		t.Fatalf("forward scan returned %d keys (%v .. %v)", len(fwd), fwd[0], fwd[len(fwd)-1])
	}
	rev := collect(t, e, "big:", engine.ScanOpts{Reverse: true})
	if len(rev) != n || rev[0] != "big:01299" || rev[n-1] != "big:00000" {
		t.Fatalf("reverse scan returned %d keys", len(rev))
	}
	lim := collect(t, e, "big:", engine.ScanOpts{Reverse: true, Limit: 700, From: []byte("big:01000")})
	if len(lim) != 700 || lim[0] != "big:01000" || lim[699] != "big:00301" {
		t.Fatalf("limited reverse scan: %d keys, %v .. %v", len(lim), lim[0], lim[len(lim)-1])
	}
}

func testSetIfAbsentRace(t *testing.T, e engine.Engine) {
	const workers = 32
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ok, err := e.SetIfAbsent([]byte("owner"), []byte(fmt.Sprint(i)))
			if err != nil {
				t.Errorf("SetIfAbsent: %v", err)
				return
			}
			if ok {
				wins.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("%d callers created the key, want exactly 1", wins.Load())
	}
	ok, err := e.SetIfAbsent([]byte("owner"), []byte("late"))
	must(t, err)
	if ok {
		t.Fatal("SetIfAbsent overwrote an existing key")
	}
}

func testUpdateConcurrency(t *testing.T, e engine.Engine) {
	must(t, e.Set([]byte("counter"), []byte("0")))
	const workers, each = 12, 8
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < each; i++ {
				err := e.Update(func(tx engine.Txn) error {
					v, err := tx.Get([]byte("counter"))
					if err != nil {
						return err
					}
					var n int
					_, _ = fmt.Sscan(string(v), &n)
					return tx.Set([]byte("counter"), []byte(fmt.Sprint(n+1)))
				})
				if err != nil {
					t.Errorf("Update: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	v, err := e.Get([]byte("counter"))
	must(t, err)
	if string(v) != fmt.Sprint(workers*each) {
		t.Fatalf("counter is %s, want %d: increments were lost", v, workers*each)
	}
}

func testUpdateRollback(t *testing.T, e engine.Engine) {
	must(t, e.Set([]byte("keep"), []byte("1")))
	boom := errors.New("boom")
	err := e.Update(func(tx engine.Txn) error {
		must(t, tx.Set([]byte("new"), []byte("x")))
		must(t, tx.Delete([]byte("keep")))
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Update returned %v, want the callback error", err)
	}
	if _, err := e.Get([]byte("new")); !errors.Is(err, engine.ErrNotFound) {
		t.Fatal("a write of a failed transaction was kept")
	}
	if _, err := e.Get([]byte("keep")); err != nil {
		t.Fatal("a delete of a failed transaction was kept")
	}
}

func testUpdateOwnWrites(t *testing.T, e engine.Engine) {
	put(t, e, "t:1", "t:2", "t:3")
	must(t, e.Update(func(tx engine.Txn) error {
		must(t, tx.Set([]byte("t:4"), []byte("new")))
		if v, err := tx.Get([]byte("t:4")); err != nil || string(v) != "new" {
			t.Fatalf("a transaction must read its own write: %q %v", v, err)
		}
		// Deleting and getting from inside a scan callback must work (retention and channel purges do it).
		return tx.Scan([]byte("t:"), engine.ScanOpts{}, func(k, _ []byte) error {
			if _, err := tx.Get(k); err != nil {
				return err
			}
			if string(k) == "t:2" {
				return tx.Delete(k)
			}
			return nil
		})
	}))
	equal(t, collect(t, e, "t:", engine.ScanOpts{}), []string{"t:1", "t:3", "t:4"})
}

func testView(t *testing.T, e engine.Engine) {
	put(t, e, "s:1", "s:2")
	must(t, e.View(func(r engine.Reader) error {
		equal(t, collect(t, r, "s:", engine.ScanOpts{}), []string{"s:1", "s:2"})
		if _, err := r.Get([]byte("s:1")); err != nil {
			return err
		}
		if _, err := r.Get([]byte("nope")); !errors.Is(err, engine.ErrNotFound) {
			t.Fatalf("view Get of a missing key: %v", err)
		}
		return nil
	}))
}

func fill(t *testing.T, e engine.Engine) {
	t.Helper()
	for i := 0; i < 600; i++ {
		must(t, e.Set([]byte(fmt.Sprintf("u:%04d", i)), []byte(fmt.Sprintf(`{"id":%d}`, i))))
	}
	must(t, e.Set([]byte{0x00, 0xFF, 0x01}, []byte{0, 1, 2, 255}))
	must(t, e.Set([]byte("empty"), nil))
}

func testBackupRestore(t *testing.T, e engine.Engine) {
	fill(t, e)
	var buf bytes.Buffer
	must(t, e.Backup(&buf))
	var before engine.Digest
	must(t, e.View(func(r engine.Reader) (err error) { before, err = engine.DigestOf(r); return }))

	must(t, e.DropAll())
	must(t, e.Restore(bytes.NewReader(buf.Bytes())))
	var after engine.Digest
	must(t, e.View(func(r engine.Reader) (err error) { after, err = engine.DigestOf(r); return }))
	if before != after || before.Count != 602 {
		t.Fatalf("data changed over a backup/restore round trip: %v -> %v", before, after)
	}
	// A restore merges into existing data without failing.
	must(t, e.Restore(bytes.NewReader(buf.Bytes())))
}

func testDropAll(t *testing.T, e engine.Engine) {
	fill(t, e)
	must(t, e.DropAll())
	var empty bool
	must(t, e.View(func(r engine.Reader) (err error) { empty, err = engine.IsEmpty(r); return }))
	if !empty {
		t.Fatal("DropAll left keys behind")
	}
	// And the database is still usable afterwards.
	must(t, e.Set([]byte("again"), []byte("1")))
	if _, err := e.Get([]byte("again")); err != nil {
		t.Fatal(err)
	}
}

func testLargeValues(t *testing.T, e engine.Engine) {
	big := make([]byte, 3<<20)
	_, _ = rand.Read(big)
	must(t, e.Set([]byte("blob"), big))
	got, err := e.Get([]byte("blob"))
	must(t, err)
	if !bytes.Equal(got, big) {
		t.Fatal("a 3 MB value came back different")
	}
	var scanned int
	must(t, e.Scan([]byte("blob"), engine.ScanOpts{}, func(_, v []byte) error { scanned = len(v); return nil }))
	if scanned != len(big) {
		t.Fatalf("scan returned %d bytes of the large value", scanned)
	}
}

func testBinary(t *testing.T, e engine.Engine) {
	keys := [][]byte{{0x00}, {0x00, 0x00}, {0x00, 0x01}, {0x7F}, {0x80}, {0xFE, 0xFF}, {0xFF}}
	for i, k := range keys {
		must(t, e.Set(k, []byte{byte(i), 0x00, 0xFF}))
	}
	var got [][]byte
	must(t, e.Scan(nil, engine.ScanOpts{}, func(k, v []byte) error { got = append(got, k); return nil }))
	if len(got) != len(keys) {
		t.Fatalf("got %d keys, want %d", len(got), len(keys))
	}
	for i := range keys {
		if !bytes.Equal(got[i], keys[i]) {
			t.Fatalf("key %d is %x, want %x: keys must sort bytewise", i, got[i], keys[i])
		}
	}
	v, err := e.Get([]byte{0x00, 0x01})
	must(t, err)
	if !bytes.Equal(v, []byte{2, 0, 0xFF}) {
		t.Fatalf("binary value came back %x", v)
	}
}

func testPingMaintenance(t *testing.T, e engine.Engine) {
	must(t, e.Ping())
	must(t, e.Maintenance())
	if e.Name() == "" {
		t.Fatal("an engine must report its name")
	}
}

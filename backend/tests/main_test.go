package tests

import (
	"os"
	"testing"

	"cove/backend/internal/crypto"
	badgerengine "cove/backend/internal/db/engine/badger"
)

// Most of the suite's time used to go to Argon2id: every test derives a key-encryption key and registers users, each
// at the production cost (64 MiB, several passes). The tests check what the server does with a hash, not how hard it
// is to crack, so the whole package runs at the smallest legal cost. The cost itself is covered in internal/crypto.
func TestMain(m *testing.M) {
	crypto.UseCheapKDFForTests()
	// Every test opens its own embedded database. With Badger's default buffers each open maps and extends several
	// hundred MiB of files, which dominates the run once tests execute in parallel (and is far worse on Windows).
	// The low-memory buffers (same on-disk format, same code paths) make an open several times cheaper. The default
	// buffers stay covered by the engine's own tests in internal/db/engine/badger.
	badgerengine.Compact = true
	badgerengine.UseSmallFilesForTests()
	os.Exit(m.Run())
}

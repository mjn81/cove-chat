package postgres

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"testing"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/engine"
	"cove/backend/internal/db/engine/enginetest"
)

// testDSN is the database the integration tests run against. They skip without it; CI sets it (see
// .github/workflows/ci.yml, job backend-postgres).
func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("COVE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("COVE_TEST_POSTGRES_DSN is not set; skipping the PostgreSQL integration tests")
	}
	return dsn
}

func newEngine(t *testing.T) *Engine {
	cfg := Config{DSN: testDSN(t), Schema: RandomSchema(), MaxConns: 20}
	e, err := Open(context.Background(), cfg, crypto.DeriveKEK("test-master-password"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = e.Close()
		if err := DropSchema(context.Background(), cfg); err != nil {
			t.Logf("could not drop test schema %s: %v", cfg.Schema, err)
		}
	})
	return e
}

func TestConformance(t *testing.T) {
	testDSN(t)
	enginetest.Run(t, func(t *testing.T) engine.Engine { return newEngine(t) })
}

func TestRestoreRefusesBadgerBackup(t *testing.T) {
	e := newEngine(t)
	// Badger's stream starts with a length-prefixed protobuf, not with the portable header.
	err := e.Restore(bytes.NewReader([]byte{0x0a, 0x1b, 0x08, 0x01, 0x12, 0x03, 'k', 'e', 'y'}))
	if !errors.Is(err, engine.ErrBadgerBackup) || !strings.Contains(err.Error(), "migrate-db") {
		t.Fatalf("got %v, want an error naming the migrate command", err)
	}
}

func TestValuesAreEncryptedInTheTable(t *testing.T) {
	e := newEngine(t)
	secret := []byte(`{"text":"the quick brown fox"}`)
	if err := e.Set([]byte("m:c1:m1"), secret); err != nil {
		t.Fatal(err)
	}
	var raw []byte
	if err := e.pool.QueryRow(context.Background(), `SELECT v FROM `+e.kv+` WHERE k = $1`, []byte("m:c1:m1")).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("quick brown fox")) {
		t.Fatal("the value is stored in plaintext")
	}
	// A value copied onto another key must not decrypt: the key is bound in as associated data.
	if _, err := e.pool.Exec(context.Background(), `INSERT INTO `+e.kv+` (k, v) VALUES ($1, $2)`, []byte("m:c1:other"), raw); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Get([]byte("m:c1:other")); err == nil {
		t.Fatal("a value moved to another key was accepted")
	}
}

func TestReopenKeepsDataAndRejectsWrongPassword(t *testing.T) {
	cfg := Config{DSN: testDSN(t), Schema: RandomSchema()}
	kek := crypto.DeriveKEK("one-password")
	e, err := Open(context.Background(), cfg, kek)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = DropSchema(context.Background(), cfg) })
	if err := e.Set([]byte("k"), []byte("v")); err != nil {
		t.Fatal(err)
	}
	_ = e.Close()

	again, err := Open(context.Background(), cfg, kek)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if v, err := again.Get([]byte("k")); err != nil || string(v) != "v" {
		t.Fatalf("data lost over a reopen: %q %v", v, err)
	}
	if _, err := Open(context.Background(), cfg, crypto.DeriveKEK("another")); err == nil {
		t.Fatal("opened with the wrong master password")
	}
}

func TestHasData(t *testing.T) {
	cfg := Config{DSN: testDSN(t), Schema: RandomSchema()}
	t.Cleanup(func() { _ = DropSchema(context.Background(), cfg) })
	if has, err := HasData(context.Background(), cfg); err != nil || has {
		t.Fatalf("a missing schema reported data: %v %v", has, err)
	}
	e, err := Open(context.Background(), cfg, crypto.DeriveKEK("p"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if has, _ := HasData(context.Background(), cfg); has {
		t.Fatal("an empty database reported data")
	}
	_ = e.Set([]byte("k"), []byte("v"))
	if has, _ := HasData(context.Background(), cfg); !has {
		t.Fatal("a database with a key reported no data")
	}
}

// ---- no database needed ----------------------------------------------------------------------------------------- //

func TestValidateConfig(t *testing.T) {
	for name, tc := range map[string]struct {
		cfg Config
		ok  bool
	}{
		"empty dsn":      {Config{}, false},
		"url":            {Config{DSN: "postgres://u:p@localhost:5432/cove"}, true},
		"bad schema":     {Config{DSN: "postgres://localhost/cove", Schema: "a;drop"}, false},
		"named schema":   {Config{DSN: "postgres://localhost/cove", Schema: "cove_app"}, true},
		"negative conns": {Config{DSN: "postgres://localhost/cove", MaxConns: -1}, false},
	} {
		if err := ValidateConfig(tc.cfg); (err == nil) != tc.ok {
			t.Errorf("%s: ValidateConfig = %v, want ok=%v", name, err, tc.ok)
		}
	}
}

func TestErrorsNeverEchoTheDSN(t *testing.T) {
	fake := "hunter" + "2-secret"
	err := ValidateConfig(Config{DSN: "postgres://user:" + fake + "@bad host/db"})
	if err != nil && strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("the password is in the error: %v", err)
	}
	r := redactErr("connect", errors.New("dial postgres://user:"+fake+"@h/db failed"), "postgres://user:"+fake+"@h/db")
	if strings.Contains(r.Error(), "hunter2") {
		t.Fatalf("redactErr leaked the DSN: %v", r)
	}
}

func TestSealBindsTheKeyAndRandomisesNonces(t *testing.T) {
	dek := make([]byte, 32)
	_, _ = rand.Read(dek)
	block, _ := aes.NewCipher(dek)
	gcm, _ := cipher.NewGCM(block)
	e := &Engine{aead: gcm}

	a, _ := e.seal([]byte("k1"), []byte("same"))
	b, _ := e.seal([]byte("k1"), []byte("same"))
	if bytes.Equal(a, b) {
		t.Fatal("two seals of the same value are identical: the nonce is not random")
	}
	if v, err := e.open([]byte("k1"), a); err != nil || string(v) != "same" {
		t.Fatalf("open: %q %v", v, err)
	}
	if _, err := e.open([]byte("k2"), a); err == nil {
		t.Fatal("a value opened under a different key")
	}
	a[len(a)-1] ^= 1
	if _, err := e.open([]byte("k1"), a); err == nil {
		t.Fatal("a tampered value was accepted")
	}
}

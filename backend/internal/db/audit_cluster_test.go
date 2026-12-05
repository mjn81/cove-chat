package db

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/engine/postgres"
	"cove/backend/internal/models"

	"github.com/google/uuid"
)

// Two servers of a cluster append to one audit chain at the same time. They share no mutex, so this calls the
// unlocked append on two separate connections pools: the serializable transaction alone must keep the chain whole.
func TestAuditChainDoesNotForkAcrossServers(t *testing.T) {
	dsn := os.Getenv("COVE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("needs PostgreSQL (COVE_TEST_POSTGRES_DSN): a cluster requires it")
	}
	cfg := postgres.Config{DSN: dsn, Schema: postgres.RandomSchema(), MaxConns: 4}
	kek := crypto.DeriveKEK("audit-cluster-test")
	open := func() *DB {
		eng, err := postgres.Open(context.Background(), cfg, kek)
		if err != nil {
			t.Fatal(err)
		}
		return OpenEngine(eng)
	}
	a, b := open(), open()
	t.Cleanup(func() {
		_ = a.Close()
		_ = b.Close()
		_ = postgres.DropSchema(context.Background(), cfg)
	})
	const each = 40
	var wg sync.WaitGroup
	for _, d := range []*DB{a, b} {
		wg.Add(1)
		go func(d *DB) {
			defer wg.Done()
			for range each {
				if err := d.appendAudit(&models.AuditEntry{ID: uuid.NewString(), Action: "test", At: time.Now().UTC()}); err != nil {
					t.Error(err)
					return
				}
			}
		}(d)
	}
	wg.Wait()
	res, err := a.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Entries != 2*each {
		t.Fatalf("chain after concurrent appends: %+v", res)
	}
}

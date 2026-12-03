package backends_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cove/backend/internal/backends"
	"cove/backend/internal/config"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/db/engine"
	"cove/backend/internal/db/engine/postgres"
	"cove/backend/internal/models"
	"cove/backend/internal/storage"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("COVE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("COVE_TEST_POSTGRES_DSN is not set; skipping the PostgreSQL migration tests")
	}
	return dsn
}

func baseConfig(t *testing.T) *config.Config {
	return &config.Config{
		Database: config.DatabaseConfig{Driver: config.DriverBadger, Path: filepath.Join(t.TempDir(), "db"), MaxConns: 5, Schema: "public"},
		Storage:  config.StorageConfig{Backend: config.StorageLocal, UploadDir: filepath.Join(t.TempDir(), "uploads"), S3: &config.S3Config{UseSSL: true, Prefix: "cove/"}},
	}
}

var kek = crypto.DeriveKEK("migration-test-password")

// seedBadger writes a realistic mix of records (including a large one) into a new Badger database and returns its digest.
func seedBadger(t *testing.T, dataDir string) engine.Digest {
	t.Helper()
	dek, err := db.BootstrapDEK(filepath.Join(dataDir, "meta"), kek)
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(filepath.Join(dataDir, "main"), dek)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for i := 0; i < 1200; i++ {
		if err := d.SetUser(&models.User{ID: fmt.Sprintf("user%05d", i), Username: fmt.Sprintf("name%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	big := make([]byte, 2<<20)
	_, _ = rand.Read(big)
	if err := d.SetKey("blob:big", map[string][]byte{"data": big}); err != nil {
		t.Fatal(err)
	}
	var dg engine.Digest
	if err := d.Engine().View(func(r engine.Reader) (e error) { dg, e = engine.DigestOf(r); return }); err != nil {
		t.Fatal(err)
	}
	return dg
}

func TestMigrateDBBadgerToPostgresAndBack(t *testing.T) {
	dsn := testDSN(t)
	cfg := baseConfig(t)
	want := seedBadger(t, cfg.Database.Path)
	cfg.Database.DSN = dsn
	cfg.Database.Schema = postgres.RandomSchema()
	t.Cleanup(func() { _ = postgres.DropSchema(context.Background(), backends.PostgresConfig(cfg)) })

	var logs []string
	logf := func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }
	ctx := context.Background()
	if err := backends.MigrateDB(ctx, cfg, kek, backends.MigrateDBOptions{To: "postgres", Log: logf}); err != nil {
		t.Fatalf("badger -> postgres: %v", err)
	}
	for _, l := range logs {
		if strings.Contains(l, dsn) || strings.Contains(l, "postgres:postgres") {
			t.Fatalf("a log line leaks the DSN: %s", l)
		}
	}

	pg, err := postgres.Open(ctx, backends.PostgresConfig(cfg), kek)
	if err != nil {
		t.Fatal(err)
	}
	var got engine.Digest
	if err := pg.View(func(r engine.Reader) (e error) { got, e = engine.DigestOf(r); return }); err != nil {
		t.Fatal(err)
	}
	_ = pg.Close()
	if got != want {
		t.Fatalf("postgres holds %v, badger had %v", got, want)
	}

	// A second run into the now non-empty target needs --resume, and then changes nothing.
	if err := backends.MigrateDB(ctx, cfg, kek, backends.MigrateDBOptions{To: "postgres"}); err == nil || !strings.Contains(err.Error(), "--resume") {
		t.Fatalf("migrating into a non-empty target: %v", err)
	}
	if err := backends.MigrateDB(ctx, cfg, kek, backends.MigrateDBOptions{To: "postgres", Resume: true}); err != nil {
		t.Fatalf("resume: %v", err)
	}

	// And back to a fresh Badger directory.
	back := filepath.Join(t.TempDir(), "restored")
	if err := backends.MigrateDB(ctx, cfg, kek, backends.MigrateDBOptions{To: "badger", Path: back}); err != nil {
		t.Fatalf("postgres -> badger: %v", err)
	}
	dek, _ := db.BootstrapDEK(filepath.Join(back, "meta"), kek)
	d, err := db.Open(filepath.Join(back, "main"), dek)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var again engine.Digest
	if err := d.Engine().View(func(r engine.Reader) (e error) { again, e = engine.DigestOf(r); return }); err != nil {
		t.Fatal(err)
	}
	if again != want {
		t.Fatalf("the round trip changed the data: %v vs %v", again, want)
	}
}

func TestMigrateDBResumesAfterAnInterruptedRun(t *testing.T) {
	dsn := testDSN(t)
	cfg := baseConfig(t)
	want := seedBadger(t, cfg.Database.Path)
	cfg.Database.DSN, cfg.Database.Schema = dsn, postgres.RandomSchema()
	t.Cleanup(func() { _ = postgres.DropSchema(context.Background(), backends.PostgresConfig(cfg)) })

	// Simulate a crash: the target has the first part of the keys.
	pg, err := postgres.Open(context.Background(), backends.PostgresConfig(cfg), kek)
	if err != nil {
		t.Fatal(err)
	}
	dek, _ := db.BootstrapDEK(filepath.Join(cfg.Database.Path, "meta"), kek)
	src, _ := db.Open(filepath.Join(cfg.Database.Path, "main"), dek)
	n := 0
	_ = src.Engine().Scan(nil, engine.ScanOpts{}, func(k, v []byte) error {
		if n++; n > 700 {
			return engine.ErrStopScan
		}
		return pg.Set(k, v)
	})
	_ = src.Close()
	_ = pg.Close()

	if err := backends.MigrateDB(context.Background(), cfg, kek, backends.MigrateDBOptions{To: "postgres", Resume: true}); err != nil {
		t.Fatalf("resume: %v", err)
	}
	pg, _ = postgres.Open(context.Background(), backends.PostgresConfig(cfg), kek)
	defer pg.Close()
	var got engine.Digest
	_ = pg.View(func(r engine.Reader) (e error) { got, e = engine.DigestOf(r); return })
	if got != want {
		t.Fatalf("after resume postgres holds %v, want %v", got, want)
	}
}

func TestStartupGuardRefusesAnEmptyPostgresBesideBadgerData(t *testing.T) {
	dsn := testDSN(t)
	cfg := baseConfig(t)
	seedBadger(t, cfg.Database.Path)
	cfg.Database.Driver, cfg.Database.DSN, cfg.Database.Schema = config.DriverPostgres, dsn, postgres.RandomSchema()
	t.Cleanup(func() { _ = postgres.DropSchema(context.Background(), backends.PostgresConfig(cfg)) })

	_, _, err := backends.OpenDatabase(context.Background(), cfg, kek)
	if err == nil || !strings.Contains(err.Error(), "cove-server migrate-db --to postgres") {
		t.Fatalf("the guard did not refuse (or did not name the migrate command): %v", err)
	}
	// With no Badger data there is nothing to protect: a fresh install starts.
	cfg.Database.Path = filepath.Join(t.TempDir(), "elsewhere")
	d, _, err := backends.OpenDatabase(context.Background(), cfg, kek)
	if err != nil {
		t.Fatalf("a fresh Postgres install was refused: %v", err)
	}
	d.Close()
}

func TestStartupGuardRefusesAnEmptyBadgerBesidePostgresData(t *testing.T) {
	dsn := testDSN(t)
	cfg := baseConfig(t)
	cfg.Database.DSN, cfg.Database.Schema = dsn, postgres.RandomSchema()
	t.Cleanup(func() { _ = postgres.DropSchema(context.Background(), backends.PostgresConfig(cfg)) })
	pg, err := postgres.Open(context.Background(), backends.PostgresConfig(cfg), kek)
	if err != nil {
		t.Fatal(err)
	}
	_ = pg.Set([]byte("u:1"), []byte(`{}`))
	_ = pg.Close()

	_, _, err = backends.OpenDatabase(context.Background(), cfg, kek) // driver is badger, its directory is new
	if err == nil || !strings.Contains(err.Error(), "migrate-db --to badger") {
		t.Fatalf("the guard did not refuse: %v", err)
	}
}

func TestOpenDatabaseDefaultsToBadgerAndStartsFresh(t *testing.T) {
	cfg := baseConfig(t)
	d, _, err := backends.OpenDatabase(context.Background(), cfg, kek)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.Driver() != "badger" {
		t.Fatalf("driver %q", d.Driver())
	}
}

func TestValidateConfig(t *testing.T) {
	cfg := baseConfig(t)
	if err := backends.ValidateConfig(cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Database.Driver = config.DriverPostgres
	if err := backends.ValidateConfig(cfg); err == nil || !strings.Contains(err.Error(), "dsn") {
		t.Fatalf("postgres without a DSN: %v", err)
	}
	cfg.Database.Driver = config.DriverBadger
	cfg.Storage.Backend = config.StorageS3
	if err := backends.ValidateConfig(cfg); err == nil || !strings.Contains(err.Error(), "bucket") {
		t.Fatalf("s3 without a bucket: %v", err)
	}
}

func TestMigrateFilesBothWaysAndNeverDeletes(t *testing.T) {
	fake := s3mem.New()
	_ = fake.CreateBucket("cove-test")
	ts := httptest.NewServer(gofakes3.New(fake).Server())
	defer ts.Close()

	cfg := baseConfig(t)
	cfg.Storage.S3 = &config.S3Config{Endpoint: strings.TrimPrefix(ts.URL, "http://"), Bucket: "cove-test", AccessKey: "a", SecretKey: "b", Prefix: "cove/"}
	local := &storage.FileSystemStorage{BaseDir: cfg.Storage.UploadDir}
	ids := []string{"aaaaaaaa-0000-4000-8000-000000000001", "aaaaaaaa-0000-4000-8000-000000000002"}
	big := bytes.Repeat([]byte("x"), 3<<20)
	_, _, _ = local.Save(ids[0], strings.NewReader("small file"))
	_, _, _ = local.Save(ids[1], bytes.NewReader(big))

	res, err := backends.MigrateFiles(cfg, "s3", nil)
	if err != nil || res.Copied != 2 {
		t.Fatalf("local -> s3: %+v %v", res, err)
	}
	if again, err := backends.MigrateFiles(cfg, "s3", nil); err != nil || again.Copied != 0 || again.AlreadyThere != 2 {
		t.Fatalf("a second run must find everything in place: %+v %v", again, err)
	}
	if _, err := local.Stat(ids[0]); err != nil {
		t.Fatal("the source blob was deleted")
	}

	// Records written for the local disk (full paths) still resolve on S3, because blobs are found by ID.
	s3, _ := storage.NewS3(backends.S3Config(cfg))
	rc, err := s3.Open(filepath.Join(cfg.Storage.UploadDir, ids[0]))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(b) != "small file" {
		t.Fatalf("got %q", b)
	}

	// And back into an empty directory.
	cfg.Storage.UploadDir = filepath.Join(t.TempDir(), "restored")
	if res, err := backends.MigrateFiles(cfg, "local", nil); err != nil || res.Copied != 2 {
		t.Fatalf("s3 -> local: %+v %v", res, err)
	}
	restored := &storage.FileSystemStorage{BaseDir: cfg.Storage.UploadDir}
	if info, err := restored.Stat(ids[1]); err != nil || info.Size != int64(len(big)) {
		t.Fatalf("restored blob: %+v %v", info, err)
	}
}

// Package postgres is the PostgreSQL engine. It stores every key and value in one table, cove_kv(k BYTEA PRIMARY KEY,
// v BYTEA NOT NULL), so the database schema never changes with the application; cove_meta holds the schema version
// and the data key.
//
// Encryption at rest: Badger encrypts its files, PostgreSQL cannot be asked to, so the engine seals every value itself
// with AES-256-GCM under the same data key (DEK) Badger would use. Each value gets a random 12-byte nonce stored with
// it, and the key is bound in as associated data, so a value copied onto another key fails to decrypt. The keys stay
// plaintext: they hold only IDs and structure ("m:<channel>:<message>"), never message text, names or e-mail
// addresses. An operator with read access to the database can therefore see which records exist and how they relate
// to each other, but not what they contain. The DEK itself is stored in cove_meta wrapped by the key derived from the
// master password, so the database alone is useless without it.
package postgres

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math/big"
	mrand "math/rand/v2"
	"regexp"
	"strings"
	"sync"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/engine"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config says where the database is.
type Config struct {
	// DSN is a libpq URL or key/value connection string. It may carry a password and is never logged.
	DSN string
	// Schema holds Cove's tables; default "public".
	Schema string
	// MaxConns caps the connection pool; default 20.
	MaxConns int
}

const (
	schemaVersion = "1"
	engineFormat  = "cove-kv/1 values=aes-256-gcm"
	valueVersion  = byte(1) // first byte of every stored value; room to change the sealing later
	metaDEK       = "dek"
	scanPage      = 500
)

// retryBudget is how long a transaction keeps being retried after PostgreSQL asks for it (serialization failure or
// deadlock). PostgreSQL always lets one of the conflicting transactions through, but on a hot row one caller can lose
// round after round while a dozen others take their turns. A count of attempts was the wrong limit: it was raised from
// 10 to 40 and still ran out for a dozen writers on one counter when the machine was busy, because each round takes
// longer then. Time is what a caller can wait for, so the limit is time; backoff (5 ms growing to 320 ms, jittered)
// spreads the retries.
const retryBudget = 30 * time.Second

var schemaName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

// Engine implements engine.Engine on PostgreSQL.
type Engine struct {
	pool   *pgxpool.Pool
	schema string
	kv     string // quoted, schema-qualified table names
	meta   string
	aead   cipher.AEAD
	once   sync.Once
}

var _ engine.Engine = (*Engine)(nil)

// ValidateConfig checks the settings that can be checked without connecting.
func ValidateConfig(c Config) error {
	if strings.TrimSpace(c.DSN) == "" {
		return errors.New("database.dsn is empty: set it in config.toml or in COVE_DATABASE_DSN")
	}
	if _, err := pgxpool.ParseConfig(c.DSN); err != nil {
		// pgx error texts can echo parts of the DSN, so report only that it is malformed.
		return errors.New("database.dsn is not a valid PostgreSQL connection string")
	}
	if c.Schema != "" && !schemaName.MatchString(c.Schema) {
		return fmt.Errorf("database.schema %q is not a plain identifier (letters, digits and underscores)", c.Schema)
	}
	if c.MaxConns < 0 {
		return errors.New("database.max_conns cannot be negative")
	}
	return nil
}

func connect(ctx context.Context, c Config) (*pgxpool.Pool, string, error) {
	if err := ValidateConfig(c); err != nil {
		return nil, "", err
	}
	pc, _ := pgxpool.ParseConfig(c.DSN)
	max := c.MaxConns
	if max <= 0 {
		max = 20
	}
	pc.MaxConns = int32(max)
	pool, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, "", redactErr("connect to PostgreSQL", err, c.DSN)
	}
	schema := c.Schema
	if schema == "" {
		schema = "public"
	}
	return pool, schema, nil
}

// redactErr wraps err without leaking the DSN: pgx can include the connection string or host details in a message.
func redactErr(what string, err error, secrets ...string) error {
	msg := err.Error()
	for _, s := range secrets {
		if s != "" {
			msg = strings.ReplaceAll(msg, s, "<dsn>")
		}
	}
	return fmt.Errorf("db: %s: %s", what, msg)
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// Open connects, creates the tables on first start, loads (or, on first start, creates) the data key and returns the
// engine. kek is the key derived from the master password; it unwraps the data key stored in cove_meta.
func Open(ctx context.Context, c Config, kek []byte) (*Engine, error) {
	pool, schema, err := connect(ctx, c)
	if err != nil {
		return nil, err
	}
	e := &Engine{pool: pool, schema: schema, kv: quoteIdent(schema) + ".cove_kv", meta: quoteIdent(schema) + ".cove_meta"}
	fail := func(err error) (*Engine, error) {
		pool.Close()
		return nil, redactErr("open PostgreSQL database", err, c.DSN)
	}
	if err := e.migrate(ctx); err != nil {
		return fail(err)
	}
	dek, err := e.loadOrCreateDEK(ctx, kek)
	if err != nil {
		return fail(err)
	}
	block, err := aes.NewCipher(dek)
	if err != nil {
		return fail(err)
	}
	if e.aead, err = cipher.NewGCM(block); err != nil {
		return fail(err)
	}
	return e, nil
}

// migrate creates the schema and tables. A transaction-scoped advisory lock serialises servers that start together.
func (e *Engine) migrate(ctx context.Context) error {
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('cove_schema_init'))`); err != nil {
		return err
	}
	stmts := []string{
		`CREATE SCHEMA IF NOT EXISTS ` + quoteIdent(e.schema),
		`CREATE TABLE IF NOT EXISTS ` + e.kv + ` (k BYTEA PRIMARY KEY, v BYTEA NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS ` + e.meta + ` (name TEXT PRIMARY KEY, value TEXT)`,
		`INSERT INTO ` + e.meta + ` (name, value) VALUES ('schema_version', '` + schemaVersion + `') ON CONFLICT DO NOTHING`,
		`INSERT INTO ` + e.meta + ` (name, value) VALUES ('engine_format', '` + engineFormat + `') ON CONFLICT DO NOTHING`,
		`INSERT INTO ` + e.meta + ` (name, value) VALUES ('created_at', to_char(now() AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')) ON CONFLICT DO NOTHING`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(ctx, s); err != nil {
			return err
		}
	}
	var ver string
	if err := tx.QueryRow(ctx, `SELECT value FROM `+e.meta+` WHERE name = 'schema_version'`).Scan(&ver); err != nil {
		return err
	}
	if ver != schemaVersion {
		return fmt.Errorf("the database schema is version %s, this server understands version %s; update the server", ver, schemaVersion)
	}
	return tx.Commit(ctx)
}

// loadOrCreateDEK returns the data key, generating and storing it wrapped by kek on the very first start. Two servers
// starting at once both try the insert; the loser reads the winner's key.
func (e *Engine) loadOrCreateDEK(ctx context.Context, kek []byte) ([]byte, error) {
	read := func() ([]byte, error) {
		var v string
		err := e.pool.QueryRow(ctx, `SELECT value FROM `+e.meta+` WHERE name = $1`, metaDEK).Scan(&v)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		blob, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return nil, errors.New("the stored data key is damaged")
		}
		dek, err := crypto.DecryptDEK(kek, blob)
		if err != nil {
			return nil, errors.New("the stored data key cannot be unlocked with this master password")
		}
		return dek, nil
	}
	if dek, err := read(); err != nil || dek != nil {
		return dek, err
	}
	raw, err := crypto.GenerateAES256Key()
	if err != nil {
		return nil, err
	}
	wrapped, err := crypto.EncryptDEK(kek, raw)
	if err != nil {
		return nil, err
	}
	if _, err := e.pool.Exec(ctx, `INSERT INTO `+e.meta+` (name, value) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		metaDEK, base64.StdEncoding.EncodeToString(wrapped)); err != nil {
		return nil, err
	}
	return read()
}

// Name implements engine.Engine.
func (e *Engine) Name() string { return "postgres" }

// Close closes the connection pool. Safe to call more than once.
func (e *Engine) Close() error {
	e.once.Do(e.pool.Close)
	return nil
}

// Ping implements engine.Engine.
func (e *Engine) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var one int
	return e.pool.QueryRow(ctx, `SELECT 1`).Scan(&one)
}

// Maintenance is a no-op: PostgreSQL vacuums itself.
func (e *Engine) Maintenance() error { return nil }

// ---- value sealing --------------------------------------------------------------------------------------------- //

func (e *Engine) seal(key, val []byte) ([]byte, error) {
	out := make([]byte, 1+e.aead.NonceSize(), 1+e.aead.NonceSize()+len(val)+e.aead.Overhead())
	out[0] = valueVersion
	if _, err := io.ReadFull(rand.Reader, out[1:]); err != nil {
		return nil, err
	}
	return e.aead.Seal(out, out[1:], val, key), nil
}

func (e *Engine) open(key, sealed []byte) ([]byte, error) {
	n := e.aead.NonceSize()
	if len(sealed) < 1+n || sealed[0] != valueVersion {
		return nil, fmt.Errorf("db: value of key %q is not a sealed Cove value", key)
	}
	val, err := e.aead.Open(nil, sealed[1:1+n], sealed[1+n:], key)
	if err != nil {
		return nil, fmt.Errorf("db: value of key %q cannot be decrypted (wrong master password, or the row was altered)", key)
	}
	return val, nil
}

// ---- statements ------------------------------------------------------------------------------------------------ //

// querier is what both the pool and a transaction offer.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (e *Engine) get(ctx context.Context, q querier, key []byte) ([]byte, error) {
	var sealed []byte
	err := q.QueryRow(ctx, `SELECT v FROM `+e.kv+` WHERE k = $1`, key).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, engine.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return e.open(key, sealed)
}

func (e *Engine) set(ctx context.Context, q querier, key, val []byte) error {
	sealed, err := e.seal(key, val)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `INSERT INTO `+e.kv+` (k, v) VALUES ($1, $2) ON CONFLICT (k) DO UPDATE SET v = EXCLUDED.v`, key, sealed)
	return err
}

func (e *Engine) del(ctx context.Context, q querier, key []byte) error {
	_, err := q.Exec(ctx, `DELETE FROM `+e.kv+` WHERE k = $1`, key)
	return err
}

// Get implements engine.Reader.
func (e *Engine) Get(key []byte) ([]byte, error) { return e.get(context.Background(), e.pool, key) }

// Set implements engine.Engine. A single-row write is atomic by itself, and PostgreSQL's row-level conflict check
// still aborts a concurrent serializable transaction that read the same row first.
func (e *Engine) Set(key, val []byte) error { return e.set(context.Background(), e.pool, key, val) }

// Delete implements engine.Engine.
func (e *Engine) Delete(key []byte) error { return e.del(context.Background(), e.pool, key) }

// SetIfAbsent implements engine.Engine with one INSERT ... ON CONFLICT DO NOTHING, so racing callers get one winner.
func (e *Engine) SetIfAbsent(key, val []byte) (bool, error) {
	sealed, err := e.seal(key, val)
	if err != nil {
		return false, err
	}
	tag, err := e.pool.Exec(context.Background(), `INSERT INTO `+e.kv+` (k, v) VALUES ($1, $2) ON CONFLICT (k) DO NOTHING`, key, sealed)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ---- transactions ---------------------------------------------------------------------------------------------- //

// retryable reports whether err is PostgreSQL asking to run the transaction again.
func retryable(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && (pg.Code == "40001" || pg.Code == "40P01")
}

func backoff(attempt int) {
	d := time.Duration(5<<min(attempt, 6)) * time.Millisecond // 5ms .. 320ms
	time.Sleep(d/2 + mrand.N(d/2+1))
}

func (e *Engine) run(opts pgx.TxOptions, fn func(ctx context.Context, tx pgx.Tx) error) error {
	ctx := context.Background()
	start := time.Now()
	var err error
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			if time.Since(start) > retryBudget {
				return fmt.Errorf("db: transaction kept conflicting for %s (%d attempts): %w", retryBudget, attempt, err)
			}
			backoff(attempt)
		}
		var tx pgx.Tx
		if tx, err = e.pool.BeginTx(ctx, opts); err != nil {
			return err
		}
		if err = fn(ctx, tx); err == nil {
			if err = tx.Commit(ctx); err == nil {
				return nil
			}
		} else {
			_ = tx.Rollback(ctx)
		}
		if !retryable(err) {
			return err
		}
	}
}

// Update implements engine.Engine: a SERIALIZABLE transaction, retried on serialization failures and deadlocks.
func (e *Engine) Update(fn func(engine.Txn) error) error {
	return e.run(pgx.TxOptions{IsoLevel: pgx.Serializable}, func(ctx context.Context, tx pgx.Tx) error {
		return fn(&txn{e: e, ctx: ctx, q: tx})
	})
}

// View implements engine.Engine: a read-only snapshot.
func (e *Engine) View(fn func(engine.Reader) error) error {
	return e.run(pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(ctx context.Context, tx pgx.Tx) error {
		return fn(&txn{e: e, ctx: ctx, q: tx})
	})
}

type txn struct {
	e   *Engine
	ctx context.Context
	q   querier
}

func (t *txn) Get(key []byte) ([]byte, error) { return t.e.get(t.ctx, t.q, key) }
func (t *txn) Set(key, val []byte) error      { return t.e.set(t.ctx, t.q, key, val) }
func (t *txn) Delete(key []byte) error        { return t.e.del(t.ctx, t.q, key) }
func (t *txn) Scan(prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	return t.e.scan(t.ctx, t.q, prefix, o, fn)
}

// Scan implements engine.Reader on a read-only snapshot, so a long scan sees one consistent state.
func (e *Engine) Scan(prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	return e.View(func(r engine.Reader) error { return r.Scan(prefix, o, fn) })
}

// scan reads the range in pages with keyset pagination and runs the callbacks between pages, when no result set is
// open, so a callback can issue its own statements on the same transaction.
func (e *Engine) scan(ctx context.Context, q querier, prefix []byte, o engine.ScanOpts, fn func(k, v []byte) error) error {
	end := engine.PrefixEnd(prefix)

	// Bounds, each with its own inclusivity. nil means unbounded.
	var lo, hi []byte
	loIncl, hiIncl := true, false
	if len(prefix) > 0 {
		lo = prefix
	}
	hi = end
	if o.From != nil {
		if o.Reverse {
			if end == nil || bytes.Compare(o.From, end) < 0 {
				hi, hiIncl = o.From, true
			}
		} else if bytes.Compare(o.From, prefix) > 0 {
			lo = o.From
		}
	}

	order := "ASC"
	if o.Reverse {
		order = "DESC"
	}
	cols := "k, v"
	if o.KeysOnly {
		cols = "k"
	}
	n := 0
	for {
		page := scanPage
		if o.Limit > 0 && o.Limit-n < page {
			page = o.Limit - n
		}
		var where []string
		var args []any
		if lo != nil {
			op := ">"
			if loIncl {
				op = ">="
			}
			args = append(args, lo)
			where = append(where, fmt.Sprintf("k %s $%d", op, len(args)))
		}
		if hi != nil {
			op := "<"
			if hiIncl {
				op = "<="
			}
			args = append(args, hi)
			where = append(where, fmt.Sprintf("k %s $%d", op, len(args)))
		}
		sql := `SELECT ` + cols + ` FROM ` + e.kv
		if len(where) > 0 {
			sql += ` WHERE ` + strings.Join(where, " AND ")
		}
		args = append(args, page)
		sql += fmt.Sprintf(` ORDER BY k %s LIMIT $%d`, order, len(args))

		rows, err := q.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		var keys, vals [][]byte
		for rows.Next() {
			var k, v []byte
			if o.KeysOnly {
				err = rows.Scan(&k)
			} else {
				err = rows.Scan(&k, &v)
			}
			if err != nil {
				rows.Close()
				return err
			}
			keys, vals = append(keys, k), append(vals, v)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for i, k := range keys {
			var v []byte
			if !o.KeysOnly {
				if v, err = e.open(k, vals[i]); err != nil {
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
		}
		if len(keys) < page || (o.Limit > 0 && n >= o.Limit) {
			return nil
		}
		last := keys[len(keys)-1]
		if o.Reverse {
			hi, hiIncl = last, false
		} else {
			lo, loIncl = last, false
		}
	}
}

// ---- backup, restore, reset ------------------------------------------------------------------------------------ //

// Backup writes the portable backup format from one consistent snapshot.
func (e *Engine) Backup(w io.Writer) error {
	return e.View(func(r engine.Reader) error { return engine.WritePortable(w, r) })
}

// Restore reads a portable backup in one transaction, so a damaged file leaves the database as it was. A backup made
// by a Badger install is refused with a pointer to the migration command.
func (e *Engine) Restore(r io.Reader) error {
	head := make([]byte, len(engine.PortableMagic))
	n, _ := io.ReadFull(r, head)
	if string(head[:n]) != engine.PortableMagic {
		return engine.ErrBadgerBackup
	}
	r = io.MultiReader(bytes.NewReader(head[:n]), r)
	ctx := context.Background()
	tx, err := e.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	err = engine.ReadPortable(r, func(batch []engine.KV) error {
		b := &pgx.Batch{}
		for _, kv := range batch {
			sealed, err := e.seal(kv.Key, kv.Value)
			if err != nil {
				return err
			}
			b.Queue(`INSERT INTO `+e.kv+` (k, v) VALUES ($1, $2) ON CONFLICT (k) DO UPDATE SET v = EXCLUDED.v`, kv.Key, sealed)
		}
		res := tx.SendBatch(ctx, b)
		for range batch {
			if _, err := res.Exec(); err != nil {
				_ = res.Close()
				return err
			}
		}
		return res.Close()
	})
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DropAll removes every key (the data key and schema version in cove_meta stay).
func (e *Engine) DropAll() error {
	_, err := e.pool.Exec(context.Background(), `TRUNCATE `+e.kv)
	return err
}

// DropSchema deletes a whole schema with everything in it. It exists for tests that run in a throwaway schema.
func DropSchema(ctx context.Context, c Config) error {
	pool, schema, err := connect(ctx, c)
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = pool.Exec(ctx, `DROP SCHEMA IF EXISTS `+quoteIdent(schema)+` CASCADE`)
	return err
}

// HasData reports whether a Cove database already exists at c and holds at least one key. It never creates anything;
// an absent schema or table means no data. Used by the start-up guard.
func HasData(ctx context.Context, c Config) (bool, error) {
	pool, schema, err := connect(ctx, c)
	if err != nil {
		return false, err
	}
	defer pool.Close()
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, quoteIdent(schema)+".cove_kv").Scan(&exists); err != nil {
		return false, redactErr("check PostgreSQL", err, c.DSN)
	}
	if !exists {
		return false, nil
	}
	var has bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+quoteIdent(schema)+`.cove_kv)`).Scan(&has); err != nil {
		return false, redactErr("check PostgreSQL", err, c.DSN)
	}
	return has, nil
}

// RandomSchema returns a fresh schema name for tests.
func RandomSchema() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	return fmt.Sprintf("cove_test_%x", n)
}

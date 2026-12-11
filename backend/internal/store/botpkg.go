package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync/atomic"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// ErrNotBotPackage means the bot has no package record (an ordinary bot, or one already removed).
var ErrNotBotPackage = errors.New("store: not an uploaded bot")

// Errors of a code bot's private store.
var (
	ErrBotKVQuota = errors.New("store: bot storage quota exceeded")
	ErrBotKVKey   = errors.New("store: bad key or value for the bot store")
)

// Limits of a bot's private key-value store, whatever its quota says.
const (
	MaxBotKVKeyBytes   = 128
	MaxBotKVValueBytes = 64 << 10
	MaxBotKVEntries    = 2000
	// maxBotLogLines is how many log lines are kept per bot.
	maxBotLogLines = 300
)

// GetBotPackage loads the install record of an uploaded bot.
func (s *Store) GetBotPackage(botID string) (*models.BotPackage, error) {
	var p models.BotPackage
	if err := s.db.GetKey(db.BotPackageKey(botID), &p); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, ErrNotBotPackage
		}
		return nil, err
	}
	return &p, nil
}

// SaveBotPackage writes the install record of an uploaded bot.
func (s *Store) SaveBotPackage(p *models.BotPackage) error {
	p.UpdatedAt = time.Now().UTC()
	return s.db.SetKey(db.BotPackageKey(p.BotID), p)
}

// ListBotPackages returns every uploaded bot's record, oldest first.
func (s *Store) ListBotPackages() ([]*models.BotPackage, error) {
	rows, err := s.db.ScanJSON(db.BotPackagePrefix(), func() any { return &models.BotPackage{} })
	if err != nil {
		return nil, err
	}
	out := make([]*models.BotPackage, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.(*models.BotPackage))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].InstalledAt.Equal(out[j].InstalledAt) {
			return out[i].BotID < out[j].BotID
		}
		return out[i].InstalledAt.Before(out[j].InstalledAt)
	})
	return out, nil
}

// deleteBotPackageData removes the package record, store, log and timers of a bot inside tx.
func deleteBotPackageData(tx *db.Tx, botID string) error {
	for _, p := range []string{db.BotKVPrefix(botID), db.BotLogPrefix(botID), db.BotTimerPrefix(botID)} {
		var keys []string
		if err := tx.Scan(p, func(k string, _ []byte) error { keys = append(keys, k); return nil }); err != nil {
			return err
		}
		for _, k := range keys {
			if err := tx.Delete(k); err != nil {
				return err
			}
		}
	}
	if err := tx.Delete(db.BotUsageKey(botID)); err != nil {
		return err
	}
	return tx.Delete(db.BotPackageKey(botID))
}

// GetBotUsage returns what the runtime last saved about the bot (zero when nothing yet).
func (s *Store) GetBotUsage(botID string) models.BotUsage {
	var u models.BotUsage
	_ = s.db.GetKey(db.BotUsageKey(botID), &u)
	return u
}

// SaveBotUsage stores the runtime's measurements of the bot.
func (s *Store) SaveBotUsage(botID string, u models.BotUsage) error {
	return s.db.SetKey(db.BotUsageKey(botID), u)
}

// ---- Key-value store ---------------------------------------------------------------------------------------------- //

type botKV struct {
	V []byte `json:"v"`
}

func checkBotKVKey(key string) error {
	if key == "" || len(key) > MaxBotKVKeyBytes {
		return ErrBotKVKey
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x20 || key[i] == 0x7f {
			return ErrBotKVKey
		}
	}
	return nil
}

// BotKVGet returns the value stored under key and whether there is one.
func (s *Store) BotKVGet(botID, key string) ([]byte, bool, error) {
	if err := checkBotKVKey(key); err != nil {
		return nil, false, err
	}
	var kv botKV
	if err := s.db.GetKey(db.BotKVKey(botID, key), &kv); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return kv.V, true, nil
}

// BotKVUsage returns how many bytes (keys plus values) and entries the bot's store holds.
func (s *Store) BotKVUsage(botID string) (bytes int64, entries int, err error) {
	prefix := db.BotKVPrefix(botID)
	err = s.db.ScanRaw(prefix, false, 0, func(k string, raw []byte) error {
		var kv botKV
		if e := json.Unmarshal(raw, &kv); e != nil {
			return e
		}
		bytes += int64(len(k)-len(prefix)) + int64(len(kv.V))
		entries++
		return nil
	})
	return bytes, entries, err
}

// BotKVSet stores a value. quotaBytes is the most the whole store may hold (keys plus values); a write that would go
// over it fails with ErrBotKVQuota and changes nothing.
func (s *Store) BotKVSet(botID, key string, value []byte, quotaBytes int64) error {
	if err := checkBotKVKey(key); err != nil {
		return err
	}
	if len(value) > MaxBotKVValueBytes {
		return ErrBotKVKey
	}
	return s.db.Tx(func(tx *db.Tx) error {
		prefix := db.BotKVPrefix(botID)
		var used int64
		var entries int
		var old int64
		own := db.BotKVKey(botID, key)
		if err := tx.Scan(prefix, func(k string, raw []byte) error {
			var kv botKV
			if e := json.Unmarshal(raw, &kv); e != nil {
				return e
			}
			size := int64(len(k)-len(prefix)) + int64(len(kv.V))
			used += size
			entries++
			if k == own {
				old = size
			}
			return nil
		}); err != nil {
			return err
		}
		if old == 0 && entries >= MaxBotKVEntries {
			return ErrBotKVQuota
		}
		if used-old+int64(len(key))+int64(len(value)) > quotaBytes {
			return ErrBotKVQuota
		}
		return tx.Set(own, botKV{V: value})
	})
}

// BotKVDelete removes a key; a missing one is not an error.
func (s *Store) BotKVDelete(botID, key string) error {
	if err := checkBotKVKey(key); err != nil {
		return err
	}
	return s.db.DeleteKey(db.BotKVKey(botID, key))
}

// BotKVList returns up to limit keys that start with keyPrefix, in key order, starting after the key "after".
func (s *Store) BotKVList(botID, keyPrefix, after string, limit int) ([]string, error) {
	base := db.BotKVPrefix(botID)
	var out []string
	err := s.db.ScanRaw(base+keyPrefix, false, 0, func(k string, _ []byte) error {
		key := k[len(base):]
		if after != "" && key <= after {
			return nil
		}
		out = append(out, key)
		if limit > 0 && len(out) >= limit {
			return errStopScan
		}
		return nil
	})
	if errors.Is(err, errStopScan) {
		err = nil
	}
	return out, err
}

var errStopScan = errors.New("stop")

// ---- Log ---------------------------------------------------------------------------------------------------------- //

var botLogSeq atomic.Int64

// AppendBotLog adds a line to the bot's log and trims the log to the newest lines.
func (s *Store) AppendBotLog(botID string, line models.BotLogLine) error {
	if line.At.IsZero() {
		line.At = time.Now().UTC()
	}
	// The sequence is the time in nanoseconds, bumped by a counter so two lines never share a key.
	seq := fmt.Sprintf("%020d", line.At.UnixNano()+botLogSeq.Add(1)%1000)
	if err := s.db.SetKey(db.BotLogKey(botID, seq), line); err != nil {
		return err
	}
	// Trim every 25th line, so the cost of counting is spread out.
	if botLogSeq.Load()%25 != 0 {
		return nil
	}
	n, err := s.db.CountPrefix(db.BotLogPrefix(botID))
	if err != nil || n <= maxBotLogLines+25 {
		return err
	}
	var drop []string
	if err := s.db.ScanRaw(db.BotLogPrefix(botID), false, n-maxBotLogLines, func(k string, _ []byte) error {
		drop = append(drop, k)
		return nil
	}); err != nil {
		return err
	}
	for _, k := range drop {
		_ = s.db.DeleteKey(k)
	}
	return nil
}

// ListBotLogs returns up to limit of the newest lines, newest first.
func (s *Store) ListBotLogs(botID string, limit int) ([]models.BotLogLine, error) {
	out := []models.BotLogLine{}
	err := s.db.ScanRaw(db.BotLogPrefix(botID), true, limit, func(_ string, raw []byte) error {
		var l models.BotLogLine
		if e := json.Unmarshal(raw, &l); e != nil {
			return e
		}
		out = append(out, l)
		return nil
	})
	return out, err
}

// ---- Timers ------------------------------------------------------------------------------------------------------- //

// MaxBotTimers is how many timers one bot may have.
const MaxBotTimers = 20

// SetBotTimer creates or replaces a timer. It fails with ErrBotKVQuota when the bot already has MaxBotTimers others.
func (s *Store) SetBotTimer(t *models.BotTimer) error {
	return s.db.Tx(func(tx *db.Tx) error {
		own := db.BotTimerKey(t.BotID, t.Name)
		exists, err := tx.Exists(own)
		if err != nil {
			return err
		}
		if !exists {
			n := 0
			if err := tx.Scan(db.BotTimerPrefix(t.BotID), func(string, []byte) error { n++; return nil }); err != nil {
				return err
			}
			if n >= MaxBotTimers {
				return ErrBotKVQuota
			}
		}
		return tx.Set(own, t)
	})
}

// DeleteBotTimer removes a timer.
func (s *Store) DeleteBotTimer(botID, name string) error {
	return s.db.DeleteKey(db.BotTimerKey(botID, name))
}

// ListBotTimers returns every timer of every bot.
func (s *Store) ListBotTimers() ([]*models.BotTimer, error) {
	rows, err := s.db.ScanJSON(db.BotTimersPrefix(), func() any { return &models.BotTimer{} })
	if err != nil {
		return nil, err
	}
	out := make([]*models.BotTimer, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.(*models.BotTimer))
	}
	return out, nil
}

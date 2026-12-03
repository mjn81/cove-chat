package db

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"cove/backend/internal/models"

	badger "github.com/dgraph-io/badger/v4"
)

// keyAuditHead holds the hash of the newest audit entry (the chain head). It deliberately does not start with the
// audit entry prefix, so listing entries never returns it.
const keyAuditHead = "srv:audit_head"

// auditMu serialises appends so two concurrent writers can never both extend the same head and fork the chain.
// The transaction below would also catch it (Badger rejects the second write), but the mutex avoids the retries.
var auditMu sync.Mutex

type auditHead struct {
	Hash string `json:"hash"`
	// AtNano is the timestamp of the newest entry. Entries are listed by timestamp, so a new entry is never allowed
	// to carry an earlier one: the key order and the chain order are then the same.
	AtNano int64 `json:"at_nano,omitempty"`
}

// AuditEntryHash returns the chain hash of e: hex SHA-256 over e.PrevHash followed by the canonical JSON of e with
// its Hash field left out. The JSON is the entry's struct encoding, which has a fixed field order.
func AuditEntryHash(e *models.AuditEntry) string {
	c := *e
	c.Hash = ""
	body, _ := json.Marshal(&c) // a struct of strings and a time cannot fail to marshal
	h := sha256.New()
	h.Write([]byte(c.PrevHash))
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// AuditKey is the storage key of e; it sorts by time.
func AuditKey(e *models.AuditEntry) string {
	return fmt.Sprintf("%s%019d:%s", prefixAudit, e.At.UnixNano(), e.ID)
}

// AppendAudit chains e to the current head and stores it, in one transaction with the new head. It fills in
// PrevHash and Hash. Entries are stored under keys that sort by time, so listing is chronological.
func (d *DB) AppendAudit(e *models.AuditEntry) error {
	auditMu.Lock()
	defer auditMu.Unlock()
	return d.Tx(func(tx *Tx) error {
		var head auditHead
		if err := tx.Get(keyAuditHead, &head); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if e.At.UnixNano() <= head.AtNano {
			e.At = time.Unix(0, head.AtNano+1).UTC()
		}
		e.PrevHash = head.Hash
		e.Hash = AuditEntryHash(e)
		if err := tx.Set(AuditKey(e), e); err != nil {
			return err
		}
		return tx.Set(keyAuditHead, &auditHead{Hash: e.Hash, AtNano: e.At.UnixNano()})
	})
}

// scanAudit calls fn for every audit entry, oldest first, inside txn.
func scanAudit(txn *badger.Txn, fn func(*models.AuditEntry) error) error {
	opts := badger.DefaultIteratorOptions
	opts.Prefix = []byte(prefixAudit)
	it := txn.NewIterator(opts)
	defer it.Close()
	for it.Rewind(); it.Valid(); it.Next() {
		var e models.AuditEntry
		if err := it.Item().Value(func(val []byte) error { return json.Unmarshal(val, &e) }); err != nil {
			return err
		}
		if err := fn(&e); err != nil {
			return err
		}
	}
	return nil
}

// ChainAudit links audit entries written before the chain existed, oldest first, the first time the server starts
// with such entries. It does nothing once a chain head exists, so entries that later lose their hash are reported
// by VerifyAudit instead of being quietly re-chained. It returns how many entries it chained.
func (d *DB) ChainAudit() (int, error) {
	auditMu.Lock()
	defer auditMu.Unlock()
	chained := 0
	err := d.Tx(func(tx *Tx) error {
		chained = 0
		if ok, err := tx.Exists(keyAuditHead); err != nil || ok {
			return err
		}
		var entries []*models.AuditEntry
		if err := scanAudit(tx.txn, func(e *models.AuditEntry) error { entries = append(entries, e); return nil }); err != nil {
			return err
		}
		prev, lastAt := "", int64(0)
		for _, e := range entries {
			lastAt = e.At.UnixNano()
			e.PrevHash = prev
			e.Hash = AuditEntryHash(e)
			if err := tx.Set(AuditKey(e), e); err != nil {
				return err
			}
			prev = e.Hash
			chained++
		}
		if chained == 0 {
			return nil
		}
		return tx.Set(keyAuditHead, &auditHead{Hash: prev, AtNano: lastAt})
	})
	return chained, err
}

// AuditVerifyResult is the outcome of walking the audit chain.
type AuditVerifyResult struct {
	OK bool `json:"ok"`
	// Entries is how many entries were examined.
	Entries int `json:"entries"`
	// FirstBrokenID is the ID of the first entry whose hash or link does not match, when one was found.
	FirstBrokenID string `json:"first_broken_id,omitempty"`
	// Reason is "entry" (an entry was changed or its predecessor was removed), "head" (entries after the last one
	// were removed, or the head record is missing or wrong).
	Reason string `json:"reason,omitempty"`
}

// VerifyAudit recomputes the chain from the oldest entry and compares it with the stored hashes and the head.
func (d *DB) VerifyAudit() (AuditVerifyResult, error) {
	res := AuditVerifyResult{OK: true}
	err := d.bdb.View(func(txn *badger.Txn) error {
		prev := ""
		err := scanAudit(txn, func(e *models.AuditEntry) error {
			res.Entries++
			if res.OK && (e.PrevHash != prev || e.Hash != AuditEntryHash(e)) {
				res.OK, res.FirstBrokenID, res.Reason = false, e.ID, "entry"
			}
			prev = e.Hash
			return nil
		})
		if err != nil {
			return err
		}
		var head auditHead
		item, gerr := txn.Get([]byte(keyAuditHead))
		if gerr != nil && !errors.Is(gerr, badger.ErrKeyNotFound) {
			return gerr
		}
		if gerr == nil {
			if err := item.Value(func(v []byte) error { return json.Unmarshal(v, &head) }); err != nil {
				return err
			}
		}
		if res.OK && head.Hash != prev {
			res.OK, res.Reason = false, "head"
		}
		return nil
	})
	return res, err
}

// AuditSnapshot runs fn against one consistent snapshot of the audit log: head is the chain head and each walks the
// entries oldest first. Calling each twice (once to hash, once to write) sees the same entries.
func (d *DB) AuditSnapshot(fn func(head string, each func(func(*models.AuditEntry) error) error) error) error {
	return d.bdb.View(func(txn *badger.Txn) error {
		var head auditHead
		item, err := txn.Get([]byte(keyAuditHead))
		if err == nil {
			if err := item.Value(func(v []byte) error { return json.Unmarshal(v, &head) }); err != nil {
				return err
			}
		} else if !errors.Is(err, badger.ErrKeyNotFound) {
			return err
		}
		return fn(head.Hash, func(f func(*models.AuditEntry) error) error { return scanAudit(txn, f) })
	})
}

package tests

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

func openAuditDB(t *testing.T) *db.DB {
	t.Helper()
	dir := t.TempDir()
	dek, err := db.BootstrapDEK(filepath.Join(dir, "meta"), crypto.DeriveKEK("test-master-password"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(filepath.Join(dir, "main"), dek)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func auditEntry(i int) *models.AuditEntry {
	return &models.AuditEntry{
		ID: fmt.Sprintf("id-%03d", i), At: time.Unix(1700000000+int64(i), 0).UTC(),
		ActorID: "u1", ActorName: "owner", Action: "test.action", Target: fmt.Sprintf("t%d", i),
	}
}

func TestAuditChainBuildsAndVerifies(t *testing.T) {
	d := openAuditDB(t)
	for i := 0; i < 5; i++ {
		if err := d.AppendAudit(auditEntry(i)); err != nil {
			t.Fatal(err)
		}
	}
	res, err := d.VerifyAudit()
	if err != nil || !res.OK || res.Entries != 5 {
		t.Fatalf("verify = %+v, %v", res, err)
	}
	list, _ := d.ListAudit(10) // newest first
	if list[4].PrevHash != "" || list[3].PrevHash != list[4].Hash || list[0].PrevHash != list[1].Hash {
		t.Fatalf("entries are not linked: %+v", list)
	}
	for _, e := range list {
		if e.Hash != db.AuditEntryHash(e) || len(e.Hash) != 64 {
			t.Errorf("bad hash on %s", e.ID)
		}
	}
}

func TestAuditChainDetectsTamperingAtTheRightEntry(t *testing.T) {
	d := openAuditDB(t)
	for i := 0; i < 6; i++ {
		if err := d.AppendAudit(auditEntry(i)); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := d.ListAudit(10)
	victim := list[3] // id-002 (list is newest first)
	victim.Target = "something else"
	if err := d.SetKey(db.AuditKey(victim), victim); err != nil {
		t.Fatal(err)
	}
	res, _ := d.VerifyAudit()
	if res.OK || res.FirstBrokenID != "id-002" {
		t.Fatalf("verify = %+v, want broken at id-002", res)
	}
}

func TestAuditChainDetectsRemovedEntries(t *testing.T) {
	d := openAuditDB(t)
	for i := 0; i < 4; i++ {
		_ = d.AppendAudit(auditEntry(i))
	}
	list, _ := d.ListAudit(10)
	// Removing a middle entry breaks the link of the one after it.
	if err := d.DeleteKey(db.AuditKey(list[2])); err != nil { // id-001
		t.Fatal(err)
	}
	if res, _ := d.VerifyAudit(); res.OK || res.FirstBrokenID != "id-002" {
		t.Fatalf("middle removal: %+v", res)
	}
	// Removing the newest entry leaves a consistent chain that no longer ends at the head.
	d2 := openAuditDB(t)
	for i := 0; i < 3; i++ {
		_ = d2.AppendAudit(auditEntry(i))
	}
	l2, _ := d2.ListAudit(10)
	_ = d2.DeleteKey(db.AuditKey(l2[0]))
	if res, _ := d2.VerifyAudit(); res.OK || res.Reason != "head" {
		t.Fatalf("tail removal: %+v", res)
	}
}

func TestAuditChainConcurrentAppendsStayLinear(t *testing.T) {
	d := openAuditDB(t)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := d.AppendAudit(auditEntry(i)); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	res, err := d.VerifyAudit()
	if err != nil || !res.OK || res.Entries != 40 {
		t.Fatalf("verify = %+v, %v", res, err)
	}
	// Linear: every PrevHash is used exactly once.
	list, _ := d.ListAudit(100)
	seen := map[string]int{}
	for _, e := range list {
		seen[e.PrevHash]++
	}
	for h, n := range seen {
		if n != 1 {
			t.Fatalf("prev hash %q used %d times: the chain forked", h, n)
		}
	}
}

func TestAuditChainLegacyEntriesAreChainedOnce(t *testing.T) {
	d := openAuditDB(t)
	// Entries written before the chain existed have no hashes.
	for i := 0; i < 3; i++ {
		e := auditEntry(i)
		if err := d.SetKey(db.AuditKey(e), e); err != nil {
			t.Fatal(err)
		}
	}
	n, err := d.ChainAudit()
	if err != nil || n != 3 {
		t.Fatalf("ChainAudit = %d, %v", n, err)
	}
	if res, _ := d.VerifyAudit(); !res.OK || res.Entries != 3 {
		t.Fatalf("verify after chaining = %+v", res)
	}
	if n, _ := d.ChainAudit(); n != 0 {
		t.Fatalf("second ChainAudit chained %d entries", n)
	}
	// New entries extend the chain.
	_ = d.AppendAudit(auditEntry(9))
	if res, _ := d.VerifyAudit(); !res.OK || res.Entries != 4 {
		t.Fatalf("verify after append = %+v", res)
	}
}

func TestAuditVerifyAndExportEndpoints(t *testing.T) {
	e := newAdminEnv(t, "open")
	owner, admin, member := e.seedRoles(t)

	// Verify: admin-only, and OK for an untouched log.
	if resp := e.do(t, "GET", "/api/admin/audit/verify", member, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("member verify = %d", resp.StatusCode)
	}
	var v struct {
		OK      bool `json:"ok"`
		Entries int  `json:"entries"`
	}
	readJSON(t, e.do(t, "GET", "/api/admin/audit/verify", admin, nil), &v)
	if !v.OK || v.Entries == 0 {
		t.Fatalf("verify = %+v", v)
	}

	// Export: admin-only.
	if resp := e.do(t, "GET", "/api/admin/audit/export", member, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("member export = %d", resp.StatusCode)
	}
	resp := e.do(t, "GET", "/api/admin/audit/export", owner, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	sum := sha256.Sum256(body)
	if got := resp.Header.Get("X-Cove-Export-SHA256"); got != hex.EncodeToString(sum[:]) {
		t.Errorf("checksum header %q does not match the body", got)
	}
	if !strings.Contains(resp.Header.Get("Content-Disposition"), ".jsonl") {
		t.Errorf("Content-Disposition = %q", resp.Header.Get("Content-Disposition"))
	}
	var last models.AuditEntry
	var actions []string
	var prev string
	sc := bufio.NewScanner(strings.NewReader(string(body)))
	for sc.Scan() {
		last = models.AuditEntry{}
		if err := json.Unmarshal(sc.Bytes(), &last); err != nil {
			t.Fatalf("bad JSON line: %v", err)
		}
		if last.PrevHash != prev || last.Hash != db.AuditEntryHash(&last) {
			t.Fatalf("exported chain broken at %s", last.ID)
		}
		prev = last.Hash
		actions = append(actions, last.Action)
	}
	if head := resp.Header.Get("X-Cove-Audit-Head"); head != last.Hash {
		t.Errorf("head header %q, last entry %q", head, last.Hash)
	}
	if actions[len(actions)-1] != "audit.export" {
		t.Errorf("the export is not audited: %v", actions)
	}
}

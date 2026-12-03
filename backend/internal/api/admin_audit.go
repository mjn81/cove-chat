package api

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// AuditVerifyResponse is the outcome of checking the audit-log hash chain.
type AuditVerifyResponse struct {
	// OK is true when every entry links to the one before it and the chain head matches.
	OK bool `json:"ok"`
	// Entries is how many entries were checked.
	Entries int `json:"entries"`
	// FirstBrokenID is the ID of the first entry that does not match; absent when OK or when only the head is wrong.
	FirstBrokenID string `json:"first_broken_id,omitempty"`
	// Reason is "entry" or "head" when OK is false.
	Reason string `json:"reason,omitempty"`
}

// AdminAuditVerify godoc
//
//	@Summary     Verify the audit-log hash chain
//	@Description Recomputes every entry's hash from the oldest entry and compares it with the stored hashes and the chain head. **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} AuditVerifyResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/audit/verify [get]
func (h *Handler) AdminAuditVerify(w http.ResponseWriter, r *http.Request) {
	res, err := h.Store.VerifyAudit()
	if err != nil {
		writeInternal(w, "admin: verify audit chain", err, "admin.errors.internal")
		return
	}
	writeJSON(w, http.StatusOK, AuditVerifyResponse(res))
}

// AdminAuditExport godoc
//
//	@Summary     Export the audit log
//	@Description Streams every entry as JSON Lines, oldest first, with its hashes. `X-Cove-Audit-Head` is the chain head and `X-Cove-Export-SHA256` the SHA-256 of the body, so the file can be checked later. The export is itself audited. **Access:** Server Admin.
//	@Tags        admin
//	@Produce     application/x-ndjson
//	@Security    BearerAuth
//	@Success     200 {string} string "JSON Lines"
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/audit/export [get]
func (h *Handler) AdminAuditExport(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	// Audited first, so the export contains its own entry and the head in the header already includes it.
	h.audit(actor, "audit.export", "")
	started := false
	err := h.Store.AuditSnapshot(func(head string, each func(func(*models.AuditEntry) error) error) error {
		write := func(dst io.Writer) error {
			enc := json.NewEncoder(dst) // one compact JSON document and a newline per entry
			return each(func(e *models.AuditEntry) error { return enc.Encode(e) })
		}
		// The checksum goes in a header, so it must be known before the first body byte: hash the snapshot, then
		// send the same snapshot.
		sum := sha256.New()
		if err := write(sum); err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Disposition", `attachment; filename="cove-audit-`+time.Now().UTC().Format("20060102-150405")+`.jsonl"`)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Cove-Audit-Head", head)
		w.Header().Set("X-Cove-Export-SHA256", hex.EncodeToString(sum.Sum(nil)))
		w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition, X-Cove-Audit-Head, X-Cove-Export-SHA256")
		started = true
		bw := bufio.NewWriter(w)
		if err := write(bw); err != nil {
			return err
		}
		return bw.Flush()
	})
	if err != nil {
		if !started {
			writeInternal(w, "admin: export audit log", err, "admin.errors.internal")
			return
		}
		// The headers are already out; a client sees a short body that fails its checksum.
		logger.Errorf("admin: export audit log: %v", err)
	}
}

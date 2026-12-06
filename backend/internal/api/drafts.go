package api

import (
	"errors"
	"net/http"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Synced drafts: the unsent text of a chat, saved per user and chat so it comes back on every device of that user. The
// client encrypts it with the chat key like a message; the server only keeps the ciphertext. A change is announced to
// the user's own connections as `draft_update`; sending a message in the chat removes the draft (internal/ws).

// draftHub is what the WebSocket hub offers the draft endpoints. Optional, like messageBroadcaster.
type draftHub interface {
	PublishDraft(userID, action string, dr *models.Draft)
}

// draftBodyLimit leaves room for a maximum size ciphertext (1 MiB) encoded as base64.
const draftBodyLimit = 2 << 20

// draftClockSkew is how far ahead of the server's clock a client's `updated_at` may be before it is cut back, so a
// device with a wrong clock cannot pin a draft that no other device could ever replace.
const draftClockSkew = time.Minute

// DraftResponse is one saved draft. The body is still encrypted: decrypt it with the chat's key, like a message.
type DraftResponse struct {
	ChannelID  string    `json:"channel_id"`
	Ciphertext []byte    `json:"ciphertext"`
	Nonce      []byte    `json:"nonce"`
	ReplyToID  string    `json:"reply_to_id,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// DraftListResponse lists the caller's drafts.
type DraftListResponse struct {
	Items []DraftResponse `json:"items"`
}

// PutDraftRequest saves a draft: the encrypted text and when it was last changed on the client.
type PutDraftRequest struct {
	Ciphertext []byte `json:"ciphertext"`
	Nonce      []byte `json:"nonce"`
	ReplyToID  string `json:"reply_to_id"`
	// UpdatedAt is RFC 3339, set by the client. The write is ignored (the answer says `applied: false`) when the
	// stored draft is newer. Missing means now.
	UpdatedAt time.Time `json:"updated_at"`
}

// PutDraftResponse answers a save: the draft that is stored afterwards, and whether this write was applied.
type PutDraftResponse struct {
	Applied bool          `json:"applied"`
	Item    DraftResponse `json:"item"`
}

func toDraftResponse(dr *models.Draft) DraftResponse {
	return DraftResponse{ChannelID: dr.ChannelID, Ciphertext: dr.Ciphertext, Nonce: dr.Nonce, ReplyToID: dr.ReplyToID, UpdatedAt: dr.UpdatedAt}
}

func (h *Handler) publishDraft(userID, action string, dr *models.Draft) {
	if dh, ok := h.Hub.(draftHub); ok {
		dh.PublishDraft(userID, action, dr)
	}
}

// PutDraft godoc
//
//	@Summary     Save the caller's draft of a chat
//	@Description Stores the text the caller typed in the chat but has not sent, encrypted by the client with the chat key (the server
//	@Description never sees the text). One draft per chat: it replaces the previous one when `updated_at` (RFC 3339, set by the client)
//	@Description is not older than the stored one; otherwise the stored draft is kept and `applied` is false (last writer wins).
//	@Description The ciphertext is at most 1 MiB and the nonce 64 bytes, like a message; at most 200 chats can have a draft (409
//	@Description `draft_limit_reached`). To remove a draft use DELETE. The caller's other connections get `draft_update`.
//	@Description **Access:** Channel Member.
//	@Tags        messages
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string          true "Channel ID"
//	@Param       body body PutDraftRequest true "Encrypted draft"
//	@Success     200 {object} PutDraftResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/draft [put]
func (h *Handler) PutDraft(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	var req PutDraftRequest
	if !decodeJSONLimit(w, r, &req, draftBodyLimit, "apiErrors.invalid_json") {
		return
	}
	if len(req.Ciphertext) == 0 || len(req.Nonce) == 0 || len(req.Ciphertext) > models.MaxDraftCiphertextBytes || len(req.Nonce) > models.MaxDraftNonceBytes {
		writeError(w, http.StatusBadRequest, "apiErrors.draft_invalid")
		return
	}
	now := time.Now()
	if req.UpdatedAt.IsZero() || req.UpdatedAt.After(now.Add(draftClockSkew)) {
		req.UpdatedAt = now
	}
	dr := &models.Draft{UserID: session.UserID, ChannelID: ch.ID, Ciphertext: req.Ciphertext, Nonce: req.Nonce, ReplyToID: req.ReplyToID, UpdatedAt: req.UpdatedAt}
	stored, applied, err := h.Store.PutDraft(dr)
	switch {
	case errors.Is(err, store.ErrDraftLimit):
		writeErrorCode(w, http.StatusConflict, apistd.CodeDraftLimitReached, "apiErrors.draft_limit_reached")
		return
	case err != nil:
		writeInternal(w, "put draft in "+ch.ID, err, "apiErrors.drafts_failed")
		return
	}
	if applied {
		h.publishDraft(session.UserID, "put", stored)
	}
	writeJSON(w, http.StatusOK, PutDraftResponse{Applied: applied, Item: toDraftResponse(stored)})
}

// DeleteDraft godoc
//
//	@Summary     Remove the caller's draft of a chat
//	@Description Removes the caller's saved draft of the chat (a no-op when there is none). The caller's other connections get
//	@Description `draft_update` with action `delete`. Sending a message in the chat removes the draft by itself.
//	@Description **Access:** Channel Member.
//	@Tags        messages
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Success     204
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/draft [delete]
func (h *Handler) DeleteDraft(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	existed, err := h.Store.DeleteDraft(session.UserID, ch.ID)
	if err != nil {
		writeInternal(w, "delete draft in "+ch.ID, err, "apiErrors.drafts_failed")
		return
	}
	if existed {
		h.publishDraft(session.UserID, "delete", &models.Draft{ChannelID: ch.ID})
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListMyDrafts godoc
//
//	@Summary     List the caller's drafts
//	@Description The caller's saved drafts in every chat (the bodies are still encrypted). Drafts of chats the caller is no longer
//	@Description an active member of are removed when they leave, so none are listed.
//	@Description **Access:** Authenticated.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} DraftListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/me/drafts [get]
func (h *Handler) ListMyDrafts(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	list, err := h.Store.ListDrafts(session.UserID)
	if err != nil {
		writeInternal(w, "list drafts of "+session.UserID, err, "apiErrors.drafts_failed")
		return
	}
	items := make([]DraftResponse, 0, len(list))
	for _, dr := range list {
		items = append(items, toDraftResponse(dr))
	}
	writeJSON(w, http.StatusOK, DraftListResponse{Items: items})
}

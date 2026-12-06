package api

import (
	"errors"
	"net/http"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

// Scheduled messages: the author's client encrypts the message with the channel key when scheduling, the server keeps
// the ciphertext and sends it at `send_at` as if typed then (internal/ws/scheduled.go). Only the author can list,
// change, send or delete their pending messages. Changes are announced to the author's devices as `scheduled_update`.

// scheduledHub is what the WebSocket hub offers the scheduled message endpoints. Optional, like messageBroadcaster.
type scheduledHub interface {
	PublishScheduled(userID, action string, sm *models.ScheduledMessage, reason, messageID string)
	SendScheduledNow(userID, id string) (ws.ScheduledOutcome, error)
}

// scheduleBodyLimit leaves room for a maximum size ciphertext (1 MiB) encoded as base64, plus a preview.
const scheduleBodyLimit = 2 << 20

// ScheduledMessageResponse is one pending scheduled message. The body is still encrypted: decrypt it with the channel
// key, like a message from the history.
type ScheduledMessageResponse struct {
	ID              string             `json:"id"`
	ChannelID       string             `json:"channel_id"`
	Type            models.MessageType `json:"type"`
	Ciphertext      []byte             `json:"ciphertext"`
	Nonce           []byte             `json:"nonce"`
	Compression     string             `json:"compression"`
	ReplyToID       string             `json:"reply_to_id,omitempty"`
	Mentions        []string           `json:"mentions,omitempty"`
	MentionEveryone bool               `json:"mention_everyone,omitempty"`
	MentionHere     bool               `json:"mention_here,omitempty"`
	Preview         []byte             `json:"preview,omitempty"`
	SendAt          time.Time          `json:"send_at"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

// ScheduledListResponse lists pending scheduled messages, soonest first.
type ScheduledListResponse struct {
	Items []ScheduledMessageResponse `json:"items"`
}

// ScheduledSendResponse answers "send now".
type ScheduledSendResponse struct {
	Status    string `json:"status"`
	MessageID string `json:"message_id"`
}

// ScheduleMessageRequest creates a scheduled message: the fields of a `message` WebSocket event plus the time.
type ScheduleMessageRequest struct {
	Type            models.MessageType `json:"type"`
	Ciphertext      []byte             `json:"ciphertext"`
	Nonce           []byte             `json:"nonce"`
	Compression     string             `json:"compression"`
	ReplyToID       string             `json:"reply_to_id"`
	Mentions        []string           `json:"mentions"`
	MentionEveryone bool               `json:"mention_everyone"`
	MentionHere     bool               `json:"mention_here"`
	Preview         []byte             `json:"preview"`
	// SendAt is RFC 3339, between 1 minute and 365 days from now.
	SendAt time.Time `json:"send_at"`
}

// UpdateScheduledRequest changes a scheduled message. Every field is optional; ciphertext and nonce go together (the
// client re-encrypts the edited text), and the mention fields and preview then replace the old ones.
type UpdateScheduledRequest struct {
	Ciphertext      []byte     `json:"ciphertext"`
	Nonce           []byte     `json:"nonce"`
	Compression     *string    `json:"compression"`
	Mentions        []string   `json:"mentions"`
	MentionEveryone bool       `json:"mention_everyone"`
	MentionHere     bool       `json:"mention_here"`
	Preview         []byte     `json:"preview"`
	SendAt          *time.Time `json:"send_at"`
}

func toScheduledResponse(sm *models.ScheduledMessage) ScheduledMessageResponse {
	return ScheduledMessageResponse{
		ID: sm.ID, ChannelID: sm.ChannelID, Type: sm.Type, Ciphertext: sm.Ciphertext, Nonce: sm.Nonce,
		Compression: sm.Compression, ReplyToID: sm.ReplyToID, Mentions: sm.Mentions, MentionEveryone: sm.MentionEveryone,
		MentionHere: sm.MentionHere, Preview: sm.Preview, SendAt: sm.SendAt, CreatedAt: sm.CreatedAt, UpdatedAt: sm.UpdatedAt,
	}
}

func toScheduledList(list []*models.ScheduledMessage) ScheduledListResponse {
	items := make([]ScheduledMessageResponse, 0, len(list))
	for _, sm := range list {
		items = append(items, toScheduledResponse(sm))
	}
	return ScheduledListResponse{Items: items}
}

// publishScheduled announces a change to the author's devices when a hub is attached.
func (h *Handler) publishScheduled(userID, action string, sm *models.ScheduledMessage) {
	if sh, ok := h.Hub.(scheduledHub); ok {
		sh.PublishScheduled(userID, action, sm, "", "")
	}
}

// validSendAt reports whether t is within the allowed window from now.
func validSendAt(t time.Time, now time.Time) bool {
	return !t.IsZero() && !t.Before(now.Add(models.MinScheduleDelay)) && !t.After(now.Add(models.MaxScheduleAhead))
}

func writeScheduledTimeInvalid(w http.ResponseWriter) {
	writeErrorCode(w, http.StatusBadRequest, apistd.CodeScheduledTimeInvalid, "apiErrors.scheduled_time_invalid")
}

// checkScheduledBody validates the encrypted body fields shared by create and edit; it answers the refusal itself.
func checkScheduledBody(w http.ResponseWriter, ciphertext, nonce, preview []byte) bool {
	if len(ciphertext) == 0 || len(nonce) == 0 || len(ciphertext) > 1<<20 || len(nonce) > 64 || len(preview) > models.MaxPreviewBytes {
		writeError(w, http.StatusBadRequest, "apiErrors.scheduled_invalid")
		return false
	}
	return true
}

// scheduleGate answers the refusal itself and returns false when scheduling in ch is not possible for the user: a
// shared channel, or a direct chat where they may not write.
func (h *Handler) scheduleGate(w http.ResponseWriter, ch *models.Channel, userID string) bool {
	// A shared channel's scheduled messages would have to be created on the other server too; refuse like reactions.
	if ch.IsFederated() {
		writeErrorCode(w, http.StatusConflict, apistd.CodeScheduledUnsupported, "apiErrors.scheduled_unsupported")
		return false
	}
	members, err := h.Store.GetChannelMembers(ch.ID)
	if err != nil {
		writeInternal(w, "scheduled "+ch.ID+": members", err, "apiErrors.members_load_failed")
		return false
	}
	if ch.IsDM(len(members)) {
		for _, m := range members {
			if m.UserID == userID {
				continue
			}
			if ok, _ := h.Store.CanSendDM(userID, m.UserID); !ok {
				writeError(w, http.StatusForbidden, "apiErrors.dm_not_allowed")
				return false
			}
		}
	}
	return true
}

// ScheduleMessage godoc
//
//	@Summary     Schedule a message
//	@Description Stores a message that the server sends later, as if typed then. The client encrypts the body with the channel key
//	@Description now (the server never sees the text) and sends the same fields as a `message` WebSocket event plus `send_at`
//	@Description (RFC 3339, from 1 minute to 365 days ahead, else 400 `scheduled_time_invalid`). Only `text` messages can be
//	@Description scheduled (else 400). At most 100 are pending per user (409 `scheduled_limit_reached`). A channel shared with
//	@Description another server refuses with 409 `scheduled_unsupported`. If the author is no longer a member (or the channel
//	@Description or its key is gone) when the time comes, the message is dropped and the author is told (`scheduled_update`
//	@Description with action `dropped`, and a message from the Cove account). The author's devices get `scheduled_update`.
//	@Description **Access:** Channel Member.
//	@Tags        messages
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string                true "Channel ID"
//	@Param       body body ScheduleMessageRequest true "Encrypted message and time"
//	@Success     201 {object} ScheduledMessageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/scheduled [post]
func (h *Handler) ScheduleMessage(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	var req ScheduleMessageRequest
	if !decodeJSONLimit(w, r, &req, scheduleBodyLimit, "apiErrors.invalid_json") {
		return
	}
	if req.Type == "" {
		req.Type = models.MessageTypeText
	}
	if req.Type != models.MessageTypeText {
		writeError(w, http.StatusBadRequest, "apiErrors.scheduled_type_unsupported")
		return
	}
	if !checkScheduledBody(w, req.Ciphertext, req.Nonce, req.Preview) {
		return
	}
	if !validSendAt(req.SendAt, time.Now()) {
		writeScheduledTimeInvalid(w)
		return
	}
	if !h.scheduleGate(w, ch, session.UserID) {
		return
	}
	keyID, err := h.Store.ChannelKeyID(ch, h.KEK)
	if err != nil {
		writeInternal(w, "scheduled "+ch.ID+": key", err, "apiErrors.message_send_failed")
		return
	}
	if req.Compression == "" {
		req.Compression = "none"
	}
	sm := &models.ScheduledMessage{
		ChannelID: ch.ID, UserID: session.UserID, Type: req.Type, Ciphertext: req.Ciphertext, Nonce: req.Nonce,
		Compression: req.Compression, ReplyToID: req.ReplyToID, Mentions: req.Mentions, MentionEveryone: req.MentionEveryone,
		MentionHere: req.MentionHere, Preview: req.Preview, SendAt: req.SendAt, KeyID: keyID,
	}
	switch err := h.Store.CreateScheduled(sm); {
	case errors.Is(err, store.ErrScheduledLimit):
		writeErrorCode(w, http.StatusConflict, apistd.CodeScheduledLimitReached, "apiErrors.scheduled_limit_reached")
		return
	case err != nil:
		writeInternal(w, "schedule message in "+ch.ID, err, "apiErrors.message_send_failed")
		return
	}
	h.publishScheduled(session.UserID, "created", sm)
	writeJSON(w, http.StatusCreated, toScheduledResponse(sm))
}

// ListChannelScheduled godoc
//
//	@Summary     List the caller's scheduled messages of a chat
//	@Description The caller's pending scheduled messages in the chat, soonest first (the bodies are still encrypted).
//	@Description **Access:** Channel Member.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Success     200 {object} ScheduledListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/scheduled [get]
func (h *Handler) ListChannelScheduled(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	list, err := h.Store.ListScheduled(session.UserID, ch.ID)
	if err != nil {
		writeInternal(w, "list scheduled of "+ch.ID, err, "apiErrors.scheduled_failed")
		return
	}
	writeJSON(w, http.StatusOK, toScheduledList(list))
}

// ListMyScheduled godoc
//
//	@Summary     List all the caller's scheduled messages
//	@Description The caller's pending scheduled messages in every chat, soonest first (the bodies are still encrypted).
//	@Description **Access:** Authenticated.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} ScheduledListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/me/scheduled [get]
func (h *Handler) ListMyScheduled(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	list, err := h.Store.ListScheduled(session.UserID, "")
	if err != nil {
		writeInternal(w, "list scheduled of "+session.UserID, err, "apiErrors.scheduled_failed")
		return
	}
	writeJSON(w, http.StatusOK, toScheduledList(list))
}

// scheduledFailure answers the error of a store call on a scheduled message.
func scheduledFailure(w http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "apiErrors.scheduled_not_found")
	case errors.Is(err, store.ErrScheduledBusy):
		writeErrorCode(w, http.StatusConflict, apistd.CodeScheduledBusy, "apiErrors.scheduled_busy")
	default:
		writeInternal(w, op, err, "apiErrors.scheduled_failed")
	}
}

// UpdateScheduled godoc
//
//	@Summary     Edit a scheduled message
//	@Description Changes the text (send `ciphertext` and `nonce`, encrypted with the channel key again, with the mention fields
//	@Description and `preview` that go with it) and/or the time (`send_at`, same window as when scheduling) of a pending message of
//	@Description the caller. 404 when it is gone or already sent, 409 `scheduled_busy` while it is being sent.
//	@Description **Access:** Author, still an active member of the chat.
//	@Tags        messages
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       sid  path string                 true "Scheduled message ID"
//	@Param       body body UpdateScheduledRequest true "Changes"
//	@Success     200 {object} ScheduledMessageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/me/scheduled/{sid} [patch]
func (h *Handler) UpdateScheduled(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	id := r.PathValue("sid")
	var req UpdateScheduledRequest
	if !decodeJSONLimit(w, r, &req, scheduleBodyLimit, "apiErrors.invalid_json") {
		return
	}
	cur, err := h.Store.GetScheduled(session.UserID, id)
	if err != nil {
		scheduledFailure(w, "get scheduled "+id, err)
		return
	}
	ch, err := h.Store.GetChannel(cur.ChannelID)
	uc, ucErr := h.Store.GetUserChannel(session.UserID, cur.ChannelID)
	if err != nil || ucErr != nil || uc.Status != models.StatusActive {
		writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
		return
	}
	if !h.scheduleGate(w, ch, session.UserID) {
		return
	}
	newBody := req.Ciphertext != nil || req.Nonce != nil
	if newBody && !checkScheduledBody(w, req.Ciphertext, req.Nonce, req.Preview) {
		return
	}
	if req.SendAt != nil && !validSendAt(*req.SendAt, time.Now()) {
		writeScheduledTimeInvalid(w)
		return
	}
	if !newBody && req.SendAt == nil {
		writeError(w, http.StatusBadRequest, "apiErrors.scheduled_invalid")
		return
	}
	keyID := ""
	if newBody {
		if keyID, err = h.Store.ChannelKeyID(ch, h.KEK); err != nil {
			writeInternal(w, "scheduled "+ch.ID+": key", err, "apiErrors.message_send_failed")
			return
		}
	}
	sm, err := h.Store.UpdateScheduled(session.UserID, id, func(sm *models.ScheduledMessage) error {
		if newBody {
			sm.Ciphertext, sm.Nonce, sm.KeyID = req.Ciphertext, req.Nonce, keyID
			sm.Mentions, sm.MentionEveryone, sm.MentionHere, sm.Preview = req.Mentions, req.MentionEveryone, req.MentionHere, req.Preview
			if req.Compression != nil && *req.Compression != "" {
				sm.Compression = *req.Compression
			}
		}
		if req.SendAt != nil {
			sm.SendAt = *req.SendAt
		}
		return nil
	})
	if err != nil {
		scheduledFailure(w, "update scheduled "+id, err)
		return
	}
	h.publishScheduled(session.UserID, "updated", sm)
	writeJSON(w, http.StatusOK, toScheduledResponse(sm))
}

// DeleteScheduled godoc
//
//	@Summary     Delete a scheduled message
//	@Description Cancels a pending scheduled message of the caller, whatever chat it is in (even one they have left).
//	@Description 404 when it is gone or already sent, 409 `scheduled_busy` while it is being sent.
//	@Description **Access:** Author.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       sid path string true "Scheduled message ID"
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/me/scheduled/{sid} [delete]
func (h *Handler) DeleteScheduled(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	sm, err := h.Store.DeleteScheduled(session.UserID, r.PathValue("sid"))
	if err != nil {
		scheduledFailure(w, "delete scheduled", err)
		return
	}
	h.publishScheduled(session.UserID, "deleted", sm)
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// SendScheduledNow godoc
//
//	@Summary     Send a scheduled message now
//	@Description Sends a pending scheduled message at once, exactly as if typed now. 404 when it is gone or already sent, 409
//	@Description `scheduled_busy` while it is being sent, 409 `scheduled_dropped` (with `details.reason`) when it can no longer be
//	@Description sent (the author left the chat, the chat is gone, its key changed); it is then removed.
//	@Description **Access:** Author.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       sid path string true "Scheduled message ID"
//	@Success     200 {object} ScheduledSendResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/me/scheduled/{sid}/send [post]
func (h *Handler) SendScheduledNow(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	sh, ok := h.Hub.(scheduledHub)
	if !ok {
		writeErrorCode(w, http.StatusServiceUnavailable, apistd.CodeUnavailable, "apiErrors.scheduled_failed")
		return
	}
	out, err := sh.SendScheduledNow(session.UserID, r.PathValue("sid"))
	switch {
	case err != nil:
		scheduledFailure(w, "send scheduled now", err)
	case out.Dropped != "":
		apistd.WriteError(w, http.StatusConflict, apistd.CodeScheduledDropped, "apiErrors.scheduled_dropped", map[string]string{"reason": out.Dropped})
	case out.Message == nil:
		writeInternal(w, "send scheduled now", out.Err, "apiErrors.scheduled_failed")
	default:
		writeJSON(w, http.StatusOK, ScheduledSendResponse{Status: "success", MessageID: out.Message.ID})
	}
}

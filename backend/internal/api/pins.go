package api

import (
	"errors"
	"net/http"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Pinned messages are metadata of a chat (see internal/db/pins.go). They are changed over REST, and the change is
// announced to every member of the chat on every node as a `pins_update` WebSocket event.

// pinGate loads what a pin request needs and answers the refusal itself: it returns false when the request must stop.
func (h *Handler) pinGate(w http.ResponseWriter, r *http.Request) (*models.Channel, string, bool) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	// A shared channel's pins are not relayed to the other server, so pinning there would make the two servers
	// disagree about the conversation.
	if ch.IsFederated() {
		writeErrorCode(w, http.StatusConflict, apistd.CodePinUnsupported, "apiErrors.pin_unsupported")
		return nil, "", false
	}
	members, err := h.Store.GetChannelMembers(ch.ID)
	if err != nil {
		writeInternal(w, "pins "+ch.ID+": members", err, "apiErrors.members_load_failed")
		return nil, "", false
	}
	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || !store.CanPin(ch, uc, len(members)) {
		writeError(w, http.StatusForbidden, "apiErrors.pin_forbidden")
		return nil, "", false
	}
	// Where the user may not write (a direct chat with the system account, or with someone who blocked them) they may
	// not pin either.
	if ch.IsDM(len(members)) {
		for _, m := range members {
			if m.UserID == session.UserID {
				continue
			}
			if ok, _ := h.Store.CanSendDM(session.UserID, m.UserID); !ok {
				writeError(w, http.StatusForbidden, "apiErrors.pin_forbidden")
				return nil, "", false
			}
		}
	}
	return ch, session.UserID, true
}

func (h *Handler) setPin(w http.ResponseWriter, r *http.Request, pin bool) {
	ch, userID, ok := h.pinGate(w, r)
	if !ok {
		return
	}
	messageID := r.PathValue("messageId")
	// Unpinning needs no message (it clears a stale pin); pinning needs one of this channel.
	if pin {
		if msg, err := h.Store.GetMessage(ch.ID, messageID); err != nil || msg.ChannelID != ch.ID {
			writeError(w, http.StatusNotFound, "apiErrors.message_not_found")
			return
		}
	}
	res, err := h.Store.SetPin(ch.ID, messageID, userID, pin)
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "apiErrors.message_not_found")
		return
	case errors.Is(err, store.ErrMessagePinLimit):
		writeErrorCode(w, http.StatusConflict, apistd.CodePinLimitReached, "apiErrors.pin_limit_reached")
		return
	case err != nil:
		writeInternal(w, "pin "+ch.ID, err, "apiErrors.pin_failed")
		return
	}
	if res.Changed && h.Hub != nil {
		// Through the broadcast queue like every channel event: delivered in order after the message it is about, and
		// relayed to the other nodes of a cluster by the dispatcher.
		h.Hub.PublishChannelEvent(ch.ID, "pins_update", map[string]any{
			"channel_id": ch.ID,
			"message_id": messageID,
			"pinned":     pin,
			"pinned_by":  res.Pin.PinnedBy,
			"pinned_at":  res.Pin.PinnedAt,
			"actor_id":   userID,
		})
	}
	writeJSON(w, http.StatusOK, PinStatusResponse{Status: "success", Changed: res.Changed, PinnedBy: res.Pin.PinnedBy, PinnedAt: res.Pin.PinnedAt})
}

// PinMessage godoc
//
//	@Summary     Pin a message
//	@Description Pins a message of the chat (idempotent: `changed` is false when it was already pinned). In a direct message
//	@Description and in Saved Messages every member may pin; in a group channel admins and the owner may, and plain members
//	@Description only when the channel's `members_can_pin` setting is on (403 `forbidden` otherwise). At most 50 messages can be
//	@Description pinned (409 `pin_limit_reached`). A channel shared with another server refuses with 409 `pin_unsupported`. A real
//	@Description change is announced to every member as the WebSocket event `pins_update`.
//	@Description **Access:** Channel Member (see above).
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id        path string true "Channel ID"
//	@Param       messageId path string true "Message ID"
//	@Success     200 {object} PinStatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/pins/{messageId} [post]
func (h *Handler) PinMessage(w http.ResponseWriter, r *http.Request) { h.setPin(w, r, true) }

// UnpinMessage godoc
//
//	@Summary     Unpin a message
//	@Description Removes the pin of a message (idempotent). Same permission rules as pinning.
//	@Description **Access:** Channel Member (see `POST /api/channels/{id}/pins/{messageId}`).
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id        path string true "Channel ID"
//	@Param       messageId path string true "Message ID"
//	@Success     200 {object} PinStatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/pins/{messageId} [delete]
func (h *Handler) UnpinMessage(w http.ResponseWriter, r *http.Request) { h.setPin(w, r, false) }

// ListPins godoc
//
//	@Summary     List the pinned messages of a chat
//	@Description The pinned messages, **newest pinned first**, each with `pinned_by`, `pinned_at` and the message as in the
//	@Description history (the body is still encrypted: decrypt with the channel key). Pins of messages the caller cleared from
//	@Description their own history are left out. At most 50.
//	@Description **Access:** Channel Member.
//	@Tags        messages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Success     200 {object} PinListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/pins [get]
func (h *Handler) ListPins(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	pins, err := h.Store.ListPins(ch.ID)
	if err != nil {
		writeInternal(w, "list pins of "+ch.ID, err, "apiErrors.pin_failed")
		return
	}
	after := func(*models.Message) bool { return true }
	if session != nil {
		if uc, err := h.Store.GetUserChannel(session.UserID, ch.ID); err == nil && uc != nil && !uc.ClearedAt.IsZero() {
			after = func(m *models.Message) bool { return m.SentAt.After(uc.ClearedAt) }
		}
	}
	items := make([]PinnedMessage, 0, len(pins))
	msgs := make([]*models.Message, 0, len(pins))
	for _, p := range pins {
		m, err := h.Store.GetMessage(ch.ID, p.MessageID)
		if err != nil || !after(m) {
			continue
		}
		items = append(items, PinnedMessage{MessageID: p.MessageID, PinnedBy: p.PinnedBy, PinnedAt: p.PinnedAt, Message: m})
		msgs = append(msgs, m)
	}
	if session != nil {
		if err := h.Store.AttachReactions(ch.ID, session.UserID, msgs); err != nil {
			logger.Warnf("api: reactions of pins of %s: %v", ch.ID, err)
		}
		if err := h.Store.AttachPolls(ch.ID, session.UserID, msgs); err != nil {
			logger.Warnf("api: polls of pins of %s: %v", ch.ID, err)
		}
	}
	writeJSON(w, http.StatusOK, PinListResponse{Items: items})
}

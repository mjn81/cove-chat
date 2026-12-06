package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// ChannelPrefsRequest is the body of PATCH /api/channels/{id}/me. Every field is optional; a field that is left out
// is not changed.
type ChannelPrefsRequest struct {
	// MutedUntil is when the mute ends (RFC 3339, in the future); null unmutes. 9999-12-31T23:59:59Z mutes always.
	MutedUntil json.RawMessage `json:"muted_until" swaggertype:"string" format:"date-time"`
	// Pinned pins or unpins the chat. At most 10 chats can be pinned; a new pin goes to the end.
	Pinned *bool `json:"pinned,omitempty"`
	// PinOrder moves a pinned chat to this position (1 = top). Use PUT /api/channels/pins/order to reorder several.
	PinOrder *int `json:"pin_order,omitempty"`
	// Archived moves the chat out of (or back into) the main list. Archiving a pinned chat unpins it.
	Archived *bool `json:"archived,omitempty"`
}

// ChannelPrefsResponse is the caller's mute / pin / archive state of one chat.
type ChannelPrefsResponse = models.ChannelPrefs

// PinOrderRequest lists the pinned chats in the order they should be shown.
type PinOrderRequest struct {
	ChannelIDs []string `json:"channel_ids"`
}

// PinOrderResponse carries the chats whose position changed.
type PinOrderResponse struct {
	Items []ChannelPrefsResponse `json:"items"`
}

// UpdateChannelPrefs godoc
//
//	@Summary     Mute, pin or archive a chat for yourself
//	@Description Changes the caller's own organisation of one chat: `muted_until` (null unmutes, 9999-12-31T23:59:59Z
//	@Description mutes always), `pinned` (at most 10, 409 beyond that), `pin_order` and `archived`. All of it is private
//	@Description to the account and works the same on a mirrored (federated) channel; it is never sent to another
//	@Description server. Archiving unpins the chat, and a new message brings an archived chat back unless it is muted.
//	@Description The answer carries the new state, and the account's other devices get a `channel_prefs` WebSocket event.
//	@Description **Access:** Channel Member (own preferences only).
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string              true "Channel ID"
//	@Param       body body ChannelPrefsRequest true "Fields to change"
//	@Success     200 {object} ChannelPrefsResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/me [patch]
func (h *Handler) UpdateChannelPrefs(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	var body ChannelPrefsRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	patch, ok := body.toPatch(time.Now().UTC())
	if !ok {
		writeError(w, http.StatusBadRequest, "apiErrors.prefs_invalid")
		return
	}
	uc, err := h.Store.UpdateChannelPrefs(session.UserID, ch.ID, patch)
	if err != nil {
		h.writePrefsError(w, "update prefs "+ch.ID, err)
		return
	}
	h.publishPrefs(uc)
	writeJSON(w, http.StatusOK, uc.Prefs(time.Now()))
}

// ReorderPinnedChats godoc
//
//	@Summary     Reorder your pinned chats
//	@Description Puts the listed pinned chats first, in the given order (position 1 is the top). Pinned chats that are
//	@Description not listed follow in their old order. An id that is not one of the caller's pinned chats is a 400.
//	@Description The answer lists the chats whose position changed, and the account's other devices get a
//	@Description `channel_prefs` WebSocket event for each.
//	@Description **Access:** Authenticated (own preferences only).
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body PinOrderRequest true "Pinned channel ids, top first"
//	@Success     200 {object} PinOrderResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/pins/order [put]
func (h *Handler) ReorderPinnedChats(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	var body PinOrderRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	if len(body.ChannelIDs) == 0 || len(body.ChannelIDs) > models.MaxPinnedChats {
		writeError(w, http.StatusBadRequest, "apiErrors.prefs_invalid")
		return
	}
	changed, err := h.Store.ReorderPinnedChats(session.UserID, body.ChannelIDs)
	if err != nil {
		h.writePrefsError(w, "reorder pins", err)
		return
	}
	now := time.Now()
	resp := PinOrderResponse{Items: make([]ChannelPrefsResponse, 0, len(changed))}
	for _, uc := range changed {
		h.publishPrefs(uc)
		resp.Items = append(resp.Items, uc.Prefs(now))
	}
	writeJSON(w, http.StatusOK, resp)
}

// toPatch validates the request and turns it into a store patch. It reports false for an empty request, a mute
// that is not a future time (or not a time at all), a pin together with an archive, or a position below 1.
func (b *ChannelPrefsRequest) toPatch(now time.Time) (store.ChannelPrefsPatch, bool) {
	var p store.ChannelPrefsPatch
	if len(bytes.TrimSpace(b.MutedUntil)) == 0 && b.Pinned == nil && b.PinOrder == nil && b.Archived == nil {
		return p, false
	}
	if raw := bytes.TrimSpace(b.MutedUntil); len(raw) > 0 {
		p.SetMute = true
		if !bytes.Equal(raw, []byte("null")) {
			var t time.Time
			if err := json.Unmarshal(raw, &t); err != nil || !t.After(now) {
				return p, false
			}
			t = t.UTC()
			if t.After(models.MuteForever) {
				t = models.MuteForever
			}
			p.MutedUntil = t
		}
	}
	if b.Pinned != nil && *b.Pinned && b.Archived != nil && *b.Archived {
		return p, false
	}
	if b.PinOrder != nil && *b.PinOrder < 1 {
		return p, false
	}
	p.Pinned, p.PinOrder, p.Archived = b.Pinned, b.PinOrder, b.Archived
	return p, true
}

// publishPrefs tells the user's devices the new state, when a hub is wired.
func (h *Handler) publishPrefs(uc *models.UserChannel) {
	if h.Hub != nil {
		h.Hub.BroadcastChannelPrefs(uc)
	}
}

func (h *Handler) writePrefsError(w http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
	case errors.Is(err, db.ErrPinLimit):
		writeError(w, http.StatusConflict, "apiErrors.pin_limit")
	case errors.Is(err, db.ErrPinInvalid):
		writeError(w, http.StatusBadRequest, "apiErrors.prefs_invalid")
	default:
		writeInternal(w, op, err, "apiErrors.prefs_save_failed")
	}
}

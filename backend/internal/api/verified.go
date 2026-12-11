package api

import (
	"net/http"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// Verified bots (docs/verified-bots.md). The badge next to a bot's name says the server vouches for it. Only the
// server decides: a bot installed from the official marketplace catalog, an uploaded package signed with an official
// Cove key, or a bot an admin marked. No request body of a person or a bot carries the flag, and a sub-bot never
// inherits it.

// SetBotVerifiedRequest is the body of PUT /api/admin/bots/{id}/verified.
type SetBotVerifiedRequest struct {
	Verified bool `json:"verified"`
}

// markBotVerified applies an automatic decision (never the admin's) and tells clients when the badge changed.
func (h *Handler) markBotVerified(botID string, verified bool, source string) {
	changed, err := h.Store.SetBotVerified(botID, verified, source, false)
	if err != nil {
		logger.Warnf("verified: could not update the badge of bot %s: %v", botID, err)
		return
	}
	if changed {
		h.broadcastBotVerified(botID, verified)
	}
}

// broadcastBotVerified sends the "bot_verified" event to connected clients (a hub that cannot is skipped, as in tests).
func (h *Handler) broadcastBotVerified(botID string, verified bool) {
	if b, ok := h.Hub.(interface{ BroadcastBotVerified(string, bool) }); ok {
		b.BroadcastBotVerified(botID, verified)
	}
}

// syncPackageVerified gives an uploaded package's bot the badge when its signature verified against an official Cove
// key, and takes back a badge that came from an earlier official signature when an update is not signed that way.
func (h *Handler) syncPackageVerified(botID string, official bool) {
	if official {
		h.markBotVerified(botID, true, models.VerifiedSourceSignature)
		return
	}
	if u, err := h.Store.GetUser(botID); err == nil && u.VerifiedSource == models.VerifiedSourceSignature {
		h.markBotVerified(botID, false, "")
	}
}

// AdminSetBotVerified godoc
//
//	@Summary     Mark or unmark a bot as verified
//	@Description Shows or hides the verified badge next to a local bot's name. The decision is the admin's own: automatic
//	@Description checks (marketplace updates, the start-up pass, package updates) do not overrule it afterwards. Written
//	@Description to the audit log (`bot.verify` / `bot.unverify`); connected clients get a `bot_verified` event.
//	@Description **Access:** Server Admin.
//	@Tags        bots
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string                true "Bot ID"
//	@Param       body body SetBotVerifiedRequest true "Verified"
//	@Success     200 {object} BotResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/bots/{id}/verified [put]
func (h *Handler) AdminSetBotVerified(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	b, err := h.Store.GetBot(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return
	}
	u, err := h.Store.GetUser(b.ID)
	if err != nil || !u.IsBot() {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return
	}
	var body SetBotVerifiedRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	if _, err := h.Store.SetBotVerified(b.ID, body.Verified, models.VerifiedSourceAdmin, true); err != nil {
		writeInternal(w, "verified: save "+b.ID, err, "apiErrors.bot_update_failed")
		return
	}
	action := "bot.unverify"
	if body.Verified {
		action = "bot.verify"
	}
	h.audit(actor, action, u.Username)
	h.broadcastBotVerified(b.ID, body.Verified)
	if u, err = h.Store.GetUser(b.ID); err != nil {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return
	}
	writeJSON(w, http.StatusOK, h.botView(b, u, true))
}

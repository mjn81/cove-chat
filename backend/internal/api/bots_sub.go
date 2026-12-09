package api

import (
	"errors"
	"net/http"
	"strings"

	"cove/backend/internal/apistd"
	"cove/backend/internal/bots"
	"cove/backend/internal/config"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Sub-bots: a bot can create bots of its own through the Bot API (docs/bots-api.md, "Sub-bots"). A sub-bot belongs to
// its parent's human owner, records the parent, counts toward the parent's cap (bots.max_sub_bots_per_bot) and never
// toward the owner's cap, and cannot create bots itself (one level only).

// parentOf returns the id and username of the bot that created sub-bot u, or empty strings for an ordinary account
// (or when the parent no longer exists).
func (h *Handler) parentOf(u *models.User) (id, username string) {
	return h.parentOfWith(u, h.Store.GetUser)
}

// parentOfWith is parentOf reading users through getUser (a per-request memo in list handlers).
func (h *Handler) parentOfWith(u *models.User, getUser func(string) (*models.User, error)) (id, username string) {
	if u == nil || u.ParentBotID == "" {
		return "", ""
	}
	p, err := getUser(u.ParentBotID)
	if err != nil {
		return u.ParentBotID, ""
	}
	return p.ID, p.Username
}

// removeBotTree deletes b and every sub-bot it created. actor is who asked for it (nil when the owner's account is
// being deleted); each deleted bot gets an audit entry, "bot.sub_delete" for a sub-bot and "bot.delete" otherwise.
func (h *Handler) removeBotTree(actor *models.User, b *models.Bot) error {
	subs, err := h.Store.ListSubBots(b.ID)
	if err != nil {
		return err
	}
	for _, sb := range subs {
		if err := h.removeBot(actor, sb); err != nil && !errors.Is(err, store.ErrBotNotFound) {
			logger.Warnf("api: could not delete sub-bot %s of bot %s: %v", sb.ID, b.ID, err)
		}
	}
	return h.removeBot(actor, b)
}

// removeBot deletes one bot: closes its connections, removes its data and tells the channels it left.
func (h *Handler) removeBot(actor *models.User, b *models.Bot) error {
	name := b.ID
	if u, err := h.Store.GetUser(b.ID); err == nil {
		name = u.Username
	}
	if h.Bots != nil {
		h.Bots.DisconnectBot(b.ID)
	}
	channels, err := h.Store.DeleteBot(b.ID)
	if err != nil {
		return err
	}
	if h.Hub != nil {
		for _, ch := range channels {
			h.Hub.BroadcastMemberLeft(ch, b.ID)
		}
	}
	if actor != nil {
		action := "bot.delete"
		if b.ParentBotID != "" {
			action = "bot.sub_delete"
		}
		h.audit(actor, action, name)
	}
	return nil
}

// loadOwnSubBot resolves {id} to a sub-bot of the calling bot. Any other bot, including a sub-bot of someone else, is
// a 404 so the existence of other bots is not revealed.
func (h *Handler) loadOwnSubBot(w http.ResponseWriter, r *http.Request) (parent *models.Bot, parentUser *models.User, sub *models.Bot, subUser *models.User) {
	parent, parentUser = BotFromContext(r.Context())
	b, err := h.Store.GetBot(r.PathValue("id"))
	if err != nil || b.ParentBotID == "" || b.ParentBotID != parent.ID {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil, nil
	}
	u, err := h.Store.GetUser(b.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil, nil
	}
	return parent, parentUser, b, u
}

// subBotPolicy applies the policy to a bot: the Bot API is on (requireBot checked), the creation policy is not
// "disabled", and bots.max_sub_bots_per_bot is above 0. A positive limit is the admin's opt-in, so it applies even
// when creation is restricted to admins and the bot's owner is not one.
func (h *Handler) subBotPolicy(w http.ResponseWriter, parent *models.Bot) (cfg config.BotsConfig, ok bool) {
	cfg = h.botSettings()
	if parent.ParentBotID != "" {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeSubBotNesting, "apiErrors.sub_bot_nesting")
		return cfg, false
	}
	if cfg.Creation == config.BotCreationDisabled {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "apiErrors.bot_creation_not_allowed")
		return cfg, false
	}
	if cfg.MaxSubBotsPerBot <= 0 {
		writeErrorCode(w, http.StatusConflict, apistd.CodeSubBotLimit, "apiErrors.sub_bots_disabled")
		return cfg, false
	}
	return cfg, true
}

// CreateSubBot godoc
//
//	@Summary     Create a sub-bot
//	@Description A bot creates a bot of its own. The sub-bot is owned by the parent's human owner (it shows in their
//	@Description Bots settings under the parent), records `parent_bot_id`, and counts toward `bots.max_sub_bots_per_bot`
//	@Description (default 5; 0 switches sub-bots off, answering 409 `sub_bot_limit`). A sub-bot cannot create bots
//	@Description (403 `sub_bot_nesting`). The token is returned **once**. A positive limit also lets a bot owned by a
//	@Description non-admin create sub-bots when bot creation is restricted to admins.
//	@Description **Access:** Bot (`Authorization: Bot <token>`).
//	@Tags        bot-api
//	@Accept      json
//	@Produce     json
//	@Security    BotAuth
//	@Param       body body CreateSubBotRequest true "Sub-bot"
//	@Success     201 {object} CreateBotResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots [post]
func (h *Handler) CreateSubBot(w http.ResponseWriter, r *http.Request) {
	parent, parentUser := BotFromContext(r.Context())
	cfg, ok := h.subBotPolicy(w, parent)
	if !ok {
		return
	}
	var body CreateSubBotRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if body.Username == "" {
		body.Username = strings.TrimSpace(body.Name)
	}
	if !bots.ValidBotName(body.Username) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_name_invalid")
		return
	}
	if err := bots.ValidateDescription(body.Description); err != nil {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_description_too_long")
		return
	}
	if body.AvatarID != "" && !h.subBotAvatarOK(parent, body.AvatarID) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.avatar_invalid")
		return
	}
	domain := parentUser.Domain
	if owner, err := h.Store.GetUser(parent.OwnerID); err == nil {
		domain = owner.Domain
	}
	u, b, token, err := h.Store.CreateSubBot(parent, body.Username, body.Description, domain, cfg.MaxSubBotsPerBot)
	switch {
	case errors.Is(err, store.ErrSubBotLimit):
		writeErrorCode(w, http.StatusConflict, apistd.CodeSubBotLimit, "apiErrors.sub_bot_limit_reached")
		return
	case errors.Is(err, store.ErrUsernameTaken):
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "apiErrors.username_taken")
		return
	case err != nil:
		writeInternal(w, "create sub-bot", err, "apiErrors.bot_create_failed")
		return
	}
	if body.AvatarID != "" {
		u.AvatarID = body.AvatarID
		if err := h.Store.UpdateUser(u); err != nil {
			writeInternal(w, "save sub-bot avatar "+b.ID, err, "apiErrors.bot_create_failed")
			return
		}
	}
	h.audit(parentUser, "bot.sub_create", u.Username)
	writeJSON(w, http.StatusCreated, CreateBotResponse{Bot: h.botView(b, u, true), Token: token})
}

// subBotAvatarOK accepts a file uploaded by the parent bot's owner or by the parent itself.
func (h *Handler) subBotAvatarOK(parent *models.Bot, fileID string) bool {
	f, err := h.Store.GetFile(fileID)
	return err == nil && (f.OwnerID == parent.OwnerID || f.OwnerID == parent.ID)
}

// ListSubBots godoc
//
//	@Summary     List my sub-bots
//	@Description Paged (`{items, next_cursor}`), oldest first. `can_create` says whether another sub-bot may be created now.
//	@Description **Access:** Bot.
//	@Tags        bot-api
//	@Produce     json
//	@Security    BotAuth
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor"
//	@Success     200 {object} BotPageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots [get]
func (h *Handler) ListSubBots(w http.ResponseWriter, r *http.Request) {
	parent, _ := BotFromContext(r.Context())
	limit, cursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	subs, err := h.Store.ListSubBots(parent.ID)
	if err != nil {
		writeInternal(w, "list sub-bots of "+parent.ID, err, "apiErrors.bots_load_failed")
		return
	}
	cfg := h.botSettings()
	canCreate := parent.ParentBotID == "" && cfg.Creation != config.BotCreationDisabled && len(subs) < cfg.MaxSubBotsPerBot
	items := make([]BotResponse, 0, len(subs))
	for _, b := range subs {
		if u, err := h.Store.GetUser(b.ID); err == nil {
			items = append(items, h.botView(b, u, true))
		}
	}
	writePage(w, items, cursor, limit, func(page []BotResponse, next string) BotPageResponse {
		return BotPageResponse{Items: page, NextCursor: next, CanCreate: canCreate, MaxPerUser: cfg.MaxPerUser, MaxSubBots: cfg.MaxSubBotsPerBot, Enabled: cfg.Enabled}
	})
}

// GetSubBot godoc
//
//	@Summary     Get a sub-bot
//	@Description **Access:** Bot; only its own sub-bots (anything else answers 404).
//	@Tags        bot-api
//	@Produce     json
//	@Security    BotAuth
//	@Param       id path string true "Sub-bot ID"
//	@Success     200 {object} BotResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots/{id} [get]
func (h *Handler) GetSubBot(w http.ResponseWriter, r *http.Request) {
	_, _, b, u := h.loadOwnSubBot(w, r)
	if b == nil {
		return
	}
	writeJSON(w, http.StatusOK, h.botView(b, u, true))
}

// UpdateSubBot godoc
//
//	@Summary     Update a sub-bot
//	@Description Changes the description and avatar of one of the bot's own sub-bots.
//	@Description **Access:** Bot; only its own sub-bots (anything else answers 404).
//	@Tags        bot-api
//	@Accept      json
//	@Produce     json
//	@Security    BotAuth
//	@Param       id   path string                true "Sub-bot ID"
//	@Param       body body UpdateSubBotRequest   true "Changes"
//	@Success     200 {object} BotResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots/{id} [patch]
func (h *Handler) UpdateSubBot(w http.ResponseWriter, r *http.Request) {
	parent, _, b, u := h.loadOwnSubBot(w, r)
	if b == nil {
		return
	}
	var body UpdateSubBotRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	if body.Description != nil {
		if err := bots.ValidateDescription(*body.Description); err != nil {
			writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_description_too_long")
			return
		}
		b.Description = *body.Description
	}
	if body.AvatarID != nil && *body.AvatarID != "" && !h.subBotAvatarOK(parent, *body.AvatarID) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.avatar_invalid")
		return
	}
	if err := h.Store.SaveBot(b); err != nil {
		writeInternal(w, "save sub-bot "+b.ID, err, "apiErrors.bot_update_failed")
		return
	}
	if body.AvatarID != nil {
		u.AvatarID = *body.AvatarID
		if err := h.Store.UpdateUser(u); err != nil {
			writeInternal(w, "save sub-bot user "+b.ID, err, "apiErrors.bot_update_failed")
			return
		}
	}
	writeJSON(w, http.StatusOK, h.botView(b, u, true))
}

// RotateSubBotToken godoc
//
//	@Summary     Regenerate a sub-bot's token
//	@Description Issues a new token (returned once) and invalidates the old one immediately; the sub-bot's open
//	@Description gateway connections are closed.
//	@Description **Access:** Bot; only its own sub-bots (anything else answers 404).
//	@Tags        bot-api
//	@Produce     json
//	@Security    BotAuth
//	@Param       id path string true "Sub-bot ID"
//	@Success     200 {object} BotTokenResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots/{id}/token [post]
func (h *Handler) RotateSubBotToken(w http.ResponseWriter, r *http.Request) {
	_, parentUser, b, u := h.loadOwnSubBot(w, r)
	if b == nil {
		return
	}
	token, err := h.Store.RotateBotToken(b.ID)
	if err != nil {
		writeInternal(w, "rotate sub-bot token "+b.ID, err, "apiErrors.bot_update_failed")
		return
	}
	if h.Bots != nil {
		h.Bots.DisconnectBot(b.ID)
	}
	h.audit(parentUser, "bot.rotate_token", u.Username)
	writeJSON(w, http.StatusOK, BotTokenResponse{Token: token})
}

// DeleteSubBot godoc
//
//	@Summary     Delete a sub-bot
//	@Description Removes one of the bot's own sub-bots with its installs, commands and keyboards, and closes its
//	@Description connections. Messages it sent stay in the history.
//	@Description **Access:** Bot; only its own sub-bots (anything else answers 404).
//	@Tags        bot-api
//	@Produce     json
//	@Security    BotAuth
//	@Param       id path string true "Sub-bot ID"
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/bots/me/sub-bots/{id} [delete]
func (h *Handler) DeleteSubBot(w http.ResponseWriter, r *http.Request) {
	_, parentUser, b, _ := h.loadOwnSubBot(w, r)
	if b == nil {
		return
	}
	if err := h.removeBot(parentUser, b); err != nil {
		writeInternal(w, "delete sub-bot "+b.ID, err, "apiErrors.bot_delete_failed")
		return
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

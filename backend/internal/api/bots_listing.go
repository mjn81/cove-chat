package api

import (
	"net/http"
	"sort"
	"strings"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Bot discovery. A bot an admin installed (marketplace or uploaded package) is "listed" by default: every member
// finds it in search, opens its profile and messages it. Listing never lets channel admins add
// the bot to a chat; that stays with Public, the owner and server admins (see InstallBot).

// botDiscoverable reports whether ordinary members may find and message the bot: enabled, and public or listed.
func botDiscoverable(b *models.Bot) bool { return !b.Disabled && (b.Public || b.Listed) }

// listedNote is the suffix of an install's audit line.
func listedNote(listed bool) string {
	if listed {
		return " listed"
	}
	return " unlisted"
}

// isServerBot reports whether an admin installed the bot from the marketplace or an uploaded package.
func isServerBot(b *models.Bot) bool { return b.MarketplaceID != "" || b.PackageID != "" }

// ---- Listing switch ----------------------------------------------------------------------------------------------- //

// SetBotListedRequest is the body of PUT /api/admin/bots/{id}/listed.
type SetBotListedRequest struct {
	Listed bool `json:"listed"`
}

// broadcastBotListed sends the "bot_listed" event to connected clients (a hub that cannot is skipped, as in tests).
func (h *Handler) broadcastBotListed(botID string, listed bool) {
	if b, ok := h.Hub.(interface{ BroadcastBotListed(string, bool) }); ok {
		b.BroadcastBotListed(botID, listed)
	}
}

// AdminSetBotListed godoc
//
//	@Summary     List or unlist a server bot
//	@Description Decides whether every member of this server can find the bot (search), open its profile
//	@Description and message it. Only bots an admin installed (marketplace or uploaded package) can be switched; other bots
//	@Description have their own `public` setting. Written to the audit log (`bot.list` / `bot.unlist`); connected clients
//	@Description get a `bot_listed` event.
//	@Description **Access:** Server Admin or owner (moderators can only view).
//	@Tags        bots
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string              true "Bot ID"
//	@Param       body body SetBotListedRequest true "Listed"
//	@Success     200 {object} BotResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/bots/{id}/listed [put]
func (h *Handler) AdminSetBotListed(w http.ResponseWriter, r *http.Request) {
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
	if !isServerBot(b) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_listing_server_only")
		return
	}
	var body SetBotListedRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	if b.Listed != body.Listed {
		b.Listed = body.Listed
		if err := h.Store.SaveBot(b); err != nil {
			writeInternal(w, "bot listing: save "+b.ID, err, "apiErrors.bot_update_failed")
			return
		}
		action := "bot.unlist"
		if b.Listed {
			action = "bot.list"
		}
		h.audit(actor, action, u.Username)
		h.broadcastBotListed(b.ID, b.Listed)
	}
	writeJSON(w, http.StatusOK, h.botView(b, u, true))
}

// ---- Profile ---------------------------------------------------------------------------------------- //

// BotCardCommand is a slash command a bot answers to.
type BotCardCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// BotCardResponse is what members see of a bot: the body of the bot profile.
type BotCardResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	// Name is the bot's display name (the package or catalog name); the username when it has none.
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	AvatarID    string `json:"avatar_id,omitempty"`
	// Verified is the official-bot badge; VerifiedSource says why.
	Verified       bool   `json:"verified"`
	VerifiedSource string `json:"verified_source,omitempty"`
	ParentBotID    string `json:"parent_bot_id,omitempty"`
	ParentUsername string `json:"parent_username,omitempty"`
	// Kind is "marketplace", "package" or "user" (a bot someone created through the API).
	Kind string `json:"kind"`
	// Listed is true when every member can find the bot.
	Listed   bool             `json:"listed"`
	Online   bool             `json:"online"`
	Commands []BotCardCommand `json:"commands"`
	// CanAddToChat is true when the caller may add the bot to a chat they administer (public bots, the caller's own bots
	// and any bot for a server admin). Adding still needs the caller to be an admin of the chat.
	CanAddToChat bool `json:"can_add_to_chat"`
	// CanMessage is false when the caller blocked the bot or the bot's DM rules refuse them.
	CanMessage bool `json:"can_message"`
	// Profile only: who wrote the bot, who added it to this server (server bots), its version and home page.
	Author   string `json:"author,omitempty"`
	AddedBy  string `json:"added_by,omitempty"`
	Version  string `json:"version,omitempty"`
	Homepage string `json:"homepage,omitempty"`
}

func botKind(b *models.Bot) string {
	switch {
	case b.PackageID != "":
		return "package"
	case b.MarketplaceID != "":
		return "marketplace"
	}
	return "user"
}

// botCard builds the card of a bot for caller. detailed adds the profile-only fields.
func (h *Handler) botCard(b *models.Bot, u *models.User, caller *models.User, detailed bool) BotCardResponse {
	c := BotCardResponse{
		ID: b.ID, Username: u.Username, Name: u.Username, Description: b.Description, AvatarID: u.AvatarID,
		Verified: u.IsVerifiedBot(), VerifiedSource: u.VerifiedSource, Kind: botKind(b), Listed: b.Listed,
		Commands:     []BotCardCommand{},
		CanAddToChat: b.Public || canManageBot(caller, b),
	}
	c.ParentBotID, c.ParentUsername = h.parentOf(u)
	if h.Bots != nil {
		c.Online = h.Bots.Online(b.ID)
	}
	if cmds, err := h.Store.ListBotCommands(b.ID, store.GlobalScope); err == nil {
		for _, cmd := range cmds {
			c.Commands = append(c.Commands, BotCardCommand{Name: cmd.Name, Description: cmd.Description})
		}
		sort.Slice(c.Commands, func(i, j int) bool { return c.Commands[i].Name < c.Commands[j].Name })
	}
	c.CanMessage = !h.Store.IsBlocked(caller.ID, u.ID)
	if c.CanMessage {
		c.CanMessage, _ = h.Store.CanSendDM(caller.ID, u.ID)
	}
	if !detailed {
		return c
	}
	c.Version = b.PackageVersion
	if c.Version == "" {
		c.Version = b.MarketplaceVersion
	}
	if owner, err := h.Store.GetUser(b.OwnerID); err == nil {
		c.AddedBy = owner.Username
		c.Author = owner.Username
	}
	if isServerBot(b) && b.PackageID == "" {
		c.Author = ""
		if in, err := h.Store.GetMarketplaceInstall(b.ID); err == nil && in.Name != "" {
			c.Name = in.Name
		}
	}
	if rec, err := h.Store.GetBotPackage(b.ID); err == nil && b.PackageID != "" {
		c.Name, c.Author, c.Homepage = rec.Name, rec.Author, rec.Homepage
		if c.Name == "" {
			c.Name = u.Username
		}
	}
	if !isServerBot(b) {
		c.AddedBy = ""
	}
	return c
}

// visibleBot loads a bot for caller; ok is false when the caller may not see it. People who can manage the bot (its
// owner, admins) see it even when unlisted or switched off.
func (h *Handler) visibleBot(caller *models.User, id string) (*models.Bot, *models.User, bool) {
	b, err := h.Store.GetBot(id)
	if err != nil {
		return nil, nil, false
	}
	u, err := h.Store.GetUser(b.ID)
	if err != nil || !u.IsBot() || u.Status == "deleted" {
		return nil, nil, false
	}
	if !canManageBot(caller, b) && !botDiscoverable(b) {
		return nil, nil, false
	}
	if h.Store.IsBlocked(b.ID, caller.ID) {
		return nil, nil, false
	}
	return b, u, true
}

// GetBotProfile godoc
//
//	@Summary     A bot's profile
//	@Description What members see of a bot: description, author, who added it, commands, verified status and whether
//	@Description they may message it or add it to a chat. Unlisted bots, disabled bots and bots that blocked the caller
//	@Description answer 404 for everyone except the bot's owner and server admins.
//	@Description **Access:** Authenticated.
//	@Tags        bots
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Bot ID"
//	@Success     200 {object} BotCardResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/bots/{id}/profile [get]
func (h *Handler) GetBotProfile(w http.ResponseWriter, r *http.Request) {
	caller := h.caller(w, r)
	if caller == nil {
		return
	}
	if !h.botSettings().Enabled {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return
	}
	b, u, ok := h.visibleBot(caller, r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return
	}
	writeJSON(w, http.StatusOK, h.botCard(b, u, caller, true))
}

// ---- Username lookup ---------------------------------------------------------------------------------------------- //

// LookupUser godoc
//
//	@Summary     Find an account by its exact username
//	@Description Resolves a typed `@username` (case-insensitive) to the public profile, so a name opens a profile even
//	@Description when the account is not in the current chat. People who blocked the caller (or whom the caller blocked),
//	@Description deleted accounts and bots the caller may not find answer 404, the same as a name that does not exist.
//	@Description Names of other servers use `/api/federation/lookup`.
//	@Description **Access:** Authenticated.
//	@Tags        users
//	@Produce     json
//	@Security    BearerAuth
//	@Param       username query string true "Username, with or without a leading @"
//	@Success     200 {object} UserResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/users/lookup [get]
func (h *Handler) LookupUser(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	name := strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("username")), "@")
	if name == "" || len(name) > 64 {
		writeError(w, http.StatusBadRequest, "apiErrors.user_not_found")
		return
	}
	users, err := h.Store.SearchUsers(name)
	if err != nil {
		writeInternal(w, "lookup user", err, "apiErrors.user_load_failed")
		return
	}
	for _, u := range users {
		if !strings.EqualFold(u.Username, name) || u.IsVouched() {
			continue
		}
		full, err := h.Store.GetUser(u.ID)
		if err != nil {
			continue
		}
		if full.ID != session.UserID && (h.Store.IsBlocked(session.UserID, full.ID) || h.Store.IsBlocked(full.ID, session.UserID)) {
			break
		}
		if full.IsBot() && !h.botSearchable(full, session.UserID) {
			break
		}
		resp := UserResponse{
			ID: full.ID, Username: full.Username, IsBot: full.IsBot(), Verified: full.IsVerifiedBot(), Domain: full.ShownDomain(),
			Status: full.Status, AvatarID: full.AvatarID, AvatarIDs: full.AvatarIDs, BannerColor: full.BannerColor, CustomMsg: full.CustomMsg,
		}
		resp.ParentBotID, resp.ParentUsername = h.parentOf(full)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	writeError(w, http.StatusNotFound, "apiErrors.user_not_found")
}

package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/federation"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/retention"
	"cove/backend/internal/store"
)

// Input bounds for channel endpoints. They are generous for real use and exist so a client cannot store or
// iterate over unbounded data.
const (
	maxChannelNameRunes = 100
	maxChannelDescRunes = 500
	maxMembersPerCall   = 200
)

// validChannelText trims s and reports whether it fits in max runes.
func validChannelText(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	return s, utf8.RuneCountInString(s) <= max
}

// ============================
//  Channel Handlers
// ============================

// CreateChannel godoc
//
//	@Summary     Create a channel or direct message
//	@Description Creates a group channel (name required) or, with exactly one other member and no name, a direct message.
//	@Description Asking for a DM that already exists returns that conversation with **200** instead of **201**.
//	@Description Members who block the caller or whose privacy settings forbid it are silently left out.
//	@Description **Access:** Authenticated.
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body CreateChannelRequest true "Channel payload"
//	@Success     200 {object} ChannelResponse "an existing direct message with that user"
//	@Success     201 {object} ChannelResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels [post]
func (h *Handler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	var body CreateChannelRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	var ok bool
	if body.Name, ok = validChannelText(body.Name, maxChannelNameRunes); !ok {
		writeError(w, http.StatusBadRequest, "apiErrors.channel_name_too_long")
		return
	}
	if body.Description, ok = validChannelText(body.Description, maxChannelDescRunes); !ok {
		writeError(w, http.StatusBadRequest, "apiErrors.channel_description_too_long")
		return
	}
	if len(body.Members) > maxMembersPerCall {
		writeError(w, http.StatusBadRequest, "apiErrors.too_many_members")
		return
	}

	memberSet := uniqueStrings(append(body.Members, session.UserID))
	for _, id := range memberSet {
		if id == models.SystemUserID {
			writeError(w, http.StatusForbidden, "apiErrors.account_not_addable")
			return
		}
	}

	// DM de-duplication: if this is a DM, check if it already exists
	isDM := (&models.Channel{Name: body.Name}).IsDM(len(memberSet))
	if !h.checkBotMembers(w, session.UserID, memberSet, isDM) {
		return
	}
	if isDM {
		// A user of another server: the conversation is shared with that server.
		for _, id := range memberSet {
			if id == session.UserID {
				continue
			}
			if other, err := h.Store.GetUser(id); err == nil && other.IsRemote() {
				h.createFederatedDM(w, r, session.UserID, other)
				return
			}
		}
		existingByMe, err := h.Store.ListUserChannels(session.UserID)
		if err != nil {
			// Not fatal: worst case a second DM is created, which the sidebar merges. Still worth knowing about.
			logger.Warnf("api: CreateChannel: DM dedupe lookup for %s failed: %v", session.UserID, err)
		}
		for _, ex := range existingByMe {
			if ex.Name != "" {
				continue
			}
			exMembers, merr := h.Store.GetChannelMembers(ex.ID)
			if merr != nil {
				logger.Warnf("api: CreateChannel: members of %s unreadable during DM dedupe: %v", ex.ID, merr)
				continue
			}
			if ex.IsDM(len(exMembers)) {
				matches := 0
				for _, m1 := range memberSet {
					for _, m2 := range exMembers {
						if m1 == m2.UserID {
							matches++
						}
					}
				}
				if matches == 2 {
					writeJSON(w, http.StatusOK, h.toChannelResponse(ex, session.UserID))
					return
				}
			}
		}
	}

	// Filter non-creator members by privacy setting. A user of another server is not added here at all: they are
	// invited once the channel exists.
	var allowedMembers, remoteMembers []string
	for _, uid := range memberSet {
		if uid == session.UserID {
			allowedMembers = append(allowedMembers, uid)
			continue
		}
		if other, err := h.Store.GetUser(uid); err == nil && other.IsRemote() {
			remoteMembers = append(remoteMembers, uid)
			continue
		}
		if ok, _ := h.Store.CanAddToChannel(session.UserID, uid); ok {
			allowedMembers = append(allowedMembers, uid)
		}
	}
	memberSet = allowedMembers

	ch, err := h.Store.CreateChannel(body.Name, session.UserID, body.IsPrivate, memberSet, h.KEK)
	if err != nil {
		writeInternal(w, "create channel", err, "apiErrors.channel_create_failed")
		return
	}
	if body.Description != "" || body.AvatarID != "" {
		ch.Description = body.Description
		ch.AvatarID = body.AvatarID
		if err := h.Store.UpdateChannel(ch); err != nil {
			// The channel exists; only its description/avatar were lost. Tell the log, not the user.
			logger.Warnf("api: CreateChannel: could not save description/avatar of %s: %v", ch.ID, err)
		}
	}

	// For DMs, override RoleOwner back to RoleMember (user's request)
	if isDM {
		for _, uid := range memberSet {
			if err := h.Store.AddMemberToChannel(ch.ID, uid, models.RoleMember); err != nil {
				logger.Warnf("api: CreateChannel: failed to downgrade DM member %s to RoleMember in channel %s: %v", uid, ch.ID, err)
			}
		}
	}

	// Members of another server: each gets an invitation, and their server makes a mirror of the channel for
	// them. One that cannot be invited does not hold the channel up. This runs after the channel is written for the
	// last time, since inviting marks it as shared.
	if len(remoteMembers) > 0 {
		h.inviteRemoteMembers(r, session.UserID, ch, remoteMembers)
		if fresh, err := h.Store.GetChannel(ch.ID); err == nil {
			ch = fresh
		}
	}

	// Notify all members via WebSocket
	if h.Hub != nil {
		h.Hub.BroadcastChannelCreated(ch)
	}

	writeJSON(w, http.StatusCreated, h.toChannelResponse(ch, session.UserID))
}

// channelCursorKind namespaces channel cursors; the value is the id of the last channel of the page just served.
const channelCursorKind = "chan"

// leaveMirror takes a user of this server out of a mirrored channel and tells its home.
func (h *Handler) leaveMirror(ch *models.Channel, userID string) error {
	if err := h.Store.RemoveMemberFromChannel(ch.ID, userID, models.StatusLeft); err != nil {
		return err
	}
	if h.Federation != nil {
		h.Federation.LeaveMirror(ch, userID)
	}
	if h.Hub != nil {
		h.Hub.BroadcastMemberLeft(ch.ID, userID)
		h.Hub.BroadcastChannelDeleted(ch.ID, []string{userID})
	}
	return nil
}

// inviteRemoteMembers invites every user of another server in the list to the channel, as a member of it. Their
// server then holds a mirror for each of them. A refused invitation is logged, never held against the channel.
func (h *Handler) inviteRemoteMembers(r *http.Request, actorID string, ch *models.Channel, memberIDs []string) {
	if h.Federation == nil || !h.Federation.Enabled() {
		return
	}
	actor, err := h.Store.GetUser(actorID)
	if err != nil {
		return
	}
	for _, uid := range memberIDs {
		if uid == actorID {
			continue
		}
		other, err := h.Store.GetUser(uid)
		if err != nil || !other.IsRemote() {
			continue
		}
		if err := h.Federation.InviteToChannel(r.Context(), actor, ch, other); err != nil {
			logger.Warnf("api: could not invite %s@%s to channel %s: %v", other.Username, other.Domain, ch.ID, err)
		}
	}
}

// federationSkipReason names the apiError key for why a user of another server could not be invited.
func federationSkipReason(err error) string {
	switch {
	case errors.Is(err, federation.ErrDisabled):
		return "apiErrors.federation_disabled"
	case errors.Is(err, federation.ErrBadAddress), errors.Is(err, federation.ErrOwnDomain):
		return "apiErrors.federation_bad_address"
	case errors.Is(err, federation.ErrNotAllowed), errors.Is(err, federation.ErrPaused), errors.Is(err, federation.ErrRemoved):
		return "apiErrors.federation_not_allowed"
	case errors.Is(err, federation.ErrKeyChanged):
		return "apiErrors.federation_key_changed"
	case errors.Is(err, federation.ErrUnreachable):
		return "apiErrors.federation_unreachable"
	case errors.Is(err, federation.ErrChannelHasBots):
		return "apiErrors.federation_channel_has_bots"
	case errors.Is(err, federation.ErrUserNotFound):
		return "apiErrors.federation_user_not_found"
	case errors.Is(err, federation.ErrTooMany):
		return "apiErrors.federation_rate_limited"
	case errors.Is(err, federation.ErrPeerLimit):
		return "apiErrors.federation_peer_limit"
	default:
		return "apiErrors.federation_failed"
	}
}

// ListChannels godoc
//
//	@Summary     List channels for the current user
//	@Description The caller's channels and direct messages, paged (`{items, next_cursor}`) in a stable order by
//	@Description channel id. Clients sort by activity themselves and fetch every page for the sidebar.
//	@Description **Access:** Authenticated.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} ChannelPageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels [get]
func (h *Handler) ListChannels(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	limit, rawCursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	after, err := apistd.DecodeCursor(channelCursorKind, rawCursor)
	if err != nil {
		writeBadCursor(w, err)
		return
	}

	listed, hasMore, err := h.Store.ListUserChannelsPageWithMemberships(session.UserID, after, limit)
	if err != nil {
		writeInternal(w, "list channels", err, "apiErrors.channels_list_failed")
		return
	}

	resp := make([]ChannelResponse, 0, len(listed))
	getUser := h.userMemo()
	for _, l := range listed {
		resp = append(resp, h.toChannelResponseWith(l.Channel, session.UserID, l.Membership, getUser))
	}
	next := ""
	if hasMore && len(listed) > 0 {
		next = apistd.EncodeCursor(channelCursorKind, listed[len(listed)-1].Channel.ID)
	}
	writeJSON(w, http.StatusOK, ChannelPageResponse{Items: resp, NextCursor: next})
}

// ExploreChannels godoc
//
//	@Summary     Search public channels
//	@Description Lists public (non-private) group channels whose name contains `q`, paged (`{items, next_cursor}`),
//	@Description ordered by name. The result carries no invite link: a public channel is joined with
//	@Description `POST /api/join/{link}` using its **id**.
//	@Description **Access:** Authenticated.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       q      query string false "Search query"
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} ExploreChannelPageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/explore [get]
func (h *Handler) ExploreChannels(w http.ResponseWriter, r *http.Request) {
	limit, cursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	searchQuery := store.FoldSearch(r.URL.Query().Get("q"))
	allChannels, err := h.Store.ListAllChannels()
	if err != nil {
		writeInternal(w, "explore channels", err, "apiErrors.channels_list_failed")
		return
	}

	// Filter first and count members only for the page that is served (one index scan, not one per channel).
	matched := make([]*models.Channel, 0)
	for _, ch := range allChannels {
		if ch.IsPrivate || ch.IsSaved() {
			continue // Hide private
		}
		if searchQuery == "" || strings.Contains(store.FoldSearch(ch.Name), searchQuery) {
			matched = append(matched, ch)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		a, b := strings.ToLower(matched[i].Name), strings.ToLower(matched[j].Name)
		if a != b {
			return a < b
		}
		return matched[i].ID < matched[j].ID
	})

	page, next, perr := apistd.Paginate(matched, cursor, limit)
	if perr != nil {
		writeBadCursor(w, perr)
		return
	}
	counts, cerr := h.Store.CountMembersByChannel()
	if cerr != nil {
		logger.Warnf("api: explore: member counts unreadable: %v", cerr)
	}
	items := make([]ExploreChannelResponse, 0, len(page))
	for _, ch := range page {
		items = append(items, ExploreChannelResponse{
			ID:          ch.ID,
			Name:        ch.Name,
			Description: ch.Description,
			AvatarID:    ch.AvatarID,
			MemberCount: counts[ch.ID],
			CreatedAt:   ch.CreatedAt,
		})
	}
	writeJSON(w, http.StatusOK, ExploreChannelPageResponse{Items: items, NextCursor: next})
}

// GetChannel godoc
//
//	@Summary     Get a channel by ID
//	@Description **Access:** Channel Member.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Success     200 {object} ChannelResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/channels/{id} [get]
func (h *Handler) GetChannel(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	writeJSON(w, http.StatusOK, h.toChannelResponse(ch, session.UserID))
}

// UpdateChannel godoc
//
//	@Summary     Update channel settings
//	@Description **Access:** Channel Admin.
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string               true "Channel ID"
//	@Param       body body UpdateChannelRequest true "Update payload"
//	@Success     200 {object} ChannelResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id} [patch]
func (h *Handler) UpdateChannel(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())

	// Permission check: Admin or Owner
	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || uc.Role < models.RoleAdmin {
		writeError(w, http.StatusForbidden, "apiErrors.insufficient_permissions")
		return
	}

	var body UpdateChannelRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	// Saved Messages keeps its fixed title, avatar and privacy; only its retention can be set.
	if ch.IsSaved() && (body.Name != nil || body.Description != nil || body.AvatarID != nil || body.IsPrivate != nil) {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	if body.Name != nil {
		newName, ok := validChannelText(*body.Name, maxChannelNameRunes)
		if newName == "" {
			writeError(w, http.StatusBadRequest, "apiErrors.channel_name_required")
			return
		}
		if !ok {
			writeError(w, http.StatusBadRequest, "apiErrors.channel_name_too_long")
			return
		}
		ch.Name = newName
	}
	if body.Description != nil {
		desc, ok := validChannelText(*body.Description, maxChannelDescRunes)
		if !ok {
			writeError(w, http.StatusBadRequest, "apiErrors.channel_description_too_long")
			return
		}
		ch.Description = desc
	}
	if body.AvatarID != nil {
		ch.AvatarID = *body.AvatarID
	}
	if body.IsPrivate != nil {
		ch.IsPrivate = *body.IsPrivate
	}
	if body.MembersCanPin != nil {
		ch.MembersCanPin = *body.MembersCanPin
	}
	oldSlow := ch.SlowModeSeconds
	if body.SlowModeSeconds != nil {
		if !models.ValidSlowMode(*body.SlowModeSeconds) {
			writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.invalid_slow_mode")
			return
		}
		if *body.SlowModeSeconds != 0 && ch.IsFederated() {
			// Messages from the other servers' members do not pass this server's send path, so the rule would only
			// hold for half the people.
			writeErrorCode(w, http.StatusConflict, apistd.CodeFeatureUnsupported, "apiErrors.slow_mode_federated")
			return
		}
		if *body.SlowModeSeconds != 0 {
			// A direct chat has two equals and Saved Messages one person: nobody to slow down.
			members, merr := h.Store.GetChannelMembers(ch.ID)
			if merr != nil {
				writeInternal(w, "update channel "+ch.ID+": members", merr, "apiErrors.members_load_failed")
				return
			}
			if ch.IsSaved() || ch.IsDM(len(members)) {
				writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.slow_mode_group_only")
				return
			}
		}
		ch.SlowModeSeconds = *body.SlowModeSeconds
	}
	oldRetention := ch.RetentionDays
	oldName, oldDesc := ch.Name, ch.Description
	if body.RetentionDays != nil {
		if !retention.ValidChannelDays(*body.RetentionDays) {
			writeError(w, http.StatusBadRequest, "apiErrors.invalid_retention")
			return
		}
		ch.RetentionDays = *body.RetentionDays
	}

	if err := h.Store.UpdateChannel(ch); err != nil {
		writeInternal(w, "update channel "+ch.ID, err, "apiErrors.channel_update_failed")
		return
	}

	// The mirrors copy what the home says a channel is called and how long it is kept.
	if h.Federation != nil && ch.IsFedHome() &&
		(ch.Name != oldName || ch.Description != oldDesc || ch.RetentionDays != oldRetention) {
		h.Federation.RefreshChannel(ch)
	}

	if ch.SlowModeSeconds != oldSlow {
		if actor, err := h.Store.GetUser(session.UserID); err == nil {
			h.audit(actor, "channel.slow_mode", fmt.Sprintf("%s %ds->%ds", ch.ID, oldSlow, ch.SlowModeSeconds))
		}
	}
	if ch.RetentionDays != oldRetention {
		if actor, err := h.Store.GetUser(session.UserID); err == nil {
			h.audit(actor, "channel.retention", fmt.Sprintf("%s %d->%d", ch.ID, oldRetention, ch.RetentionDays))
		}
	}

	if h.Hub != nil {
		h.Hub.BroadcastChannelUpdated(ch)
	}

	writeJSON(w, http.StatusOK, h.toChannelResponse(ch, session.UserID))
}

// DeleteChannel godoc
//
//	@Summary     Delete or clear a channel/direct message
//	@Description In a group channel only the owner may delete, always for everyone. In a direct message either side may
//	@Description clear it for themselves, or delete it for both with `for_both=true`.
//	@Description **Access:** Channel Member (group channels: Channel Owner).
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Param       for_both query bool false "If true, permanently deletes for all participants (owner required for group channels)"
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id} [delete]
func (h *Handler) DeleteChannel(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())

	// Saved Messages is the user's for good: it can be cleared (POST /api/channels/{id}/clear) but not deleted.
	if ch.IsSaved() {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	// Fetch members before deletion for permission checks and WS broadcast
	members, err := h.Store.GetChannelMembers(ch.ID)
	if err != nil {
		writeInternal(w, "delete channel "+ch.ID+": members", err, "apiErrors.members_load_failed")
		return
	}

	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || uc.Status != models.StatusActive {
		writeError(w, http.StatusForbidden, "apiErrors.not_channel_member")
		return
	}

	isDM := ch.IsDM(len(members))
	forBoth := r.URL.Query().Get("for_both") == "true" || r.URL.Query().Get("for_everyone") == "true"

	if ch.IsFedMirror() {
		// A mirror is one member's view of a channel whose home is elsewhere: they may remove it, and that is all.
		// Their copy of the messages stays, under this server's rules for a cleared conversation.
		if forBoth {
			writeError(w, http.StatusForbidden, "apiErrors.federation_delete_for_both")
			return
		}
		// Removing it is leaving the channel: the home is told, and stops sending.
		if err := h.Store.ClearChannelForUser(session.UserID, ch.ID, time.Now().UTC()); err != nil {
			writeInternal(w, "clear channel "+ch.ID, err, "apiErrors.channel_clear_failed")
			return
		}
		if err := h.leaveMirror(ch, session.UserID); err != nil {
			writeInternal(w, "leave channel "+ch.ID, err, "apiErrors.channel_leave_failed")
			return
		}
		writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
		return
	}

	if !isDM {
		// Group channels can only be deleted by the owner, and are always deleted for everyone
		if uc.Role < models.RoleOwner {
			writeError(w, http.StatusForbidden, "apiErrors.owner_only_delete_channel")
			return
		}
		forBoth = true
	}

	if forBoth && ch.FedDomain != "" {
		// The other server keeps its own copy; this one cannot delete it.
		writeError(w, http.StatusForbidden, "apiErrors.federation_delete_for_both")
		return
	}

	if forBoth {
		var memberIDs []string
		for _, m := range members {
			memberIDs = append(memberIDs, m.UserID)
		}

		// The mirrors of a channel shared with other servers are told before the channel goes.
		if h.Federation != nil {
			h.Federation.CloseChannel(ch)
		}

		if err := h.Store.DeleteChannel(ch.ID); err != nil {
			writeInternal(w, "delete channel "+ch.ID, err, "apiErrors.channel_delete_failed")
			return
		}

		if h.Hub != nil {
			h.Hub.BroadcastChannelDeleted(ch.ID, memberIDs)
		}

		writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
		return
	}

	// Delete only for the requesting user (DM only)
	now := time.Now().UTC()
	if err := h.Store.ClearChannelForUser(session.UserID, ch.ID, now); err != nil {
		writeInternal(w, "clear channel "+ch.ID, err, "apiErrors.channel_clear_failed")
		return
	}

	// Notify only the requesting user's connected clients
	if h.Hub != nil {
		h.Hub.BroadcastChannelDeleted(ch.ID, []string{session.UserID})
	}

	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// JoinChannel godoc
//
//	@Summary     Join a channel via a unique invite link or a public channel's id
//	@Description Joins the channel and returns it. `link` is the channel's invite link, or the id of a public (non-private)
//	@Description group channel as listed by explore. Members who were kicked cannot rejoin through a link; members who left can.
//	@Description **Access:** Authenticated.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       link path string true "Unique Channel Invite Link, or a public channel ID"
//	@Success     200 {object} ChannelResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/join/{link} [post]
func (h *Handler) JoinChannel(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())

	ch, _, ok := h.groupByInviteLink(w, r.PathValue("link"))
	if !ok {
		return
	}

	// Check if already a member
	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err == nil && uc.Status == models.StatusActive {
		writeJSON(w, http.StatusOK, h.toChannelResponse(ch, session.UserID))
		return
	}
	// A kick is an admin decision: the public link must not undo it (an admin can still re-add the user).
	if err == nil && uc.Status == models.StatusKicked {
		writeError(w, http.StatusForbidden, "apiErrors.kicked_cannot_rejoin")
		return
	}

	if err := h.Store.AddMemberToChannel(ch.ID, session.UserID, models.RoleMember); err != nil {
		writeInternal(w, "join channel "+ch.ID, err, "apiErrors.channel_join_failed")
		return
	}

	// Notify members
	if h.Hub != nil {
		h.Hub.BroadcastMemberJoined(ch.ID, session.UserID)
	}
	// The mirrors of a channel shared with other servers learn the new member.
	if ch.IsFedHome() && h.Federation != nil {
		h.Federation.RefreshChannel(ch)
	}

	writeJSON(w, http.StatusOK, h.toChannelResponse(ch, session.UserID))
}

// groupByInviteLink resolves an invite link (or, for a public channel, its id) to a group channel and its active
// member count. Unknown links, private channels addressed by id, and DMs all answer 404, so a link never reveals a
// direct conversation. A public channel's id is accepted because explore no longer hands out its invite link; the
// channel is already listed to everyone there, so this grants nothing new.
func (h *Handler) groupByInviteLink(w http.ResponseWriter, link string) (*models.Channel, int, bool) {
	ch, err := h.Store.GetChannelByInviteLink(link)
	if err != nil {
		if !errors.Is(err, db.ErrNotFound) {
			writeInternal(w, "invite link lookup", err, "apiErrors.channel_load_failed")
			return nil, 0, false
		}
		byID, idErr := h.Store.GetChannel(link)
		if idErr != nil || byID.IsPrivate || byID.IsSaved() {
			writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
			return nil, 0, false
		}
		ch = byID
	}
	members, err := h.Store.GetChannelMembers(ch.ID)
	if err != nil {
		writeInternal(w, "invite link: list members of channel "+ch.ID, err, "apiErrors.channel_load_failed")
		return nil, 0, false
	}
	if ch.IsDM(len(members)) || ch.IsSaved() {
		writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
		return nil, 0, false
	}
	return ch, len(members), true
}

// PreviewInvite godoc
//
//	@Summary     Preview the channel behind an invite link
//	@Description Returns public-facing details so a client can show a join card before joining. Direct messages are never previewable.
//	@Description **Access:** Authenticated.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       link path string true "Unique Channel Invite Link, or a public channel ID"
//	@Success     200 {object} InvitePreviewResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/join/{link} [get]
func (h *Handler) PreviewInvite(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())

	ch, count, ok := h.groupByInviteLink(w, r.PathValue("link"))
	if !ok {
		return
	}
	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	writeJSON(w, http.StatusOK, InvitePreviewResponse{
		ID:            ch.ID,
		Name:          ch.Name,
		Description:   ch.Description,
		AvatarID:      ch.AvatarID,
		IsPrivate:     ch.IsPrivate,
		MemberCount:   count,
		AlreadyMember: err == nil && uc.Status == models.StatusActive,
	})
}

// RegenerateInvite godoc
//
//	@Summary     Replace a channel's invite link
//	@Description Issues a new random invite link; the previous link stops working immediately.
//	@Description **Access:** Channel Admin.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Channel ID"
//	@Success     200 {object} ChannelResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/invite/regenerate [post]
func (h *Handler) RegenerateInvite(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	if ch.IsSaved() {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	uc, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || uc.Role < models.RoleAdmin {
		writeError(w, http.StatusForbidden, "apiErrors.insufficient_permissions")
		return
	}
	if err := h.Store.RegenerateInviteLink(ch); err != nil {
		writeInternal(w, "regenerate invite for channel "+ch.ID, err, "apiErrors.invite_regenerate_failed")
		return
	}
	if h.Hub != nil {
		h.Hub.BroadcastChannelUpdated(ch)
	}
	writeJSON(w, http.StatusOK, h.toChannelResponse(ch, session.UserID))
}

// GetChannelMembers godoc
//
//	@Summary     List members of a channel
//	@Description Paged (`{items, next_cursor}`). Profiles are loaded only for the page that is served.
//	@Description In a direct message or a group of up to 20 members on this server, each other member also carries `last_read_at` (their "Seen" receipt), left out for members who turned read receipts off or have a block with the caller in either direction, and for everyone when the caller turned them off.
//	@Description **Access:** Channel Member.
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id     path  string true  "Channel ID"
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} UserPageResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/members [get]
func (h *Handler) GetChannelMembers(w http.ResponseWriter, r *http.Request) {
	ch := ChannelFromContext(r.Context())
	limit, cursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	memberList, err := h.Store.GetChannelMembers(ch.ID)
	if err != nil {
		writeInternal(w, "list members of channel "+ch.ID, err, "apiErrors.members_load_failed")
		return
	}
	sort.Slice(memberList, func(i, j int) bool { return memberList[i].UserID < memberList[j].UserID })

	page, next, perr := apistd.Paginate(memberList, cursor, limit)
	if perr != nil {
		writeBadCursor(w, perr)
		return
	}
	// "Seen" receipts: only in direct messages and small groups, and never to or from someone who turned them off.
	session := auth.SessionFromContext(r.Context())
	showSeen := false
	if session != nil && ch.SeenEligible(len(memberList)) {
		if me, err := h.Store.GetUser(session.UserID); err == nil && !me.ReadReceiptsOff {
			showSeen = true
		}
	}
	members := make([]UserResponse, 0, len(page))
	for _, m := range page {
		u, err := h.Store.GetUser(m.UserID)
		if err != nil {
			logger.Warnf("api: members of %s: user %s unreadable: %v", ch.ID, m.UserID, err)
			continue
		}
		var lastRead *time.Time
		if showSeen && m.UserID != session.UserID && !u.ReadReceiptsOff && !h.Store.IsBlocked(session.UserID, m.UserID) && !h.Store.IsBlocked(m.UserID, session.UserID) {
			if uc, err := h.Store.GetUserChannel(m.UserID, ch.ID); err == nil && !uc.LastReadAt.IsZero() {
				t := uc.LastReadAt.UTC()
				lastRead = &t
			}
		}
		member := UserResponse{
			LastReadAt: lastRead,
			ID:         u.ID,
			Username:   u.Username,
			Domain:     u.ShownDomain(),
			Status:     u.Status,
			AvatarID:   u.AvatarID,
			IsBot:      u.IsBot(),
			Verified:   u.IsVerifiedBot(),
			IsRemote:   u.IsRemote(),
		}
		member.ParentBotID, member.ParentUsername = h.parentOf(u)
		members = append(members, member)
	}
	writeJSON(w, http.StatusOK, UserPageResponse{Items: members, NextCursor: next})
}

// AddMembers godoc
//
//	@Summary     Add multiple members to a channel by user id
//	@Description Adds up to 200 users. Users who block the caller or whose privacy settings forbid it are reported in `skipped`.
//	@Description **Access:** Channel Admin.
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string        true "Channel ID"
//	@Param       body body AddMembersRequest true "Members to add (by user id)"
//	@Success     200 {object} AddMembersResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/channels/{id}/members [post]
func (h *Handler) AddMembers(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	if ch.IsSaved() {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	actorUC, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || actorUC.Role < models.RoleAdmin {
		writeError(w, http.StatusForbidden, "apiErrors.cannot_add_members")
		return
	}

	var body AddMembersRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	if len(body.UserIDs) == 0 {
		writeError(w, http.StatusBadRequest, "apiErrors.user_ids_required")
		return
	}
	if len(body.UserIDs) > maxMembersPerCall {
		writeError(w, http.StatusBadRequest, "apiErrors.too_many_user_ids")
		return
	}

	added := []string{}
	skipped := []SkippedMember{}

	for _, uid := range uniqueStrings(body.UserIDs) {
		if h.isBotUser(uid) {
			// Bots join only through the install flow, which records the scopes the admin grants.
			skipped = append(skipped, SkippedMember{UserID: uid, Reason: apistd.CodeBotInstallRequired})
			continue
		}
		// A user of another server is not added here but invited: their server makes a mirror of the channel
		// for them, and until it accepts they simply take part through it.
		if other, err := h.Store.GetUser(uid); err == nil && other.IsRemote() {
			if h.Federation == nil {
				skipped = append(skipped, SkippedMember{UserID: uid, Reason: "apiErrors.federation_disabled"})
				continue
			}
			actor, aerr := h.Store.GetUser(session.UserID)
			if aerr != nil {
				skipped = append(skipped, SkippedMember{UserID: uid, Reason: "failed to add to channel"})
				continue
			}
			if err := h.Federation.InviteToChannel(r.Context(), actor, ch, other); err != nil {
				skipped = append(skipped, SkippedMember{UserID: uid, Reason: federationSkipReason(err)})
				continue
			}
			added = append(added, uid)
			if h.Hub != nil {
				h.Hub.BroadcastMemberJoined(ch.ID, uid)
			}
			continue
		}
		canAdd, reason := h.Store.CanAddToChannel(session.UserID, uid)
		if !canAdd {
			skipped = append(skipped, SkippedMember{UserID: uid, Reason: reason})
			continue
		}
		if err := h.Store.AddMemberToChannel(ch.ID, uid, models.RoleMember); err != nil {
			logger.Errorf("api: add member %s to channel %s: %v", uid, ch.ID, err)
			skipped = append(skipped, SkippedMember{UserID: uid, Reason: "failed to add to channel"})
			continue
		}
		added = append(added, uid)
		if h.Hub != nil {
			h.Hub.BroadcastMemberJoined(ch.ID, uid)
		}
	}
	// The mirrors learn a changed roster, whoever joined.
	if len(added) > 0 && ch.IsFedHome() && h.Federation != nil {
		if fresh, err := h.Store.GetChannel(ch.ID); err == nil {
			h.Federation.RefreshChannel(fresh)
		}
	}
	writeJSON(w, http.StatusOK, AddMembersResponse{Added: added, Skipped: skipped})
}

// RemoveMember godoc
//
//	@Summary     Remove a member from a channel
//	@Description Any member can remove themselves (leave). Removing someone else needs an admin or owner with a strictly higher role than the target.
//	@Description **Access:** Channel Member (self) or Channel Admin (others).
//	@Tags        channels
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id  path string true "Channel ID"
//	@Param       uid path string true "User ID to remove"
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/members/{uid} [delete]
func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	targetUID := r.PathValue("uid")
	if ch.IsSaved() {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	// Get actor's role
	actorUC, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil {
		writeError(w, http.StatusForbidden, "apiErrors.not_channel_member")
		return
	}

	if h.isBotUser(targetUID) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeBotInstallRequired, "apiErrors.bot_uninstall_required")
		return
	}
	if ch.IsFedMirror() {
		// Membership of a mirrored channel is the home's business; all a member can do here is leave.
		if targetUID != session.UserID {
			writeError(w, http.StatusForbidden, "apiErrors.federation_unsupported")
			return
		}
		if err := h.leaveMirror(ch, session.UserID); err != nil {
			writeInternal(w, "leave channel "+ch.ID, err, "apiErrors.channel_leave_failed")
			return
		}
		writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
		return
	}
	target, targetErr := h.Store.GetUser(targetUID)
	isRemoteTarget := targetErr == nil && target.IsRemote()
	if ch.FedDomain != "" && !isRemoteTarget {
		// A direct message with another server always has exactly its two people.
		writeError(w, http.StatusForbidden, "apiErrors.federation_unsupported")
		return
	}
	if session.UserID == targetUID {
		if err := h.Store.RemoveMemberFromChannel(ch.ID, targetUID, models.StatusLeft); err != nil {
			writeInternal(w, "leave channel "+ch.ID, err, "apiErrors.channel_leave_failed")
			return
		}
		if h.Hub != nil {
			h.Hub.BroadcastMemberLeft(ch.ID, targetUID)
		}
		// The mirrors drop them from their view of the channel at the next roster update.
		if ch.IsFedHome() && h.Federation != nil {
			if isRemoteTarget {
				h.Federation.RemoveRemoteMember(ch, target)
			} else {
				h.Federation.RefreshChannel(ch)
			}
		}
		writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
		return
	}

	// Case 2: Kick-out (Requires Admin/Owner)
	if actorUC.Role < models.RoleAdmin {
		writeError(w, http.StatusForbidden, "apiErrors.cannot_kick_members")
		return
	}

	// Target role check: cannot kick someone with equal or higher role
	targetUC, err := h.Store.GetUserChannel(targetUID, ch.ID)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "apiErrors.member_not_found")
		} else {
			writeInternal(w, "kick: load member "+targetUID, err, "apiErrors.member_remove_failed")
		}
		return
	}
	if targetUC.Role >= actorUC.Role {
		writeError(w, http.StatusForbidden, "apiErrors.cannot_kick_higher_role")
		return
	}

	if err := h.Store.RemoveMemberFromChannel(ch.ID, targetUID, models.StatusKicked); err != nil {
		writeInternal(w, "kick member from channel "+ch.ID, err, "apiErrors.member_remove_failed")
		return
	}
	// Their server is told to close that member's mirror of the channel.
	if isRemoteTarget && h.Federation != nil {
		h.Federation.RemoveRemoteMember(ch, target)
	}
	if h.Hub != nil {
		h.Hub.BroadcastMemberLeft(ch.ID, targetUID)
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// UpdateMember godoc
//
//	@Summary     Update a channel member's role
//	@Description Promotes a member to admin (10) or demotes an admin to member (0). Ownership cannot be granted here and
//	@Description the owner's own role cannot be changed; any other role value is rejected with `validation_failed`.
//	@Description **Access:** Channel Owner.
//	@Tags        channels
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string              true "Channel ID"
//	@Param       uid  path string              true "Target user ID"
//	@Param       body body UpdateMemberRequest true "New role"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/channels/{id}/members/{uid} [patch]
func (h *Handler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	ch := ChannelFromContext(r.Context())
	targetUID := r.PathValue("uid")
	if ch.IsSaved() {
		writeError(w, http.StatusForbidden, apiErrSavedRestricted)
		return
	}

	// Only Owner can change roles
	actorUC, err := h.Store.GetUserChannel(session.UserID, ch.ID)
	if err != nil || actorUC.Role < models.RoleOwner {
		writeError(w, http.StatusForbidden, "apiErrors.owner_only_manage_roles")
		return
	}

	var req UpdateMemberRequest
	if !decodeJSON(w, r, &req, "apiErrors.invalid_json") {
		return
	}
	if req.Role != models.RoleMember && req.Role != models.RoleAdmin {
		writeError(w, http.StatusBadRequest, "apiErrors.invalid_role")
		return
	}

	if h.isBotUser(targetUID) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeBotInstallRequired, "apiErrors.bot_no_roles")
		return
	}
	// Membership, roles and everything else about a shared channel live on its home; a member of another server is
	// always a plain member there, and nobody hands them a role.
	if target, err := h.Store.GetUser(targetUID); err == nil && target.IsRemote() {
		writeError(w, http.StatusForbidden, "apiErrors.federation_unsupported")
		return
	}

	// Cannot change owner's role
	targetUC, err := h.Store.GetUserChannel(targetUID, ch.ID)
	if err != nil || targetUC.Status != models.StatusActive {
		writeError(w, http.StatusNotFound, "apiErrors.member_not_found")
		return
	}
	if targetUC.Role >= models.RoleOwner {
		writeError(w, http.StatusForbidden, "apiErrors.cannot_change_owner_role")
		return
	}

	if err := h.Store.UpdateMemberRole(ch.ID, targetUID, req.Role); err != nil {
		writeInternal(w, "update role in channel "+ch.ID, err, "apiErrors.role_update_failed")
		return
	}

	if h.Hub != nil {
		h.Hub.BroadcastMemberRoleUpdated(ch.ID, targetUID, req.Role)
	}

	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// --- Helpers & Middleware ---

type apiContextKey int

const channelCtxKey apiContextKey = 0

// RequireMember loads the channel named by {id} and requires the caller to be an active member. A missing channel
// and a channel the caller is not in both answer 404, so the response never reveals whether a channel exists.
func (h *Handler) RequireMember(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := auth.SessionFromContext(r.Context())
		channelID := r.PathValue("id")
		if channelID == "" {
			writeError(w, http.StatusBadRequest, "apiErrors.channel_id_required")
			return
		}

		ch, err := h.Store.GetChannel(channelID)
		if err != nil {
			writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
			return
		}

		uc, err := h.Store.GetUserChannel(session.UserID, channelID)
		if err != nil || uc.Status != models.StatusActive {
			writeError(w, http.StatusNotFound, "apiErrors.channel_not_found")
			return
		}

		ctx := context.WithValue(r.Context(), channelCtxKey, ch)
		next(w, r.WithContext(ctx))
	}
}

// ChannelFromContext returns the channel RequireMember loaded for this request.
func ChannelFromContext(ctx context.Context) *models.Channel {
	ch, _ := ctx.Value(channelCtxKey).(*models.Channel)
	return ch
}

func (h *Handler) toChannelResponse(ch *models.Channel, userID string) ChannelResponse {
	return h.toChannelResponseWith(ch, userID, nil, h.Store.GetUser)
}

// userMemo returns a GetUser that reads each user once. A channel list repeats the same people (the system account,
// bots, friends in several groups) in every channel, so one request does one store read per distinct user, not one
// per member per channel. It is for a single request and not safe for concurrent use.
func (h *Handler) userMemo() func(string) (*models.User, error) {
	type hit struct {
		u   *models.User
		err error
	}
	seen := map[string]hit{}
	return func(id string) (*models.User, error) {
		if c, ok := seen[id]; ok {
			return c.u, c.err
		}
		u, err := h.Store.GetUser(id)
		seen[id] = hit{u, err}
		return u, err
	}
}

// uc is the requester's membership when the caller already has it (the channel list), else nil and it is read here.
func (h *Handler) toChannelResponseWith(ch *models.Channel, userID string, uc *models.UserChannel, getUser func(string) (*models.User, error)) ChannelResponse {
	lastMessageAt := ch.LastMessageAt
	if lastMessageAt.IsZero() {
		lastMessageAt = ch.CreatedAt
	}

	memberNames := make(map[string]string)
	memberAvatars := make(map[string]string)
	memberDomains := make(map[string]string)
	memberStatuses := make(map[string]string)
	memberRoles := make(map[string]int)
	memberSystem := make(map[string]bool)
	memberBots := make(map[string]bool)
	memberBotParents := make(map[string]string)
	memberVerified := make(map[string]bool)
	memberRemote := make(map[string]bool)
	members, err := h.Store.GetChannelMembers(ch.ID)

	userRole := models.RoleMember
	var prefs models.ChannelPrefs
	var lastReadAt *time.Time
	canPin := false
	var slowRetry int64
	if uc == nil {
		uc, _ = h.Store.GetUserChannel(userID, ch.ID)
	}
	if uc != nil {
		userRole = uc.Role
		if next, _ := h.Store.SlowModeNextAllowed(ch, uc); !next.IsZero() {
			slowRetry = max(0, time.Until(next).Milliseconds())
		}
		prefs = uc.Prefs(time.Now())
		canPin = !ch.IsFederated() && store.CanPin(ch, uc, len(members))
		if !uc.LastReadAt.IsZero() {
			t := uc.LastReadAt.UTC()
			lastReadAt = &t
		}
	}

	var memberIDs []string
	if err == nil {
		for _, m := range members {
			memberIDs = append(memberIDs, m.UserID)
			memberRoles[m.UserID] = m.Role
			u, err := getUser(m.UserID)
			if err == nil {
				memberNames[m.UserID] = u.Username
				if u.IsSystem {
					// The system account's name carries this server's domain so users know who is notifying them.
					memberNames[m.UserID] = h.systemDisplayName()
					memberSystem[m.UserID] = true
				}
				if u.IsBot() {
					memberBots[m.UserID] = true
					if u.IsVerifiedBot() {
						memberVerified[m.UserID] = true
					}
					if _, parentName := h.parentOfWith(u, getUser); parentName != "" {
						memberBotParents[m.UserID] = parentName
					}
				}
				if u.IsRemote() {
					memberRemote[m.UserID] = true
				}
				memberAvatars[m.UserID] = u.AvatarID
				memberDomains[m.UserID] = u.ShownDomain()
				memberStatuses[m.UserID] = u.Status
			}
		}
	}

	// The link is a join credential: only admins and the owner get to see (and re-share) it.
	inviteLink := ""
	if userRole >= models.RoleAdmin && !ch.IsSaved() {
		inviteLink = ch.InviteLink
	}

	return ChannelResponse{
		ID:                     ch.ID,
		Name:                   ch.Name,
		Description:            ch.Description,
		AvatarID:               ch.AvatarID,
		IsPrivate:              ch.IsPrivate,
		InviteLink:             inviteLink,
		CreatorID:              ch.CreatorID,
		Kind:                   ch.Kind,
		UserRole:               userRole,
		RetentionDays:          ch.RetentionDays,
		EffectiveRetentionDays: retention.Effective(h.retentionDays(), ch.RetentionDays),
		MembersCanPin:          ch.MembersCanPin,
		CanPin:                 canPin,
		SlowModeSeconds:        ch.SlowModeSeconds,
		SlowModeRetryMS:        slowRetry,
		Members:                memberIDs,
		MemberNames:            memberNames,
		MemberAvatars:          memberAvatars,
		MemberDomains:          memberDomains,
		MemberStatuses:         memberStatuses,
		MemberRoles:            memberRoles,
		MemberSystem:           memberSystem,
		MemberBots:             memberBots,
		MemberBotParents:       memberBotParents,
		MemberVerified:         memberVerified,
		MemberRemote:           memberRemote,
		FederatedDomain:        ch.FedDomain,
		FederatedDomains:       ch.FedDomains,
		CreatedAt:              ch.CreatedAt,
		UnreadCount:            ch.UnreadCount,
		UnreadMentions:         prefs.UnreadMentions,
		LastReadAt:             lastReadAt,
		LastMessageAt:          lastMessageAt,
		LastMessageCiphertext:  ch.LastMessageCiphertext,
		LastMessageNonce:       ch.LastMessageNonce,
		LastMessageType:        string(ch.LastMessageType),
		LastMessageSenderID:    ch.LastMessageSenderID,
		LastMessageID:          ch.LastMessageID,
		MutedUntil:             prefs.MutedUntil,
		Pinned:                 prefs.Pinned,
		PinOrder:               prefs.PinOrder,
		Archived:               prefs.Archived,
	}
}

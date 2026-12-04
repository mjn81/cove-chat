package api

import (
	"errors"
	"net/http"
	"strings"

	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/federation"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// The client side of federation (what servers say to each other is in internal/federation).

// FederationOverviewResponse is the federation state shown in the admin panel.
type FederationOverviewResponse struct {
	federation.Overview
	// Allow and Deny are the saved lists (editable through PATCH /api/admin/config).
	Allow []string `json:"allow"`
	Deny  []string `json:"deny"`
}

// FederationPeerRequest names a server to contact.
type FederationPeerRequest struct {
	Domain string `json:"domain" example:"chat.example.org"`
}

// FederationPeerActionRequest changes one peer. password is needed to resume a peer or accept a key; key_id names the
// new key being accepted.
type FederationPeerActionRequest struct {
	Password string `json:"password,omitempty"`
	KeyID    string `json:"key_id,omitempty" example:"ed25519:3q2-7wKJxkQ0aVn1"`
}

// usernameBlockedByFederation reports whether a new name is refused because "@" separates name and server in the
// address of a federating server. Names that already contain it are left alone (they simply do not federate).
func (h *Handler) usernameBlockedByFederation(name string) bool {
	return h.Federation.Enabled() && strings.Contains(name, "@")
}

// writeFederationError answers a client with the reason a federation operation failed.
func writeFederationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, federation.ErrDisabled):
		writeError(w, http.StatusNotFound, "apiErrors.federation_disabled")
	case errors.Is(err, federation.ErrBadAddress):
		writeError(w, http.StatusBadRequest, "apiErrors.federation_bad_address")
	case errors.Is(err, federation.ErrOwnDomain):
		writeError(w, http.StatusBadRequest, "apiErrors.federation_own_domain")
	case errors.Is(err, federation.ErrNotAllowed), errors.Is(err, federation.ErrPaused), errors.Is(err, federation.ErrRemoved):
		writeError(w, http.StatusForbidden, "apiErrors.federation_not_allowed")
	case errors.Is(err, federation.ErrKeyChanged):
		writeError(w, http.StatusConflict, "apiErrors.federation_key_changed")
	case errors.Is(err, federation.ErrUnreachable):
		writeError(w, http.StatusServiceUnavailable, "apiErrors.federation_unreachable")
	case errors.Is(err, federation.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "apiErrors.federation_user_not_found")
	case errors.Is(err, federation.ErrTooMany):
		writeError(w, http.StatusTooManyRequests, "apiErrors.federation_rate_limited")
	case errors.Is(err, federation.ErrPeerLimit):
		writeError(w, http.StatusConflict, "apiErrors.federation_peer_limit")
	default:
		writeInternal(w, "federation", err, "apiErrors.federation_failed")
	}
}

// FederationLookup godoc
//
//	@Summary     Look up a user of another server
//	@Description Resolves a "name@domain" address. The server's allow and deny lists are applied before any request leaves it.
//	@Description **Access:** Authenticated. 404 while federation is off.
//	@Tags        federation
//	@Produce     json
//	@Security    BearerAuth
//	@Param       address query string true "name@domain"
//	@Success     200 {object} UserResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     503 {object} ErrorResponse
//	@Router      /api/federation/lookup [get]
func (h *Handler) FederationLookup(w http.ResponseWriter, r *http.Request) {
	session := auth.SessionFromContext(r.Context())
	if !h.Federation.Enabled() {
		writeFederationError(w, federation.ErrDisabled)
		return
	}
	actor, err := h.Store.GetUser(session.UserID)
	if err != nil {
		writeInternal(w, "federation lookup: caller", err, "apiErrors.federation_failed")
		return
	}
	u, err := h.Federation.Lookup(r.Context(), actor, r.URL.Query().Get("address"))
	if err != nil {
		writeFederationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, publicUser(u))
}

// createFederatedDM is the part of CreateChannel for a direct message with a user of another server.
func (h *Handler) createFederatedDM(w http.ResponseWriter, r *http.Request, creatorID string, remote *models.User) {
	if !h.Federation.Enabled() {
		writeFederationError(w, federation.ErrDisabled)
		return
	}
	if remote.IsVouched() {
		// Known only through a channel's home: look them up by address to talk to them.
		writeError(w, http.StatusForbidden, "apiErrors.federation_not_allowed")
		return
	}
	creator, err := h.Store.GetUser(creatorID)
	if err != nil {
		writeInternal(w, "federated DM: caller", err, "apiErrors.channel_create_failed")
		return
	}
	ch, created, err := h.Federation.OpenDM(r.Context(), creator, remote)
	if err != nil {
		writeFederationError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
		if h.Hub != nil {
			h.Hub.BroadcastChannelCreated(ch)
		}
	}
	writeJSON(w, status, h.toChannelResponse(ch, creatorID))
}

// AdminFederation godoc
//
//	@Summary     Federation status and peers
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} FederationOverviewResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/admin/federation [get]
func (h *Handler) AdminFederation(w http.ResponseWriter, r *http.Request) {
	out := FederationOverviewResponse{Overview: federation.Overview{Peers: []federation.PeerStatus{}}, Allow: []string{}, Deny: []string{}}
	if h.Federation != nil {
		overview, err := h.Federation.Status()
		if err != nil {
			writeInternal(w, "federation status", err, "admin.errors.internal")
			return
		}
		out.Overview = overview
	}
	if cfg, err := h.readConfig(); err == nil {
		out.Allow = append(out.Allow, cfg.Federation.Allow...)
		out.Deny = append(out.Deny, cfg.Federation.Deny...)
		if !out.Enabled {
			out.Domain, out.APIURL, out.Mode = cfg.FederationDomain(), cfg.FederationAPIURL(), cfg.Federation.Mode
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// AdminAddFederationPeer godoc
//
//	@Summary     Contact a server and pin its key
//	@Description The domain must be permitted by the allow and deny lists.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body FederationPeerRequest true "Server to contact"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Failure     503 {object} ErrorResponse
//	@Router      /api/admin/federation/peers [post]
func (h *Handler) AdminAddFederationPeer(w http.ResponseWriter, r *http.Request) {
	var body FederationPeerRequest
	if !decodeJSONLimit(w, r, &body, 1<<12, "admin.errors.invalid_json") {
		return
	}
	if !h.Federation.Enabled() {
		writeFederationError(w, federation.ErrDisabled)
		return
	}
	if err := h.Federation.AddPeer(r.Context(), adminActor(r), strings.ToLower(strings.TrimSpace(body.Domain))); err != nil {
		writeFederationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// AdminFederationPeerAction godoc
//
//	@Summary     Pause, resume or remove a peer, or accept its new key
//	@Description `action` is pause, remove, resume or accept-key. Pausing and removing take effect at once. Resuming and
//	@Description accepting a key need the owner and their password.
//	@Description **Access:** Server Admin (resume and accept-key: Owner).
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       domain path string true "Peer domain"
//	@Param       action path string true "pause, resume, remove or accept-key"
//	@Param       body   body FederationPeerActionRequest false "Password and key id"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/federation/peers/{domain}/{action} [post]
func (h *Handler) AdminFederationPeerAction(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	var body FederationPeerActionRequest
	if !decodeJSONLimit(w, r, &body, 1<<12, "admin.errors.invalid_json") {
		return
	}
	domain, action := r.PathValue("domain"), r.PathValue("action")
	if h.Federation == nil {
		writeFederationError(w, federation.ErrDisabled)
		return
	}
	// Stopping is open to every admin; letting a server (back) in is the owner's decision.
	if action == "resume" || action == "accept-key" {
		if actor.ServerRole != models.ServerRoleOwner {
			writeError(w, http.StatusForbidden, "admin.errors.owner_only_setting")
			return
		}
		if !h.confirmPassword(w, actor, body.Password) {
			return
		}
	}
	var err error
	switch action {
	case "pause":
		err = h.Federation.SetPeerStatus(actor, domain, store.PeerPaused)
	case "remove":
		err = h.Federation.SetPeerStatus(actor, domain, store.PeerRemoved)
	case "resume":
		err = h.Federation.SetPeerStatus(actor, domain, store.PeerActive)
	case "accept-key":
		err = h.Federation.AcceptKey(actor, domain, body.KeyID)
	default:
		writeError(w, http.StatusNotFound, "admin.errors.not_found")
		return
	}
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "admin.errors.not_found")
		return
	}
	if err != nil {
		writeFederationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

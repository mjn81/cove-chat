package api

import (
	"errors"
	"net/http"
	"time"

	"cove/backend/internal/auth"
	"cove/backend/internal/config"
	"cove/backend/internal/store"
)

// ============================
//  Auth Handlers
// ============================

// Register godoc
//
//	@Summary     Register a new account
//	@Description Creates a new Cove user account. Depends on the server's registration mode:
//	@Description **open** lets anyone sign up, **invite_only** needs a valid invite_code, **closed** refuses everyone.
//	@Description The very first account on a fresh server is always accepted and becomes the server owner.
//	@Description When the sign-up check is on (captcha_required in /api/server-info) every sign-up except the first must carry a solved proof-of-work challenge in `captcha`.
//	@Description When the server has a privacy notice (`privacy_notice` in /api/server-info), `privacy_notice_version` must equal its version, otherwise the answer is 400 `auth.errors.privacy_notice_required`. The accepted version and time are stored on the account.
//	@Description **Access:** Public.
//	@Tags        auth
//	@Accept      json
//	@Produce     json
//	@Param       body body RegisterRequest true "Registration payload"
//	@Success     201 {object} RegisterResponse
//	@Failure     400 {object} ErrorResponse "invalid input, or the privacy notice was not accepted (auth.errors.privacy_notice_required)"
//	@Failure     403 {object} ErrorResponse "registration closed, invite required, invite not valid or demo server full"
//	@Failure     409 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse "too many requests, or too many sign-ups from this IP (demo mode)"
//	@Failure     413 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var body RegisterRequest
	if !decodeJSON(w, r, &body, "auth.errors.invalid_json") {
		return
	}
	if len(body.Username) < 3 || len(body.Password) < 8 {
		writeError(w, http.StatusBadRequest, "auth.errors.invalid_length")
		return
	}
	if !store.ValidUsername(body.Username) || h.usernameBlockedByFederation(body.Username) {
		writeError(w, http.StatusBadRequest, "auth.errors.username_invalid")
		return
	}
	if store.IsReservedUsername(body.Username) {
		writeError(w, http.StatusBadRequest, "auth.errors.username_reserved")
		return
	}

	// The notice must be acknowledged by every new account, the first one included. Checked before anything is
	// consumed (invite use, captcha, per-IP slot).
	if h.PrivacyNoticeVersion != "" && body.PrivacyNoticeVersion != h.PrivacyNoticeVersion {
		writeError(w, http.StatusBadRequest, "auth.errors.privacy_notice_required")
		return
	}

	mode := h.registrationMode()
	// A fresh server has no owner yet; its first account must always be able
	// to register, otherwise a closed or invite-only server could never be set up.
	bootstrap := !h.Store.HasOwner()

	// The proof-of-work check runs before an invite use or a per-IP slot is consumed. The bootstrap owner is
	// exempt so an operator can always set a fresh server up.
	if h.captchaOn() && !bootstrap {
		if status, msg := h.captchaDenied(body.Captcha); status != 0 {
			writeError(w, status, msg)
			return
		}
	}

	reservedCode := ""
	if !bootstrap {
		switch mode {
		case config.RegistrationClosed:
			writeError(w, http.StatusForbidden, "auth.errors.registration_closed")
			return
		case config.RegistrationInviteOnly:
			code := body.InviteCode
			if code == "" {
				writeError(w, http.StatusForbidden, "auth.errors.invite_required")
				return
			}
			// Take the use first (atomically); give it back if the account is not created.
			if err := h.Store.ReserveInviteUse(code, time.Now()); err != nil {
				if errors.Is(err, store.ErrInviteInvalid) {
					writeError(w, http.StatusForbidden, "auth.errors.invite_invalid")
				} else {
					writeError(w, http.StatusInternalServerError, "auth.errors.session_failed")
				}
				return
			}
			reservedCode = code
		}
	}

	// Demo limits are checked after the invite is reserved only to keep one failure path; they are
	// cheap, so the reservation is released on rejection just like a failed account creation.
	if h.Demo.Enabled && !bootstrap {
		if status, msg := h.demoSignupDenied(r); status != 0 {
			if reservedCode != "" {
				h.Store.ReleaseInviteUse(reservedCode)
			}
			writeError(w, status, msg)
			return
		}
	}

	u, err := h.Store.CreateUser(body.Username, body.Password, "localhost")
	if err != nil {
		if reservedCode != "" {
			h.Store.ReleaseInviteUse(reservedCode)
		}
		if errors.Is(err, store.ErrUsernameTaken) {
			writeError(w, http.StatusConflict, "auth.errors.username_taken")
			return
		}
		writeInternal(w, "register: create user", err, "auth.errors.session_failed")
		return
	}

	if h.PrivacyNoticeVersion != "" {
		accepted := time.Now().UTC()
		u.PrivacyNoticeVersion, u.PrivacyNoticeAcceptedAt = h.PrivacyNoticeVersion, &accepted
		if err := h.Store.UpdateUser(u); err != nil {
			_ = h.Store.PurgeUser(u.ID)
			if reservedCode != "" {
				h.Store.ReleaseInviteUse(reservedCode)
			}
			writeInternal(w, "register: store privacy notice acceptance", err, "auth.errors.session_failed")
			return
		}
		h.audit(u, "user.privacy_notice_accepted", "version "+h.PrivacyNoticeVersion)
	}

	// Claim ownership if still unclaimed. Exactly one concurrent first
	// sign-up wins; a loser on a non-open server must not stay registered.
	if bootstrap {
		claimed, cerr := h.Store.ClaimOwner(u)
		if cerr != nil {
			_ = h.Store.PurgeUser(u.ID)
			writeError(w, http.StatusInternalServerError, "auth.errors.session_failed")
			return
		}
		if !claimed && mode != config.RegistrationOpen {
			_ = h.Store.PurgeUser(u.ID)
			if mode == config.RegistrationClosed {
				writeError(w, http.StatusForbidden, "auth.errors.registration_closed")
			} else {
				writeError(w, http.StatusForbidden, "auth.errors.invite_required")
			}
			return
		}
	}
	writeJSON(w, http.StatusCreated, RegisterResponse{ID: u.ID, Username: u.Username})
}

// Login godoc
//
//	@Summary     Log in and obtain a session token
//	@Description Sets the httpOnly `cove_session` and `cove_csrf` cookies for browsers and also returns the token for Bearer clients.
//	@Description **Access:** Public.
//	@Tags        auth
//	@Accept      json
//	@Produce     json
//	@Param       body body LoginRequest true "Login credentials"
//	@Success     200 {object} LoginResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse "too many requests, or too many wrong passwords for this account (auth.errors.too_many_attempts)"
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body LoginRequest
	if !decodeJSON(w, r, &body, "auth.errors.invalid_json") {
		return
	}
	if h.logins.locked(body.Username, time.Now()) {
		writeError(w, http.StatusTooManyRequests, "auth.errors.too_many_attempts")
		return
	}
	u, err := h.Store.AuthenticateUser(body.Username, body.Password)
	if err != nil {
		if errors.Is(err, store.ErrInvalidCredentials) {
			h.logins.fail(body.Username, time.Now())
			writeError(w, http.StatusUnauthorized, "auth.errors.invalid_credentials")
			return
		}
		// A database or hashing failure is not a wrong password: report it as ours.
		writeInternal(w, "login", err, "auth.errors.session_failed")
		return
	}
	h.logins.reset(body.Username)
	meta := h.sessionMetaFor(r)
	token, _, err := h.Sessions.CreateWithMeta(u.ID, u.Username, meta)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "auth.errors.session_failed")
		return
	}
	csrfToken, err := auth.GenerateCSRFToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "auth.errors.session_failed")
		return
	}
	h.recordLogin(u.ID, meta)
	// Set cookies for the web client. The desktop (Wails) client ignores
	// these and continues to use the `token` field below via the
	// Authorization header — see auth.SetSessionCookies for why this
	// cookie+CSRF scheme is architecturally unusable cross-origin, not just
	// a stopgap.
	auth.SetSessionCookies(w, token, csrfToken, h.TokenTTL, !h.IsDev)

	writeJSON(w, http.StatusOK, LoginResponse{
		ID:                   u.ID,
		Username:             u.Username,
		Domain:               u.Domain,
		Status:               u.Status,
		StatusPreference:     u.StatusPreference,
		AvatarID:             u.AvatarID,
		BannerColor:          u.BannerColor,
		CustomMsg:            u.CustomMsg,
		ServerRole:           u.ServerRole,
		SendTypingIndicators: sendTyping(u),
		SendReadReceipts:     sendReceipts(u),
		Token:                token,
	})
}

// Logout godoc
//
//	@Summary     Log out and invalidate session
//	@Description **Access:** Authenticated.
//	@Tags        auth
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	token, _, _ := auth.ResolveToken(r)
	session := auth.SessionFromContext(r.Context())
	if session != nil {
		_ = h.Store.SetPresence(session.UserID, "offline")
	}
	h.Sessions.Delete(token)
	if session != nil {
		h.disconnectSessions(session.ID) // a signed-out device must not keep receiving live events
	}
	auth.ClearSessionCookies(w, !h.IsDev)

	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

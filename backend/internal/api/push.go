package api

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"cove/backend/internal/auth"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/push"
)

// PushService is the push configuration the API needs: what to tell clients and how strictly to vet endpoints. A nil
// Handler.Push means push is off and the routes answer 404.
type PushService struct {
	// VAPIDPublicKey is the server's public VAPID key (base64url), which browsers need to subscribe.
	VAPIDPublicKey string
	// AllowPrivate lifts the endpoint address rules (see push.ValidateEndpoint).
	AllowPrivate bool
}

// PushInfo is the push block of /api/server-info; absent while push is off.
type PushInfo struct {
	// VAPIDPublicKey is the key a browser passes as applicationServerKey when subscribing (base64url).
	VAPIDPublicKey string `json:"vapid_public_key" example:"BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U"`
	// UnifiedPush is true when the server accepts UnifiedPush endpoints (Android).
	UnifiedPush bool `json:"unified_push" example:"true"`
}

// PushKeys is the RFC 8291 key material of a device (base64url, as PushSubscription.toJSON() gives it).
type PushKeys struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

// PushSubscribeRequest is the body of POST /api/push/subscriptions. For a browser it is PushSubscription.toJSON()
// plus the provider; for Android it is the endpoint (and keys) the UnifiedPush connector hands out.
type PushSubscribeRequest struct {
	// Provider is "webpush" or "unifiedpush".
	Provider string `json:"provider" example:"webpush"`
	// Endpoint is the https URL of the push service; it is where the server POSTs the wake-up.
	Endpoint string `json:"endpoint" example:"https://push.example.net/wpush/v1/abc"`
	// Keys are required for webpush. For unifiedpush they are optional, but both or none.
	Keys *PushKeys `json:"keys,omitempty"`
	// NotifyAllInMuted mirrors the device's "notify for @everyone in muted chats" switch (default false).
	NotifyAllInMuted bool `json:"notify_all_in_muted,omitempty"`
}

// PushSubscriptionStatus says whether this device (session) has a push subscription. The endpoint is never returned.
type PushSubscriptionStatus struct {
	Subscribed       bool   `json:"subscribed" example:"true"`
	Provider         string `json:"provider,omitempty" example:"webpush"`
	NotifyAllInMuted bool   `json:"notify_all_in_muted,omitempty"`
}

// decodeKey decodes base64 in either alphabet, with or without padding, and returns it as unpadded base64url.
func decodeKey(s string) ([]byte, bool) {
	s = strings.TrimRight(strings.TrimSpace(s), "=")
	if s == "" {
		return nil, false
	}
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, true
	}
	if b, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return b, true
	}
	return nil, false
}

// validateKeys checks the key material and returns it normalised (base64url without padding).
func validateKeys(k *PushKeys) (p256dh, authSecret string, ok bool) {
	pub, ok1 := decodeKey(k.P256dh)
	sec, ok2 := decodeKey(k.Auth)
	if !ok1 || !ok2 || len(sec) != 16 {
		return "", "", false
	}
	if _, err := ecdh.P256().NewPublicKey(pub); err != nil { // 65-byte uncompressed point on the curve
		return "", "", false
	}
	return base64.RawURLEncoding.EncodeToString(pub), base64.RawURLEncoding.EncodeToString(sec), true
}

// SubscribePush godoc
//
//	@Summary     Register this device for push notifications
//	@Description Optional, OFF by default (config `[push] enabled`; reported as `push` in /api/server-info). Stores where to send the
//	@Description wake-up for the device making the request (one subscription per session; posting again replaces it). **Privacy:**
//	@Description a push never contains message text, sender or chat name; it is `{type, channel_id, message_id, unread}` encrypted for
//	@Description the device (RFC 8291), and the device fetches and decrypts the message itself. Only members who are offline (no live
//	@Description socket on any node) are pushed, following the chat's mute and mention rules, at most once per chat per ~10 s.
//	@Description The endpoint must be https and may not point at a loopback, private, link-local or metadata address (checked again
//	@Description at connect time). It is never logged or returned. The subscription is removed on logout, session termination or
//	@Description when the push service answers 404/410.
//	@Description **Access:** Authenticated.
//	@Tags        push
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body PushSubscribeRequest true "The subscription"
//	@Success     200 {object} PushSubscriptionStatus
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse "Push is switched off on this server"
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/push/subscriptions [post]
func (h *Handler) SubscribePush(w http.ResponseWriter, r *http.Request) {
	svc := h.Push
	if svc == nil {
		writeError(w, http.StatusNotFound, "apiErrors.push_disabled")
		return
	}
	session := auth.SessionFromContext(r.Context())
	var body PushSubscribeRequest
	if !decodeJSONLimit(w, r, &body, 8<<10, "apiErrors.invalid_request") {
		return
	}
	if body.Provider != models.PushProviderWebPush && body.Provider != models.PushProviderUnifiedPush {
		writeError(w, http.StatusBadRequest, "apiErrors.push_invalid_subscription")
		return
	}
	endpoint, err := push.ValidateEndpoint(strings.TrimSpace(body.Endpoint), svc.AllowPrivate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "apiErrors.push_invalid_endpoint")
		return
	}
	sub := &models.PushSubscription{
		UserID: session.UserID, SessionID: session.ID, Provider: body.Provider, Endpoint: endpoint,
		NotifyAllInMuted: body.NotifyAllInMuted, CreatedAt: time.Now().UTC(),
	}
	hasKeys := body.Keys != nil && (body.Keys.P256dh != "" || body.Keys.Auth != "")
	switch {
	case hasKeys:
		var ok bool
		if sub.P256dh, sub.Auth, ok = validateKeys(body.Keys); !ok {
			writeError(w, http.StatusBadRequest, "apiErrors.push_invalid_subscription")
			return
		}
	case body.Provider == models.PushProviderWebPush: // a browser subscription always has keys
		writeError(w, http.StatusBadRequest, "apiErrors.push_invalid_subscription")
		return
	}
	if err := h.Store.SetPushSubscription(sub); err != nil {
		logger.Errorf("api: save push subscription: %v", err)
		writeError(w, http.StatusInternalServerError, "apiErrors.push_failed")
		return
	}
	writeJSON(w, http.StatusOK, PushSubscriptionStatus{Subscribed: true, Provider: sub.Provider, NotifyAllInMuted: sub.NotifyAllInMuted})
}

// GetPushSubscription godoc
//
//	@Summary     Is this device registered for push?
//	@Description Reports whether the session making the request has a push subscription (the endpoint itself is never returned).
//	@Description **Access:** Authenticated.
//	@Tags        push
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} PushSubscriptionStatus
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse "Push is switched off on this server"
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/push/subscriptions [get]
func (h *Handler) GetPushSubscription(w http.ResponseWriter, r *http.Request) {
	if h.Push == nil {
		writeError(w, http.StatusNotFound, "apiErrors.push_disabled")
		return
	}
	session := auth.SessionFromContext(r.Context())
	subs, err := h.Store.ListPushSubscriptions(session.UserID)
	if err != nil {
		logger.Errorf("api: list push subscriptions: %v", err)
		writeError(w, http.StatusInternalServerError, "apiErrors.push_failed")
		return
	}
	for _, s := range subs {
		if s.SessionID == session.ID {
			writeJSON(w, http.StatusOK, PushSubscriptionStatus{Subscribed: true, Provider: s.Provider, NotifyAllInMuted: s.NotifyAllInMuted})
			return
		}
	}
	writeJSON(w, http.StatusOK, PushSubscriptionStatus{})
}

// UnsubscribePush godoc
//
//	@Summary     Unregister this device from push notifications
//	@Description Removes the push subscription of the session making the request. Idempotent.
//	@Description **Access:** Authenticated.
//	@Tags        push
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse "Push is switched off on this server"
//	@Failure     429 {object} ErrorResponse
//	@Router      /api/push/subscriptions [delete]
func (h *Handler) UnsubscribePush(w http.ResponseWriter, r *http.Request) {
	if h.Push == nil {
		writeError(w, http.StatusNotFound, "apiErrors.push_disabled")
		return
	}
	session := auth.SessionFromContext(r.Context())
	if err := h.Store.DeletePushSubscription(session.UserID, session.ID); err != nil && !errors.Is(err, db.ErrNotFound) {
		logger.Errorf("api: delete push subscription: %v", err)
		writeError(w, http.StatusInternalServerError, "apiErrors.push_failed")
		return
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

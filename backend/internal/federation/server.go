package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/middleware"
	"cove/backend/internal/store"
)

const (
	// maxEventsBody bounds one delivery: a full message with a thumbnail, or a batch of small ones.
	maxEventsBody = 4 << 20
	// maxBatchEvents is the most events one delivery may carry.
	maxBatchEvents = 50
)

var ErrTooMany = errors.New("rate_limited")

// capabilities lists what this server's federation understands.
func capabilities() []string { return []string{"dm", "files", "channels"} }

func (s *Service) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+wellKnownPath, s.handleDocument)
	mux.HandleFunc("GET /fed/v1/users/{name}", s.signed(0, s.handleUser))
	mux.HandleFunc("GET /fed/v1/avatars/{id}", s.signed(0, s.handleAvatar))
	mux.HandleFunc("GET /fed/v1/files/{id}", s.signed(0, s.handleFile))
	mux.HandleFunc("POST /fed/v1/events", s.signed(maxEventsBody, s.handleEvents))
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, reason string) {
	apistd.WriteError(w, status, "", reason, nil)
}

func (s *Service) handleDocument(w http.ResponseWriter, r *http.Request) {
	a := s.current()
	if a == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if !s.ipRate.allow(middleware.ClientIP(r)) {
		writeError(w, http.StatusTooManyRequests, ErrTooMany.Error())
		return
	}
	writeJSON(w, serverDocument{
		Domain: a.settings.Domain, APIURL: a.settings.APIURL,
		Keys:   []documentKey{{ID: a.id.keyID, Algorithm: "ed25519", Key: a.id.signingPublic()}},
		BoxKey: a.id.box.PublicKey().Bytes(), Version: s.deps.Version, Capabilities: capabilities(),
	})
}

type signedHandler func(w http.ResponseWriter, r *http.Request, a *active, p *store.FederationPeer, body []byte)

// signed admits only requests made by a peer the policy allows: addressed to this server, signed with that peer's
// pinned key, recent and never seen before. Nothing of the body is read before the signature holds.
func (s *Service) signed(maxBody int64, next signedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := s.current()
		if a == nil {
			writeError(w, http.StatusNotFound, "not_found")
			return
		}
		ip := middleware.ClientIP(r)
		if !s.ipRate.allow(ip) {
			writeError(w, http.StatusTooManyRequests, ErrTooMany.Error())
			return
		}
		now := s.deps.Options.Now()
		sig, err := parseSignature(r, a.settings.Domain, now)
		if err != nil {
			s.reject(w, http.StatusUnauthorized, "", ip, err)
			return
		}
		// The nonce table starts empty, so a single server refuses what was signed before it started.
		if s.cluster() == nil && sig.created.Before(a.started.Truncate(time.Second)) {
			s.reject(w, http.StatusUnauthorized, sig.origin, ip, errSignatureExpired)
			return
		}
		// Policy first: nothing is fetched from a domain that is not allowed.
		if _, err := s.permitted(a, sig.origin); err != nil {
			s.reject(w, http.StatusForbidden, sig.origin, ip, err)
			return
		}
		p, err := s.peer(r.Context(), a, sig.origin, false)
		if err == nil && sig.keyID != p.KeyID {
			// The peer signs with a key this server does not know: read its document again.
			p, err = s.peer(r.Context(), a, sig.origin, true)
			if err == nil && sig.keyID != p.KeyID {
				err = errSignatureInvalid
			}
		}
		if err != nil {
			status := http.StatusForbidden
			switch {
			case errors.Is(err, ErrUnreachable):
				status = http.StatusServiceUnavailable
			case errors.Is(err, errSignatureInvalid):
				status = http.StatusUnauthorized
			}
			s.reject(w, status, sig.origin, ip, err)
			return
		}
		if err := sig.verify(r, p.SigningKey); err != nil {
			s.reject(w, http.StatusUnauthorized, sig.origin, ip, err)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
		if err != nil {
			writeError(w, http.StatusBadRequest, "unreadable_body")
			return
		}
		if int64(len(body)) > maxBody {
			s.reject(w, http.StatusRequestEntityTooLarge, sig.origin, ip, errors.New("body_too_large"))
			return
		}
		if contentDigest(body) != r.Header.Get(headerContentDigest) {
			s.reject(w, http.StatusUnauthorized, sig.origin, ip, errDigestMismatch)
			return
		}
		fresh, err := s.freshNonce(r.Context(), sig.origin, sig.nonce)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "replay_check_unavailable")
			return
		}
		if !fresh {
			s.reject(w, http.StatusUnauthorized, sig.origin, ip, errReplayed)
			return
		}
		if !s.allowPeer(r.Context(), sig.origin) {
			writeError(w, http.StatusTooManyRequests, ErrTooMany.Error())
			return
		}
		s.contacted(p)
		// The peer is evidently up: deliver what waits for it without waiting out the back-off.
		s.heardFrom(p.Domain)
		next(w, r, a, p, body)
	}
}

// reject refuses a request and notes it in the audit log, at most once per ten minutes for each domain and reason.
func (s *Service) reject(w http.ResponseWriter, status int, domain, ip string, cause error) {
	reason := cause.Error()
	if i := strings.IndexByte(reason, ':'); i >= 0 {
		reason = reason[:i]
	}
	who := domain
	if who == "" {
		who = "unsigned from " + ip
	}
	if s.rejectAudit.allow(who + "|" + reason) {
		s.audit(nil, "federation.request_rejected", who+" "+reason)
	}
	writeError(w, status, reason)
}

// freshNonce records a nonce, on this server and (in a cluster) for all of them.
func (s *Service) freshNonce(ctx context.Context, origin, nonce string) (bool, error) {
	key := origin + "|" + nonce
	if !s.nonces.add(key, nonceTTL) {
		return false, nil
	}
	if n := s.cluster(); n != nil {
		return n.SetNX(ctx, "fed:nonce:"+n.HashName(key), "1", nonceTTL)
	}
	return true, nil
}

func (s *Service) allowPeer(ctx context.Context, domain string) bool {
	if !s.peerRate.allow(domain) {
		return false
	}
	if n := s.cluster(); n != nil {
		if ok, err := n.Take(ctx, "fed:rate:"+n.HashName(domain), s.peerRate.rate, int(s.peerRate.burst)); err == nil {
			return ok
		}
	}
	return true
}

// handleUser answers a peer's question about one local person: only people who can be written to from another
// server. Friendship does not cross servers, so someone who takes direct messages only from friends (or from
// nobody) cannot be written to from there, and their profile is not given out either.
func (s *Service) handleUser(w http.ResponseWriter, r *http.Request, _ *active, _ *store.FederationPeer, _ []byte) {
	name := r.PathValue("name")
	if !ValidAddressName(name) {
		writeError(w, http.StatusNotFound, "user_not_found")
		return
	}
	u, err := s.deps.Store.GetUserByUsername(name)
	if err != nil || u.IsBot() || u.IsSystem || u.IsRemote() || u.Status == "deleted" {
		if err != nil && !errors.Is(err, db.ErrNotFound) {
			logger.Errorf("federation: user lookup: %v", err)
		}
		writeError(w, http.StatusNotFound, "user_not_found")
		return
	}
	switch u.DMPermission {
	case "nobody", "friends":
		writeError(w, http.StatusNotFound, "user_not_found")
		return
	}
	writeJSON(w, s.localProfile(u))
}

// localProfile is what this server tells a peer about one of its users.
func (s *Service) localProfile(u *userModel) wireUser {
	w := wireUser{ID: u.ID, Username: u.Username, BannerColor: u.BannerColor, CustomMsg: u.CustomMsg}
	if f := s.ownAvatar(u, u.AvatarID); f != nil {
		w.AvatarID = f.ID
	}
	return w
}

// ownAvatar returns the file fileID when it really is u's own profile picture: uploaded by them, in no channel, and a
// plain image. A user's avatar field is free text, so it is not trusted to name a file other servers may read.
func (s *Service) ownAvatar(u *userModel, fileID string) *fileModel {
	if fileID == "" || u.AvatarID != fileID {
		return nil
	}
	f, err := s.deps.Store.GetFile(fileID)
	if err != nil || f.ChannelID != "" || f.OwnerID != u.ID || !strings.HasPrefix(f.MIMEType, "image/") || f.SizeBytes > maxAvatarBytes {
		return nil
	}
	return f
}

func (s *Service) handleAvatar(w http.ResponseWriter, r *http.Request, _ *active, _ *store.FederationPeer, _ []byte) {
	u, err := s.deps.Store.GetUser(r.URL.Query().Get("user"))
	if err != nil || u.IsRemote() || u.IsBot() || u.IsSystem || u.Status == "deleted" {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	f := s.ownAvatar(u, r.PathValue("id"))
	if f == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	rc, err := s.deps.Storage.Open(f.StoragePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, maxAvatarBytes+1))
	if err != nil || len(data) > maxAvatarBytes || sniffImage(data) == "" {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", sniffImage(data))
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, bytes.NewReader(data))
}

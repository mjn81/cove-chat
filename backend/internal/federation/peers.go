package federation

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

const (
	wellKnownPath = "/.well-known/cove/server"

	// keyRecheck is how long a peer's published document is trusted before it is read again.
	keyRecheck = time.Hour
	// keyRefreshMin limits how often an unexpected key makes this server read the document again.
	keyRefreshMin = 30 * time.Second
	// maxDocumentBytes bounds a peer's published document.
	maxDocumentBytes = 16 << 10
)

// serverDocument is what a server publishes about itself.
type serverDocument struct {
	Domain       string        `json:"domain"`
	APIURL       string        `json:"api_url"`
	Keys         []documentKey `json:"keys"`
	BoxKey       []byte        `json:"box_key"`
	Version      string        `json:"version"`
	Capabilities []string      `json:"capabilities"`
}

type documentKey struct {
	ID        string `json:"id"`
	Algorithm string `json:"algorithm"`
	Key       []byte `json:"key"`
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// fetchDocument reads and checks the document a domain publishes. The TLS certificate of the domain is what makes the
// keys in it that domain's keys.
func (s *Service) fetchDocument(ctx context.Context, a *active, domain string) (*serverDocument, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+domain+wellKnownPath, nil)
	if err != nil {
		return nil, err
	}
	res, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound && peerReason(res.Body) == ErrDisabled.Error() {
			return nil, fmt.Errorf("%w: %w", ErrUnreachable, errPeerDisabled)
		}
		return nil, fmt.Errorf("%w: %s answered %d", ErrUnreachable, wellKnownPath, res.StatusCode)
	}
	var doc serverDocument
	if err := json.NewDecoder(io.LimitReader(res.Body, maxDocumentBytes)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("%w: unreadable server document", ErrUnreachable)
	}
	if doc.Domain != domain {
		return nil, fmt.Errorf("%w: the document names another domain", ErrUnreachable)
	}
	if err := config.ValidFederationAPIURL(doc.APIURL, domain); err != nil {
		return nil, fmt.Errorf("%w: api_url: %v", ErrUnreachable, err)
	}
	if len(doc.Keys) == 0 || doc.Keys[0].Algorithm != "ed25519" || len(doc.Keys[0].Key) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: no usable signing key", ErrUnreachable)
	}
	if _, err := ecdh.X25519().NewPublicKey(doc.BoxKey); err != nil {
		return nil, fmt.Errorf("%w: no usable encryption key", ErrUnreachable)
	}
	doc.Keys[0].ID = keyID(doc.Keys[0].Key)
	doc.Version = clip(doc.Version, 64)
	if len(doc.Capabilities) > 32 {
		doc.Capabilities = doc.Capabilities[:32]
	}
	for i := range doc.Capabilities {
		doc.Capabilities[i] = clip(doc.Capabilities[i], 32)
	}
	return &doc, nil
}

// permitted applies the policy and the peer's stored state to a domain. It makes no network request, and it reads the
// database every time, so pausing or removing a peer takes effect at once on every server of a cluster.
func (s *Service) permitted(a *active, domain string) (*store.FederationPeer, error) {
	if domain == a.settings.Domain {
		return nil, ErrOwnDomain
	}
	if !a.settings.permits(domain) {
		return nil, ErrNotAllowed
	}
	p, err := s.deps.Store.FederationPeer(domain)
	if errors.Is(err, db.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	switch p.Status {
	case store.PeerPaused:
		return p, ErrPaused
	case store.PeerRemoved:
		return p, ErrRemoved
	}
	return p, nil
}

// peer returns a peer that may be talked to, with its pinned keys: the policy is checked first, the keys are read
// from the domain on first contact (and again from time to time, or when refresh asks), and a key that differs from
// the pinned one stops everything until an administrator decides.
func (s *Service) peer(ctx context.Context, a *active, domain string, refresh bool) (*store.FederationPeer, error) {
	p, err := s.permitted(a, domain)
	if err != nil {
		return p, err
	}
	now := time.Now().UTC()
	pinned := p != nil && len(p.SigningKey) > 0
	if pinned {
		age := now.Sub(p.KeysCheckedAt)
		if age < keyRefreshMin || (!refresh && age < keyRecheck) {
			if p.PendingKeyID != "" {
				return p, ErrKeyChanged
			}
			return p, nil
		}
	} else if !s.failedOnce.add("doc:"+domain, 5*time.Second) {
		// Somebody just asked and the domain did not answer; do not let requests turn into a stream of fetches.
		return p, ErrUnreachable
	}
	doc, err := s.fetchDocument(ctx, a, domain)
	if err != nil {
		s.noteError(domain, err, false)
		if pinned && p.PendingKeyID == "" {
			return p, nil // the pinned key stays valid while the document cannot be read
		}
		if pinned {
			return p, ErrKeyChanged
		}
		if errors.Is(err, errPeerDisabled) {
			return p, err // wraps ErrUnreachable
		}
		return p, ErrUnreachable
	}
	if !pinned {
		s.failedOnce.forget("doc:" + domain)
	}
	var added, changed bool
	p, err = s.deps.Store.UpdateFederationPeer(domain, true, func(p *store.FederationPeer) error {
		added, changed = false, false
		p.KeysCheckedAt, p.Version, p.Capabilities = now, doc.Version, doc.Capabilities
		switch {
		case len(p.SigningKey) == 0:
			added = true
			p.APIURL, p.KeyID, p.SigningKey, p.BoxKey = doc.APIURL, doc.Keys[0].ID, doc.Keys[0].Key, doc.BoxKey
			if p.FirstSeen.IsZero() {
				p.FirstSeen = now
			}
		case bytes.Equal(p.SigningKey, doc.Keys[0].Key) && bytes.Equal(p.BoxKey, doc.BoxKey):
			p.APIURL = doc.APIURL
			p.PendingKeyID, p.PendingSigningKey, p.PendingBoxKey = "", nil, nil
		default:
			changed = !bytes.Equal(p.PendingSigningKey, doc.Keys[0].Key) || !bytes.Equal(p.PendingBoxKey, doc.BoxKey)
			p.PendingKeyID, p.PendingSigningKey, p.PendingBoxKey = doc.Keys[0].ID, doc.Keys[0].Key, doc.BoxKey
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if added {
		s.audit(nil, "federation.peer_added", domain+" key="+p.KeyID)
	}
	if changed {
		s.audit(nil, "federation.key_changed", domain+" new_key="+p.PendingKeyID)
		logger.Warnf("federation: %s published a different key; nothing is exchanged with it until an owner accepts the new key", domain)
	}
	if p.PendingKeyID != "" {
		return p, ErrKeyChanged
	}
	return p, nil
}

func (s *expiringSet) forget(key string) {
	s.mu.Lock()
	delete(s.m, key)
	s.mu.Unlock()
}

// noteError remembers the last failure with a known peer, for the admin panel. With contact false nothing is
// recorded for a domain this server has never reached.
func (s *Service) noteError(domain string, cause error, create bool) {
	_, err := s.deps.Store.UpdateFederationPeer(domain, create, func(p *store.FederationPeer) error {
		p.LastError, p.LastErrorAt = clip(cause.Error(), 200), time.Now().UTC()
		return nil
	})
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		logger.Warnf("federation: could not record an error for %s: %v", domain, err)
	}
}

// contacted records a successful exchange with a peer.
func (s *Service) contacted(p *store.FederationPeer) {
	if time.Since(p.LastContact) < 5*time.Second && p.LastError == "" {
		return
	}
	_, err := s.deps.Store.UpdateFederationPeer(p.Domain, false, func(p *store.FederationPeer) error {
		p.LastContact, p.LastError = time.Now().UTC(), ""
		return nil
	})
	if err != nil {
		logger.Warnf("federation: could not record contact with %s: %v", p.Domain, err)
	}
}

// ---- Administration ----------------------------------------------------------- //

// PeerStatus is one peer as the admin panel shows it. No key material beyond the key IDs.
type PeerStatus struct {
	Domain string `json:"domain"`
	// Status is "active", "paused", "removed", "key_changed" or "not_allowed" (excluded by the allow or deny list).
	Status       string     `json:"status"`
	KeyID        string     `json:"key_id,omitempty"`
	PendingKeyID string     `json:"pending_key_id,omitempty"`
	Version      string     `json:"version,omitempty"`
	FirstSeen    *time.Time `json:"first_seen,omitempty"`
	LastContact  *time.Time `json:"last_contact,omitempty"`
	LastError    string     `json:"last_error,omitempty"`
	LastErrorAt  *time.Time `json:"last_error_at,omitempty"`
	Queued       int        `json:"queued"`
}

// Overview is the federation state for the admin panel.
type Overview struct {
	Enabled bool         `json:"enabled"`
	Domain  string       `json:"domain"`
	APIURL  string       `json:"api_url"`
	Mode    string       `json:"mode"`
	KeyID   string       `json:"key_id,omitempty"`
	Peers   []PeerStatus `json:"peers"`
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// Status describes federation as it is now.
func (s *Service) Status() (Overview, error) {
	out := Overview{Peers: []PeerStatus{}}
	a := s.current()
	if a != nil {
		out.Enabled, out.Domain, out.APIURL, out.Mode, out.KeyID = true, a.settings.Domain, a.settings.APIURL, a.settings.Mode, a.id.keyID
	}
	peers, err := s.deps.Store.ListFederationPeers()
	if err != nil {
		return out, err
	}
	for _, p := range peers {
		v := PeerStatus{
			Domain: p.Domain, Status: p.Status, KeyID: p.KeyID, PendingKeyID: p.PendingKeyID, Version: p.Version,
			FirstSeen: timePtr(p.FirstSeen), LastContact: timePtr(p.LastContact),
			LastError: p.LastError, LastErrorAt: timePtr(p.LastErrorAt),
		}
		switch {
		case p.Status != store.PeerActive:
		case a != nil && !a.settings.permits(p.Domain):
			v.Status = "not_allowed"
		case p.PendingKeyID != "":
			v.Status = "key_changed"
		}
		queued, err := s.deps.Store.FederationOutbox(p.Domain, 0)
		if err != nil {
			return out, err
		}
		v.Queued = len(queued)
		out.Peers = append(out.Peers, v)
	}
	slices.SortFunc(out.Peers, func(x, y PeerStatus) int { return bytes.Compare([]byte(x.Domain), []byte(y.Domain)) })
	return out, nil
}

// AddPeer contacts a domain the policy allows and pins its key, so an admin can check it before anyone writes.
func (s *Service) AddPeer(ctx context.Context, actor *models.User, domain string) error {
	a := s.current()
	if a == nil {
		return ErrDisabled
	}
	s.failedOnce.forget("doc:" + domain)
	if _, err := s.peer(ctx, a, domain, true); err != nil {
		return err
	}
	s.audit(actor, "federation.peer_checked", domain)
	return nil
}

// SetPeerStatus pauses, resumes or removes a peer. Removing forgets the pinned key and gives up on everything queued;
// a removed peer stays refused until it is resumed.
func (s *Service) SetPeerStatus(actor *models.User, domain, status string) error {
	if !config.ValidFederationDomain(domain) {
		return ErrBadAddress
	}
	switch status {
	case store.PeerActive, store.PeerPaused, store.PeerRemoved:
	default:
		return ErrBadAddress
	}
	create := status != store.PeerActive
	_, err := s.deps.Store.UpdateFederationPeer(domain, create, func(p *store.FederationPeer) error {
		p.Status = status
		if status == store.PeerRemoved {
			p.KeyID, p.SigningKey, p.BoxKey = "", nil, nil
			p.PendingKeyID, p.PendingSigningKey, p.PendingBoxKey = "", nil, nil
		}
		return nil
	})
	if err != nil {
		return err
	}
	action := map[string]string{store.PeerActive: "federation.peer_resumed", store.PeerPaused: "federation.peer_paused", store.PeerRemoved: "federation.peer_removed"}[status]
	s.audit(actor, action, domain)
	if status == store.PeerRemoved {
		s.failQueue(domain, ErrRemoved.Error())
	}
	s.kick(domain)
	return nil
}

// AcceptKey pins the new key a peer published. keyID must name the key the admin looked at.
func (s *Service) AcceptKey(actor *models.User, domain, keyID string) error {
	_, err := s.deps.Store.UpdateFederationPeer(domain, false, func(p *store.FederationPeer) error {
		if p.PendingKeyID == "" || p.PendingKeyID != keyID {
			return db.ErrNotFound
		}
		p.KeyID, p.SigningKey, p.BoxKey = p.PendingKeyID, p.PendingSigningKey, p.PendingBoxKey
		p.PendingKeyID, p.PendingSigningKey, p.PendingBoxKey = "", nil, nil
		// The document is read again before the next use, so a moved api_url is picked up too.
		p.LastError, p.KeysCheckedAt = "", time.Time{}
		return nil
	})
	if err != nil {
		return err
	}
	s.audit(actor, "federation.key_accepted", domain+" key="+keyID)
	s.kick(domain)
	return nil
}

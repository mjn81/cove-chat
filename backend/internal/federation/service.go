// Package federation lets users of this server talk to users of other Cove servers. It is off by default; while it is
// off the service holds no key, starts no goroutine, serves no route and makes no connection.
//
// The trust model: a peer is a server named by its domain. Its Ed25519 key is read from the domain over TLS on first
// contact and pinned. Every request between servers is signed (RFC 9421), names the server it is meant for, and is
// accepted once. A peer can only ever speak for users of its own domain, in conversations it takes part in.
package federation

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"cove/backend/internal/cluster"
	"cove/backend/internal/config"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/storage"
	"cove/backend/internal/store"
)

// Why a federation operation is refused. The text doubles as the reason shown to admins and stored on messages.
var (
	ErrDisabled   = errors.New("federation_disabled")
	ErrBadAddress = errors.New("bad_address")
	ErrOwnDomain  = errors.New("own_domain")
	ErrNotAllowed = errors.New("not_allowed")
	// ErrChannelHasBots refuses sharing a channel a bot is installed in.
	ErrChannelHasBots = errors.New("channel_has_bots")
	ErrPaused         = errors.New("peer_paused")
	ErrRemoved        = errors.New("peer_removed")
	ErrKeyChanged     = errors.New("key_changed")
	ErrUnreachable    = errors.New("peer_unreachable")
	// errPeerDisabled: the peer answered that its federation is off. It is always wrapped together with
	// ErrUnreachable, so callers that only know the latter keep working.
	errPeerDisabled = errors.New("peer_federation_disabled")
	ErrUserNotFound = errors.New("user_not_found")
	ErrPeerLimit    = errors.New("peer_limit")
)

// Hub is what federation needs from the WebSocket hub; *ws.Hub implements it.
type Hub interface {
	BroadcastChannelCreated(ch *models.Channel)
	PublishMessage(eventType string, msg *models.Message)
	PublishChannelEvent(channelID, eventType string, payload any)
	// BroadcastChannelDeleted tells members (or a specific member) that a channel is gone from their list.
	BroadcastChannelDeleted(channelID string, targetUserIDs []string)
}

// Deps are the parts of the server the service uses.
type Deps struct {
	Store   *store.Store
	KEK     []byte
	Storage storage.BlobStorage
	Hub     Hub
	// MaxFileBytes is the largest file accepted from another server.
	MaxFileBytes func() int64
	// RetentionDays is the server-wide message retention default in days (0 = keep for ever), read on every use.
	// It caps what mirrors of this server's channels keep.
	RetentionDays func() int
	// Version is the server version published to peers.
	Version string
	// Options are test hooks; leave zero.
	Options Options
}

// Settings is the part of the configuration the service acts on.
type Settings struct {
	Enabled      bool
	Mode         string
	Allow, Deny  []string
	Domain       string
	APIURL       string
	AllowPrivate bool
}

// SettingsFrom reads the federation settings of a loaded configuration.
func SettingsFrom(c *config.Config) Settings {
	return Settings{
		Enabled: c.Federation.Enabled, Mode: c.Federation.Mode,
		Allow: slices.Clone(c.Federation.Allow), Deny: slices.Clone(c.Federation.Deny),
		Domain: c.FederationDomain(), APIURL: c.FederationAPIURL(), AllowPrivate: c.Federation.AllowPrivateNetworks,
	}
}

func (s Settings) equal(o Settings) bool {
	return s.Enabled == o.Enabled && s.Mode == o.Mode && slices.Equal(s.Allow, o.Allow) && slices.Equal(s.Deny, o.Deny) &&
		s.Domain == o.Domain && s.APIURL == o.APIURL && s.AllowPrivate == o.AllowPrivate
}

// permits applies the allow and deny lists to a domain.
func (s Settings) permits(domain string) bool {
	if !config.ValidFederationDomain(domain) || domain == s.Domain || slices.Contains(s.Deny, domain) {
		return false
	}
	return s.Mode == config.FederationOpen || slices.Contains(s.Allow, domain)
}

// active is the state of a switched-on service.
type active struct {
	settings Settings
	id       *identity
	client   *http.Client
	ctx      context.Context
	cancel   context.CancelFunc
	wg       *sync.WaitGroup
	started  time.Time
}

// Service is this server's side of federation. The zero state is off.
type Service struct {
	deps Deps

	applyMu sync.Mutex // one Apply at a time

	mu     sync.RWMutex
	cur    *active // nil while off
	node   *cluster.Node
	leader bool

	mux  *http.ServeMux
	wake chan string

	nonces      *expiringSet
	ipRate      *buckets
	peerRate    *buckets
	lookupRate  *buckets
	rejectAudit *buckets
	// contactNotice limits how often a server tells the cluster's leader that a peer was heard from.
	contactNotice *buckets

	peerLocks  sync.Map // domain -> *sync.Mutex: events of one peer are applied one at a time
	failedOnce *expiringSet

	retryMu sync.Mutex
	retry   map[string]*retryState
}

// New builds a service that is off until Apply switches it on.
func New(d Deps) *Service {
	if d.Options.RetryMin <= 0 {
		d.Options.RetryMin = time.Second
	}
	if d.Options.RetryMax <= 0 {
		d.Options.RetryMax = 5 * time.Minute
	}
	if d.Options.Now == nil {
		d.Options.Now = time.Now
	}
	if d.MaxFileBytes == nil {
		d.MaxFileBytes = func() int64 { return 100 << 20 }
	}
	s := &Service{
		deps: d, leader: true,
		wake:          make(chan string, 64),
		nonces:        newExpiringSet(),
		ipRate:        newBuckets(20, 60),
		peerRate:      newBuckets(20, 40),
		lookupRate:    newBuckets(0.5, 10),
		rejectAudit:   newBuckets(1.0/600, 1),
		contactNotice: newBuckets(0.1, 1),
		failedOnce:    newExpiringSet(),
		retry:         map[string]*retryState{},
	}
	s.mux = s.routes()
	return s
}

func (s *Service) current() *active {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cur
}

// Enabled reports whether federation is switched on. A nil service is off.
func (s *Service) Enabled() bool { return s.current() != nil }

// Domain is the name other servers know this one by; empty while off.
func (s *Service) Domain() string {
	if a := s.current(); a != nil {
		return a.settings.Domain
	}
	return ""
}

// Apply switches the service on or off, or changes its policy, and takes effect for the very next request.
func (s *Service) Apply(next Settings) error {
	s.applyMu.Lock()
	defer s.applyMu.Unlock()
	cur := s.current()
	if !next.Enabled {
		s.stop(cur)
		return nil
	}
	if cur != nil && cur.settings.equal(next) {
		return nil
	}
	if !config.ValidFederationDomain(next.Domain) {
		s.stop(cur)
		return ErrBadAddress
	}
	if cur != nil {
		updated := *cur
		updated.settings = next
		if cur.settings.AllowPrivate != next.AllowPrivate {
			updated.client = newHTTPClient(next.AllowPrivate, s.deps.Options)
		}
		s.mu.Lock()
		s.cur = &updated
		s.mu.Unlock()
		s.poke("")
		return nil
	}
	id, err := loadIdentity(s.deps.Store, s.deps.KEK)
	if err != nil {
		return err
	}
	// Peers order messages by ID, so IDs made in the same second must sort by time.
	store.OrderMessageIDsAcrossNodes()
	ctx, cancel := context.WithCancel(context.Background())
	a := &active{
		settings: next, id: id, client: newHTTPClient(next.AllowPrivate, s.deps.Options),
		ctx: ctx, cancel: cancel, wg: &sync.WaitGroup{}, started: s.deps.Options.Now(),
	}
	s.mu.Lock()
	s.cur = a
	s.mu.Unlock()
	a.wg.Add(1)
	go s.dispatch(a)
	s.warnAtNames()
	logger.Infof("federation: enabled as %s (%s mode, key %s)", next.Domain, next.Mode, id.keyID)
	return nil
}

func (s *Service) stop(cur *active) {
	if cur == nil {
		return
	}
	s.mu.Lock()
	s.cur = nil
	s.mu.Unlock()
	cur.cancel()
	cur.wg.Wait()
	cur.client.CloseIdleConnections()
	logger.Info("federation: disabled")
}

// Reload switches off and on again with the same settings, after the database was replaced underneath the server.
func (s *Service) Reload() {
	cur := s.current()
	if cur == nil {
		return
	}
	settings := cur.settings
	_ = s.Apply(Settings{})
	if err := s.Apply(settings); err != nil {
		logger.Errorf("federation: could not restart: %v", err)
	}
}

// Close switches the service off and waits for its goroutines.
func (s *Service) Close() {
	if s != nil {
		_ = s.Apply(Settings{})
	}
}

// warnAtNames tells the operator about accounts that cannot be reached from other servers because their name holds
// the "@" that separates name from server in an address.
func (s *Service) warnAtNames() {
	users, err := s.deps.Store.ListAllUsers()
	if err != nil {
		return
	}
	n := 0
	for _, u := range users {
		if u.Status != "deleted" && strings.Contains(u.Username, "@") {
			n++
		}
	}
	if n > 0 {
		logger.Warnf("federation: %d account(s) have \"@\" in their username and cannot take part in federation until renamed", n)
	}
}

// Bus topics between the servers of a cluster: wakeTopic says a queue has something new, kickTopic that a peer's
// queue should be tried at once, whatever its back-off.
const (
	wakeTopic = "federation.wake"
	kickTopic = "federation.kick"
)

// JoinCluster makes several servers behind one address act as one peer: they share the replay check and the rate
// limits, any of them receives, and only the one running Lead delivers. Call before Apply.
func (s *Service) JoinCluster(n *cluster.Node) {
	s.mu.Lock()
	s.node = n
	s.leader = false
	s.mu.Unlock()
	n.Subscribe(wakeTopic, func(m cluster.Message) { s.pokeLocal(string(m.Data)) })
	n.Subscribe(kickTopic, func(m cluster.Message) { s.kickLocal(string(m.Data)) })
}

// Lead delivers the outbox on this server until ctx ends. Only the cluster's leader calls it.
func (s *Service) Lead(ctx context.Context) {
	s.setLeader(true)
	s.pokeLocal("")
	<-ctx.Done()
	s.setLeader(false)
}

func (s *Service) setLeader(v bool) {
	s.mu.Lock()
	s.leader = v
	s.mu.Unlock()
}

func (s *Service) isLeader() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.leader
}

func (s *Service) cluster() *cluster.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.node
}

// poke tells whichever server delivers that domain's queue has something to do ("" = look at all).
func (s *Service) poke(domain string) {
	if n := s.cluster(); n != nil {
		n.Publish(wakeTopic, []byte(domain))
	}
	s.pokeLocal(domain)
}

// kick makes domain's queue due now, on whichever server delivers it.
func (s *Service) kick(domain string) {
	if n := s.cluster(); n != nil {
		n.Publish(kickTopic, []byte(domain))
	}
	s.kickLocal(domain)
}

func (s *Service) kickLocal(domain string) {
	s.clearBackoff(domain)
	s.pokeLocal(domain)
}

// heardFrom notes that a peer is evidently up, so what waits for it need not wait out the back-off.
func (s *Service) heardFrom(domain string) {
	if n := s.cluster(); n != nil && !s.isLeader() {
		if s.contactNotice.allow(domain) {
			n.Publish(kickTopic, []byte(domain))
		}
		return
	}
	if s.clearBackoff(domain) {
		s.pokeLocal(domain)
	}
}

func (s *Service) pokeLocal(domain string) {
	select {
	case s.wake <- domain:
	default: // the dispatcher looks again on its next tick anyway
	}
}

var federationActor = &models.User{ID: "system:federation", Username: "federation"}

// audit records something federation did or refused. Targets are domains, addresses and reasons, never content or keys.
func (s *Service) audit(actor *models.User, action, target string) {
	if actor == nil {
		actor = federationActor
	}
	logger.Infof("federation: %s target=%q", action, target)
	if err := s.deps.Store.Audit(actor, action, target); err != nil {
		logger.Warnf("federation: could not write audit entry for %s: %v", action, err)
	}
}

// Wrap serves the federation routes in front of next while the service is on. While it is off, the federation routes
// (and the discovery document) answer 404 with the reason federation_disabled, so a peer can tell "this server has
// federation off" from a proxy's or an unrelated server's 404 and stops retrying; every other request goes to next
// untouched. A server whose service was never built (nil) does not answer them at all.
func (s *Service) Wrap(next http.Handler) http.Handler {
	if s == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/fed/") || strings.HasPrefix(r.URL.Path, "/.well-known/cove/") {
			if s.Enabled() {
				s.mux.ServeHTTP(w, r)
			} else {
				writeError(w, http.StatusNotFound, ErrDisabled.Error())
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}

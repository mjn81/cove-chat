package store

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"

	"github.com/google/uuid"
)

// Federation records. Peers are other Cove servers; the outbox holds what still has to reach them.
const (
	keyFedIdentity = "fed:identity"
	prefixFedPeer  = "fed:peer:"
	prefixFedOut   = "fed:out:"
)

// FederationIdentity is this server's signing and key-agreement key pair. The private halves are stored encrypted
// with the server KEK; they are generated the first time federation is switched on.
type FederationIdentity struct {
	SigningPublic []byte    `json:"signing_public"`
	SigningSealed []byte    `json:"signing_sealed"` // Ed25519 seed, sealed with the KEK
	BoxPublic     []byte    `json:"box_public"`
	BoxSealed     []byte    `json:"box_sealed"` // X25519 private key, sealed with the KEK
	CreatedAt     time.Time `json:"created_at"`
}

// Peer states.
const (
	PeerActive  = "active"
	PeerPaused  = "paused"
	PeerRemoved = "removed"
)

// FederationPeer is what this server remembers about another one. The keys are pinned on first contact; a different
// key is only recorded as pending until an administrator accepts it.
type FederationPeer struct {
	Domain     string `json:"domain"`
	APIURL     string `json:"api_url"`
	KeyID      string `json:"key_id,omitempty"`
	SigningKey []byte `json:"signing_key,omitempty"`
	BoxKey     []byte `json:"box_key,omitempty"`

	PendingKeyID      string `json:"pending_key_id,omitempty"`
	PendingSigningKey []byte `json:"pending_signing_key,omitempty"`
	PendingBoxKey     []byte `json:"pending_box_key,omitempty"`

	Version      string   `json:"version,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	Status       string   `json:"status"`

	FirstSeen     time.Time `json:"first_seen"`
	LastContact   time.Time `json:"last_contact"`
	KeysCheckedAt time.Time `json:"keys_checked_at"`
	LastError     string    `json:"last_error,omitempty"`
	LastErrorAt   time.Time `json:"last_error_at"`
}

// Outbox event kinds.
const (
	FedMessageCreate = "message.create"
	FedMessageEdit   = "message.edit"
	FedMessageDelete = "message.delete"
	// FedChannelInvite invites one member of a peer to a channel of this server (its home), carrying the channel
	// key wrapped for the peer. Applying it again is harmless: the mirror and its members are only ensured.
	FedChannelInvite = "channel.invite"
	// FedChannelClose tells a peer that one of its members is no longer in the channel (or that the channel is
	// gone), so its mirror of it is closed.
	FedChannelClose = "channel.close"
	// FedChannelLeave tells the home of a mirrored channel that the sender left it.
	FedChannelLeave = "channel.leave"
)

// FederationOutboxItem is one event still to be delivered to a peer. It only refers to local records; the event is
// built when it is sent, so a message deleted in the meantime is never transmitted.
type FederationOutboxItem struct {
	ID        string `json:"id"` // a message-ID-style KSUID, so keys sort in queueing order
	Domain    string `json:"domain"`
	Type      string `json:"type"`
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
	SenderID  string `json:"sender_id"`
	// RecipientID is the local record of the one member the event is for. A shared channel produces one event per
	// remote member, so each mirror of it receives what it should. Empty on the mirror side, where the event is
	// for the home itself, and on the older DM items.
	RecipientID string    `json:"recipient_id,omitempty"`
	QueuedAt    time.Time `json:"queued_at"`
}

// MessageFileID reads the file a file, voice or video message carries; "" when there is none or the body cannot be
// read with key (the channel's raw AES key).
func (s *Store) MessageFileID(key []byte, m *models.Message) string { return fileIDOf(key, m) }

// ---- Identity ---------------------------------------------------------------- //

// FederationIdentity returns the stored identity, or db.ErrNotFound when none was ever generated.
func (s *Store) FederationIdentity() (*FederationIdentity, error) {
	var id FederationIdentity
	if err := s.db.GetKey(keyFedIdentity, &id); err != nil {
		return nil, err
	}
	return &id, nil
}

// CreateFederationIdentity stores id unless one exists already, and returns the one that is kept (several servers of
// a cluster may try at once).
func (s *Store) CreateFederationIdentity(id *FederationIdentity) (*FederationIdentity, error) {
	var kept FederationIdentity
	err := s.db.Tx(func(tx *db.Tx) error {
		kept = FederationIdentity{}
		err := tx.Get(keyFedIdentity, &kept)
		if err == nil {
			return nil
		}
		if !errors.Is(err, db.ErrNotFound) {
			return err
		}
		kept = *id
		return tx.Set(keyFedIdentity, id)
	})
	if err != nil {
		return nil, err
	}
	return &kept, nil
}

// ---- Peers ------------------------------------------------------------------- //

// FederationPeer returns the record for domain, or db.ErrNotFound.
func (s *Store) FederationPeer(domain string) (*FederationPeer, error) {
	var p FederationPeer
	if err := s.db.GetKey(prefixFedPeer+domain, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListFederationPeers returns every peer record in domain order.
func (s *Store) ListFederationPeers() ([]*FederationPeer, error) {
	items, err := s.db.ScanJSON(prefixFedPeer, func() any { return &FederationPeer{} })
	if err != nil {
		return nil, err
	}
	out := make([]*FederationPeer, 0, len(items))
	for _, it := range items {
		out = append(out, it.(*FederationPeer))
	}
	return out, nil
}

// UpdateFederationPeer changes one peer record in a transaction. With create, a missing record starts as an active
// peer; without it a missing record is db.ErrNotFound. fn may run more than once.
func (s *Store) UpdateFederationPeer(domain string, create bool, fn func(p *FederationPeer) error) (*FederationPeer, error) {
	var p FederationPeer
	err := s.db.Tx(func(tx *db.Tx) error {
		p = FederationPeer{}
		err := tx.Get(prefixFedPeer+domain, &p)
		if errors.Is(err, db.ErrNotFound) {
			if !create {
				return err
			}
			p = FederationPeer{Domain: domain, Status: PeerActive}
		} else if err != nil {
			return err
		}
		if err := fn(&p); err != nil {
			return err
		}
		return tx.Set(prefixFedPeer+domain, &p)
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ---- Outbox ------------------------------------------------------------------ //

func fedOutPrefix(domain string) string { return prefixFedOut + domain + ":" }

// EnqueueFederationEvent adds an event to the peer's outbox.
func (s *Store) EnqueueFederationEvent(it *FederationOutboxItem) error {
	if it.ID == "" {
		it.ID = NewMessageID()
	}
	if it.QueuedAt.IsZero() {
		it.QueuedAt = time.Now().UTC()
	}
	return s.db.SetKey(fedOutPrefix(it.Domain)+it.ID, it)
}

// FederationOutbox returns the peer's queued events, oldest first, at most limit of them (0 = all).
func (s *Store) FederationOutbox(domain string, limit int) ([]*FederationOutboxItem, error) {
	var out []*FederationOutboxItem
	stop := errors.New("stop")
	err := s.db.View(func(tx *db.Tx) error {
		return tx.Scan(fedOutPrefix(domain), func(_ string, raw []byte) error {
			it, err := decodeOutboxItem(raw)
			if err != nil {
				return err
			}
			out = append(out, it)
			if limit > 0 && len(out) >= limit {
				return stop
			}
			return nil
		})
	})
	if errors.Is(err, stop) {
		err = nil
	}
	return out, err
}

// DeleteFederationEvent removes one event from the outbox.
func (s *Store) DeleteFederationEvent(domain, id string) error {
	return s.db.DeleteKey(fedOutPrefix(domain) + id)
}

// FederationOutboxDomains returns the domains that have something queued.
func (s *Store) FederationOutboxDomains() ([]string, error) {
	var out []string
	last := ""
	err := s.db.View(func(tx *db.Tx) error {
		return tx.Scan(prefixFedOut, func(key string, _ []byte) error {
			rest := strings.TrimPrefix(key, prefixFedOut)
			if i := strings.IndexByte(rest, ':'); i > 0 && rest[:i] != last {
				last = rest[:i]
				out = append(out, last)
			}
			return nil
		})
	})
	return out, err
}

// ---- Messages ---------------------------------------------------------------- //

// SetMessageDelivery records how far a message got towards the other server. It changes only the delivery fields, in
// a transaction, so it cannot undo an edit made meanwhile, and does nothing when the message is gone.
func (s *Store) SetMessageDelivery(channelID, messageID, state, reason string) (bool, error) {
	changed := false
	key := "m:" + channelID + ":" + messageID
	err := s.db.Tx(func(tx *db.Tx) error {
		changed = false
		var m models.Message
		if err := tx.Get(key, &m); errors.Is(err, db.ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		if m.Delivery == state && m.DeliveryError == reason {
			return nil
		}
		m.Delivery, m.DeliveryError = state, reason
		changed = true
		return tx.Set(key, &m)
	})
	return changed, err
}

func decodeOutboxItem(raw []byte) (*FederationOutboxItem, error) {
	var it FederationOutboxItem
	if err := json.Unmarshal(raw, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

// ---- Files and conversations ------------------------------------------------- //

// SaveFederatedFile records a file copied from a peer, under the identifier the caller derived for it.
func (s *Store) SaveFederatedFile(f *models.File) error { return s.db.SetFile(f) }

// DeleteFile removes a file's metadata record; the bytes are the storage layer's job.
func (s *Store) DeleteFile(id string) error { return s.db.DeleteFile(id) }

// CreateChannelWithMembers writes a channel that already has its ID and sealed key, with the given members. The
// memberships are written first, so the channel never exists without them.
func (s *Store) CreateChannelWithMembers(ch *models.Channel, memberIDs []string) error {
	for _, uid := range memberIDs {
		if err := s.db.SetUserChannel(&models.UserChannel{
			UserID: uid, ChannelID: ch.ID, Role: models.RoleMember, Status: models.StatusActive, JoinedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
	}
	return s.db.SetChannel(ch)
}

// SetLastRead moves a membership's read marker, so a message that arrives late (sent before the member last read the
// conversation) still counts as unread.
func (s *Store) SetLastRead(userID, channelID string, t time.Time) error {
	return s.db.UpdateUserChannelReadTime(userID, channelID, t)
}

// ---- Remote users ------------------------------------------------------------ //

// fedUserSpace is the UUIDv5 namespace of everything derived from a peer's identifiers.
var fedUserSpace = uuid.NewSHA1(uuid.NameSpaceDNS, []byte("federation.cove"))

// FederatedID derives the local identifier for something a peer names. It is a version 5 UUID, so it can never equal
// the random (version 4) identifier of a local record, and two peers can never produce the same one.
func FederatedID(kind, domain string, parts ...string) string {
	return uuid.NewSHA1(fedUserSpace, []byte(kind+"\x00"+domain+"\x00"+strings.Join(parts, "\x00"))).String()
}

// RemoteUserID is the local identifier of the user the peer at domain calls remoteID.
func RemoteUserID(domain, remoteID string) string { return FederatedID("user", domain, remoteID) }

// CountFedMirrors counts the mirrored channels of peer domain that userID is an active member of.
func (s *Store) CountFedMirrors(domain, userID string) (int, error) {
	channels, err := s.db.ListUserChannels(userID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, ch := range channels {
		if ch.FedDomain == domain && len(ch.FedDomains) == 0 && strings.TrimSpace(ch.Name) != "" {
			n++
		}
	}
	return n, nil
}

// FindRemoteUser returns the cached account name@domain, or db.ErrNotFound.
func (s *Store) FindRemoteUser(domain, username string) (*models.User, error) {
	users, err := s.db.ListUsers()
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.IsRemote() && !u.IsVouched() && u.Domain == domain && u.Username == username && u.Status != "deleted" {
			return u, nil
		}
	}
	return nil, db.ErrNotFound
}

// CountRemoteUsers counts the accounts cached for domain.
func (s *Store) CountRemoteUsers(domain string) (int, error) {
	users, err := s.db.ListUsers()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, u := range users {
		if u.IsRemote() && u.Domain == domain {
			n++
		}
	}
	return n, nil
}

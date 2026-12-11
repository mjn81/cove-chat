package bots

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"cove/backend/internal/cluster"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"github.com/google/uuid"
)

// Config wires a Dispatcher. Only Store and KEK are required.
type Config struct {
	Store *store.Store
	KEK   []byte
	// Enabled is consulted on every connection and delivery so the admin switch applies live. Nil means enabled.
	Enabled func() bool
	// AllowPrivate lets webhooks reach private addresses (config bots.webhook_allow_private). Nil means no.
	AllowPrivate func() bool
	// Backoff is the wait before each retry of a webhook delivery; its length is the number of retries.
	// Nil means 1 s, 5 s, 30 s, 5 min.
	Backoff []time.Duration
}

// Per-bot ephemeral limits (documented in docs/bots-api.md).
const (
	maxGatewaySessions = 3
	maxPendingWebhooks = 200
	eventQueueSize     = 1024
)

// Dispatcher fans events out to bots: through an open gateway connection when there is one, otherwise through the
// bot's webhook. Everything it keeps in memory is ephemeral by design: the open gateway connections, the webhook
// retry queue (bounded per bot, lost on restart) and the event queue. Bots recover state through the REST API.
type Dispatcher struct {
	cfg    Config
	client *http.Client

	mu       sync.RWMutex
	sessions map[string][]*gwSession // bot id -> open connections
	pending  map[string]int          // bot id -> webhook deliveries in flight or waiting to retry
	// connecting counts gateway handshakes that passed the connection limit but have not joined sessions yet, so
	// two simultaneous connects (or a connect right behind another one) cannot both slip under the limit.
	connecting map[string]int

	// cluster is nil on a single server; see cluster.go.
	cluster *cluster.Node

	// internal runs bots the server itself hosts (marketplace bots): when it reports true for a bot, the event is
	// handled there and goes to no gateway or webhook. See SetInternal.
	internal func(botID, eventType string, payload any) bool

	events chan func()
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewDispatcher starts a Dispatcher. Call Close to stop it.
func NewDispatcher(cfg Config) *Dispatcher {
	if cfg.Backoff == nil {
		cfg.Backoff = []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 5 * time.Minute}
	}
	if cfg.Enabled == nil {
		cfg.Enabled = func() bool { return true }
	}
	if cfg.AllowPrivate == nil {
		cfg.AllowPrivate = func() bool { return false }
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &Dispatcher{
		cfg: cfg, client: newHTTPClient(cfg.AllowPrivate),
		sessions: map[string][]*gwSession{}, pending: map[string]int{}, connecting: map[string]int{},
		events: make(chan func(), eventQueueSize), ctx: ctx, cancel: cancel,
	}
	d.wg.Add(1)
	go d.worker()
	return d
}

// SetInternal registers the handler for bots the server hosts itself (marketplace bots). It runs on Deliver before any
// gateway or webhook is considered and must not block. Call once, before serving.
func (d *Dispatcher) SetInternal(fn func(botID, eventType string, payload any) bool) { d.internal = fn }

// Close stops the worker and every gateway connection and waits for in-flight deliveries to give up.
func (d *Dispatcher) Close() {
	d.cancel()
	d.mu.Lock()
	var all []*gwSession
	var ids []string
	for id, l := range d.sessions {
		ids = append(ids, id)
		all = append(all, l...)
	}
	d.sessions = map[string][]*gwSession{}
	d.mu.Unlock()
	for _, id := range ids {
		d.register(id) // withdraws this node's entry
	}
	for _, s := range all {
		s.close("server shutting down")
	}
	d.wg.Wait()
}

// worker runs queued event builders one at a time, so events of one channel reach bots in the order they happened.
func (d *Dispatcher) worker() {
	defer d.wg.Done()
	for {
		select {
		case <-d.ctx.Done():
			return
		case fn := <-d.events:
			fn()
		}
	}
}

// enqueueTimeout bounds how long a producer waits for room, so a stuck worker cannot hold it for ever.
const enqueueTimeout = 10 * time.Second

// enqueue waits when the worker is behind: that slows the sender down instead of a bot missing the event.
func (d *Dispatcher) enqueue(fn func()) {
	select {
	case d.events <- fn:
		return
	default:
	}
	timer := time.NewTimer(enqueueTimeout)
	defer timer.Stop()
	select {
	case d.events <- fn:
	case <-d.ctx.Done():
	case <-timer.C:
		logger.Warnf("bots: event queue full, dropping an event")
	}
}

func (d *Dispatcher) enabled() bool { return d.cfg.Enabled() }

// Online reports whether the bot has an open gateway connection.
func (d *Dispatcher) Online(botID string) bool { return d.openSessions(botID) > 0 }

// DisconnectBot closes the bot's gateway connections (token rotated, bot disabled or deleted).
func (d *Dispatcher) DisconnectBot(botID string) {
	if d.cluster != nil {
		d.cluster.Publish(botDisconnectTopic, []byte(botID))
	}
	d.disconnectLocal(botID)
}

func (d *Dispatcher) disconnectLocal(botID string) {
	d.mu.Lock()
	list := d.sessions[botID]
	delete(d.sessions, botID)
	d.mu.Unlock()
	for _, s := range list {
		s.close("bot token changed or bot disabled")
	}
	d.register(botID)
}

// wire is the envelope of every event.
type wire struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	BotID   string          `json:"bot_id,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

// Deliver sends one event to a bot and reports whether it was handed to a gateway connection or queued for the
// webhook. False means the bot is offline and has no webhook.
func (d *Dispatcher) Deliver(botID, eventType string, payload any) bool {
	if !d.enabled() {
		return false
	}
	if fn := d.internal; fn != nil && fn(botID, eventType, payload) {
		return true
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	ev := wire{ID: uuid.New().String(), Type: eventType, BotID: botID, Payload: raw}
	sent := d.pushLocal(botID, ev)
	if d.forward(botID, ev, sent) || sent {
		return true
	}
	return d.webhook(botID, ev)
}

// pushLocal queues the event on this node's gateway connections of the bot and reports whether one took it.
func (d *Dispatcher) pushLocal(botID string, ev wire) bool {
	d.mu.RLock()
	sessions := append([]*gwSession(nil), d.sessions[botID]...)
	d.mu.RUnlock()
	if len(sessions) == 0 {
		return false
	}
	frame, _ := json.Marshal(ev)
	sent := false
	for _, s := range sessions {
		if s.push(frame) {
			sent = true
		}
	}
	return sent
}

// webhook queues the event for the bot's webhook, if it has one.
func (d *Dispatcher) webhook(botID string, ev wire) bool {
	b, err := d.cfg.Store.GetBot(botID)
	if err != nil || b.Disabled || b.WebhookURL == "" {
		return false
	}
	return d.queueWebhook(b, ev)
}

func (d *Dispatcher) queueWebhook(b *models.Bot, ev wire) bool {
	d.mu.Lock()
	if d.pending[b.ID] >= maxPendingWebhooks {
		d.mu.Unlock()
		logger.Warnf("bots: webhook queue of bot %s is full, dropping %s", b.ID, ev.Type)
		return false
	}
	d.pending[b.ID]++
	d.mu.Unlock()
	body, _ := json.Marshal(ev)
	url, secret := b.WebhookURL, b.WebhookSecret
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer func() {
			d.mu.Lock()
			d.pending[b.ID]--
			d.mu.Unlock()
		}()
		for attempt := 0; ; attempt++ {
			retry, err := post(d.ctx, d.client, url, secret, ev.ID, ev.Type, body)
			if err == nil {
				return
			}
			// Ids only: the error text and body never carry message content.
			logger.Debugf("bots: webhook delivery %s of bot %s failed (attempt %d): %v", ev.ID, b.ID, attempt+1, err)
			if !retry || attempt >= len(d.cfg.Backoff) {
				logger.Warnf("bots: giving up on webhook delivery %s (%s) of bot %s", ev.ID, ev.Type, b.ID)
				return
			}
			select {
			case <-time.After(d.cfg.Backoff[attempt]):
			case <-d.ctx.Done():
				return
			}
		}
	}()
	return true
}

type botAccess struct {
	user   *models.User
	scopes []string
}

// botMembers returns the bots that are active members of the channel with their scopes. Bots without an install in
// a group channel are not listed.
func (d *Dispatcher) botMembers(channelID string) []botAccess {
	// This runs on every message of every channel, so it must not cost more as a channel grows.
	// Bots are few and channels can be large, so ask about each bot's membership (one read each) instead of listing the
	// channel's members and looking every one up to see whether it is a bot. The bot ids come from the database on
	// every call, so a bot made or removed on another node is seen at once.
	ids, err := d.cfg.Store.BotIDs()
	if err != nil || len(ids) == 0 {
		return nil
	}
	var out []botAccess
	for _, id := range ids {
		if uc, err := d.cfg.Store.GetUserChannel(id, channelID); err != nil || uc.Status != models.StatusActive {
			continue
		}
		u, err := d.cfg.Store.GetUser(id)
		if err != nil || !u.IsBot() {
			continue
		}
		scopes, ok := d.cfg.Store.BotChannelScopes(channelID, u.ID)
		if !ok {
			continue
		}
		out = append(out, botAccess{user: u, scopes: scopes})
	}
	return out
}

// EmitMessage tells the bots in the message's channel about a created or updated message. A bot gets it when it has
// the messages.read scope, or when the message mentions it, replies to it, or sits in a DM with it. The sender
// never receives its own message. Work is queued so the caller (a user's socket or a REST handler) is not slowed.
func (d *Dispatcher) EmitMessage(eventType string, msg *models.Message) {
	if !d.enabled() {
		return
	}
	d.enqueue(func() {
		for _, b := range d.botMembers(msg.ChannelID) {
			if b.user.ID == msg.SenderID {
				continue
			}
			dto := BuildMessageDTO(d.cfg.Store, d.cfg.KEK, msg, b.user)
			if !store.HasScope(b.scopes, models.ScopeMessagesRead) && !dto.Mentioned {
				continue
			}
			d.Deliver(b.user.ID, eventType, dto)
		}
	})
}

// EmitMessageDelete tells bots with the messages.read scope that a message was removed (id only, no content).
func (d *Dispatcher) EmitMessageDelete(channelID, messageID, senderID string) {
	if !d.enabled() {
		return
	}
	d.enqueue(func() {
		for _, b := range d.botMembers(channelID) {
			if b.user.ID == senderID || !store.HasScope(b.scopes, models.ScopeMessagesRead) {
				continue
			}
			d.Deliver(b.user.ID, EventMessageDelete, DeleteEvent{ChannelID: channelID, MessageID: messageID})
		}
	})
}

// EmitReaction tells the bots the server runs itself (uploaded packages) with the messages.read scope that someone
// reacted to a message. Gateway and webhook bots do not get this event.
func (d *Dispatcher) EmitReaction(channelID, messageID, userID, emoji string, added bool) {
	if !d.enabled() || d.internal == nil {
		return
	}
	d.enqueue(func() {
		u, err := d.cfg.Store.GetUser(userID)
		if err != nil {
			return
		}
		ev := ReactionEvent{ChannelID: channelID, MessageID: messageID, User: Author{ID: u.ID, Username: u.Username, IsBot: u.IsBot()}, Emoji: emoji, Added: added}
		for _, b := range d.botMembers(channelID) {
			if b.user.ID == userID || !store.HasScope(b.scopes, models.ScopeMessagesRead) {
				continue
			}
			d.internal(b.user.ID, EventReactionUpdate, ev)
		}
	})
}

// EmitMember tells bots with the members.read scope that someone joined or left the channel.
func (d *Dispatcher) EmitMember(eventType, channelID, userID string) {
	if !d.enabled() {
		return
	}
	d.enqueue(func() {
		u, err := d.cfg.Store.GetUser(userID)
		if err != nil {
			return
		}
		for _, b := range d.botMembers(channelID) {
			if b.user.ID == userID || !store.HasScope(b.scopes, models.ScopeMembersRead) {
				continue
			}
			d.Deliver(b.user.ID, eventType, MemberEvent{ChannelID: channelID, User: Author{ID: u.ID, Username: u.Username, IsBot: u.IsBot()}})
		}
	})
}

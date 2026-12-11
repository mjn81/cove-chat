package ws

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/auth"
	"cove/backend/internal/cluster"
	"cove/backend/internal/desktop"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/version"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// WhisperSession tracks an active in-memory peer-to-peer E2EE session.
// The Hub only maintains routing state in RAM and NEVER sees keys, plaintext, or stores messages.
type WhisperSession struct {
	ID                string    `json:"session_id"`
	InitiatorID       string    `json:"initiator_id"`
	InitiatorUsername string    `json:"initiator_username"`
	TargetID          string    `json:"target_id"`
	PubKey            string    `json:"pub_key"`
	ExpiryMode        string    `json:"expiry_mode"` // "persistent", "5m", "1h", "24h", "session_only"
	CreatedAt         time.Time `json:"created_at"`
	Pending           bool      `json:"pending"`
}

// RTCSignalHandler is the subset of *rtc.Manager the Hub needs: dispatching
// inbound "call_*" signaling messages, and cleaning up a user's active call
// state on disconnect. Declared here (rather than importing internal/rtc's
// concrete type) to keep ws decoupled from the call engines — wired up
// via SetRTCManager once both are constructed in main.go.
type RTCSignalHandler interface {
	HandleSignal(userID, username, msgType string, payload json.RawMessage) error
	RemoveUser(userID string)
	RemoveUserFromChannel(userID, channelID string)
	ActiveRooms() map[string][]string
}

// BotSink receives the chat events bots may be interested in. It is declared here so ws does not depend on the
// bot package; *bots.Dispatcher implements it and is wired in with SetBotSink.
type BotSink interface {
	EmitMessage(eventType string, msg *models.Message)
	EmitMessageDelete(channelID, messageID, senderID string)
	EmitMember(eventType, channelID, userID string)
	EmitReaction(channelID, messageID, userID, emoji string, added bool)
}

// Federation carries what happens in direct messages with users of other servers; *federation.Service implements it
// and is wired in with SetFederation.
type Federation interface {
	// Enabled reports whether federation is switched on right now.
	Enabled() bool
	// CheckSend says whether a message of this type can be sent in ch.
	CheckSend(ch *models.Channel, t models.MessageType) error
	// Queue puts a new, edited or deleted message (kind is a store.FedMessage* value) on its way to the other server.
	Queue(kind string, ch *models.Channel, msg *models.Message)
}

// PushSink is told about every new message so members who are offline can be woken by push (see internal/push). It
// must not block: the hub calls it on the message path.
type PushSink interface {
	MessageCreated(msg *models.Message)
}

// Hub manages all active WebSocket connections and broadcasts messages.
type Hub struct {
	mu      sync.RWMutex
	clients map[string][]*Client // key: userID, value: slice of active connections

	whisperMu       sync.RWMutex
	whisperSessions map[string]*WhisperSession // key: session_id

	store    *store.Store
	sessions *auth.SessionStore
	kek      []byte

	rtc RTCSignalHandler
	// bots, when set, is told about messages and membership changes so bots receive them (set once before serving).
	bots BotSink
	// push, when set, wakes offline members' devices for new messages (set once before serving).
	push PushSink
	// federation, when set, is told about direct messages with users of other servers (set once before serving).
	federation Federation
	// voiceMode is the configured calling engine; "raw_udp" makes the hello event advertise the encrypted UDP media
	// capability instead of inferring the engine from whether rtc is set (the UDP media router is also an RTCSignalHandler).
	voiceMode string
	// whisperEnabled reports the live Whisper switch; nil means on (set once before serving).
	whisperEnabled func() bool
	// extraCapabilities lists further live capabilities for the hello event (set once before serving).
	extraCapabilities func() []string

	// background counts connection work that still reads the store (the handler goroutine and the channel-key
	// push). Close waits for it, so shutting down never closes the database underneath a live connection.
	background sync.WaitGroup

	isDev          bool
	originPatterns []string

	// minClientVersion is advertised in the hello event; set once at startup, before connections are served.
	minClientVersion string

	broadcast chan *envelope
	closed    bool

	// typingLast is when each (user, channel) last had a typing event relayed; see typing.go.
	typingMu   sync.Mutex
	typingLast map[typingKey]time.Time

	// readSlots coalesces `read_update` events per (user, channel); see readupdate.go.
	readMu     sync.Mutex
	readSlots  map[typingKey]*readSlot
	readClosed bool

	// cluster is nil on a single server; see cluster.go.
	cluster       *cluster.Node
	stopHeartbeat chan struct{}
	heartbeatDone chan struct{}
}

// Client represents a connected WebSocket peer.
type Client struct {
	UserID   string
	Username string
	// SessionID is the public id of the session that opened this socket, so terminating that session can close it.
	SessionID  string
	RemoteAddr string
	conn       *websocket.Conn
	send       chan *envelope
	hub        *Hub
	// limiter throttles client-originated events so one connection cannot flood the hub.
	limiter *tokenBucket
	// lastWrite (Unix nanoseconds) and tooSlow serve flow control, see flow.go.
	lastWrite atomic.Int64
	tooSlow   atomic.Bool
}

// envelope wraps a wire message with routing metadata.
type envelope struct {
	channelID string
	senderID  string
	msg       *models.WSMessage
	// remote marks an event that came from another node: it is delivered here and not announced again.
	remote bool
}

// NewHub creates and starts a Hub. isDev relaxes WebSocket Origin
// verification for local development; in production, origin patterns are
// derived from frontendOrigin (a comma-separated list, same format as the
// HTTP CORS config) so the handshake only accepts the deployed frontend(s)
// as defense-in-depth against cross-site WebSocket hijacking.
func NewHub(s *store.Store, sessions *auth.SessionStore, kek []byte, isDev bool, frontendOrigin string) *Hub {
	h := &Hub{
		clients:         make(map[string][]*Client),
		whisperSessions: make(map[string]*WhisperSession),
		store:           s,
		sessions:        sessions,
		kek:             kek,
		isDev:           isDev,
		originPatterns:  append(originPatternsFrom(frontendOrigin), desktop.Origins...),
		broadcast:       make(chan *envelope, 256),
	}
	// A new message can bring an archived chat back for some of its members: tell their devices.
	s.SetChannelPrefsNotifier(func(uc *models.UserChannel) { h.BroadcastChannelPrefs(uc) })
	go h.run()
	return h
}

// SetMinClientVersion sets the minimum client version advertised in the hello event. Call before serving.
func (h *Hub) SetMinClientVersion(v string) {
	h.minClientVersion = v
}

// helloMessage builds the first event of every connection: the same version/capability block as GET
// /api/version, so a client can gate features and detect a mismatch without an extra request.
func (h *Hub) helloMessage() *models.WSMessage {
	payload, _ := json.Marshal(apistd.ServerInfo{
		Version:          version.Version,
		APIVersion:       apistd.APIVersion,
		MinClientVersion: h.minClientVersion,
		Capabilities:     h.capabilities(),
	})
	return &models.WSMessage{Type: "hello", Payload: payload}
}

// SetWhisperEnabled wires the live Whisper switch in (the admin setting). Without it Whisper is on. Call before serving.
func (h *Hub) SetWhisperEnabled(f func() bool) { h.whisperEnabled = f }

// WhisperEnabled reports whether Whisper is switched on right now.
func (h *Hub) WhisperEnabled() bool { return h.whisperEnabled == nil || h.whisperEnabled() }

// BroadcastCapabilities sends every connected client a fresh hello event, so a feature switch an admin just changed
// (Whisper) reaches open apps at once. Clients treat hello as the current capability list.
func (h *Hub) BroadcastCapabilities() {
	h.sendAll(h.helloMessage())
}

// capabilities lists what the hello event advertises.
func (h *Hub) capabilities() []string {
	caps := h.callCapabilities()
	if !h.WhisperEnabled() {
		caps = apistd.WithoutCapability(caps, apistd.CapWhisper)
	}
	if h.federation != nil && h.federation.Enabled() {
		caps = append(caps, apistd.CapFederation)
	}
	if h.extraCapabilities != nil {
		caps = append(caps, h.extraCapabilities()...)
	}
	return caps
}

// SetExtraCapabilities wires in capabilities that depend on live admin settings (uploaded bots), so the hello event
// matches GET /api/version. Call before serving.
func (h *Hub) SetExtraCapabilities(f func() []string) { h.extraCapabilities = f }

// callCapabilities lists what the hello event advertises for the configured calling engine.
func (h *Hub) callCapabilities() []string {
	if h.voiceMode == "raw_udp" {
		return apistd.CapabilitiesForMode(h.voiceMode)
	}
	return apistd.Capabilities(h.rtc != nil)
}

// SetVoiceMode records the configured voice.mode so the hello event matches GET /api/version. Call before serving.
func (h *Hub) SetVoiceMode(mode string) {
	h.voiceMode = mode
}

// SetFederation wires the federation service in after construction. Call before serving.
func (h *Hub) SetFederation(f Federation) { h.federation = f }

// SetPushSink wires the push dispatcher in after construction. Call before serving.
func (h *Hub) SetPushSink(p PushSink) { h.push = p }

// notifyPush hands a new message to the push dispatcher, if there is one.
func (h *Hub) notifyPush(msg *models.Message) {
	if h.push != nil {
		h.push.MessageCreated(msg)
	}
}

// SetBotSink wires the bot event dispatcher in after construction. Call before serving.
func (h *Hub) SetBotSink(b BotSink) { h.bots = b }

// PublishMessage broadcasts a message created or changed outside a user's socket (a bot posting over REST) to the
// members of its channel as eventType ("message" or "message_update"). Bots are told by the caller.
func (h *Hub) PublishMessage(eventType string, msg *models.Message) {
	payload, _ := json.Marshal(msg)
	h.enqueue(&envelope{channelID: msg.ChannelID, senderID: msg.SenderID, msg: &models.WSMessage{Type: eventType, Payload: payload}})
	if eventType == "message" {
		h.notifyPush(msg)
	}
}

// PublishChannelEvent broadcasts an arbitrary JSON event to every member of the channel.
func (h *Hub) PublishChannelEvent(channelID, eventType string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.enqueue(&envelope{channelID: channelID, msg: &models.WSMessage{Type: eventType, Payload: raw}})
}

// SetRTCManager wires the WebRTC group-calling SFU in after construction.
func (h *Hub) SetRTCManager(r RTCSignalHandler) {
	h.rtc = r
}

// originPatternsFrom converts a comma-separated list of origins (e.g.
// "https://chat.example.com,https://admin.example.com") into the
// scheme://host patterns expected by websocket.AcceptOptions.OriginPatterns.
func originPatternsFrom(frontendOrigin string) []string {
	var patterns []string
	for _, o := range strings.Split(frontendOrigin, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			patterns = append(patterns, u.Scheme+"://"+u.Host)
		} else {
			patterns = append(patterns, o)
		}
	}
	return patterns
}

// beginBackground registers one unit of work that Close must wait for. It reports false once the hub is
// closed, in which case the caller must not start the work. Add happens under the same lock that sets the
// closed flag, so it can never race with the Wait in Close.
func (h *Hub) beginBackground() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.background.Add(1)
	return true
}

// goBackground runs fn in a goroutine that Close waits for; it does nothing once the hub is closed.
func (h *Hub) goBackground(fn func()) {
	if !h.beginBackground() {
		return
	}
	go func() {
		defer h.background.Done()
		fn()
	}()
}

// ConnectionCount returns the number of open WebSocket connections (a user with two devices counts twice).
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	n := 0
	for _, list := range h.clients {
		n += len(list)
	}
	return n
}

// Close gracefully disconnects all active WebSocket clients and waits for their teardown, so the caller can
// close the database right after it returns.
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	var allClients []*Client
	for _, clientList := range h.clients {
		allClients = append(allClients, clientList...)
	}
	h.clients = make(map[string][]*Client)
	h.mu.Unlock()
	h.stopReadUpdates()

	// Close waits up to 5 s for each peer's close frame, so close them side by side: shutdown costs one wait, not
	// one per connection.
	var closing sync.WaitGroup
	for _, c := range allClients {
		closing.Add(1)
		go func() {
			defer closing.Done()
			_ = c.conn.Close(websocket.StatusGoingAway, "server shutting down")
		}()
	}
	closing.Wait()
	h.background.Wait()
	h.leaveCluster()
}

// DisconnectAllExcept closes every WebSocket except those of keepUserID. The
// admin "reset server" action uses it so removed accounts cannot keep a live
// connection after their data and sessions are gone.
func (h *Hub) DisconnectAllExcept(keepUserID string) {
	h.publish(hubOp{Op: opDisconnectAll, ID: keepUserID})
	h.disconnectLocalExcept(keepUserID)
}

func (h *Hub) disconnectLocalExcept(keepUserID string) {
	h.mu.Lock()
	var drop []*Client
	for uid, list := range h.clients {
		if uid == keepUserID {
			continue
		}
		drop = append(drop, list...)
		delete(h.clients, uid)
	}
	h.mu.Unlock()
	for _, c := range drop {
		_ = c.conn.Close(websocket.StatusPolicyViolation, "server reset")
	}
}

// DisconnectSession closes every WebSocket opened by the session with the given public id, used when the user
// terminates a device or a password change revokes it.
func (h *Hub) DisconnectSession(sessionID string) {
	h.publish(hubOp{Op: opDisconnectSession, ID: sessionID})
	h.disconnectLocalSession(sessionID)
}

func (h *Hub) disconnectLocalSession(sessionID string) {
	h.mu.Lock()
	var drop []*Client
	for uid, list := range h.clients {
		kept := list[:0]
		for _, c := range list {
			if c.SessionID == sessionID {
				drop = append(drop, c)
			} else {
				kept = append(kept, c)
			}
		}
		if len(kept) == 0 {
			delete(h.clients, uid)
		} else {
			h.clients[uid] = kept
		}
	}
	h.mu.Unlock()
	for _, c := range drop {
		// Close waits for the peer's close frame (up to 5 s); doing it inline would stall the sign-out request
		// of an unresponsive client.
		go func(c *Client) { _ = c.conn.Close(websocket.StatusPolicyViolation, "session terminated") }(c)
	}
}

// run is the Hub's main event loop — dispatches inbound envelopes to the
// correct channel members, one at a time and in the order they were
// submitted. This guarantees clients observe messages, edits, and deletes
// for a given channel in the order they were sent — fanning each envelope
// out in its own goroutine (as before) let goroutine scheduling and
// per-envelope DB latency reorder deliveries, so a fast edit could reach
// clients before the original message.
func (h *Hub) run() {
	for env := range h.broadcast {
		h.dispatch(env)
	}
}

// dispatch delivers one envelope to every member of its channel.
func (h *Hub) dispatch(e *envelope) {
	if !e.remote {
		// Announced from the dispatcher goroutine, so other nodes see a channel's events in the same order.
		h.publish(hubOp{Op: opChannel, Channel: e.channelID, Sender: e.senderID, Msg: e.msg})
	}
	members, err := h.store.GetChannelMembers(e.channelID)
	if err != nil {
		logger.Warnf("ws: dropping envelope for channel %s: failed to load members: %v", e.channelID, err)
		return
	}
	h.pace(members)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, m := range members {
		for _, c := range h.clients[m.UserID] {
			c.deliver(e)
		}
	}
}

// ServeHTTP upgrades an HTTP request to a WebSocket connection.
// Authentication is via the `cove_session` cookie, an Authorization
// header, or (for the Wails desktop client, whose webview doesn't reliably
// persist httpOnly cookies) a `cove-token.<token>` WebSocket subprotocol.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, _, err := auth.ResolveToken(r)
	if err != nil {
		apistd.WriteError(w, http.StatusUnauthorized, apistd.CodeUnauthorized, "unauthorized", nil)
		return
	}
	session, err := h.sessions.Validate(token)
	if err != nil {
		apistd.WriteError(w, http.StatusUnauthorized, apistd.CodeUnauthorized, "unauthorized", nil)
		return
	}

	opts := &websocket.AcceptOptions{}
	if h.isDev {
		// Allow any origin in development, where the frontend often runs on
		// an arbitrary local port not known ahead of time.
		opts.InsecureSkipVerify = true
	} else {
		opts.OriginPatterns = h.originPatterns
	}
	if proto, ok := auth.WSSubprotocol(r); ok {
		// Per RFC 6455, the server must echo back a subprotocol the client
		// offered for the connection to be accepted.
		opts.Subprotocols = []string{proto}
	}

	conn, err := websocket.Accept(w, r, opts)
	if err != nil {
		logger.Warnf("ws: upgrade failed for user %s: %v", session.UserID, err)
		return
	}
	// Track this connection until its teardown (which still uses the store) has finished.
	if !h.beginBackground() {
		_ = conn.Close(websocket.StatusGoingAway, "server shutting down")
		return
	}
	defer h.background.Done()
	// Set a generous read limit for encrypted file/voice payloads (20 MB).
	conn.SetReadLimit(20 << 20)

	client := &Client{
		UserID:     session.UserID,
		Username:   session.Username,
		SessionID:  session.ID,
		RemoteAddr: r.RemoteAddr,
		conn:       conn,
		send:       make(chan *envelope, sendBuffer),
		hub:        h,
		limiter:    newTokenBucket(clientEventsPerSecond, clientEventBurst),
	}
	h.register(client)
	// The upgrade response reaches the peer before the client is registered, so a session terminated in between was
	// not found by DisconnectSession. Termination deletes the session before disconnecting, so checking again now
	// that the client is registered leaves no gap: either the disconnect sees the client or this check sees the end.
	if _, err := h.sessions.Validate(token); err != nil {
		h.unregister(client)
		_ = conn.Close(websocket.StatusPolicyViolation, "session terminated")
		return
	}
	if h.cluster != nil {
		_ = h.setPresence(session.UserID)
	}
	// Queued before the pumps start (the buffer is empty), so hello is always the first frame the client sees.
	client.send <- &envelope{msg: h.helloMessage()}

	// The write pump starts now, before the presence bookkeeping below (database writes and a broadcast): hello and the
	// channel keys must not wait for it. Anything queued meanwhile is written in order, after hello.
	go client.writePump(r.Context())

	h.announceOnline(session.UserID)

	// Replay any pending incoming whisper invitations for this user
	if h.WhisperEnabled() {
		h.ReplayPendingWhisperInvites(client)
	}

	// Synchronize active voice sessions for channels this user is a member of
	if h.rtc != nil {
		go func(targetUserID string) {
			rooms := h.rtc.ActiveRooms()
			for chID, participants := range rooms {
				if len(participants) == 0 {
					continue
				}
				if _, err := h.store.GetUserChannel(targetUserID, chID); err == nil {
					h.SendVoiceState(targetUserID, chID, participants)
				}
			}
		}(session.UserID)
	}

	// The read pump runs here and the write pump (started above) as its own goroutine, so slow network connections
	// don't block the Hub.
	client.readPump(r.Context())

	// Cleanup on disconnect
	h.unregister(client)

	if !h.connectedHere(session.UserID) && !h.dropPresence(session.UserID) {
		h.markOffline(session.UserID)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "goodbye")
}

// writePump handles outgoing messages from the Hub to the Client.
func (c *Client) writePump(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	var pinging atomic.Bool
	defer func() {
		ticker.Stop()
		_ = c.conn.Close(websocket.StatusAbnormalClosure, "write pump closed")
	}()

	// Push channel keys in background immediately
	c.hub.goBackground(func() { c.writeChannelKeys(ctx, c.hub.store, c.hub.kek) })

	for {
		select {
		case <-ctx.Done():
			return
		case env, ok := <-c.send:
			if !ok {
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := wsjson.Write(writeCtx, c.conn, env.msg)
			cancel()
			if err != nil {
				return
			}
			c.lastWrite.Store(time.Now().UnixNano())
		case <-ticker.C:
			// A revoked or expired session must not keep a live socket: the token is never sent again after the
			// handshake, so this is the only place the server can notice.
			if !c.hub.sessions.Alive(c.SessionID) {
				_ = c.conn.Close(websocket.StatusPolicyViolation, "session ended")
				return
			}
			// Heartbeat
			if !pinging.CompareAndSwap(false, true) {
				continue
			}
			go func() {
				defer pinging.Store(false)
				pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
				defer cancel()
				if err := c.conn.Ping(pingCtx); err != nil {
					_ = c.conn.Close(websocket.StatusPolicyViolation, "no answer to ping")
				}
			}()
		}
	}
}

// readPump handles incoming messages from the Client to the Hub.
func (c *Client) readPump(ctx context.Context) {
	defer func() {
		_ = c.conn.Close(websocket.StatusAbnormalClosure, "read pump closed")
	}()

	for {
		var raw models.WSMessage
		if err := wsjson.Read(ctx, c.conn, &raw); err != nil {
			break
		}
		// Over the allowance the event waits, and with it everything the client sends after it.
		if c.limiter != nil {
			if wait := c.limiter.take(); wait > 0 {
				select {
				case <-time.After(wait):
				case <-ctx.Done():
					return
				}
			}
		}
		if err := c.handleMessage(ctx, &raw); err != nil {
			logger.Warnf("ws: handle error for %s: %v", c.UserID, err)
		}
	}
}

// connectedHere reports whether the user has a socket on this node.
func (h *Hub) connectedHere(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// markOffline records and announces that a user has no connection left.
func (h *Hub) markOffline(userID string) {
	_ = h.store.SetPresence(userID, "offline")
	if u, err := h.store.GetUser(userID); err == nil {
		if u.StatusPreference == "auto" || u.StatusPreference == "" {
			_ = h.store.UpdateUserStatus(userID, "offline")
		}
	}
	h.BroadcastPresence(userID, "offline")
}

// announceOnline records and announces the presence of a connected user.
func (h *Hub) announceOnline(userID string) {
	status, isAuto := "online", true
	if u, err := h.store.GetUser(userID); err == nil {
		status, isAuto = effectiveStatus(u)
	}

	_ = h.store.SetPresence(userID, status)
	if isAuto {
		_ = h.store.UpdateUserStatus(userID, status)
	}

	if status != "offline" {
		h.BroadcastPresence(userID, status)
	}
}

// deliverUsers queues env on every socket this node holds for the users, and reports whether there was one.
func (h *Hub) deliverUsers(userIDs []string, env *envelope) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	found := false
	for _, uid := range userIDs {
		for _, c := range h.clients[uid] {
			found = true
			c.deliver(env)
		}
	}
	return found
}

// deliverAll queues env on every socket of this node. It carries presence, which the next change supersedes, so a
// full queue skips it.
func (h *Hub) deliverAll(env *envelope) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, clients := range h.clients {
		for _, c := range clients {
			select {
			case c.send <- env:
			default:
			}
		}
	}
}

// sendUsers delivers msg to the users' sockets on every node.
func (h *Hub) sendUsers(userIDs []string, msg *models.WSMessage) {
	h.deliverUsers(userIDs, &envelope{msg: msg})
	h.publish(hubOp{Op: opUsers, Users: userIDs, Msg: msg})
}

// sendAll delivers msg to every socket on every node.
func (h *Hub) sendAll(msg *models.WSMessage) {
	h.deliverAll(&envelope{msg: msg})
	h.publish(hubOp{Op: opAll, Msg: msg})
}

// channelKeyMessage builds the event carrying a channel's AES key.
func (h *Hub) channelKeyMessage(ch *models.Channel) (*models.WSMessage, bool) {
	rawKey, err := h.store.DecryptChannelKey(ch, h.kek)
	if err != nil {
		logger.Errorf("ws: cannot decrypt key for channel %s: %v", ch.ID, err)
		return nil, false
	}
	payload, _ := json.Marshal(map[string]any{
		"channel_id": ch.ID,
		"aes_key":    rawKey,
	})
	return &models.WSMessage{Type: "channel_key", Payload: payload}, true
}

// deliverChannelKey sends the key of a channel to the users' sockets on this node. Each node reads the key from the
// database itself: keys never cross the bus.
func (h *Hub) deliverChannelKey(channelID string, userIDs []string) {
	if h.cluster != nil && !h.anyConnectedHere(userIDs) {
		return
	}
	ch, err := h.store.GetChannel(channelID)
	if err != nil {
		return
	}
	if msg, ok := h.channelKeyMessage(ch); ok {
		h.deliverUsers(userIDs, &envelope{msg: msg})
	}
}

func (h *Hub) anyConnectedHere(userIDs []string) bool {
	for _, id := range userIDs {
		if h.connectedHere(id) {
			return true
		}
	}
	return false
}

// BroadcastChannelCreated hands the new channel's key to its connected members.
func (h *Hub) BroadcastChannelCreated(ch *models.Channel) {
	msg, ok := h.channelKeyMessage(ch)
	if !ok {
		return
	}
	members, err := h.store.GetChannelMembers(ch.ID)
	if err != nil {
		return
	}
	userIDs := make([]string, 0, len(members))
	for _, m := range members {
		userIDs = append(userIDs, m.UserID)
	}
	h.deliverUsers(userIDs, &envelope{msg: msg})
	h.publish(hubOp{Op: opChannelKey, Channel: ch.ID, Users: userIDs})
}

// SendChannelKey pushes a specific channel's AES key to a specific user.
func (h *Hub) SendChannelKey(channelID, userID string) {
	ch, err := h.store.GetChannel(channelID)
	if err != nil {
		return
	}
	msg, ok := h.channelKeyMessage(ch)
	if !ok {
		return
	}
	h.deliverUsers([]string{userID}, &envelope{msg: msg})
	h.publish(hubOp{Op: opChannelKey, Channel: channelID, Users: []string{userID}})
}

// BroadcastPresence notifies all connected clients of a user's status change.
func (h *Hub) BroadcastPresence(userID, status string) {
	payload, _ := json.Marshal(map[string]string{
		"user_id": userID,
		"status":  status,
	})
	h.sendAll(&models.WSMessage{Type: "presence", Payload: payload})
}

// BroadcastMessage fans out an already-persisted message (for example one authored by the Cove system account)
// to every member of its channel, exactly like a message sent by a client.
func (h *Hub) BroadcastMessage(msg *models.Message) {
	payload, _ := json.Marshal(msg)
	h.enqueue(&envelope{
		channelID: msg.ChannelID,
		senderID:  msg.SenderID,
		msg:       &models.WSMessage{Type: "message", Payload: payload},
	})
}

// broadcastEnqueueTimeout bounds how long a producer waits for room in the broadcast queue. The queue is drained
// by one dispatcher goroutine, and waiting here is what slows senders down when it cannot keep up (see flow.go). The
// bound only keeps a stuck dispatcher from holding every handler (and REST request) for ever.
const broadcastEnqueueTimeout = 10 * time.Second

// enqueue hands an envelope to the dispatcher in order, waiting at most broadcastEnqueueTimeout. It reports false
// (and logs) when the envelope was dropped because the queue stayed full or the hub is closed.
func (h *Hub) enqueue(e *envelope) bool {
	select {
	case h.broadcast <- e:
		return true
	default:
	}
	timer := time.NewTimer(broadcastEnqueueTimeout)
	defer timer.Stop()
	select {
	case h.broadcast <- e:
		return true
	case <-timer.C:
		logger.Warnf("ws: broadcast queue full, dropping %q envelope for channel %s", e.msg.Type, e.channelID)
		return false
	}
}

// BroadcastMemberJoined notifies channel members that a new user has joined,
// and ensures the new member receives the channel's AES key.
func (h *Hub) BroadcastMemberJoined(channelID string, userID string) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"user_id":    userID,
		"type":       "member_joined",
	})
	msg := &models.WSMessage{Type: "channel_update", Payload: payload}
	h.enqueue(&envelope{channelID: channelID, msg: msg})
	if h.bots != nil {
		h.bots.EmitMember("member_join", channelID, userID)
	}

	// Also send the AES key to the joining user immediately.
	h.SendChannelKey(channelID, userID)
}

// BroadcastMemberLeft notifies channel members that a user has left or been kicked.
func (h *Hub) BroadcastMemberLeft(channelID string, userID string) {
	// Someone who left or was kicked must not stay in the channel's call (both call engines implement this).
	if h.rtc != nil {
		h.rtc.RemoveUserFromChannel(userID, channelID)
	}
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"user_id":    userID,
		"type":       "member_left",
	})
	msg := &models.WSMessage{Type: "channel_update", Payload: payload}
	// Broadcast to remaining members
	h.enqueue(&envelope{channelID: channelID, msg: msg})
	if h.bots != nil {
		h.bots.EmitMember("member_leave", channelID, userID)
	}

	// Also send targeted notification to the user who left/was kicked
	// so their UI can react (e.g. remove channel from sidebar)
	kickPayload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"type":       "kicked",
	})
	h.sendUsers([]string{userID}, &models.WSMessage{Type: "channel_update", Payload: kickPayload})
}

// BroadcastMemberRoleUpdated notifies all members that a user's role has changed.
// This is important for the affected user to gain/lose permissions in real-time.
func (h *Hub) BroadcastMemberRoleUpdated(channelID string, userID string, role int) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"user_id":    userID,
		"role":       role,
		"type":       "role_updated",
	})
	msg := &models.WSMessage{Type: "channel_update", Payload: payload}
	// Broadcast to everyone in the channel
	h.enqueue(&envelope{channelID: channelID, msg: msg})

	// Also send targeted notification to the user who was updated
	h.sendUsers([]string{userID}, msg)
}

// BroadcastChannelUpdated notifies all members that channel settings (like Name, Description, AvatarID) have changed.
func (h *Hub) BroadcastChannelUpdated(ch *models.Channel) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id":  ch.ID,
		"name":        ch.Name,
		"description": ch.Description,
		"avatar_id":   ch.AvatarID,
		"is_private":  ch.IsPrivate,
		// Whether plain members can pin messages: clients show or hide Pin accordingly.
		"members_can_pin": ch.MembersCanPin,
		// Slow mode in seconds (0 = off): clients show the hint and countdown in the composer.
		"slow_mode_seconds": ch.SlowModeSeconds,
		"type":            "settings_updated",
	})
	msg := &models.WSMessage{Type: "channel_update", Payload: payload}
	h.enqueue(&envelope{channelID: ch.ID, msg: msg})
}

// BroadcastChannelPrefs tells every device of the membership's user (and only them: the preferences are private to the
// account) the new mute, pin and archive state of the chat, as a `channel_prefs` event.
func (h *Hub) BroadcastChannelPrefs(uc *models.UserChannel) {
	payload, _ := json.Marshal(uc.Prefs(time.Now()))
	h.sendUsers([]string{uc.UserID}, &models.WSMessage{Type: "channel_prefs", Payload: payload})
}

// BroadcastChannelDeleted notifies specified users (or channel members) that a channel has been deleted or cleared.
func (h *Hub) BroadcastChannelDeleted(channelID string, targetUserIDs []string) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
	})
	h.sendUsers(targetUserIDs, &models.WSMessage{Type: "channel_delete", Payload: payload})
}

// BroadcastRelationshipUpdate notifies a specific user of a relationship change.
func (h *Hub) BroadcastRelationshipUpdate(targetUserID string, rel *models.Relationship) {
	payload, _ := json.Marshal(rel)
	h.sendUsers([]string{targetUserID}, &models.WSMessage{Type: "relationship_update", Payload: payload})
}

// BroadcastVideoReady notifies channel members that an uploaded video is processed and ready.
func (h *Hub) BroadcastVideoReady(fileID string, channelID string) {
	payload, _ := json.Marshal(map[string]any{
		"file_id":    fileID,
		"channel_id": channelID,
		"status":     "ready",
	})
	msg := &models.WSMessage{Type: "video_ready", Payload: payload}
	if channelID != "" {
		h.enqueue(&envelope{channelID: channelID, msg: msg})
	} else {
		// Broadcast to all clients if not channel-specific
		h.sendAll(msg)
	}
}

// BroadcastVoiceState notifies channel members of who is currently in the voice session.
func (h *Hub) BroadcastVoiceState(channelID string, activeUsers []string) {
	if activeUsers == nil {
		activeUsers = []string{}
	}
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"users":      activeUsers,
	})
	msg := &models.WSMessage{Type: "voice_update", Payload: payload}
	h.enqueue(&envelope{channelID: channelID, msg: msg})
}

// SendVoiceState notifies a specific user of who is currently in the voice session.
func (h *Hub) SendVoiceState(userID string, channelID string, activeUsers []string) {
	if activeUsers == nil {
		activeUsers = []string{}
	}
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"users":      activeUsers,
	})
	h.sendUsers([]string{userID}, &models.WSMessage{Type: "voice_update", Payload: payload})
}

// maxPendingWhisperPerUser caps how many not-yet-accepted whisper invitations one user may have outstanding. Pending
// invites live in RAM only (whisper plaintext/keys are never persisted), so without a cap a single connection could
// grow the map without bound.
const maxPendingWhisperPerUser = 20

// pendingWhisperTTL is how long an unanswered invitation is held; it matches the cleanup in ReplayPendingWhisperInvites.
const pendingWhisperTTL = 30 * time.Minute

// Errors returned by RegisterWhisperSession.
var (
	// ErrWhisperSessionExists means the session id is already taken by another (or the same) session.
	ErrWhisperSessionExists = errors.New("whisper session id already in use")
	// ErrWhisperTooManyPending means the initiator has too many unanswered invitations.
	ErrWhisperTooManyPending = errors.New("too many pending whisper invitations")
)

// RegisterWhisperSession stores an active in-memory whisper session. It never replaces an existing session: ids are
// chosen by clients, so overwriting would let anyone hijack another pair's session by guessing or reusing its id.
func (h *Hub) RegisterWhisperSession(sess *WhisperSession) error {
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	if _, exists := h.whisperSessions[sess.ID]; exists {
		return ErrWhisperSessionExists
	}
	pending := 0
	now := time.Now().UTC()
	for _, s := range h.whisperSessions {
		if s.InitiatorID == sess.InitiatorID && s.Pending && now.Sub(s.CreatedAt) <= pendingWhisperTTL {
			pending++
		}
	}
	if pending >= maxPendingWhisperPerUser {
		return ErrWhisperTooManyPending
	}
	h.whisperSessions[sess.ID] = sess
	cp := *sess
	h.publish(hubOp{Op: opWhisperPut, Whisper: &cp})
	return nil
}

// GetWhisperSession returns a snapshot of an active whisper session. It is a copy so callers never read fields the
// hub mutates under whisperMu.
func (h *Hub) GetWhisperSession(id string) (*WhisperSession, bool) {
	h.whisperMu.RLock()
	defer h.whisperMu.RUnlock()
	sess, ok := h.whisperSessions[id]
	if !ok {
		return nil, false
	}
	cp := *sess
	return &cp, true
}

// AcceptWhisperSession marks a pending session as established when userID is its target and returns a snapshot. The
// Pending flag is written under whisperMu because CleanupUserWhisperSessions and ReplayPendingWhisperInvites read it
// concurrently.
func (h *Hub) AcceptWhisperSession(id, userID string) (*WhisperSession, bool) {
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	sess, ok := h.whisperSessions[id]
	if !ok || sess.TargetID != userID {
		return nil, false
	}
	sess.Pending = false
	cp := *sess
	h.publish(hubOp{Op: opWhisperPut, Whisper: &cp})
	return &cp, true
}

// RemoveWhisperSession deletes a whisper session from RAM regardless of who asks; use RemoveWhisperSessionBy for
// requests that originate from a client.
func (h *Hub) RemoveWhisperSession(id string) *WhisperSession {
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	sess, ok := h.whisperSessions[id]
	if ok {
		h.deleteWhisperLocked(id)
	}
	return sess
}

// RemoveWhisperSessionBy deletes the session only when userID is its initiator or target, and returns nil otherwise
// (also when it does not exist), so a caller cannot tell the two cases apart.
func (h *Hub) RemoveWhisperSessionBy(id, userID string) *WhisperSession {
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	sess, ok := h.whisperSessions[id]
	if !ok || (sess.InitiatorID != userID && sess.TargetID != userID) {
		return nil
	}
	h.deleteWhisperLocked(id)
	return sess
}

// CleanupUserWhisperSessions removes all sessions involving the user and returns them.
// Pending invitations are NOT deleted when the target disconnects, preserving them for when the target reconnects/logs in.
func (h *Hub) CleanupUserWhisperSessions(userID string) []*WhisperSession {
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	var closed []*WhisperSession
	for id, sess := range h.whisperSessions {
		if sess.InitiatorID == userID {
			// Initiator disconnected; their ephemeral private key is destroyed in client memory
			closed = append(closed, sess)
			h.deleteWhisperLocked(id)
		} else if sess.TargetID == userID && !sess.Pending {
			// Target disconnected from an already established session
			closed = append(closed, sess)
			h.deleteWhisperLocked(id)
		}
	}
	return closed
}

// ReplayPendingWhisperInvites delivers pending whisper invitations to a newly connected client.
func (h *Hub) ReplayPendingWhisperInvites(c *Client) {
	h.whisperMu.Lock()
	var pending []WhisperSession
	now := time.Now().UTC()
	for id, sess := range h.whisperSessions {
		if sess.Pending && now.Sub(sess.CreatedAt) > pendingWhisperTTL {
			h.deleteWhisperLocked(id)
			continue
		}
		if sess.Pending && sess.TargetID == c.UserID {
			pending = append(pending, *sess)
		}
	}
	h.whisperMu.Unlock()

	// Presence is looked up outside the lock: with several nodes it is a network call.
	var toDeliver []WhisperSession
	for _, sess := range pending {
		if h.IsUserOnline(sess.InitiatorID) {
			toDeliver = append(toDeliver, sess)
		} else {
			h.RemoveWhisperSession(sess.ID)
		}
	}

	for _, sess := range toDeliver {
		relayedPayload, _ := json.Marshal(map[string]any{
			"session_id":         sess.ID,
			"initiator_id":       sess.InitiatorID,
			"initiator_username": sess.InitiatorUsername,
			"pub_key":            sess.PubKey,
			"expiry_mode":        sess.ExpiryMode,
		})
		msg := &models.WSMessage{
			Type:    "whisper_init",
			Payload: relayedPayload,
		}
		select {
		case c.send <- &envelope{msg: msg}:
		default:
		}
	}
}

// deleteWhisperLocked removes a whisper session here and on the other nodes; the caller holds whisperMu.
func (h *Hub) deleteWhisperLocked(id string) {
	delete(h.whisperSessions, id)
	h.publish(hubOp{Op: opWhisperDel, ID: id})
}

// IsUserOnline returns true if the user has at least one active connection, on this node or another.
func (h *Hub) IsUserOnline(userID string) bool {
	return h.connectedHere(userID) || h.onlineElsewhere(userID)
}

// SendToUser dispatches a WSMessage to all active connections for a given user, on whichever nodes they are, and
// reports whether there is one.
func (h *Hub) SendToUser(userID string, msg *models.WSMessage) bool {
	local := h.deliverUsers([]string{userID}, &envelope{msg: msg})
	if !h.onlineElsewhere(userID) {
		return local
	}
	h.publish(hubOp{Op: opUsers, Users: []string{userID}, Msg: msg})
	return true
}

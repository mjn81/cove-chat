// Package calls pins each channel's call to one node of a cluster. The media of a call stays on that node; the
// signalling of users connected elsewhere is relayed to it over the bus, and its answers reach them through the hub
// like any other event. Clients see no difference: the addresses and credentials they receive are the owning node's.
//
// Ownership is a lease in Redis per channel, renewed while the room exists. If the owner dies the lease expires and
// the next join picks a new owner. While Redis is unreachable a node keeps the calls it already hosts and refuses to
// start others, so a channel's call is never split in two.
package calls

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"cove/backend/internal/cluster"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// Engine is a call engine on this node (*rtc.Manager or *mediarouter.Router).
type Engine interface {
	HandleSignal(userID, username, msgType string, payload json.RawMessage) error
	RemoveUser(userID string)
	RemoveUserFromChannel(userID, channelID string)
	ActiveRooms() map[string][]string
}

// Notifier reaches users and channels on every node (*ws.Hub).
type Notifier interface {
	SendToUser(userID string, msg *models.WSMessage) bool
	BroadcastVoiceState(channelID string, activeUsers []string)
}

const (
	topic = "calls"

	msgJoin  = "call_join"
	msgLeave = "call_leave"
	msgError = "call_error"

	opSignal       = "signal"        // a user's signalling message for the owning node
	opRemoveUser   = "remove_user"   // end the user's call, wherever it is
	opRemoveMember = "remove_member" // end the user's call if it is in the channel

	// maxHops stops a join from travelling between nodes that disagree about who owns a channel.
	maxHops = 2

	keyRooms      = "calls"      // set of channels with a call somewhere
	keyMediaNodes = "medianodes" // nodes that may host calls

	signalQueue = 1024

	errUnavailable = "Calls are temporarily unavailable"
	errNoMediaNode = "No server can host this call right now"
	errMoved       = "The call moved to another server. Join it again."
)

func leaseKey(channelID string) string { return "call:" + channelID }
func voiceKey(channelID string) string { return "voice:" + channelID }

type message struct {
	Op       string          `json:"op"`
	User     string          `json:"u,omitempty"`
	Username string          `json:"n,omitempty"`
	Type     string          `json:"t,omitempty"`
	Channel  string          `json:"c,omitempty"`
	Payload  json.RawMessage `json:"p,omitempty"`
	Except   string          `json:"x,omitempty"` // a node that must ignore this broadcast
	Hops     int             `json:"h,omitempty"`
}

// Router is the hub's call handler in a cluster. It implements the same interface as the engines.
type Router struct {
	node   *cluster.Node
	local  Engine // nil when this node hosts no media
	notify Notifier

	mu   sync.Mutex
	held map[string]time.Time // channels whose lease this node took, and when

	// syncMu keeps two goroutines from publishing the same room's state out of order.
	syncMu sync.Mutex

	inbox  chan message
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	once   sync.Once

	// raw_udp only: clients build the media address themselves, so a second media node is a misconfiguration.
	singleMediaNode bool
	warnedMedia     bool
}

// New joins the call routing of the cluster. local is the node's call engine, or nil when it hosts no media.
func New(n *cluster.Node, local Engine, notify Notifier) *Router {
	r := &Router{node: n, local: local, notify: notify, held: map[string]time.Time{}, inbox: make(chan message, signalQueue)}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	r.forgetOwnLeases()
	n.Subscribe(topic, r.onMessage)
	n.OnReconnect(r.refresh)
	r.refresh()
	r.wg.Add(2)
	go r.work()
	go r.renew()
	return r
}

// SingleMediaNode makes the router warn while more than one node hosts media. Use it in raw_udp mode, where clients
// send their media to the one address they know and calls pinned to a second node would fail.
func (r *Router) SingleMediaNode() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.singleMediaNode = true
}

func (r *Router) checkMediaNodes() {
	r.mu.Lock()
	check := r.singleMediaNode
	r.mu.Unlock()
	if !check {
		return
	}
	nodes, err := r.node.Fields(context.Background(), keyMediaNodes)
	if err != nil {
		return
	}
	// Only the renewal goroutine touches warnedMedia.
	if len(nodes) > 1 && !r.warnedMedia {
		logger.Errorf("calls: voice.mode = raw_udp allows one server with cluster.media = true, found %d: set it to false on all but the one the UDP port reaches", len(nodes))
	}
	r.warnedMedia = len(nodes) > 1
}

// forgetOwnLeases drops the leases a previous process under this node ID left behind: it hosts no call yet.
func (r *Router) forgetOwnLeases() {
	ctx := context.Background()
	channels, err := r.node.Members(ctx, keyRooms)
	if err != nil {
		return
	}
	for _, ch := range channels {
		_ = r.node.Forget(ctx, leaseKey(ch))
	}
}

// Close releases the calls this node hosts, so they can be started elsewhere at once. Call it before stopping the
// engine and the hub.
func (r *Router) Close() {
	r.once.Do(func() {
		r.cancel()
		r.wg.Wait()
		ctx := context.Background()
		_ = r.node.DeleteField(ctx, keyMediaNodes, r.node.NodeID())
		r.mu.Lock()
		channels := make([]string, 0, len(r.held))
		for ch := range r.held {
			channels = append(channels, ch)
		}
		r.mu.Unlock()
		for _, ch := range channels {
			r.release(ch)
			r.notify.BroadcastVoiceState(ch, nil)
		}
	})
}

// HandleSignal sends one signalling message of a user to the node that hosts the channel's call.
func (r *Router) HandleSignal(userID, username, msgType string, payload json.RawMessage) error {
	var body struct {
		ChannelID string `json:"channel_id"`
	}
	if err := json.Unmarshal(payload, &body); err != nil || body.ChannelID == "" {
		if r.local != nil {
			return r.local.HandleSignal(userID, username, msgType, payload) // the engine rejects it
		}
		return err
	}
	m := message{Op: opSignal, User: userID, Username: username, Type: msgType, Channel: body.ChannelID, Payload: payload}
	owner, err := r.ownerFor(msgType, body.ChannelID)
	if err != nil {
		if r.hosts(body.ChannelID) {
			return r.handleLocal(m)
		}
		r.sendError(userID, body.ChannelID, errUnavailable)
		return nil
	}
	if owner == "" {
		switch {
		case msgType == msgJoin:
			r.sendError(userID, body.ChannelID, errNoMediaNode)
		case r.local != nil && msgType != msgLeave:
			return r.handleLocal(m) // the engine answers that there is no such call
		}
		return nil
	}
	if msgType == msgJoin {
		// A user is in one call at a time; the owner handles that for its own rooms, the others need telling.
		r.publish(message{Op: opRemoveUser, User: userID, Except: owner})
		if owner != r.node.NodeID() && r.local != nil {
			r.local.RemoveUser(userID)
			r.syncAll()
		}
	}
	if owner == r.node.NodeID() {
		return r.handleLocal(m)
	}
	r.send(owner, m)
	return nil
}

// ownerFor returns the node that hosts, or for a join is to host, the channel's call; empty when there is none.
func (r *Router) ownerFor(msgType, channelID string) (string, error) {
	ctx := context.Background()
	if msgType == msgJoin && r.local != nil {
		owner, err := r.node.Acquire(ctx, leaseKey(channelID), r.node.TTL())
		if err == nil && owner == r.node.NodeID() {
			r.hold(channelID)
		}
		return owner, err
	}
	owner, ok, err := r.node.Owner(ctx, leaseKey(channelID))
	if err != nil || ok {
		return owner, err
	}
	if msgType != msgJoin {
		return "", nil
	}
	nodes, err := r.node.Fields(ctx, keyMediaNodes)
	if err != nil {
		return "", err
	}
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return "", nil
	}
	return ids[rand.IntN(len(ids))], nil // it takes the lease when the join arrives
}

// hosts reports whether this node has the channel's room right now.
func (r *Router) hosts(channelID string) bool {
	if r.local == nil {
		return false
	}
	_, ok := r.local.ActiveRooms()[channelID]
	return ok
}

func (r *Router) hold(channelID string) {
	r.mu.Lock()
	r.held[channelID] = time.Now()
	r.mu.Unlock()
}

func (r *Router) handleLocal(m message) error {
	err := r.local.HandleSignal(m.User, m.Username, m.Type, m.Payload)
	r.sync(m.Channel)
	return err
}

// RemoveUser ends the user's call on whichever node hosts it.
func (r *Router) RemoveUser(userID string) {
	if r.local != nil {
		r.local.RemoveUser(userID)
		r.syncAll()
	}
	r.publish(message{Op: opRemoveUser, User: userID})
}

// RemoveUserFromChannel ends the user's call if it is in the channel (they left or were removed).
func (r *Router) RemoveUserFromChannel(userID, channelID string) {
	if r.local != nil {
		r.local.RemoveUserFromChannel(userID, channelID)
		r.sync(channelID)
	}
	r.publish(message{Op: opRemoveMember, User: userID, Channel: channelID})
}

// ActiveRooms returns the calls of all nodes. During a Redis outage only this node's.
func (r *Router) ActiveRooms() map[string][]string {
	rooms := map[string][]string{}
	ctx := context.Background()
	channels, err := r.node.Members(ctx, keyRooms)
	if err == nil {
		for _, ch := range channels {
			v, ok, err := r.node.Get(ctx, voiceKey(ch))
			if err != nil {
				break
			}
			var users []string
			if ok && json.Unmarshal([]byte(v), &users) == nil && len(users) > 0 {
				rooms[ch] = users
			}
		}
	}
	if r.local != nil {
		for ch, users := range r.local.ActiveRooms() {
			rooms[ch] = users
		}
	}
	return rooms
}

func (r *Router) publish(m message) {
	if body, err := json.Marshal(m); err == nil {
		r.node.Publish(topic, body)
	}
}

func (r *Router) send(node string, m message) {
	if body, err := json.Marshal(m); err == nil {
		r.node.Send(node, topic, body)
	}
}

func (r *Router) sendError(userID, channelID, text string) {
	payload, _ := json.Marshal(map[string]string{"channel_id": channelID, "error": text})
	r.notify.SendToUser(userID, &models.WSMessage{Type: msgError, Payload: payload})
}

// onMessage runs on the bus reader, so the work is queued: negotiating a call must not hold up chat events.
func (r *Router) onMessage(msg cluster.Message) {
	var m message
	if err := json.Unmarshal(msg.Data, &m); err != nil {
		logger.Warnf("calls: malformed message from node %s", msg.From)
		return
	}
	if r.local == nil || m.Except == r.node.NodeID() {
		return
	}
	select {
	case r.inbox <- m:
	default:
		logger.Warnf("calls: signalling queue full, dropping a message from node %s", msg.From)
	}
}

// work handles relayed signalling one message at a time, in the order it arrived.
func (r *Router) work() {
	defer r.wg.Done()
	for {
		select {
		case <-r.ctx.Done():
			return
		case m := <-r.inbox:
			switch m.Op {
			case opSignal:
				r.relayed(m)
			case opRemoveUser:
				r.local.RemoveUser(m.User)
				r.syncAll()
			case opRemoveMember:
				r.local.RemoveUserFromChannel(m.User, m.Channel)
				r.sync(m.Channel)
			}
		}
	}
}

// relayed handles a signalling message another node sent here as the channel's owner.
func (r *Router) relayed(m message) {
	if m.Type == msgJoin {
		owner, err := r.node.Acquire(context.Background(), leaseKey(m.Channel), r.node.TTL())
		switch {
		case err != nil:
			if !r.hosts(m.Channel) {
				r.sendError(m.User, m.Channel, errUnavailable)
				return
			}
		case owner != r.node.NodeID():
			if m.Hops++; m.Hops <= maxHops {
				r.send(owner, m)
			} else {
				r.sendError(m.User, m.Channel, errUnavailable)
			}
			return
		default:
			r.hold(m.Channel)
		}
	}
	if err := r.handleLocal(m); err != nil {
		logger.Warnf("calls: signalling of user %s failed: %v", m.User, err)
	}
}

// sync publishes the state of one room this node holds: its participants for new connections to show. An empty room
// older than the grace period is released.
func (r *Router) sync(channelID string) {
	if r.local == nil {
		return
	}
	r.syncMu.Lock()
	defer r.syncMu.Unlock()
	users := r.local.ActiveRooms()[channelID]
	r.mu.Lock()
	taken, held := r.held[channelID]
	r.mu.Unlock()
	if !held && len(users) == 0 {
		return
	}
	ctx := context.Background()
	ttl := r.node.TTL()
	if len(users) == 0 {
		// A lease just taken has no room yet while the join is being negotiated.
		if v, ok, err := r.node.Get(ctx, voiceKey(channelID)); (err == nil && ok && v != "") || time.Since(taken) > ttl/3 {
			r.release(channelID)
		}
		return
	}
	owner, err := r.node.Acquire(ctx, leaseKey(channelID), ttl)
	if err != nil {
		return // keep the call; the lease is renewed when Redis returns
	}
	if owner != r.node.NodeID() {
		// Only after this node was cut off for longer than the lease: another node started the call meanwhile.
		logger.Warnf("calls: channel %s now belongs to node %s; ending the local room", channelID, owner)
		r.mu.Lock()
		delete(r.held, channelID)
		r.mu.Unlock()
		for _, u := range users {
			r.local.RemoveUserFromChannel(u, channelID)
			r.sendError(u, channelID, errMoved)
		}
		return
	}
	if !held {
		r.hold(channelID)
	}
	slices.Sort(users)
	body, _ := json.Marshal(users)
	_ = r.node.Set(ctx, voiceKey(channelID), string(body), ttl)
	_ = r.node.AddMember(ctx, keyRooms, channelID)
}

// release gives a channel up.
func (r *Router) release(channelID string) {
	ctx := context.Background()
	if err := r.node.Release(ctx, leaseKey(channelID)); err != nil {
		return // tried again on the next renewal; the lease expires anyway
	}
	r.mu.Lock()
	delete(r.held, channelID)
	r.mu.Unlock()
	if _, owned, err := r.node.Owner(ctx, leaseKey(channelID)); err == nil && !owned {
		_ = r.node.Delete(ctx, voiceKey(channelID))
		_ = r.node.RemoveMember(ctx, keyRooms, channelID)
	}
}

func (r *Router) syncAll() {
	if r.local == nil {
		return
	}
	channels := map[string]bool{}
	for ch := range r.local.ActiveRooms() {
		channels[ch] = true
	}
	r.mu.Lock()
	for ch := range r.held {
		channels[ch] = true
	}
	r.mu.Unlock()
	for ch := range channels {
		r.sync(ch)
	}
}

// refresh registers the node as able to host calls and renews what it hosts.
func (r *Router) refresh() {
	if r.local == nil {
		return
	}
	_ = r.node.PutField(context.Background(), keyMediaNodes, r.node.NodeID(), "up", r.node.TTL())
	r.syncAll()
}

func (r *Router) renew() {
	defer r.wg.Done()
	t := time.NewTicker(r.node.TTL() / 5)
	defer t.Stop()
	for {
		select {
		case <-r.ctx.Done():
			return
		case <-t.C:
			r.refresh()
			r.checkMediaNodes()
		}
	}
}

// SweepOrphans runs on the leader until ctx ends: a call whose owner died is cleared from everyone's view.
func (r *Router) SweepOrphans(ctx context.Context) {
	t := time.NewTicker(r.node.TTL() / 2)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		channels, err := r.node.Members(ctx, keyRooms)
		if err != nil {
			continue
		}
		for _, ch := range channels {
			_, owned, err := r.node.Owner(ctx, leaseKey(ch))
			if err != nil || owned {
				continue
			}
			_ = r.node.Delete(ctx, voiceKey(ch))
			_ = r.node.RemoveMember(ctx, keyRooms, ch)
			r.notify.BroadcastVoiceState(ch, nil)
		}
	}
}

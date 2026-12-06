package ws

import (
	"context"
	"encoding/json"
	"time"

	"cove/backend/internal/cluster"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// With several nodes each hub still holds only its own sockets. Whatever a hub delivers it also announces on the bus,
// and the other hubs deliver it to theirs; channel keys are the exception, which every node reads from the shared
// database itself so that no key crosses the bus. Presence is kept in Redis (one expiring entry per user and node).
// Whisper sessions are copied between the nodes over publish/subscribe only and are never stored in Redis.
//
// Every method here does nothing when the hub has no cluster.

const hubTopic = "hub"

// Operations carried on hubTopic.
const (
	opChannel           = "channel"        // an event for the members of a channel
	opAll               = "all"            // an event for every socket
	opUsers             = "users"          // an event for the sockets of some users
	opTyping            = "typing"         // a typing event for the other members of a channel
	opReadUpdate        = "read_update"    // a member's new last_read_at for the other members of a small chat
	opChannelKey        = "channel_key"   // send a channel's key to some users
	opDisconnectSession = "end_session"    // close the sockets of one session
	opDisconnectAll     = "end_all_except" // close every socket but one user's
	opWhisperPut        = "whisper_put"
	opWhisperDel        = "whisper_del"
	opWhisperSync       = "whisper_sync" // a node asks for the others' whisper sessions
)

type hubOp struct {
	Op      string            `json:"op"`
	Channel string            `json:"c,omitempty"`
	Sender  string            `json:"s,omitempty"`
	Users   []string          `json:"u,omitempty"`
	ID      string            `json:"id,omitempty"`
	Msg     *models.WSMessage `json:"m,omitempty"`
	Whisper *WhisperSession   `json:"w,omitempty"`
}

// Redis keys of the presence registry.
const (
	keyNodes      = "nodes"       // node id -> instance, expiring with the node
	keyKnownNodes = "nodes:known" // every node that has not been cleaned up yet
)

func presenceKey(userID string) string  { return "conn:" + userID }
func nodeUsersKey(nodeID string) string { return "nodeusers:" + nodeID }

// SetCluster connects the hub to the other nodes. Call once, before serving.
func (h *Hub) SetCluster(n *cluster.Node) {
	h.cluster = n
	n.Subscribe(hubTopic, h.onClusterMessage)
	// What a previous process under this node ID left behind is stale: nobody is connected to this one yet.
	h.cleanUpNode(context.Background(), n.NodeID())
	h.heartbeat()
	n.OnReconnect(h.resync)
	h.publish(hubOp{Op: opWhisperSync})

	h.stopHeartbeat = make(chan struct{})
	h.heartbeatDone = make(chan struct{})
	go func() {
		defer close(h.heartbeatDone)
		t := time.NewTicker(n.TTL() / 3)
		defer t.Stop()
		for {
			select {
			case <-h.stopHeartbeat:
				return
			case <-t.C:
				h.heartbeat()
			}
		}
	}()
}

// leaveCluster withdraws this node from the registry; called by Close once every socket is gone.
func (h *Hub) leaveCluster() {
	if h.cluster == nil || h.stopHeartbeat == nil {
		return
	}
	close(h.stopHeartbeat)
	<-h.heartbeatDone
	ctx := context.Background()
	id := h.cluster.NodeID()
	_ = h.cluster.DeleteField(ctx, keyNodes, id)
	_ = h.cluster.RemoveMember(ctx, keyKnownNodes, id)
	_ = h.cluster.Delete(ctx, nodeUsersKey(id))
	flushCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	h.cluster.Flush(flushCtx)
}

func (h *Hub) localUsers() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	users := make([]string, 0, len(h.clients))
	for id := range h.clients {
		users = append(users, id)
	}
	return users
}

// heartbeat renews this node's registration and the presence of its users.
func (h *Hub) heartbeat() {
	ctx := context.Background()
	n := h.cluster
	id, ttl := n.NodeID(), n.TTL()
	if err := n.PutField(ctx, keyNodes, id, "up", ttl); err != nil {
		return
	}
	_ = n.AddMember(ctx, keyKnownNodes, id)
	for _, u := range h.localUsers() {
		if err := h.setPresence(u); err != nil {
			return
		}
	}
}

func (h *Hub) setPresence(userID string) error {
	ctx := context.Background()
	n := h.cluster
	if err := n.PutField(ctx, presenceKey(userID), n.NodeID(), "1", n.TTL()); err != nil {
		return err
	}
	return n.AddMember(ctx, nodeUsersKey(n.NodeID()), userID)
}

// dropPresence withdraws this node's presence entry of a user with no socket here, and reports whether the user is
// still connected to another node.
func (h *Hub) dropPresence(userID string) (elsewhere bool) {
	if h.cluster == nil {
		return false
	}
	ctx := context.Background()
	id := h.cluster.NodeID()
	_ = h.cluster.DeleteField(ctx, presenceKey(userID), id)
	_ = h.cluster.RemoveMember(ctx, nodeUsersKey(id), userID)
	if h.connectedHere(userID) { // reconnected meanwhile
		_ = h.setPresence(userID)
	}
	return h.onlineElsewhere(userID)
}

// onlineElsewhere reports whether another node has a socket of the user. During a Redis outage it is false: this node
// then only knows its own sockets.
func (h *Hub) onlineElsewhere(userID string) bool {
	if h.cluster == nil {
		return false
	}
	nodes, err := h.cluster.Fields(context.Background(), presenceKey(userID))
	if err != nil {
		return false
	}
	for id := range nodes {
		if id != h.cluster.NodeID() {
			return true
		}
	}
	return false
}

// resync repairs what an outage may have broken: registrations Redis lost, presence other nodes gave up on, and
// whisper sessions announced while this node could not hear.
func (h *Hub) resync() {
	h.heartbeat()
	for _, userID := range h.localUsers() {
		h.announceOnline(userID)
	}
	h.publish(hubOp{Op: opWhisperSync})
	h.shareWhisperSessions("")
}

// SweepDeadNodes runs on the leader until ctx ends. A node that stopped renewing its registration (crashed, or cut
// off for good) has its users marked offline and their calls and whisper sessions ended.
func (h *Hub) SweepDeadNodes(ctx context.Context) {
	if h.cluster == nil {
		return
	}
	t := time.NewTicker(h.cluster.TTL() / 2)
	defer t.Stop()
	// A node is cleaned up only after being missing twice, so nodes get a chance to register again after an outage.
	missing := map[string]bool{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		known, err := h.cluster.Members(ctx, keyKnownNodes)
		if err != nil {
			clear(missing)
			continue
		}
		live, err := h.cluster.Fields(ctx, keyNodes)
		if err != nil {
			clear(missing)
			continue
		}
		for _, id := range known {
			if _, ok := live[id]; ok || id == h.cluster.NodeID() {
				delete(missing, id)
				continue
			}
			if !missing[id] {
				missing[id] = true
				continue
			}
			delete(missing, id)
			logger.Warnf("ws: node %s stopped responding; cleaning up its connections", id)
			h.cleanUpNode(ctx, id)
		}
	}
}

// cleanUpNode forgets a node's presence entries and treats users who are connected nowhere else as disconnected.
func (h *Hub) cleanUpNode(ctx context.Context, nodeID string) {
	users, err := h.cluster.Members(ctx, nodeUsersKey(nodeID))
	if err != nil {
		return
	}
	for _, userID := range users {
		_ = h.cluster.DeleteField(ctx, presenceKey(userID), nodeID)
		if h.connectedHere(userID) || h.onlineElsewhere(userID) {
			continue
		}
		h.endUserState(userID)
		h.markOffline(userID)
	}
	_ = h.cluster.Delete(ctx, nodeUsersKey(nodeID))
	if nodeID != h.cluster.NodeID() {
		_ = h.cluster.RemoveMember(ctx, keyKnownNodes, nodeID)
		_ = h.cluster.DeleteField(ctx, keyNodes, nodeID)
	}
}

func (h *Hub) publish(op hubOp) {
	if h.cluster == nil {
		return
	}
	body, err := json.Marshal(op)
	if err != nil {
		logger.Errorf("ws: encode cluster operation %q: %v", op.Op, err)
		return
	}
	h.cluster.Publish(hubTopic, body)
}

func (h *Hub) onClusterMessage(m cluster.Message) {
	var op hubOp
	if err := json.Unmarshal(m.Data, &op); err != nil {
		logger.Warnf("ws: malformed cluster operation from node %s", m.From)
		return
	}
	switch op.Op {
	case opChannel:
		if op.Msg != nil {
			h.enqueue(&envelope{channelID: op.Channel, senderID: op.Sender, msg: op.Msg, remote: true})
		}
	case opTyping:
		if op.Msg != nil {
			h.fanoutTyping(op.Channel, op.Sender, op.Msg)
		}
	case opReadUpdate:
		if op.Msg != nil {
			h.fanoutReadUpdate(op.Channel, op.Sender, op.Msg)
		}
	case opAll:
		if op.Msg != nil {
			h.deliverAll(&envelope{msg: op.Msg})
		}
	case opUsers:
		if op.Msg != nil {
			h.deliverUsers(op.Users, &envelope{msg: op.Msg})
		}
	case opChannelKey:
		h.deliverChannelKey(op.Channel, op.Users)
	case opDisconnectSession:
		h.disconnectLocalSession(op.ID)
	case opDisconnectAll:
		h.disconnectLocalExcept(op.ID)
	case opWhisperPut:
		h.applyWhisper(op.Whisper)
	case opWhisperDel:
		h.whisperMu.Lock()
		delete(h.whisperSessions, op.ID)
		h.whisperMu.Unlock()
	case opWhisperSync:
		h.shareWhisperSessions(m.From)
	default:
		logger.Debugf("ws: unknown cluster operation %q from node %s", op.Op, m.From)
	}
}

// applyWhisper stores another node's copy of a whisper session. A session already known under the same id is only
// updated when it is between the same two users, and never goes back from established to pending.
func (h *Hub) applyWhisper(s *WhisperSession) {
	if s == nil || s.ID == "" {
		return
	}
	h.whisperMu.Lock()
	defer h.whisperMu.Unlock()
	if old, ok := h.whisperSessions[s.ID]; ok {
		if old.InitiatorID != s.InitiatorID || old.TargetID != s.TargetID {
			return
		}
		old.Pending = old.Pending && s.Pending
		return
	}
	cp := *s
	h.whisperSessions[s.ID] = &cp
}

// shareWhisperSessions sends this node's whisper sessions to one node, or to all when node is empty.
func (h *Hub) shareWhisperSessions(node string) {
	if h.cluster == nil {
		return
	}
	h.whisperMu.RLock()
	sessions := make([]WhisperSession, 0, len(h.whisperSessions))
	for _, s := range h.whisperSessions {
		sessions = append(sessions, *s)
	}
	h.whisperMu.RUnlock()
	for i := range sessions {
		body, err := json.Marshal(hubOp{Op: opWhisperPut, Whisper: &sessions[i]})
		if err != nil {
			continue
		}
		if node == "" {
			h.cluster.Publish(hubTopic, body)
		} else {
			h.cluster.Send(node, hubTopic, body)
		}
	}
}

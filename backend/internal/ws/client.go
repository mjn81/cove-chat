package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"

	"github.com/coder/websocket/wsjson"
)

func (h *Hub) register(c *Client) {
	h.mu.Lock()
	h.clients[c.UserID] = append(h.clients[c.UserID], c)
	h.mu.Unlock()
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	clients, ok := h.clients[c.UserID]
	if !ok {
		h.mu.Unlock()
		return
	}

	for i, client := range clients {
		if client == c {
			// Remove the client from the slice
			h.clients[c.UserID] = append(clients[:i], clients[i+1:]...)
			close(c.send)
			break
		}
	}

	stillConnected := len(h.clients[c.UserID]) > 0
	if !stillConnected {
		delete(h.clients, c.UserID)
	}
	h.mu.Unlock()

	// If user has no more active connections, here or on another node, clean up what only a connected user can have.
	if !stillConnected && !h.dropPresence(c.UserID) {
		h.endUserState(c.UserID)
	}
}

// endUserState cleans up any whisper sessions of a user who is gone, purges stale call state (a client that
// crashes/drops without sending call_leave would otherwise stay a ghost participant forever), and notifies peers.
func (h *Hub) endUserState(userID string) {
	if h.rtc != nil {
		h.rtc.RemoveUser(userID)
	}
	closedSessions := h.CleanupUserWhisperSessions(userID)
	for _, sess := range closedSessions {
		peerID := sess.TargetID
		if peerID == userID {
			peerID = sess.InitiatorID
		}
		payload, _ := json.Marshal(map[string]any{
			"session_id": sess.ID,
			"reason":     "peer_disconnected",
		})
		h.SendToUser(peerID, &models.WSMessage{
			Type:    "whisper_close",
			Payload: payload,
		})
	}
}

// writeChannelKeys pushes all decrypted AES channel keys to the client so it
// can decrypt incoming messages immediately.
func (c *Client) writeChannelKeys(ctx context.Context, s *store.Store, kek []byte) {
	channels, err := s.ListUserChannels(c.UserID)
	if err != nil {
		logger.Errorf("ws: writeChannelKeys list error for %s: %v", c.UserID, err)
		return
	}
	for _, ch := range channels {
		rawKey, err := s.DecryptChannelKey(ch, kek)
		if err != nil {
			logger.Errorf("ws: cannot decrypt key for channel %s: %v", ch.ID, err)
			continue
		}
		payload, _ := json.Marshal(map[string]any{
			"channel_id": ch.ID,
			"aes_key":    rawKey,
		})
		msg := &models.WSMessage{Type: "channel_key", Payload: payload}
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		_ = wsjson.Write(writeCtx, c.conn, msg)
		cancel()
	}
}

// handleMessage routes inbound WSS frames.
func (c *Client) handleMessage(ctx context.Context, msg *models.WSMessage) error {
	switch msg.Type {
	case "message":
		return c.handleChatMessage(msg)
	case "message_edit":
		return c.handleEditMessage(msg)
	case "message_delete":
		return c.handleDeleteMessage(msg)
	case "reaction_add":
		return c.handleReaction(msg, true)
	case "reaction_remove":
		return c.handleReaction(msg, false)
	case "poll_vote":
		return c.handlePollVote(msg)
	case "poll_close":
		return c.handlePollClose(msg)
	case "typing", "typing_stop":
		return c.handleTyping(msg)
	case "read_receipt":
		return c.handleReadReceipt(msg)
	case "whisper_init", "whisper_accept", "whisper_msg":
		// Whisper switched off by the admin: nothing is relayed and no invitation can be accepted. Declining and
		// closing stay possible so clients can still tidy up.
		if !c.hub.WhisperEnabled() {
			var ref struct {
				SessionID string `json:"session_id"`
			}
			_ = json.Unmarshal(msg.Payload, &ref)
			c.sendWhisperDisabled(ref.SessionID)
			return nil
		}
		switch msg.Type {
		case "whisper_init":
			return c.handleWhisperInit(msg)
		case "whisper_accept":
			return c.handleWhisperAccept(msg)
		}
		return c.handleWhisperMsg(msg)
	case "whisper_reject":
		return c.handleWhisperReject(msg)
	case "whisper_close":
		return c.handleWhisperClose(msg)
	case "call_join", "call_leave", "call_publish_offer", "call_subscribe_answer",
		"call_ice_candidate", "call_track_state", "call_request_keyframe":
		if c.hub.rtc == nil {
			return fmt.Errorf("calling is not enabled on this server")
		}
		return c.hub.rtc.HandleSignal(c.UserID, c.Username, msg.Type, msg.Payload)
	case "ping":
		pongMsg := &models.WSMessage{Type: "pong"}
		select {
		case c.send <- &envelope{msg: pongMsg}:
		default:
		}
		// A heartbeat must not undo the user's explicit status (dnd/away/offline): keep the effective one.
		status := "online"
		if u, err := c.hub.store.GetUser(c.UserID); err == nil {
			status, _ = effectiveStatus(u)
		}
		return c.hub.store.SetPresence(c.UserID, status)
	default:
		// Forward compatibility (docs/api-standard.md section 5): a newer client may send events this server
		// does not know. Ignore them quietly; erroring here would be logged as a fault and tempt callers to drop
		// the connection.
		logger.Debugf("ws: ignoring unknown event type %q from %s", msg.Type, c.UserID)
		return nil
	}
}

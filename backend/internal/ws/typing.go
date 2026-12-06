package ws

import (
	"encoding/json"
	"fmt"
	"time"

	"cove/backend/internal/models"
)

// "X is typing" indicators are ephemeral: nothing is stored, nothing is replayed, and they never reach the sender's
// own sockets. Clients send `typing` (at most every 3 s while the composer changes) and `typing_stop` (sent, cleared
// or left). Members' sockets get `typing` / `typing_stop` with {channel_id, user_id}; clients resolve the name from
// the member list, because the hub carries no display names.
const (
	// typingMinInterval is the shortest gap between two `typing` events of one user in one channel that are relayed;
	// closer ones are dropped. Clients send every 3 s, so honest traffic is never touched.
	typingMinInterval = 2 * time.Second
	// typingStopWindow is how long after a relayed `typing` a `typing_stop` is still passed on. A stop with no
	// recent typing is noise and is dropped, so it cannot be used to flood.
	typingStopWindow = 10 * time.Second
	// typingPruneAbove bounds the rate-limit table: above it, expired entries are removed.
	typingPruneAbove = 4096
)

type typingKey struct{ userID, channelID string }

// allowTyping reports whether a `typing` event of the user in the channel may be relayed now, and records it.
func (h *Hub) allowTyping(userID, channelID string, now time.Time) bool {
	h.typingMu.Lock()
	defer h.typingMu.Unlock()
	if h.typingLast == nil {
		h.typingLast = make(map[typingKey]time.Time)
	}
	k := typingKey{userID, channelID}
	if last, ok := h.typingLast[k]; ok && now.Sub(last) < typingMinInterval {
		return false
	}
	if len(h.typingLast) >= typingPruneAbove {
		for key, at := range h.typingLast {
			if now.Sub(at) > typingStopWindow {
				delete(h.typingLast, key)
			}
		}
	}
	h.typingLast[k] = now
	return true
}

// allowTypingStop reports whether a `typing_stop` may be relayed: only right after a relayed `typing`. It clears the
// record, so the next `typing` goes through at once.
func (h *Hub) allowTypingStop(userID, channelID string, now time.Time) bool {
	h.typingMu.Lock()
	defer h.typingMu.Unlock()
	k := typingKey{userID, channelID}
	last, ok := h.typingLast[k]
	if !ok {
		return false
	}
	delete(h.typingLast, k)
	return now.Sub(last) <= typingStopWindow
}

// handleTyping relays a typing / typing_stop event to the other members of the channel.
func (c *Client) handleTyping(raw *models.WSMessage) error {
	var body struct {
		ChannelID string `json:"channel_id"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid %s payload: %w", raw.Type, err)
	}
	if body.ChannelID == "" {
		return fmt.Errorf("missing channel_id")
	}
	if !c.isActiveMember(body.ChannelID) {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}
	now := time.Now()
	if raw.Type == "typing_stop" {
		if !c.hub.allowTypingStop(c.UserID, body.ChannelID, now) {
			return nil
		}
	} else {
		if !c.hub.allowTyping(c.UserID, body.ChannelID, now) {
			return nil
		}
		// A person who switched typing indicators off sends none; the server holds that line even if a client does not.
		if u, err := c.hub.store.GetUser(c.UserID); err == nil && u.TypingIndicatorsOff {
			return nil
		}
	}
	payload, _ := json.Marshal(map[string]string{"channel_id": body.ChannelID, "user_id": c.UserID})
	msg := &models.WSMessage{Type: raw.Type, Payload: payload}
	c.hub.fanoutTyping(body.ChannelID, c.UserID, msg)
	c.hub.publish(hubOp{Op: opTyping, Channel: body.ChannelID, Sender: c.UserID, Msg: msg})
	return nil
}

// fanoutTyping delivers a typing event to this node's sockets of the channel's active members, leaving out the
// sender and everyone who has blocked the sender. A full send queue skips the event: the next one supersedes it.
// The store is never read under the hub lock, and a socket's send channel is never touched outside it: unregister
// closes that channel under the lock, so delivery looks the sockets up again while holding it.
func (h *Hub) fanoutTyping(channelID, senderID string, msg *models.WSMessage) {
	members, err := h.store.GetChannelMembers(channelID)
	if err != nil {
		return
	}
	var online []string
	h.mu.RLock()
	for _, m := range members {
		if m.UserID != senderID && m.Status == models.StatusActive && len(h.clients[m.UserID]) > 0 {
			online = append(online, m.UserID)
		}
	}
	h.mu.RUnlock()

	recipients := online[:0]
	for _, uid := range online {
		if !h.store.IsBlocked(uid, senderID) {
			recipients = append(recipients, uid)
		}
	}
	h.deliverTyping(recipients, &envelope{channelID: channelID, senderID: senderID, msg: msg})
}

// deliverTyping queues env on the sockets the users have now, skipping any whose queue is full.
func (h *Hub) deliverTyping(userIDs []string, env *envelope) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range userIDs {
		for _, c := range h.clients[uid] {
			select {
			case c.send <- env:
			default:
			}
		}
	}
}

package ws

import (
	"encoding/json"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// Synced drafts. A draft (models.Draft) is the user's unsent text of one chat, encrypted by their client with the
// chat key and stored by the API (internal/api/drafts.go). Every change is announced as `draft_update` to the user's
// own connections only, on this node and the others, and never to the other members of the chat.

// PublishDraft tells all the connections of a user that their draft of a chat changed: action "put" carries the draft
// as `item`, action "delete" only the chat id. It does no database work and takes no hub lock beyond what SendToUser
// takes itself.
func (h *Hub) PublishDraft(userID, action string, dr *models.Draft) {
	payload := map[string]any{"action": action, "channel_id": dr.ChannelID}
	if action == "put" {
		item := *dr
		item.UserID = ""
		payload["item"] = &item
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.SendToUser(userID, &models.WSMessage{Type: "draft_update", Payload: raw})
}

// clearDraftOnSend removes the sender's draft of the chat after they sent a message in it, and tells their other
// devices to stop showing it. Only a message typed on a connection counts: one the server sends itself (a scheduled
// message coming due) must not delete what the user is typing at that moment.
func (h *Hub) clearDraftOnSend(userID, channelID string) {
	existed, err := h.store.DeleteDraft(userID, channelID)
	if err != nil {
		logger.Warnf("ws: clear draft of %s in %s: %v", userID, channelID, err)
		return
	}
	if existed {
		h.PublishDraft(userID, "delete", &models.Draft{ChannelID: channelID})
	}
}

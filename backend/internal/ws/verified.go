package ws

import (
	"encoding/json"

	"cove/backend/internal/models"
)

// BroadcastBotVerified tells every connected client that a bot's verified badge changed, so open apps redraw it at
// once. The event is "bot_verified" with {user_id, verified}.
func (h *Hub) BroadcastBotVerified(userID string, verified bool) {
	payload, _ := json.Marshal(map[string]any{"user_id": userID, "verified": verified})
	h.sendAll(&models.WSMessage{Type: "bot_verified", Payload: payload})
}

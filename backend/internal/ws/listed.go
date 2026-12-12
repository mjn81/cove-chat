package ws

import (
	"encoding/json"

	"cove/backend/internal/models"
)

// BroadcastBotListed tells every connected client that a bot was listed or unlisted, so open Bots directories and
// profiles refresh. The event is "bot_listed" with {user_id, listed}.
func (h *Hub) BroadcastBotListed(userID string, listed bool) {
	payload, _ := json.Marshal(map[string]any{"user_id": userID, "listed": listed})
	h.sendAll(&models.WSMessage{Type: "bot_listed", Payload: payload})
}

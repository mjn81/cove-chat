package ws

import (
	"encoding/json"

	"cove/backend/internal/models"
)

// NotifyServerRole tells one user's open apps that their server role changed, so they refresh what they may do. The
// event is "server_role_changed" with {user_id, server_role}; server_role is "" when the role was removed.
func (h *Hub) NotifyServerRole(userID, role string) {
	payload, _ := json.Marshal(map[string]any{"user_id": userID, "server_role": role})
	h.SendToUser(userID, &models.WSMessage{Type: "server_role_changed", Payload: payload})
}

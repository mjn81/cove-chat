package ws

import (
	"encoding/json"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// PublishToReportModerators sends a `report_update` event (payload: {action: "created" | "closed", report}) to the
// devices of everyone who may handle r, on every node: the server's admins and the admins of the report's channel.
// The people are looked up in the database first, and only then handed to the delivery helper, so no database work
// happens under a hub lock.
func (h *Hub) PublishToReportModerators(r *models.Report, payload any) {
	ids, err := h.store.ReportModerators(r)
	if err != nil {
		logger.Warnf("reports: find moderators of %s: %v", r.ID, err)
		return
	}
	if len(ids) == 0 {
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.sendUsers(ids, &models.WSMessage{Type: "report_update", Payload: raw})
}

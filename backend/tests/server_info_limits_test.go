package tests

import (
	"net/http"
	"testing"

	"cove/backend/internal/api"
)

// Clients read the video limits from /api/server-info so a recording stops at the length the admin set, not at a
// number hard-coded in the client.
func TestServerInfo_ReportsVideoLimits(t *testing.T) {
	t.Parallel()
	srv := testServerWith(t, func(h *api.Handler) {
		h.MaxVideoSizeMB = 7
		h.MaxVideoDurationSec = 25
	})
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/server-info", "", nil)), &info)
	if info.MaxVideoSizeMB != 7 || info.MaxVideoDurationSec != 25 {
		t.Fatalf("video limits = %d MB / %d s, want 7 / 25", info.MaxVideoSizeMB, info.MaxVideoDurationSec)
	}
}

// A handler without limits applies 50 MB / 60 s when uploads are checked; server-info must report what is enforced.
func TestServerInfo_VideoLimitsFallBackToTheEnforcedDefaults(t *testing.T) {
	t.Parallel()
	srv := testServerWith(t, func(h *api.Handler) {
		h.MaxVideoSizeMB = 0
		h.MaxVideoDurationSec = 0
	})
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/server-info", "", nil)), &info)
	if info.MaxVideoSizeMB != 50 || info.MaxVideoDurationSec != 60 {
		t.Fatalf("video limits = %d MB / %d s, want 50 / 60", info.MaxVideoSizeMB, info.MaxVideoDurationSec)
	}
}

package tests

import (
	"net/http"
	"os"
	"sort"
	"testing"
	"time"

	"cove/backend/internal/api"
)

// A measurement, not a check: run with COVE_PERF=1 to see how long the channel list takes for a user in many
// channels that share the same members (the list used to read every member of every channel on its own).
//
//	COVE_PERF=1 go test ./tests -run TestPerf_ChannelList -v
func TestPerf_ChannelList(t *testing.T) {
	if os.Getenv("COVE_PERF") == "" {
		t.Skip("set COVE_PERF=1 to measure")
	}
	srv, st, cleanup := setupWhisperTestServer(t)
	defer cleanup()

	const people, channels = 24, 60
	owner := registerAndLogin(t, srv, "perf_owner", "Password123!")
	ownerID := getUser(t, srv, owner).ID
	ids := make([]string, 0, people)
	for i := 0; i < people; i++ {
		tok := registerAndLogin(t, srv, "perf_u"+string(rune('a'+i%26))+string(rune('a'+i/26)), "Password123!")
		id := getUser(t, srv, tok).ID
		befriend(t, st, ownerID, id)
		ids = append(ids, id)
	}
	for c := 0; c < channels; c++ {
		createGroupChannel(t, srv, owner, "perf-"+string(rune('a'+c%26))+string(rune('a'+c/26)), ids...)
	}

	var runs []time.Duration
	for i := 0; i < 30; i++ {
		start := time.Now()
		resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/channels?limit=100", owner, nil))
		wantStatus(t, resp, http.StatusOK)
		var page api.ChannelPageResponse
		decodeJSON(t, resp, &page)
		runs = append(runs, time.Since(start))
		if len(page.Items) != channels {
			t.Fatalf("listed %d channels, want %d", len(page.Items), channels)
		}
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i] < runs[j] })
	t.Logf("GET /api/channels with %d channels x %d members: median %v, p90 %v", channels, people+1, runs[len(runs)/2], runs[len(runs)*9/10])
}

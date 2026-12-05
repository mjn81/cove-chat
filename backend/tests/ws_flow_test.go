package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/models"

	"github.com/coder/websocket/wsjson"
)

// A reader that stops reading is disconnected, not silently skipped, and costs the others nothing.
func TestWS_StuckReaderIsDisconnected(t *testing.T) {
	t.Parallel()
	srv, _, hub, cleanup := setupWhisperTestServerHub(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	tok := registerAndLogin(t, srv, "flow_user", "Password123!")
	chID := createGroupChannel(t, srv, tok, "g")
	reader := wsDial(t, ctx, srv, tok)
	reader.SetReadLimit(1 << 20)
	wsSync(t, ctx, reader)
	stuck := wsDial(t, ctx, srv, tok) // the same user's second device, never read again
	_ = stuck
	for hub.ConnectionCount() != 2 {
		time.Sleep(10 * time.Millisecond)
	}

	// Each event is published only after the reading connection got the one before, so only the stuck one falls
	// behind. The size fills the operating system's socket buffers quickly.
	payload := strings.Repeat("x", 64<<10)
	for i := 0; hub.ConnectionCount() == 2; i++ {
		if i == 3000 {
			t.Fatal("the stuck connection is still there after 3000 events")
		}
		hub.PublishChannelEvent(chID, "flow_test", map[string]any{"n": i, "pad": payload})
		for {
			var m models.WSMessage
			if err := wsjson.Read(ctx, reader, &m); err != nil {
				t.Fatalf("event %d: %v", i, err)
			}
			if m.Type == "flow_test" {
				break
			}
		}
	}
}

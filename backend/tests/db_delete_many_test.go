package tests

import (
	"fmt"
	"testing"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	badgerengine "cove/backend/internal/db/engine/badger"
	"cove/backend/internal/models"
)

// A channel with more messages than one transaction takes can still be cleared, also with the small buffers of a
// low-memory host.
func TestDeleteChannelMessagesBeyondOneTransaction(t *testing.T) {
	was := badgerengine.Compact
	badgerengine.Compact = true
	t.Cleanup(func() { badgerengine.Compact = was })
	d := dbtest.Open(t, t.TempDir(), crypto.DeriveKEK("test-master-password"))

	const n = 30000
	for i := range n {
		if err := d.SetMessage(&models.Message{ID: fmt.Sprintf("%06d", i), ChannelID: "busy"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.SetMessage(&models.Message{ID: "000000", ChannelID: "other"}); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteChannelMessages("busy"); err != nil {
		t.Fatal(err)
	}
	for channel, want := range map[string]int{"busy": 0, "other": 1} {
		msgs, err := d.ListMessages(channel, "", n)
		if err != nil {
			t.Fatal(err)
		}
		if len(msgs) != want {
			t.Errorf("%s: %d messages left, want %d", channel, len(msgs), want)
		}
	}
}

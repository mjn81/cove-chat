package store

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/models"
)

// An @everyone in a channel of 2000 members: every other active member gets exactly +1, each is told once, and
// RecordMentions returns without waiting for any of it (the sender's read loop is free for its next message).
func TestRecordMentions_EveryoneInBigChannelRunsInTheBackground(t *testing.T) {
	t.Parallel()
	const n = 2000
	d := dbtest.Open(t, t.TempDir(), crypto.DeriveKEK("mention-big-test"))
	s := New(d)
	for i := 0; i < n; i++ {
		status := models.StatusActive
		if i%500 == 499 {
			status = models.StatusLeft // never counted
		}
		if err := d.SetUserChannel(&models.UserChannel{UserID: fmt.Sprintf("u%04d", i), ChannelID: "big", Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	var told atomic.Int64
	s.SetChannelPrefsNotifier(func(uc *models.UserChannel) {
		if uc.UnreadMentions != 1 {
			t.Errorf("%s told count %d", uc.UserID, uc.UnreadMentions)
		}
		told.Add(1)
	})

	// Hold the workers: the call must return while no job has run.
	release := make(chan struct{})
	s.mentions.gate = func() { <-release }
	msg := &models.Message{ID: NewMessageID(), ChannelID: "big", SenderID: "u0000", MentionEveryone: true}
	start := time.Now()
	s.RecordMentions(msg, nil)
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("RecordMentions blocked for %v", time.Since(start))
	}
	if got := told.Load(); got != 0 {
		t.Fatalf("%d members were told before the workers ran", got)
	}
	close(release)
	s.WaitMentions()

	active := 0
	for i := 0; i < n; i++ {
		uc, err := d.GetUserChannel(fmt.Sprintf("u%04d", i), "big")
		if err != nil {
			t.Fatal(err)
		}
		want := 1
		if uc.Status != models.StatusActive || i == 0 {
			want = 0 // inactive members and the sender are not counted
		} else {
			active++
		}
		if uc.UnreadMentions != want {
			t.Fatalf("%s unread = %d, want %d", uc.UserID, uc.UnreadMentions, want)
		}
	}
	if int(told.Load()) != active {
		t.Fatalf("told %d members, want %d", told.Load(), active)
	}
}

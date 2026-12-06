package db_test

import (
	"fmt"
	"testing"
	"time"

	"cove/backend/internal/models"
)

func unread(t *testing.T, uid, cid string, get func(string, string) (*models.UserChannel, error)) int {
	t.Helper()
	uc, err := get(uid, cid)
	if err != nil {
		t.Fatal(err)
	}
	return uc.UnreadMentions
}

// Runs on whichever engine the test environment selects (Badger by default, Postgres with the DSN variable set).
func TestMentions_CounterIncrementsAndResetsOnRead(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	join(t, d, "u1", "c1", 0, models.StatusActive)
	join(t, d, "u2", "c1", 0, models.StatusActive)
	join(t, d, "u3", "c1", 0, models.StatusLeft)

	rows, err := d.AddUnreadMentions("c1", []string{"u1", "u3", "nobody"}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].UserID != "u1" || rows[0].UnreadMentions != 1 {
		t.Fatalf("rows = %+v (only the active member counts)", rows)
	}
	if _, err := d.AddUnreadMentions("c1", []string{"u1"}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if got := unread(t, "u1", "c1", d.GetUserChannel); got != 2 {
		t.Fatalf("u1 = %d, want 2", got)
	}
	if got := unread(t, "u2", "c1", d.GetUserChannel); got != 0 {
		t.Fatalf("u2 = %d, want 0", got)
	}
	if got := unread(t, "u3", "c1", d.GetUserChannel); got != 0 {
		t.Fatalf("a member who left was counted: %d", got)
	}

	if err := d.UpdateUserChannelReadTime("u1", "c1", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if got := unread(t, "u1", "c1", d.GetUserChannel); got != 0 {
		t.Fatalf("after read = %d, want 0", got)
	}
}

// Counting is asynchronous, so a read receipt can land before the count of an earlier message. That message is
// read: counting it afterwards must not bring the badge back, while a newer message still counts.
func TestMentions_CountAfterReadSkipsReadMessages(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	join(t, d, "u1", "c1", 0, models.StatusActive)

	sent := time.Now().UTC()
	readAt := sent.Add(time.Millisecond)
	if reset, err := d.MarkUserChannelRead("u1", "c1", readAt); err != nil || reset != 0 {
		t.Fatalf("read: reset=%d err=%v", reset, err)
	}
	rows, err := d.AddUnreadMentions("c1", []string{"u1"}, sent)
	if err != nil || len(rows) != 0 {
		t.Fatalf("a message sent before the read was counted: rows=%v err=%v", rows, err)
	}
	if got := unread(t, "u1", "c1", d.GetUserChannel); got != 0 {
		t.Fatalf("badge = %d, want 0", got)
	}
	if rows, err = d.AddUnreadMentions("c1", []string{"u1"}, readAt.Add(time.Millisecond)); err != nil || len(rows) != 1 {
		t.Fatalf("a newer message was not counted: rows=%v err=%v", rows, err)
	}
	if reset, err := d.MarkUserChannelRead("u1", "c1", readAt.Add(time.Second)); err != nil || reset != 1 {
		t.Fatalf("second read: reset=%d err=%v", reset, err)
	}
}

func TestMentions_ConcurrentIncrementsAreNotLost(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	join(t, d, "u1", "c1", 0, models.StatusActive)
	done := make(chan error, 20)
	for i := 0; i < 20; i++ {
		go func() {
			_, err := d.AddUnreadMentions("c1", []string{"u1"}, time.Time{})
			done <- err
		}()
	}
	for i := 0; i < 20; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if got := unread(t, "u1", "c1", d.GetUserChannel); got != 20 {
		t.Fatalf("counter = %d, want 20", got)
	}
}

func TestMentions_ListMentionsNewestFirstAndCapped(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	put := func(id, sender string, mentions []string, everyone bool) {
		t.Helper()
		m := &models.Message{ID: id, ChannelID: "c1", SenderID: sender, Type: models.MessageTypeText, SentAt: time.Now().UTC(), Mentions: mentions, MentionEveryone: everyone}
		if err := d.SetMessage(m); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 6; i++ {
		put(fmt.Sprintf("m%02d", i), "other", []string{"me"}, false)
	}
	put("m06", "other", nil, true)       // @everyone counts
	put("m07", "other", []string{"x"}, false) // someone else
	put("m08", "me", []string{"me"}, false)   // my own message never counts

	got, err := d.ListMentions("c1", "me", 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"m06", "m05", "m04"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ids = %v, want %v", got, want)
	}
	all, _ := d.ListMentions("c1", "me", 50)
	if len(all) != 7 {
		t.Fatalf("all = %v", all)
	}
}

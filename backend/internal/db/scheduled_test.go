package db_test

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

const ttl = 2 * time.Minute

func ids(list []*models.ScheduledMessage) []string {
	out := make([]string, 0, len(list))
	for _, sm := range list {
		out = append(out, sm.ID)
	}
	return out
}

func sched(user, id string, at time.Time) *models.ScheduledMessage {
	return &models.ScheduledMessage{ID: id, ChannelID: "c1", UserID: user, Type: models.MessageTypeText,
		Ciphertext: []byte("ct"), Nonce: []byte("123456789012"), Compression: "none", SendAt: at}
}

func TestScheduled_CreateListUpdateDelete(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	now := time.Now()
	for i, id := range []string{"b", "a", "c"} {
		if err := d.CreateScheduled(sched("u1", id, now.Add(time.Duration(3-i)*time.Hour)), 100); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.CreateScheduled(sched("u2", "x", now.Add(time.Hour)), 100); err != nil {
		t.Fatal(err)
	}
	list, err := d.ListScheduled("u1", "")
	if err != nil || len(list) != 3 || list[0].ID != "c" || list[2].ID != "b" {
		t.Fatalf("list soonest first = %v %v", ids(list), err)
	}
	if l, _ := d.ListScheduled("u1", "other"); len(l) != 0 {
		t.Fatalf("channel filter = %v", ids(l))
	}
	// Editing the time moves it in the order and the due index.
	if _, err := d.UpdateScheduled("u1", "b", now, ttl, func(sm *models.ScheduledMessage) error {
		sm.SendAt = now.Add(time.Minute)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if l, _ := d.ListScheduled("u1", ""); l[0].ID != "b" {
		t.Fatalf("after edit = %v", ids(l))
	}
	due, _ := d.DueScheduled(now.Add(2*time.Minute), ttl, 10)
	if len(due) != 1 || due[0][1] != "b" {
		t.Fatalf("due after moving b = %v", due)
	}
	if _, err := d.DeleteScheduled("u2", "b", now, ttl); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("deleting another user's message = %v", err)
	}
	if _, err := d.DeleteScheduled("u1", "b", now, ttl); err != nil {
		t.Fatal(err)
	}
	if due, _ := d.DueScheduled(now.Add(2*time.Minute), ttl, 10); len(due) != 0 {
		t.Fatalf("deleted message still due: %v", due)
	}
	if err := d.DeleteUserScheduled("u1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := d.ListScheduled("u1", ""); len(l) != 0 {
		t.Fatal("user's messages remain")
	}
	if l, _ := d.ListScheduled("u2", ""); len(l) != 1 {
		t.Fatal("another user's message was removed")
	}
}

func TestScheduled_LimitPerUser(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	now := time.Now().Add(time.Hour)
	for i := 0; i < 5; i++ {
		if err := d.CreateScheduled(sched("u1", fmt.Sprintf("m%d", i), now), 5); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.CreateScheduled(sched("u1", "over", now), 5); !errors.Is(err, db.ErrScheduledLimit) {
		t.Fatalf("6th = %v, want limit", err)
	}
	if err := d.CreateScheduled(sched("u2", "ok", now), 5); err != nil {
		t.Fatalf("another user is not limited: %v", err)
	}
}

func TestScheduled_ClaimIsExclusiveAndExpires(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	at := time.Now().Add(time.Minute)
	if err := d.CreateScheduled(sched("u1", "m", at), 100); err != nil {
		t.Fatal(err)
	}
	var ids atomic.Int32
	newID := func() string { return fmt.Sprintf("msg%d", ids.Add(1)) }
	// Not due yet.
	if _, err := d.ClaimScheduled("u1", "m", time.Now(), ttl, true, newID); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("early claim = %v", err)
	}
	now := at.Add(time.Second)
	var wins atomic.Int32
	var firstID atomic.Value
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if sm, err := d.ClaimScheduled("u1", "m", now, ttl, true, newID); err == nil {
				wins.Add(1)
				firstID.Store(sm.MessageID)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("%d claims won, want exactly 1", wins.Load())
	}
	// Claimed: not listed as due, cannot be edited or deleted.
	if due, _ := d.DueScheduled(now, ttl, 10); len(due) != 0 {
		t.Fatalf("claimed message listed as due: %v", due)
	}
	if _, err := d.DeleteScheduled("u1", "m", now, ttl); !errors.Is(err, db.ErrScheduledBusy) {
		t.Fatalf("delete while sending = %v", err)
	}
	// A dead sender's claim expires; the retry keeps the message id.
	later := now.Add(ttl + time.Second)
	sm, err := d.ClaimScheduled("u1", "m", later, ttl, true, newID)
	if err != nil || sm.MessageID != firstID.Load().(string) || sm.Attempts != 2 {
		t.Fatalf("reclaim = %+v %v", sm, err)
	}
	if err := d.FinishScheduled("u1", "m"); err != nil {
		t.Fatal(err)
	}
	if due, _ := d.DueScheduled(later, ttl, 10); len(due) != 0 {
		t.Fatal("finished message still due")
	}
	if err := d.FinishScheduled("u1", "m"); err != nil {
		t.Fatalf("finishing twice = %v", err)
	}
}

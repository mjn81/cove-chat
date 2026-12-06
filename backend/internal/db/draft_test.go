package db_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

func draft(user, channel, text string, at time.Time) *models.Draft {
	return &models.Draft{UserID: user, ChannelID: channel, Ciphertext: []byte(text), Nonce: []byte("123456789012"), UpdatedAt: at}
}

func TestDraft_PutListDeleteLastWriterWins(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	t0 := time.Now().UTC()

	stored, written, err := d.PutDraft(draft("u1", "c1", "one", t0), 10)
	if err != nil || !written || string(stored.Ciphertext) != "one" {
		t.Fatalf("first put = %v %v %v", stored, written, err)
	}
	// Older loses and returns what is stored; newer and equal win.
	stored, written, _ = d.PutDraft(draft("u1", "c1", "old", t0.Add(-time.Second)), 10)
	if written || string(stored.Ciphertext) != "one" {
		t.Fatalf("stale put = %v %v", stored, written)
	}
	if _, written, _ = d.PutDraft(draft("u1", "c1", "new", t0.Add(time.Second)), 10); !written {
		t.Fatal("newer put not written")
	}
	if _, written, _ = d.PutDraft(draft("u1", "c1", "same", t0.Add(time.Second)), 10); !written {
		t.Fatal("equal-time put (a retry) not written")
	}
	list, _ := d.ListDrafts("u1")
	if len(list) != 1 || string(list[0].Ciphertext) != "same" {
		t.Fatalf("list = %+v", list)
	}

	// Other chats and users are separate; the user prefix does not match a longer user id.
	d.PutDraft(draft("u1", "c2", "two", t0), 10)
	d.PutDraft(draft("u10", "c1", "ten", t0), 10)
	if l, _ := d.ListDrafts("u1"); len(l) != 2 {
		t.Fatalf("u1 has %d drafts, want 2", len(l))
	}
	if existed, err := d.DeleteDraft("u1", "c1"); err != nil || !existed {
		t.Fatalf("delete = %v %v", existed, err)
	}
	if existed, _ := d.DeleteDraft("u1", "c1"); existed {
		t.Fatal("deleting twice reported a draft")
	}
	if l, _ := d.ListDrafts("u1"); len(l) != 1 || l[0].ChannelID != "c2" {
		t.Fatalf("after delete = %+v", l)
	}
	if err := d.DeleteUserDrafts("u1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := d.ListDrafts("u1"); len(l) != 0 {
		t.Fatal("user's drafts remain")
	}
	if l, _ := d.ListDrafts("u10"); len(l) != 1 {
		t.Fatal("another user's draft was removed")
	}
}

func TestDraft_Limit(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	now := time.Now()
	for i := 0; i < 3; i++ {
		if _, _, err := d.PutDraft(draft("u1", fmt.Sprint("c", i), "x", now), 3); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := d.PutDraft(draft("u1", "c3", "x", now), 3); !errors.Is(err, db.ErrDraftLimit) {
		t.Fatalf("beyond the limit = %v", err)
	}
	// Replacing an existing draft at the limit is fine, and so is another user.
	if _, written, err := d.PutDraft(draft("u1", "c1", "y", now.Add(time.Second)), 3); err != nil || !written {
		t.Fatalf("replace at limit = %v %v", written, err)
	}
	if _, _, err := d.PutDraft(draft("u2", "c3", "x", now), 3); err != nil {
		t.Fatal(err)
	}
	// Deleting one frees a slot.
	d.DeleteDraft("u1", "c0")
	if _, _, err := d.PutDraft(draft("u1", "c3", "x", now), 3); err != nil {
		t.Fatalf("after freeing a slot = %v", err)
	}
}

// Concurrent writers with different times leave the newest, whichever order they run in.
func TestDraft_ConcurrentWritesKeepNewest(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	t0 := time.Now().UTC()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.PutDraft(draft("u1", "c1", fmt.Sprint(i), t0.Add(time.Duration(i)*time.Millisecond)), 10)
		}()
	}
	wg.Wait()
	l, _ := d.ListDrafts("u1")
	if len(l) != 1 || string(l[0].Ciphertext) != "19" {
		t.Fatalf("kept %+v, want the newest (19)", l)
	}
}

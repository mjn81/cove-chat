package db_test

import (
	"errors"
	"testing"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

func ptr[T any](v T) *T { return &v }

func TestPrefs_ArchiveIndexFollowsTheRow(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	join(t, d, "u1", "c1", models.RoleMember, models.StatusActive)
	join(t, d, "u2", "c1", models.RoleMember, models.StatusActive)

	if _, err := d.ApplyChannelPrefs("u1", "c1", db.PrefsPatch{Archived: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if got := rawKeys(t, d, "ar:"); len(got) != 1 || got[0] != "ar:c1:u1" {
		t.Fatalf("archive index = %v, want [ar:c1:u1]", got)
	}
	// Leaving drops the index entry; deleting the row too.
	join(t, d, "u1", "c1", models.RoleMember, models.StatusLeft)
	if got := rawKeys(t, d, "ar:"); len(got) != 0 {
		t.Errorf("index after leave = %v, want none", got)
	}
	if _, err := d.ApplyChannelPrefs("u1", "c1", db.PrefsPatch{Archived: ptr(true)}); !errors.Is(err, db.ErrNotFound) {
		t.Errorf("prefs of a former member = %v, want ErrNotFound", err)
	}
	if _, err := d.ApplyChannelPrefs("ghost", "c1", db.PrefsPatch{Archived: ptr(true)}); !errors.Is(err, db.ErrNotFound) {
		t.Errorf("prefs of a stranger = %v, want ErrNotFound", err)
	}

	join(t, d, "u2", "c1", models.RoleMember, models.StatusActive)
	if _, err := d.ApplyChannelPrefs("u2", "c1", db.PrefsPatch{Archived: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteUserChannel("u2", "c1"); err != nil {
		t.Fatal(err)
	}
	if got := rawKeys(t, d, "ar:"); len(got) != 0 {
		t.Errorf("index after delete = %v, want none", got)
	}

	// A rebuild (backup restore) re-derives the index from the rows, and drops entries without one.
	join(t, d, "u3", "c2", models.RoleMember, models.StatusActive)
	if _, err := d.ApplyChannelPrefs("u3", "c2", db.PrefsPatch{Archived: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if err := d.Engine().Delete([]byte("ar:c2:u3")); err != nil {
		t.Fatal(err)
	}
	if err := d.Engine().Set([]byte("ar:c9:nobody"), []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := d.RebuildMemberIndex(); err != nil {
		t.Fatal(err)
	}
	if got := rawKeys(t, d, "ar:"); len(got) != 1 || got[0] != "ar:c2:u3" {
		t.Errorf("index after rebuild = %v, want [ar:c2:u3]", got)
	}
}

func TestPrefs_UnarchiveOnMessageSkipsMuted(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	now := time.Now().UTC()
	for _, u := range []string{"a", "b", "c"} {
		join(t, d, u, "c1", models.RoleMember, models.StatusActive)
		if _, err := d.ApplyChannelPrefs(u, "c1", db.PrefsPatch{Archived: ptr(true)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := d.ApplyChannelPrefs("b", "c1", db.PrefsPatch{SetMute: true, MutedUntil: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	// c's mute has run out: that is the same as not muted.
	if _, err := d.ApplyChannelPrefs("c", "c1", db.PrefsPatch{SetMute: true, MutedUntil: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}

	changed, err := d.UnarchiveOnMessage("c1", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 2 {
		t.Fatalf("unarchived %v, want a and c", changed)
	}
	for u, wantArchived := range map[string]bool{"a": false, "b": true, "c": false} {
		uc, err := d.GetUserChannel(u, "c1")
		if err != nil || uc.Archived != wantArchived {
			t.Errorf("%s: archived=%v err=%v, want %v", u, uc != nil && uc.Archived, err, wantArchived)
		}
	}
	if got := rawKeys(t, d, "ar:"); len(got) != 1 || got[0] != "ar:c1:b" {
		t.Errorf("archive index = %v, want [ar:c1:b]", got)
	}
	if again, _ := d.UnarchiveOnMessage("c1", now); len(again) != 0 {
		t.Errorf("second message unarchived %v, want nobody", again)
	}
	// Archived is per user: a message in a channel nobody archived touches nothing.
	if none, err := d.UnarchiveOnMessage("other", now); err != nil || len(none) != 0 {
		t.Errorf("unarchive in an untouched channel = %v, %v", none, err)
	}
}

func TestPrefs_PinCapOrderAndReorder(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	chans := make([]string, 0, models.MaxPinnedChats+1)
	for i := 0; i <= models.MaxPinnedChats; i++ {
		cid := string(rune('a' + i))
		chans = append(chans, cid)
		join(t, d, "u", cid, models.RoleMember, models.StatusActive)
		// Another user's pins never count against u.
		join(t, d, "other", cid, models.RoleMember, models.StatusActive)
		if i < models.MaxPinnedChats {
			if _, err := d.ApplyChannelPrefs("other", cid, db.PrefsPatch{Pinned: ptr(true)}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := 0; i < models.MaxPinnedChats; i++ {
		uc, err := d.ApplyChannelPrefs("u", chans[i], db.PrefsPatch{Pinned: ptr(true)})
		if err != nil || uc.PinOrder != i+1 {
			t.Fatalf("pin %d: order=%v err=%v", i, uc, err)
		}
	}
	if _, err := d.ApplyChannelPrefs("u", chans[10], db.PrefsPatch{Pinned: ptr(true)}); !errors.Is(err, db.ErrPinLimit) {
		t.Fatalf("11th pin = %v, want ErrPinLimit", err)
	}
	// A pin to a position, an invalid position, and an archived chat.
	if uc, err := d.ApplyChannelPrefs("u", chans[0], db.PrefsPatch{PinOrder: ptr(5)}); err != nil || uc.PinOrder != 5 {
		t.Fatalf("move = %v, %v", uc, err)
	}
	if _, err := d.ApplyChannelPrefs("u", chans[10], db.PrefsPatch{PinOrder: ptr(1)}); !errors.Is(err, db.ErrPinInvalid) {
		t.Errorf("order of an unpinned chat = %v, want ErrPinInvalid", err)
	}

	// Reorder: listed first in that order, the rest keep their relative order after them; unchanged rows are not rewritten.
	changed, err := d.ReorderPins("u", []string{chans[9], chans[1]})
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) == 0 {
		t.Fatal("reorder changed nothing")
	}
	got := map[string]int{}
	for _, cid := range chans[:10] {
		uc, err := d.GetUserChannel("u", cid)
		if err != nil || !uc.Pinned {
			t.Fatalf("%s: %v %v", cid, uc, err)
		}
		got[cid] = uc.PinOrder
	}
	if got[chans[9]] != 1 || got[chans[1]] != 2 {
		t.Errorf("listed chats at %d,%d, want 1,2", got[chans[9]], got[chans[1]])
	}
	seen := map[int]bool{}
	for cid, o := range got {
		if o < 1 || o > 10 || seen[o] {
			t.Errorf("%s has order %d: orders must be 1..10 and distinct (%v)", cid, o, got)
		}
		seen[o] = true
	}
	if _, err := d.ReorderPins("u", []string{chans[10]}); !errors.Is(err, db.ErrPinInvalid) {
		t.Errorf("reorder with an unpinned chat = %v, want ErrPinInvalid", err)
	}
	if _, err := d.ReorderPins("u", []string{chans[1], chans[1]}); !errors.Is(err, db.ErrPinInvalid) {
		t.Errorf("reorder with a duplicate = %v, want ErrPinInvalid", err)
	}

	// Archiving unpins; pinning an archived chat is refused.
	uc, err := d.ApplyChannelPrefs("u", chans[9], db.PrefsPatch{Archived: ptr(true)})
	if err != nil || uc.Pinned || uc.PinOrder != 0 {
		t.Fatalf("archive a pinned chat = %+v, %v", uc, err)
	}
	if _, err := d.ApplyChannelPrefs("u", chans[9], db.PrefsPatch{Pinned: ptr(true)}); !errors.Is(err, db.ErrPinInvalid) {
		t.Errorf("pin an archived chat = %v, want ErrPinInvalid", err)
	}
	// The freed slot can be used.
	if _, err := d.ApplyChannelPrefs("u", chans[10], db.PrefsPatch{Pinned: ptr(true)}); err != nil {
		t.Errorf("pin after archive freed a slot: %v", err)
	}
}

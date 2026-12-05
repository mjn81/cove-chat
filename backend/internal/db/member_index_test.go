package db_test

import (
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/db/engine"
	"cove/backend/internal/models"
)

func openIdx(t *testing.T) *db.DB {
	t.Helper()
	return dbtest.Open(t, t.TempDir(), crypto.DeriveKEK("member-index-test"))
}

func join(t *testing.T, d *db.DB, uid, cid string, role int, status string) {
	t.Helper()
	if err := d.SetUserChannel(&models.UserChannel{UserID: uid, ChannelID: cid, Role: role, Status: status}); err != nil {
		t.Fatal(err)
	}
}

func memberIDs(t *testing.T, d *db.DB, cid string) []string {
	t.Helper()
	list, err := d.ListChannelMembers(cid)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(list))
	for _, m := range list {
		if m.ChannelID != cid || m.Status != models.StatusActive {
			t.Errorf("member %+v does not belong in the list of %s", m, cid)
		}
		ids = append(ids, m.UserID)
	}
	sort.Strings(ids)
	return ids
}

func want(t *testing.T, d *db.DB, cid string, ids ...string) {
	t.Helper()
	got := memberIDs(t, d, cid)
	sort.Strings(ids)
	if strings.Join(got, ",") != strings.Join(ids, ",") {
		t.Fatalf("members of %s = %v, want %v", cid, got, ids)
	}
}

func rawKeys(t *testing.T, d *db.DB, prefix string) []string {
	t.Helper()
	var keys []string
	if err := d.Engine().Scan([]byte(prefix), engine.ScanOpts{KeysOnly: true}, func(k, _ []byte) error {
		keys = append(keys, string(k))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return keys
}

func TestMemberIndexAddRemoveAndStatus(t *testing.T) {
	d := openIdx(t)
	join(t, d, "alice", "c1", models.RoleOwner, models.StatusActive)
	join(t, d, "bob", "c1", models.RoleMember, models.StatusActive)
	join(t, d, "bob", "c2", models.RoleMember, models.StatusActive)
	join(t, d, "carol", "c1", models.RoleMember, models.StatusKicked) // never active: not listed
	want(t, d, "c1", "alice", "bob")
	want(t, d, "c2", "bob")
	want(t, d, "nobody")

	list, _ := d.ListChannelMembers("c1")
	for _, m := range list {
		if m.UserID == "alice" && m.Role != models.RoleOwner {
			t.Errorf("alice role = %d, want owner", m.Role)
		}
		if m.JoinedAt.IsZero() {
			t.Errorf("%s has no join time", m.UserID)
		}
	}

	// A role change shows in the list.
	join(t, d, "bob", "c1", models.RoleAdmin, models.StatusActive)
	list, _ = d.ListChannelMembers("c1")
	for _, m := range list {
		if m.UserID == "bob" && m.Role != models.RoleAdmin {
			t.Errorf("bob role = %d after promotion", m.Role)
		}
	}

	// Leaving, being kicked or banned removes the entry; coming back adds it again.
	for _, st := range []string{models.StatusLeft, models.StatusKicked, models.StatusBanned} {
		join(t, d, "bob", "c1", models.RoleMember, st)
		want(t, d, "c1", "alice")
		join(t, d, "bob", "c1", models.RoleMember, models.StatusActive)
		want(t, d, "c1", "alice", "bob")
	}

	if err := d.DeleteUserChannel("bob", "c1"); err != nil {
		t.Fatal(err)
	}
	want(t, d, "c1", "alice")
	want(t, d, "c2", "bob") // the other channel is untouched
	if err := d.DeleteUserChannel("bob", "c1"); err != nil {
		t.Fatalf("deleting twice: %v", err)
	}
}

func TestMemberIndexKeepsChannelsApart(t *testing.T) {
	d := openIdx(t)
	// "c1" is a prefix of "c10": a scan of one must not return the other.
	join(t, d, "u1", "c1", 0, models.StatusActive)
	join(t, d, "u2", "c10", 0, models.StatusActive)
	want(t, d, "c1", "u1")
	want(t, d, "c10", "u2")
}

func TestMemberIndexReadReceiptNeitherAddsNorResurrects(t *testing.T) {
	d := openIdx(t)
	join(t, d, "bob", "c1", 0, models.StatusActive)
	if err := d.UpdateUserChannelReadTime("bob", "c1", time.Now()); err != nil {
		t.Fatal(err)
	}
	uc, err := d.GetUserChannel("bob", "c1")
	if err != nil || uc.LastReadAt.IsZero() || uc.Status != models.StatusActive {
		t.Fatalf("row after receipt: %+v, %v", uc, err)
	}
	want(t, d, "c1", "bob")

	join(t, d, "bob", "c1", 0, models.StatusLeft)
	if err := d.UpdateUserChannelReadTime("bob", "c1", time.Now()); err != db.ErrNotFound {
		t.Fatalf("receipt of a member who left = %v, want ErrNotFound", err)
	}
	want(t, d, "c1")
	if err := d.UpdateUserChannelReadTime("ghost", "c1", time.Now()); err != db.ErrNotFound {
		t.Fatalf("receipt without membership = %v, want ErrNotFound", err)
	}
	want(t, d, "c1")
}

// Deleting a channel removes the memberships one by one (store.DeleteChannel), a deleted user leaves each channel:
// both end with no index entry behind.
func TestMemberIndexChannelAndUserDelete(t *testing.T) {
	d := openIdx(t)
	for _, u := range []string{"a", "b", "c"} {
		join(t, d, u, "doomed", 0, models.StatusActive)
		join(t, d, u, "kept", 0, models.StatusActive)
	}
	for _, m := range memberIDs(t, d, "doomed") {
		if err := d.DeleteUserChannel(m, "doomed"); err != nil {
			t.Fatal(err)
		}
	}
	want(t, d, "doomed")
	want(t, d, "kept", "a", "b", "c")

	memberships, err := d.ListActiveMemberships("b")
	if err != nil {
		t.Fatal(err)
	}
	for _, uc := range memberships {
		if err := d.DeleteUserChannel("b", uc.ChannelID); err != nil {
			t.Fatal(err)
		}
	}
	want(t, d, "kept", "a", "c")
	if n := len(rawKeys(t, d, "cm:")); n != 2 {
		t.Fatalf("%d index entries left, want 2: %v", n, rawKeys(t, d, "cm:"))
	}
}

func TestCountActiveMembersByChannelUsesIndex(t *testing.T) {
	d := openIdx(t)
	join(t, d, "a", "c1", 0, models.StatusActive)
	join(t, d, "b", "c1", 0, models.StatusActive)
	join(t, d, "c", "c1", 0, models.StatusLeft)
	join(t, d, "a", "c2", 0, models.StatusActive)
	got, err := d.CountActiveMembersByChannel()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["c1"] != 2 || got["c2"] != 1 {
		t.Fatalf("counts = %v", got)
	}
}

// forgetIndex puts the database back in the state an older server left it in: membership rows, no index, no marker.
func forgetIndex(t *testing.T, d *db.DB) {
	t.Helper()
	for _, k := range append(rawKeys(t, d, "cm:"), "sys:member_index") {
		if err := d.Engine().Delete([]byte(k)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMemberIndexBackfill(t *testing.T) {
	d := openIdx(t)
	for i := 0; i < 450; i++ { // more than one batch
		join(t, d, "u"+string(rune('a'+i%26))+strings.Repeat("x", i/26), "big", 0, models.StatusActive)
	}
	join(t, d, "alice", "c1", models.RoleOwner, models.StatusActive)
	join(t, d, "bob", "c1", 0, models.StatusActive)
	join(t, d, "carol", "c1", 0, models.StatusBanned)
	join(t, d, "bob", "c2", 0, models.StatusActive)
	bigBefore := memberIDs(t, d, "big")
	forgetIndex(t, d)

	// An entry whose row is gone, and one whose row is no longer active, are dropped by the rebuild.
	if err := d.Engine().Set([]byte("cm:c1:ghost"), []byte(`{"user_id":"ghost"}`)); err != nil {
		t.Fatal(err)
	}
	if err := d.Engine().Set([]byte("cm:c1:carol"), []byte(`{"user_id":"carol"}`)); err != nil {
		t.Fatal(err)
	}

	if err := d.EnsureMemberIndex(); err != nil {
		t.Fatal(err)
	}
	want(t, d, "c1", "alice", "bob")
	want(t, d, "c2", "bob")
	if got := memberIDs(t, d, "big"); strings.Join(got, ",") != strings.Join(bigBefore, ",") {
		t.Fatalf("big channel: %d members after backfill, want %d", len(got), len(bigBefore))
	}
	list, _ := d.ListChannelMembers("c1")
	for _, m := range list {
		if m.UserID == "alice" && m.Role != models.RoleOwner {
			t.Errorf("alice role = %d after backfill", m.Role)
		}
	}
	if _, err := d.Engine().Get([]byte("sys:member_index")); err != nil {
		t.Fatalf("marker not set: %v", err)
	}

	// With the marker set a second call does nothing, even if the index were damaged; a forced rebuild repairs it.
	if err := d.Engine().Delete([]byte("cm:c1:alice")); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureMemberIndex(); err != nil {
		t.Fatal(err)
	}
	want(t, d, "c1", "bob")
	if err := d.RebuildMemberIndex(); err != nil {
		t.Fatal(err)
	}
	want(t, d, "c1", "alice", "bob")
}

func TestMemberIndexBackfillIsInterruptible(t *testing.T) {
	d := openIdx(t)
	join(t, d, "alice", "c1", 0, models.StatusActive)
	join(t, d, "bob", "c1", 0, models.StatusActive)
	forgetIndex(t, d)
	// Half done (one entry written, no marker): running again finishes the job.
	if err := d.Engine().Set([]byte("cm:c1:alice"), []byte(`{"user_id":"alice"}`)); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureMemberIndex(); err != nil {
		t.Fatal(err)
	}
	want(t, d, "c1", "alice", "bob")
	// The half-written entry was replaced by the full one.
	list, _ := d.ListChannelMembers("c1")
	for _, m := range list {
		if m.JoinedAt.IsZero() {
			t.Errorf("%s: entry was not rewritten from its row", m.UserID)
		}
	}
}

// Two servers start together, and live traffic keeps changing memberships while the index is built.
func TestMemberIndexBackfillConcurrent(t *testing.T) {
	d := openIdx(t)
	for i := 0; i < 60; i++ {
		join(t, d, "u"+string(rune('a'+i%26))+strings.Repeat("y", i/26), "room", 0, models.StatusActive)
	}
	forgetIndex(t, d)

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); errs <- d.EnsureMemberIndex() }()
	}
	wg.Add(1)
	go func() { // a member leaves and another joins while the rebuild runs
		defer wg.Done()
		errs <- d.SetUserChannel(&models.UserChannel{UserID: "ua", ChannelID: "room", Status: models.StatusLeft})
		errs <- d.SetUserChannel(&models.UserChannel{UserID: "newbie", ChannelID: "room", Status: models.StatusActive})
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	// Whatever the interleaving, the index equals what the rows say.
	rows, err := d.ListActiveMemberships("ua")
	if err != nil || len(rows) != 0 {
		t.Fatalf("ua still active: %v %v", rows, err)
	}
	if err := d.RebuildMemberIndex(); err != nil {
		t.Fatal(err)
	}
	after := memberIDs(t, d, "room")
	for _, id := range after {
		if id == "ua" {
			t.Fatal("ua left but is still listed")
		}
	}
	found := false
	for _, id := range after {
		found = found || id == "newbie"
	}
	if !found || len(after) != 60 {
		t.Fatalf("room has %d members (newbie listed: %v), want 60 with newbie", len(after), found)
	}
}

func TestListBotIDs(t *testing.T) {
	d := openIdx(t)
	ids, err := d.ListBotIDs()
	if err != nil || len(ids) != 0 {
		t.Fatalf("no bots: %v %v", ids, err)
	}
	for _, id := range []string{"b2", "b1"} {
		if err := d.SetKey(db.BotKey(id), &models.Bot{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	// Other prefixes that merely start with "bot" are not bots.
	if err := d.SetKey(db.BotOwnerKey("owner", "b1"), struct{}{}); err != nil {
		t.Fatal(err)
	}
	ids, err = d.ListBotIDs()
	if err != nil || strings.Join(ids, ",") != "b1,b2" {
		t.Fatalf("bot ids = %v, %v", ids, err)
	}
	if err := d.DeleteKey(db.BotKey("b1")); err != nil {
		t.Fatal(err)
	}
	if ids, _ = d.ListBotIDs(); strings.Join(ids, ",") != "b2" {
		t.Fatalf("after delete = %v", ids)
	}
}

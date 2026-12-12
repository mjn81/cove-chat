package db_test

import (
	"testing"

	"cove/backend/internal/models"
)

func putUser(t *testing.T, d interface{ SetUser(*models.User) error }, id, name, role string) {
	t.Helper()
	if err := d.SetUser(&models.User{ID: id, Username: name, ServerRole: role}); err != nil {
		t.Fatal(err)
	}
}

// Runs on Badger by default and on PostgreSQL with COVE_TEST_POSTGRES_DSN (see dbtest).
func TestMigrateAdminsToModerators_OnceOnly(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	putUser(t, d, "u1", "owner", models.ServerRoleOwner)
	putUser(t, d, "u2", "adm1", models.ServerRoleAdmin)
	putUser(t, d, "u3", "adm2", models.ServerRoleAdmin)
	putUser(t, d, "u4", "mod", models.ServerRoleModerator)
	putUser(t, d, "u5", "plain", "")

	names, err := d.MigrateAdminsToModerators()
	if err != nil || len(names) != 2 {
		t.Fatalf("first run = %v, %v; want 2 accounts", names, err)
	}
	role := func(id string) string {
		u, err := d.GetUser(id)
		if err != nil {
			t.Fatal(err)
		}
		return u.ServerRole
	}
	if role("u1") != "owner" || role("u2") != "moderator" || role("u3") != "moderator" || role("u4") != "moderator" || role("u5") != "" {
		t.Fatalf("roles after migration: %s %s %s %s %s", role("u1"), role("u2"), role("u3"), role("u4"), role("u5"))
	}

	// The owner promotes someone to admin; a restart (the migration runs again) must not undo it.
	putUser(t, d, "u2", "adm1", models.ServerRoleAdmin)
	names, err = d.MigrateAdminsToModerators()
	if err != nil || len(names) != 0 {
		t.Fatalf("second run = %v, %v; want nothing", names, err)
	}
	if role("u2") != "admin" {
		t.Fatalf("a later promotion was undone: %q", role("u2"))
	}
}

func TestMigrateAdminsToModerators_EmptyServerSetsMarker(t *testing.T) {
	t.Parallel()
	d := openIdx(t)
	if names, err := d.MigrateAdminsToModerators(); err != nil || len(names) != 0 {
		t.Fatalf("empty = %v, %v", names, err)
	}
	// An admin that appears afterwards (a fresh promotion) is kept.
	putUser(t, d, "u1", "adm", models.ServerRoleAdmin)
	if names, _ := d.MigrateAdminsToModerators(); len(names) != 0 {
		t.Fatalf("ran again on a marked server: %v", names)
	}
}

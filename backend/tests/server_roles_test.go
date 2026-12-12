package tests

import (
	"net/http"
	"testing"
)

// roleCase is one attempt to change a role: who does it, to whom, which role ("" = remove).
type roleCase struct {
	name   string
	actor  string
	target string
	role   string
	want   int
}

func TestServerRoles_ChangeRules(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, admin, member := e.seedRoles(t)
	mod := e.seedModerator(t, owner)
	tokens := map[string]string{"owner": owner, "admin": admin, "moderator": mod, "member": member}
	for _, n := range []string{"extra", "admin2"} {
		if _, err := e.store.CreateUser(n, testPassword, "chat.test"); err != nil {
			t.Fatal(err)
		}
	}
	// admin2 is a second admin so an admin has an admin to try (and fail) to change.
	resp := e.do(t, "PUT", "/api/admin/admins/admin2", owner, map[string]any{"password": testPassword, "role": "admin"})
	wantStatus(t, resp, http.StatusOK)
	resp.Body.Close()

	cases := []roleCase{
		{"owner makes a moderator", "owner", "extra", "moderator", 200},
		{"owner promotes the moderator to admin", "owner", "extra", "admin", 200},
		{"owner demotes the admin to moderator", "owner", "extra", "moderator", 200},
		{"owner removes the moderator", "owner", "extra", "", 200},
		{"owner cannot touch the owner", "owner", "owner", "moderator", 400},
		{"admin makes a moderator", "admin", "extra", "moderator", 200},
		{"admin cannot make an admin", "admin", "extra", "admin", 403},
		{"admin cannot demote another admin", "admin", "admin2", "moderator", 403},
		{"admin cannot remove another admin", "admin", "admin2", "", 403},
		{"admin cannot touch the owner", "admin", "owner", "", 400},
		{"admin removes the moderator", "admin", "extra", "", 200},
		{"moderator cannot make a moderator", "moderator", "extra", "moderator", 403},
		{"moderator cannot remove a moderator", "moderator", "moderator", "", 403},
		{"member cannot change roles", "member", "extra", "moderator", 403},
		{"an unknown role is refused", "owner", "extra", "superuser", 400},
		{"the owner role cannot be granted", "owner", "extra", "owner", 400},
	}
	for _, c := range cases {
		method, body := "PUT", map[string]any{"password": testPassword, "role": c.role}
		if c.role == "" {
			method, body = "DELETE", map[string]any{"password": testPassword}
		}
		resp := e.do(t, method, "/api/admin/admins/"+c.target, tokens[c.actor], body)
		if resp.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, resp.StatusCode, c.want)
		}
		resp.Body.Close()
	}
}

func TestServerRoles_ListShowsModeratorsAndAuditsChanges(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, admin, _ := e.seedRoles(t)
	mod := e.seedModerator(t, owner)

	resp := e.do(t, "GET", "/api/admin/admins", mod, nil)
	wantStatus(t, resp, http.StatusOK)
	var out struct {
		Admins []struct{ Username, Role string } `json:"admins"`
	}
	readJSON(t, resp, &out)
	roles := map[string]string{}
	for _, a := range out.Admins {
		roles[a.Username] = a.Role
	}
	if roles["owner"] != "owner" || roles["admin"] != "admin" || roles["moderator"] != "moderator" {
		t.Fatalf("team list = %v", roles)
	}
	// The admin may not read an owner-only thing, a moderator reads the panel; both are covered by the RBAC matrix.
	entries, err := e.store.ListAudit(50)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, en := range entries {
		if en.Action == "admin.grant" && en.Target == "moderator moderator" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no audit entry for the moderator grant: %+v", entries)
	}
	_ = admin
}

func TestServerRoles_ModeratorCannotChangeBotSettings(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, admin, _ := e.seedRoles(t)
	mod := e.seedModerator(t, owner)
	body := map[string]any{"changes": map[string]any{"bots.max_per_user": 3}}
	resp := e.do(t, "PATCH", "/api/admin/config", mod, body)
	if resp.StatusCode != http.StatusForbidden || errorCode(t, resp) != "admin.errors.admin_only_setting" {
		t.Fatalf("moderator changing a bots setting: %d", resp.StatusCode)
	}
	resp = e.do(t, "PATCH", "/api/admin/config", admin, body)
	if resp.StatusCode == http.StatusForbidden {
		t.Fatalf("admin changing a bots setting is refused")
	}
	resp.Body.Close()
}

func TestServerRoles_MigrationIsAuditedAsASystemEvent(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, _, _ := e.seedRoles(t)
	_ = owner
	// seedRoles made "admin" an admin through the API; the migration turns that account into a moderator once.
	n, err := e.store.MigrateAdminsToModerators()
	if err != nil || n != 1 {
		t.Fatalf("migration = %d, %v; want 1", n, err)
	}
	u, _ := e.store.GetUserByUsername("admin")
	if u.ServerRole != "moderator" {
		t.Fatalf("role = %q", u.ServerRole)
	}
	entries, _ := e.store.ListAudit(50)
	found := false
	for _, en := range entries {
		if en.Action == "roles.migrated" && en.ActorID == "" {
			found = true
		}
	}
	if !found {
		t.Fatal("no roles.migrated system audit entry")
	}
	// A restart runs it again: no change, no second entry.
	if n, _ := e.store.MigrateAdminsToModerators(); n != 0 {
		t.Fatalf("second run changed %d", n)
	}
	count := 0
	entries, _ = e.store.ListAudit(100)
	for _, en := range entries {
		if en.Action == "roles.migrated" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%d roles.migrated entries, want 1", count)
	}
}

// Creating bots and managing other people's bots needs an admin; a moderator only reads the full list.
func TestServerRoles_BotsAPIByRole(t *testing.T) {
	e := newBotEnv(t)
	mod := e.seedModerator(t, e.owner)
	made := e.createBot(t, e.admin, "adminbot", nil)

	wantStatus(t, e.do(t, "POST", "/api/bots", mod, map[string]any{"username": "modbot"}), http.StatusForbidden)
	wantStatus(t, e.do(t, "POST", "/api/bots", e.member, map[string]any{"username": "memberbot"}), http.StatusForbidden)
	wantStatus(t, e.do(t, "GET", "/api/bots?all=1", mod, nil), http.StatusOK)
	wantStatus(t, e.do(t, "PATCH", "/api/bots/"+made.ID, mod, map[string]any{"description": "x"}), http.StatusNotFound)
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+made.ID, mod, nil), http.StatusNotFound)
	wantStatus(t, e.do(t, "POST", "/api/bots/"+made.ID+"/token", mod, nil), http.StatusNotFound)
	// The owner of the bot, another admin and the server owner may manage it.
	wantStatus(t, e.do(t, "PATCH", "/api/bots/"+made.ID, e.owner, map[string]any{"description": "x"}), http.StatusOK)
}

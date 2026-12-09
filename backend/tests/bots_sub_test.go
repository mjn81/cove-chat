package tests

import (
	"net/http"
	"testing"

	"cove/backend/internal/apistd"
	"cove/backend/internal/config"
)

// subBot is the part of a bot response the sub-bot tests look at.
type subBot struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	OwnerID        string `json:"owner_id"`
	ParentBotID    string `json:"parent_bot_id"`
	ParentUsername string `json:"parent_username"`
	SubBotCount    int    `json:"sub_bot_count"`
	Description    string `json:"description"`
}

// createSub creates a sub-bot as the bot holding token and returns it with its token.
func (e *botEnv) createSub(t *testing.T, token, name string) (subBot, string) {
	t.Helper()
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", token, map[string]any{"username": name, "description": "helper"})
	wantStatus(t, resp, http.StatusCreated)
	var out struct {
		Bot   subBot `json:"bot"`
		Token string `json:"token"`
	}
	readJSON(t, resp, &out)
	if out.Token == "" || out.Bot.ID == "" {
		t.Fatalf("create sub-bot returned no token or id: %+v", out)
	}
	return out.Bot, out.Token
}

func TestSubBots_CreateListGetUpdateRegenerateDelete(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "parentbot", nil)

	sub, subToken := e.createSub(t, parent.Token, "kidone")
	if sub.ParentBotID != parent.ID || sub.ParentUsername != "parentbot" || sub.OwnerID != e.userID(t, "admin") {
		t.Fatalf("sub-bot = %+v", sub)
	}
	// The returned token works.
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me", subToken, nil), http.StatusOK)

	// List and get.
	resp := e.asBot(t, "GET", "/api/bots/me/sub-bots", parent.Token, nil)
	wantStatus(t, resp, http.StatusOK)
	var list struct {
		Items      []subBot `json:"items"`
		CanCreate  bool     `json:"can_create"`
		MaxSubBots int      `json:"max_sub_bots_per_bot"`
	}
	readJSON(t, resp, &list)
	if len(list.Items) != 1 || list.Items[0].ID != sub.ID || !list.CanCreate || list.MaxSubBots != 5 {
		t.Fatalf("list = %+v", list)
	}
	resp = e.asBot(t, "GET", "/api/bots/me/sub-bots/"+sub.ID, parent.Token, nil)
	wantStatus(t, resp, http.StatusOK)

	// Update.
	resp = e.asBot(t, "PATCH", "/api/bots/me/sub-bots/"+sub.ID, parent.Token, map[string]any{"description": "changed"})
	wantStatus(t, resp, http.StatusOK)
	var upd subBot
	readJSON(t, resp, &upd)
	if upd.Description != "changed" {
		t.Fatalf("description = %q", upd.Description)
	}
	resp = e.asBot(t, "PATCH", "/api/bots/me/sub-bots/"+sub.ID, parent.Token, map[string]any{"avatar_id": "nofile"})
	wantStatus(t, resp, http.StatusBadRequest)

	// Regenerate: the old token stops working at once.
	resp = e.asBot(t, "POST", "/api/bots/me/sub-bots/"+sub.ID+"/token", parent.Token, nil)
	wantStatus(t, resp, http.StatusOK)
	var tok struct {
		Token string `json:"token"`
	}
	readJSON(t, resp, &tok)
	if tok.Token == "" || tok.Token == subToken {
		t.Fatal("regenerate must return a new token")
	}
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me", subToken, nil), http.StatusUnauthorized)
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me", tok.Token, nil), http.StatusOK)

	// The parent shows its sub-bot count to its owner.
	resp = e.do(t, "GET", "/api/bots/"+parent.ID, e.admin, nil)
	var pv subBot
	readJSON(t, resp, &pv)
	if pv.SubBotCount != 1 || pv.ParentBotID != "" {
		t.Fatalf("parent view = %+v", pv)
	}

	// Delete.
	wantStatus(t, e.asBot(t, "DELETE", "/api/bots/me/sub-bots/"+sub.ID, parent.Token, nil), http.StatusOK)
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me", tok.Token, nil), http.StatusUnauthorized)
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me/sub-bots/"+sub.ID, parent.Token, nil), http.StatusNotFound)
	// The slot is free again and the name can be reused.
	e.createSub(t, parent.Token, "kidone")
}

func TestSubBots_LimitAndZeroDisables(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	e.setBots(func(c *config.BotsConfig) { c.MaxSubBotsPerBot = 2 })
	parent := e.createBot(t, e.admin, "parentbot", nil)
	e.createSub(t, parent.Token, "kidone")
	e.createSub(t, parent.Token, "kidtwo")
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", parent.Token, map[string]any{"username": "kidthree"})
	wantCode(t, resp, http.StatusConflict, apistd.CodeSubBotLimit)

	// Sub-bots do not count toward the person's own limit: the admin can still create bots up to the cap.
	e.setBots(func(c *config.BotsConfig) { c.MaxPerUser = 2 })
	e.createBot(t, e.admin, "second", nil) // parentbot + second = 2
	resp = e.do(t, "POST", "/api/bots", e.admin, map[string]any{"username": "third"})
	wantCode(t, resp, http.StatusConflict, apistd.CodeBotLimitReached)
	// And the human's list says so: two own bots, the cap reached, even though three bots are listed.
	resp = e.do(t, "GET", "/api/bots", e.admin, nil)
	var page struct {
		Items     []subBot `json:"items"`
		CanCreate bool     `json:"can_create"`
	}
	readJSON(t, resp, &page)
	if len(page.Items) != 4 || page.CanCreate {
		t.Fatalf("list = %d items, can_create %v", len(page.Items), page.CanCreate)
	}

	// 0 switches sub-bot creation off entirely.
	e.setBots(func(c *config.BotsConfig) { c.MaxSubBotsPerBot = 0 })
	resp = e.asBot(t, "POST", "/api/bots/me/sub-bots", parent.Token, map[string]any{"username": "kidfour"})
	wantCode(t, resp, http.StatusConflict, apistd.CodeSubBotLimit)
	// Existing sub-bots keep working and stay manageable.
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me/sub-bots", parent.Token, nil), http.StatusOK)
	// The limit is validated like the other bot settings.
	resp = e.patchConfig(t, e.admin, map[string]any{"bots.max_sub_bots_per_bot": 51})
	wantStatus(t, resp, http.StatusBadRequest)
	resp = e.patchConfig(t, e.admin, map[string]any{"bots.max_sub_bots_per_bot": 3})
	wantStatus(t, resp, http.StatusOK)
	e.createSub(t, parent.Token, "kidfive")
}

func TestSubBots_OneLevelOnly(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "parentbot", nil)
	_, subToken := e.createSub(t, parent.Token, "kidone")
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", subToken, map[string]any{"username": "grandkid"})
	wantCode(t, resp, http.StatusForbidden, apistd.CodeSubBotNesting)
}

func TestSubBots_CreationPolicy(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	// A person with a bot of their own (created by an admin on their behalf is not possible, so the admin allows users).
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationUsers })
	memberBot := e.createBot(t, e.member, "membot", nil)
	// Creation is now restricted to admins again: the non-admin's bot may still create sub-bots (the admin opted in
	// with a positive bots.max_sub_bots_per_bot) ...
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationAdmins })
	e.createSub(t, memberBot.Token, "memkid")
	// ... but not when creation is disabled for everyone, nor when the Bot API is off.
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationDisabled })
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", memberBot.Token, map[string]any{"username": "memkid2"})
	wantStatus(t, resp, http.StatusForbidden)
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationUsers; c.Enabled = false })
	resp = e.asBot(t, "POST", "/api/bots/me/sub-bots", memberBot.Token, map[string]any{"username": "memkid2"})
	wantCode(t, resp, http.StatusForbidden, apistd.CodeBotsDisabled)
}

func TestSubBots_ValidationAndNames(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "parentbot", nil)
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", parent.Token, map[string]any{"username": "Bad Name"})
	wantStatus(t, resp, http.StatusBadRequest)
	resp = e.asBot(t, "POST", "/api/bots/me/sub-bots", parent.Token, map[string]any{"username": "member"})
	wantStatus(t, resp, http.StatusConflict)
	// "name" is accepted as the username.
	resp = e.asBot(t, "POST", "/api/bots/me/sub-bots", parent.Token, map[string]any{"name": "named"})
	wantStatus(t, resp, http.StatusCreated)
}

func TestSubBots_OtherBotsCannotTouchThem(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	a := e.createBot(t, e.admin, "bota", nil)
	b := e.createBot(t, e.admin, "botb", nil) // same owner, different parent
	sub, _ := e.createSub(t, a.Token, "akid")

	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/bots/me/sub-bots/" + sub.ID},
		{"PATCH", "/api/bots/me/sub-bots/" + sub.ID},
		{"DELETE", "/api/bots/me/sub-bots/" + sub.ID},
		{"POST", "/api/bots/me/sub-bots/" + sub.ID + "/token"},
		// An ordinary bot is not a sub-bot either.
		{"GET", "/api/bots/me/sub-bots/" + a.ID},
		{"DELETE", "/api/bots/me/sub-bots/" + a.ID},
	} {
		resp := e.asBot(t, rt.method, rt.path, b.Token, map[string]any{"description": "x"})
		wantStatus(t, resp, http.StatusNotFound)
	}
	resp := e.asBot(t, "GET", "/api/bots/me/sub-bots", b.Token, nil)
	var list struct {
		Items []subBot `json:"items"`
	}
	readJSON(t, resp, &list)
	if len(list.Items) != 0 {
		t.Fatalf("another bot's list must be empty: %+v", list)
	}
	// A bot of another owner neither.
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationUsers })
	m := e.createBot(t, e.member, "botm", nil)
	wantStatus(t, e.asBot(t, "DELETE", "/api/bots/me/sub-bots/"+sub.ID, m.Token, nil), http.StatusNotFound)
	if _, err := e.store.GetBot(sub.ID); err != nil {
		t.Fatalf("sub-bot must survive: %v", err)
	}
	// A person who does not own the parent gets a 404 on the management API.
	wantStatus(t, e.do(t, "GET", "/api/bots/"+sub.ID, e.member, nil), http.StatusNotFound)
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+sub.ID, e.member, nil), http.StatusNotFound)
}

func TestSubBots_OwnerAndAdminManageAndCascade(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationUsers })
	parent := e.createBot(t, e.member, "parentbot", nil)
	s1, s1Token := e.createSub(t, parent.Token, "kidone")
	s2, _ := e.createSub(t, parent.Token, "kidtwo")

	// The owner sees the sub-bots in their own list, with the parent.
	resp := e.do(t, "GET", "/api/bots", e.member, nil)
	var page struct {
		Items []subBot `json:"items"`
	}
	readJSON(t, resp, &page)
	if len(page.Items) != 3 {
		t.Fatalf("owner list has %d bots, want 3", len(page.Items))
	}
	// An admin sees them all too, with the parent.
	resp = e.do(t, "GET", "/api/bots?all=1", e.admin, nil)
	readJSON(t, resp, &page)
	withParent := 0
	for _, b := range page.Items {
		if b.ParentBotID == parent.ID && b.ParentUsername == "parentbot" {
			withParent++
		}
	}
	if len(page.Items) != 3 || withParent != 2 {
		t.Fatalf("admin list = %+v", page.Items)
	}
	resp = e.do(t, "GET", "/api/bots/"+parent.ID, e.member, nil)
	var pv subBot
	readJSON(t, resp, &pv)
	if pv.SubBotCount != 2 {
		t.Fatalf("sub_bot_count = %d, want 2", pv.SubBotCount)
	}

	// The owner can manage one sub-bot: rotate the token, then delete it.
	wantStatus(t, e.do(t, "POST", "/api/bots/"+s1.ID+"/token", e.member, nil), http.StatusOK)
	wantStatus(t, e.asBot(t, "GET", "/api/bots/me", s1Token, nil), http.StatusUnauthorized)
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+s1.ID, e.member, nil), http.StatusOK)
	// An admin can delete any: removing the parent takes the remaining sub-bot along.
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+parent.ID, e.admin, nil), http.StatusOK)
	for _, id := range []string{parent.ID, s1.ID, s2.ID} {
		if _, err := e.store.GetBot(id); err == nil {
			t.Errorf("bot %s must be gone", id)
		}
		if u, _ := e.store.GetUser(id); u != nil {
			t.Errorf("user record of %s must be gone", id)
		}
	}
	// A parent delete by its owner cascades as well.
	p2 := e.createBot(t, e.member, "parenttwo", nil)
	k, _ := e.createSub(t, p2.Token, "kidthree")
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+p2.ID, e.member, nil), http.StatusOK)
	if _, err := e.store.GetBot(k.ID); err == nil {
		t.Fatal("the sub-bot must be deleted with its parent")
	}
}

func TestSubBots_DeletingTheOwnerDeletesTheTree(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	e.setBots(func(c *config.BotsConfig) { c.Creation = config.BotCreationUsers })
	parent := e.createBot(t, e.member, "parentbot", nil)
	k, _ := e.createSub(t, parent.Token, "kidone")
	wantStatus(t, e.do(t, "DELETE", "/api/users/me", e.member, map[string]string{"password": testPassword}), http.StatusOK)
	for _, id := range []string{parent.ID, k.ID} {
		if _, err := e.store.GetBot(id); err == nil {
			t.Errorf("bot %s must be gone with its owner", id)
		}
	}
}

func TestSubBots_UserPayloadsCarryTheParent(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "parentbot", nil)
	sub, _ := e.createSub(t, parent.Token, "kidone")
	ch := e.channel(t, "room")
	e.install(t, ch, parent.ID)
	e.install(t, ch, sub.ID)

	resp := e.do(t, "GET", "/api/users/"+sub.ID, e.member, nil)
	wantStatus(t, resp, http.StatusOK)
	var u struct {
		IsBot          bool   `json:"is_bot"`
		ParentBotID    string `json:"parent_bot_id"`
		ParentUsername string `json:"parent_username"`
	}
	readJSON(t, resp, &u)
	if !u.IsBot || u.ParentBotID != parent.ID || u.ParentUsername != "parentbot" {
		t.Fatalf("user = %+v", u)
	}
	// An ordinary bot has no parent.
	resp = e.do(t, "GET", "/api/users/"+parent.ID, e.member, nil)
	u.ParentBotID, u.ParentUsername = "", ""
	readJSON(t, resp, &u)
	if u.ParentBotID != "" || u.ParentUsername != "" {
		t.Fatalf("parent user = %+v", u)
	}

	resp = e.do(t, "GET", "/api/channels/"+ch, e.owner, nil)
	wantStatus(t, resp, http.StatusOK)
	var c struct {
		MemberBots       map[string]bool   `json:"member_bots"`
		MemberBotParents map[string]string `json:"member_bot_parents"`
	}
	readJSON(t, resp, &c)
	if !c.MemberBots[sub.ID] || c.MemberBotParents[sub.ID] != "parentbot" || len(c.MemberBotParents) != 1 {
		t.Fatalf("channel = %+v", c)
	}
}

func TestSubBots_AuditTrail(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "parentbot", nil)
	k, _ := e.createSub(t, parent.Token, "kidone")
	wantStatus(t, e.asBot(t, "DELETE", "/api/bots/me/sub-bots/"+k.ID, parent.Token, nil), http.StatusOK)
	e.createSub(t, parent.Token, "kidtwo")
	wantStatus(t, e.do(t, "DELETE", "/api/bots/"+parent.ID, e.admin, nil), http.StatusOK)

	resp := e.do(t, "GET", "/api/admin/audit?limit=100", e.owner, nil)
	var audit struct {
		Items []struct {
			Action string `json:"action"`
			Target string `json:"target"`
		} `json:"items"`
	}
	readJSON(t, resp, &audit)
	count := map[string]int{}
	for _, it := range audit.Items {
		count[it.Action]++
	}
	if count["bot.sub_create"] != 2 || count["bot.sub_delete"] != 2 || count["bot.delete"] != 1 {
		t.Fatalf("audit counts = %v", count)
	}
}

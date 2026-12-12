package tests

import (
	"net/http"
	"net/url"
	"testing"
)

// listingCard is the part of a search item or bot profile these tests read.
type listingCard struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Listed       bool   `json:"listed"`
	Verified     bool   `json:"verified"`
	CanMessage   bool   `json:"can_message"`
	CanAddToChat bool   `json:"can_add_to_chat"`
	AddedBy      string `json:"added_by"`
	Commands     []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"commands"`
}

// searchHas reports whether the user search shows an account with this username.
func (e *botEnv) searchHas(t *testing.T, token, name string) bool {
	t.Helper()
	resp := e.do(t, "GET", "/api/users?q="+url.QueryEscape(name), token, nil)
	wantStatus(t, resp, http.StatusOK)
	var out struct {
		Items []struct {
			Username string `json:"username"`
			IsBot    bool   `json:"is_bot"`
		} `json:"items"`
	}
	readJSON(t, resp, &out)
	for _, u := range out.Items {
		if u.Username == name {
			return true
		}
	}
	return false
}

func (e *botEnv) setListed(t *testing.T, token, botID string, on bool, want int) {
	t.Helper()
	resp := e.do(t, "PUT", "/api/admin/bots/"+botID+"/listed", token, map[string]any{"listed": on})
	wantStatus(t, resp, want)
	resp.Body.Close()
}

func (e *botEnv) lookup(t *testing.T, token, name string) int {
	t.Helper()
	resp := e.do(t, "GET", "/api/users/lookup?username="+url.QueryEscape(name), token, nil)
	defer resp.Body.Close()
	return resp.StatusCode
}

func TestBotListing_NewServerBotIsListedForEveryone(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)

	if !m.searchHas(t, m.member, bot.Username) {
		t.Fatal("a member cannot find the listed bot in search")
	}
	resp := m.do(t, "GET", "/api/bots/"+bot.BotID+"/profile", m.member, nil)
	wantStatus(t, resp, http.StatusOK)
	var prof listingCard
	readJSON(t, resp, &prof)
	if prof.Kind != "marketplace" || !prof.Listed || prof.CanAddToChat || prof.AddedBy != "admin" || prof.Name == "" || len(prof.Commands) == 0 || !prof.CanMessage {
		t.Fatalf("profile = %+v", prof)
	}
	// An admin may add it to a chat; an ordinary member may not (the existing channel rules are not widened).
	resp = m.do(t, "GET", "/api/bots/"+bot.BotID+"/profile", m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	readJSON(t, resp, &prof)
	if !prof.CanAddToChat {
		t.Fatalf("an admin cannot add the bot: %+v", prof)
	}

	// The member opens a chat with it.
	wantStatus(t, m.do(t, "POST", "/api/bots/"+bot.BotID+"/start", m.member, nil), http.StatusCreated)
	if m.lookup(t, m.member, bot.Username) != http.StatusOK {
		t.Fatal("lookup of a listed bot failed")
	}
	// ...but still cannot put it into a chat.
	ch := m.channel(t, "general")
	wantStatus(t, m.do(t, "PUT", "/api/channels/"+ch+"/bots/"+bot.BotID, m.member, nil), http.StatusForbidden)
}

func TestBotListing_UnlistedBotIsHiddenAndCannotBeMessaged(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	m.setListed(t, m.admin, bot.BotID, false, http.StatusOK)

	if m.searchHas(t, m.member, bot.Username) || m.searchHas(t, m.member, bot.Username) {
		t.Fatal("an unlisted bot shows up for a member")
	}
	wantStatus(t, m.do(t, "GET", "/api/bots/"+bot.BotID+"/profile", m.member, nil), http.StatusNotFound)
	wantStatus(t, m.do(t, "POST", "/api/bots/"+bot.BotID+"/start", m.member, nil), http.StatusNotFound)
	if got := m.lookup(t, m.member, bot.Username); got != http.StatusNotFound {
		t.Fatalf("lookup of an unlisted bot = %d, want 404", got)
	}
	// Admins and the owner still find it.
	for _, tok := range []string{m.admin, m.owner} {
		if !m.searchHas(t, tok, bot.Username) || !m.searchHas(t, tok, bot.Username) {
			t.Fatal("admins no longer find the unlisted bot")
		}
	}
	// Listing it again brings it back.
	m.setListed(t, m.admin, bot.BotID, true, http.StatusOK)
	if !m.searchHas(t, m.member, bot.Username) {
		t.Fatal("the bot did not come back")
	}
}

func TestBotListing_InstallChoiceAndOnlyAdminsChangeIt(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	mod := m.seedModerator(t, m.owner)

	resp := m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.dice", "listed": false})
	wantStatus(t, resp, http.StatusCreated)
	var bot installedBot
	readJSON(t, resp, &bot)
	if m.searchHas(t, m.member, bot.Username) {
		t.Fatal("installed as unlisted but a member finds it")
	}

	m.setListed(t, m.member, bot.BotID, true, http.StatusForbidden)
	m.setListed(t, mod, bot.BotID, true, http.StatusForbidden)
	m.setListed(t, "", bot.BotID, true, http.StatusUnauthorized)
	m.setListed(t, m.admin, "no-such-bot", true, http.StatusNotFound)
	if m.searchHas(t, m.member, bot.Username) {
		t.Fatal("a refused call listed the bot")
	}
	// A moderator may only view it in the admin panel; it is not in the search for them.
	if m.searchHas(t, mod, bot.Username) {
		t.Fatal("a moderator sees the unlisted bot in the search")
	}
	m.setListed(t, m.owner, bot.BotID, true, http.StatusOK)
	if !m.searchHas(t, m.member, bot.Username) {
		t.Fatal("the owner could not list the bot")
	}
	m.setListed(t, m.admin, bot.BotID, false, http.StatusOK)

	var inst struct {
		Items []installedBot2 `json:"items"`
	}
	readJSON(t, m.do(t, "GET", "/api/admin/marketplace/installed", m.admin, nil), &inst)
	if len(inst.Items) != 1 || inst.Items[0].Listed {
		t.Fatalf("installed list = %+v", inst.Items)
	}

	var audit struct {
		Items []struct {
			Action string `json:"action"`
			Target string `json:"target"`
		} `json:"items"`
	}
	readJSON(t, m.do(t, "GET", "/api/admin/audit", m.owner, nil), &audit)
	seen := map[string]bool{}
	for _, en := range audit.Items {
		if en.Target == bot.Username {
			seen[en.Action] = true
		}
	}
	if !seen["bot.list"] || !seen["bot.unlist"] {
		t.Fatalf("audit log = %+v", audit.Items)
	}
}

type installedBot2 struct {
	BotID  string `json:"bot_id"`
	Listed bool   `json:"listed"`
}

func TestBotListing_DisabledBotsAreHidden(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	wantStatus(t, m.do(t, "PATCH", "/api/bots/"+bot.BotID, m.admin, map[string]any{"disabled": true}), http.StatusOK)

	if m.searchHas(t, m.member, bot.Username) || m.searchHas(t, m.member, bot.Username) {
		t.Fatal("a disabled bot is findable")
	}
	wantStatus(t, m.do(t, "GET", "/api/bots/"+bot.BotID+"/profile", m.member, nil), http.StatusNotFound)
	wantStatus(t, m.do(t, "POST", "/api/bots/"+bot.BotID+"/start", m.member, nil), http.StatusNotFound)
}

func TestBotListing_OtherBotsKeepTheirOwnRules(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	priv := e.createBot(t, e.admin, "privbot", nil)
	pub := e.createBot(t, e.admin, "pubbot", map[string]any{"public": true})

	// Only server bots have the listing switch.
	e.setListed(t, e.admin, priv.ID, true, http.StatusBadRequest)
	if e.searchHas(t, e.member, "privbot") || e.searchHas(t, e.member, "privbot") {
		t.Fatal("a private bot is findable")
	}
	if !e.searchHas(t, e.member, "pubbot") {
		t.Fatal("a public bot is missing from the search")
	}
	var card listingCard
	resp := e.do(t, "GET", "/api/bots/"+pub.ID+"/profile", e.member, nil)
	wantStatus(t, resp, http.StatusOK)
	readJSON(t, resp, &card)
	if card.Kind != "user" || !card.CanAddToChat || card.AddedBy != "" {
		t.Fatalf("public user bot profile = %+v", card)
	}
	wantStatus(t, e.do(t, "GET", "/api/bots/"+priv.ID+"/profile", e.member, nil), http.StatusNotFound)
	// The owner sees their own private bot in the search.
	if !e.searchHas(t, e.admin, "privbot") {
		t.Fatal("the owner does not see their own bot")
	}
}

func TestBotListing_LookupHidesBlockedAndMissingAccounts(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	if e.lookup(t, e.member, "ADMIN") != http.StatusOK { // names are compared without case
		t.Fatal("lookup of a person failed")
	}
	if got := e.lookup(t, e.member, "nobody-here"); got != http.StatusNotFound {
		t.Fatalf("missing account = %d", got)
	}
	wantStatus(t, e.do(t, "GET", "/api/users/lookup", e.member, nil), http.StatusBadRequest)
	wantStatus(t, e.do(t, "GET", "/api/users/lookup?username=admin", "", nil), http.StatusUnauthorized)

	adminID := e.userID(t, "admin")
	wantStatus(t, e.do(t, "PUT", "/api/users/"+adminID+"/relationship", e.member, map[string]any{"action": "block"}), http.StatusOK)
	if got := e.lookup(t, e.member, "admin"); got != http.StatusNotFound {
		t.Fatalf("an account the caller blocked = %d, want 404", got)
	}
	if got := e.lookup(t, e.admin, "member"); got != http.StatusNotFound {
		t.Fatalf("an account that blocked the caller = %d, want 404", got)
	}
}

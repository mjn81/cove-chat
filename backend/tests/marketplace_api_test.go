package tests

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"

	"cove/backend/internal/config"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
)

type mpListResponse struct {
	Enabled       bool   `json:"enabled"`
	Source        string `json:"source"`
	Error         string `json:"error"`
	Signed        bool   `json:"signed"`
	ServerVersion string `json:"server_version"`
	Items         []struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		AvatarURL  string `json:"avatar_url"`
		Compatible bool   `json:"compatible"`
		Kind       string `json:"kind"`
		Installs   []struct {
			BotID           string `json:"bot_id"`
			Username        string `json:"username"`
			UpdateAvailable bool   `json:"update_available"`
		} `json:"installs"`
	} `json:"items"`
}

func (m *mpEnv) list(t *testing.T, query string) mpListResponse {
	t.Helper()
	resp := m.do(t, "GET", "/api/admin/marketplace"+query, m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	var out mpListResponse
	readJSON(t, resp, &out)
	return out
}

func (m *mpEnv) installed(t *testing.T) []installedBot {
	t.Helper()
	resp := m.do(t, "GET", "/api/admin/marketplace/installed", m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	var out struct {
		Items []installedBot `json:"items"`
	}
	readJSON(t, resp, &out)
	return out.Items
}

// errorOf reads the standard error envelope of a failed response.
func errorOf(t *testing.T, resp *http.Response, wantStatusCode int) (msg string, details map[string]string) {
	t.Helper()
	wantStatus(t, resp, wantStatusCode)
	var env struct {
		Error   string            `json:"error"`
		Details map[string]string `json:"details"`
	}
	readJSON(t, resp, &env)
	return env.Error, env.Details
}

func TestMarketplace_OnlyAdminsMayUseIt(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)

	calls := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/admin/marketplace", nil},
		{"GET", "/api/admin/marketplace/installed", nil},
		{"POST", "/api/admin/marketplace/install", map[string]any{"id": "dev.covechat.dice"}},
		{"PATCH", "/api/admin/marketplace/installed/" + bot.BotID, map[string]any{"config": map[string]any{}}},
		{"POST", "/api/admin/marketplace/installed/" + bot.BotID + "/update", nil},
		{"DELETE", "/api/admin/marketplace/installed/" + bot.BotID, nil},
	}
	for _, c := range calls {
		wantStatus(t, m.do(t, c.method, c.path, m.member, c.body), http.StatusForbidden)
		wantStatus(t, m.do(t, c.method, c.path, "", c.body), http.StatusUnauthorized)
	}
	// Nothing happened to the bot.
	if got := m.installed(t); len(got) != 1 {
		t.Fatalf("installed = %+v", got)
	}
}

func TestMarketplace_BrowseCacheAndOfflineFallback(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	got := m.list(t, "")
	if !got.Enabled || got.Source != marketplace.SourceRemote || got.Error != "" || len(got.Items) != 7 || got.ServerVersion != "0.12.0" {
		t.Fatalf("list = %+v", got)
	}
	for _, it := range got.Items {
		// The server serves the avatar itself (as a data URL), so the screens never load it from the catalog host.
		if !it.Compatible || strings.Contains(it.AvatarURL, m.catSrv.URL) || !isPNGDataURL(it.AvatarURL) {
			t.Fatalf("item %+v", it)
		}
	}

	// A change on the site is not seen until the cache expires or the admin refreshes.
	m.editCatalog(func(c *marketplace.Catalog) { c.Bots = c.Bots[:3] })
	if got := m.list(t, ""); len(got.Items) != 7 {
		t.Fatalf("not cached: %d items", len(got.Items))
	}
	if got := m.list(t, "?refresh=1"); len(got.Items) != 3 {
		t.Fatalf("refresh: %d items", len(got.Items))
	}

	// The site goes away: the last good copy is shown and says so; with nothing cached the built-in list is.
	m.setCatalogDown(true)
	got = m.list(t, "?refresh=1")
	if got.Source != marketplace.SourceStale || got.Error != marketplace.ErrCodeFetch || len(got.Items) != 3 {
		t.Fatalf("stale = %+v", got)
	}
	m.settings.SetMarketplace(config.MarketplaceConfig{Enabled: true, URL: m.catSrv.URL + "/other/catalog.json"})
	got = m.list(t, "")
	if got.Source != marketplace.SourceBuiltin || got.Error != marketplace.ErrCodeFetch || len(got.Items) != 7 {
		t.Fatalf("built-in = %+v", got)
	}
	// The embedded avatars show offline too.
	for _, it := range got.Items {
		if !isPNGDataURL(it.AvatarURL) {
			t.Fatalf("built-in avatar of %s: %q", it.ID, it.AvatarURL)
		}
	}
	// And the built-in list is installable while offline.
	resp := m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.dice"})
	wantStatus(t, resp, http.StatusCreated)
}

func TestMarketplace_DisabledShowsNothingAndRefusesInstalls(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)

	m.settings.SetMarketplace(config.MarketplaceConfig{Enabled: false, URL: m.catSrv.URL + "/marketplace/v1/catalog.json"})
	if got := m.list(t, ""); got.Enabled || len(got.Items) != 0 {
		t.Fatalf("disabled list = %+v", got)
	}
	wantStatus(t, m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.welcome"}), http.StatusForbidden)
	wantStatus(t, m.do(t, "POST", "/api/admin/marketplace/installed/"+bot.BotID+"/update", m.admin, nil), http.StatusForbidden)

	// What is installed stays visible and removable, but stops answering.
	if got := m.installed(t); len(got) != 1 {
		t.Fatalf("installed = %+v", got)
	}
	m.send(t, bot, ch, "!flip")
	if got := m.botMessages(t, ch, bot.BotID); len(got) != 0 {
		t.Fatalf("a bot answered while the marketplace is off: %+v", got)
	}
	wantStatus(t, m.do(t, "DELETE", "/api/admin/marketplace/installed/"+bot.BotID, m.admin, nil), http.StatusOK)
}

func TestMarketplace_InstallCreatesAnOrdinaryBotAccount(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	if bot.Username != "dice" || bot.Version != "1.0.0" || bot.Kind != marketplace.KindCommands || bot.Name != "Dice & 8-Ball" {
		t.Fatalf("installed = %+v", bot)
	}

	// It is a normal bot: owned by the admin who installed it, with the marketplace id and version recorded.
	b, err := m.store.GetBot(bot.BotID)
	if err != nil {
		t.Fatal(err)
	}
	if b.OwnerID != m.userID(t, "admin") || b.MarketplaceID != "dev.covechat.dice" || b.MarketplaceVersion != "1.0.0" || b.Public {
		t.Fatalf("bot = %+v", b)
	}
	if u, _ := m.store.GetUser(bot.BotID); u == nil || !u.IsBot() {
		t.Fatalf("user = %+v", u)
	}
	// It shows up in the Bots list, with the marketplace tag data.
	resp := m.do(t, "GET", "/api/bots?all=1", m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	var list struct {
		Items []struct {
			ID                 string `json:"id"`
			MarketplaceID      string `json:"marketplace_id"`
			MarketplaceVersion string `json:"marketplace_version"`
			CommandCount       int    `json:"command_count"`
		} `json:"items"`
	}
	readJSON(t, resp, &list)
	if len(list.Items) != 1 || list.Items[0].MarketplaceID != "dev.covechat.dice" || list.Items[0].MarketplaceVersion != "1.0.0" || list.Items[0].CommandCount != 4 {
		t.Fatalf("bots list = %+v", list.Items)
	}
	cmds, _ := m.store.ListBotCommands(bot.BotID, "global")
	if len(cmds) != 4 {
		t.Fatalf("commands = %d", len(cmds))
	}

	// The same entry can be installed again; the username gets a suffix.
	second := m.installBot(t, "dev.covechat.dice", nil)
	if second.Username != "dice_2" {
		t.Fatalf("second username = %q", second.Username)
	}
	// An explicit username that is taken is refused instead.
	resp = m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.dice", "username": "dice"})
	wantStatus(t, resp, http.StatusConflict)
	resp = m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.dice", "username": "Bad Name"})
	wantStatus(t, resp, http.StatusBadRequest)
	resp = m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.dice", "username": "rolls"})
	wantStatus(t, resp, http.StatusCreated)

	// Unknown entries are a 404.
	wantStatus(t, m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.nobody.nothing"}), http.StatusNotFound)

	// It was written to the audit log.
	for _, action := range []string{"marketplace.install"} {
		if !m.auditHas(t, action) {
			t.Errorf("no %s audit entry", action)
		}
	}
}

func (m *mpEnv) auditHas(t *testing.T, action string) bool {
	t.Helper()
	resp := m.do(t, "GET", "/api/admin/audit", m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return strings.Contains(string(raw), `"`+action+`"`)
}

func TestMarketplace_InstallChecksTheServerVersionAndTheConfig(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)

	// An entry that needs a newer server than this one.
	m.editCatalog(func(c *marketplace.Catalog) { c.Bots[0].MinServerVersion = "9.0.0" })
	msg, details := errorOf(t, m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": m.catalog.Bots[0].ID}), http.StatusConflict)
	if msg != "admin.errors.marketplace_server_too_old" || details["min_server_version"] != "9.0.0" {
		t.Fatalf("too old: %q %v", msg, details)
	}
	if got := m.list(t, "?refresh=1"); got.Items[0].Compatible {
		t.Fatal("the list must say the entry is not compatible")
	}

	// Config validation: every refusal names the setting and the reason, and nothing is created.
	standup := "dev.covechat.standup"
	for name, tc := range map[string]struct {
		cfg    map[string]any
		key    string
		reason string
	}{
		"bad time":        {map[string]any{"time": "25:61"}, "time", "pattern"},
		"bad timezone":    {map[string]any{"timezone": "Mars/Base"}, "timezone", "format"},
		"bad days":        {map[string]any{"days": "someday"}, "days", "option"},
		"unknown setting": {map[string]any{"colour": "red"}, "colour", "unknown"},
		"wrong type":      {map[string]any{"message": 12}, "message", "type"},
		"too long":        {map[string]any{"message": strings.Repeat("x", 601)}, "message", "length"},
		"missing chat":    {map[string]any{"channel": "no-such-channel"}, "channel", "channel"},
	} {
		msg, details := errorOf(t, m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": standup, "config": tc.cfg}), http.StatusBadRequest)
		if msg != "admin.errors.marketplace_config_invalid" || details["key"] != tc.key || details["reason"] != tc.reason {
			t.Errorf("%s: %q %v", name, msg, details)
		}
	}
	// Required settings without a default must be given.
	msg, details = errorOf(t, m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": "dev.covechat.news"}), http.StatusBadRequest)
	if msg != "admin.errors.marketplace_config_invalid" || details["key"] != "feed_url" || details["reason"] != "required" {
		t.Fatalf("missing feed: %q %v", msg, details)
	}
	if got := m.installed(t); len(got) != 0 {
		t.Fatalf("a refused install left bots behind: %+v", got)
	}

	// A group chat is accepted as the target; a DM-like or foreign id is not.
	ch := m.channel(t, "standups")
	bot := m.installBot(t, standup, map[string]any{"channel": ch, "time": "10:15", "days": "mon"})
	if bot.Config["channel"] != ch || bot.Config["time"] != "10:15" || bot.Config["timezone"] != "UTC" {
		t.Fatalf("config = %v", bot.Config)
	}
}

func TestMarketplace_ConfigurePersistsAndValidates(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.faq", nil)
	path := "/api/admin/marketplace/installed/" + bot.BotID

	resp := m.do(t, "PATCH", path, m.admin, map[string]any{"config": map[string]any{"entries": "parking | Behind the building."}})
	wantStatus(t, resp, http.StatusOK)
	var out installedBot
	readJSON(t, resp, &out)
	if out.Config["entries"] != "parking | Behind the building." || out.Config["not_found"] == "" {
		t.Fatalf("config = %v", out.Config)
	}
	in, _ := m.store.GetMarketplaceInstall(bot.BotID)
	if in.Config["entries"] != "parking | Behind the building." {
		t.Fatalf("not stored: %v", in.Config)
	}

	// An invalid change is refused as a whole and changes nothing.
	msg, details := errorOf(t, m.do(t, "PATCH", path, m.admin, map[string]any{"config": map[string]any{"entries": "", "not_found": strings.Repeat("x", 301)}}), http.StatusBadRequest)
	if msg != "admin.errors.marketplace_config_invalid" || details["reason"] == "" {
		t.Fatalf("%q %v", msg, details)
	}
	in, _ = m.store.GetMarketplaceInstall(bot.BotID)
	if in.Config["entries"] != "parking | Behind the building." {
		t.Fatalf("a refused change was stored: %v", in.Config)
	}
	// Only marketplace bots can be configured this way.
	plain := m.createBot(t, m.admin, "plainbot", nil)
	wantStatus(t, m.do(t, "PATCH", "/api/admin/marketplace/installed/"+plain.ID, m.admin, map[string]any{"config": map[string]any{}}), http.StatusNotFound)
	if !m.auditHas(t, "marketplace.config") {
		t.Error("no marketplace.config audit entry")
	}
}

func TestMarketplace_UpdateToANewerVersion(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	faq := m.installBot(t, "dev.covechat.faq", map[string]any{"entries": "wifi | Ask the desk"})
	path := "/api/admin/marketplace/installed/" + faq.BotID + "/update"

	// Up to date: nothing to do.
	wantStatus(t, m.do(t, "POST", path, m.admin, nil), http.StatusConflict)
	if got := m.installed(t); got[0].UpdateAvailable {
		t.Fatalf("update offered for the current version: %+v", got[0])
	}

	// A newer version adds a command and a setting; the admin's settings are kept.
	m.editCatalog(func(c *marketplace.Catalog) {
		for i := range c.Bots {
			if c.Bots[i].ID == "dev.covechat.faq" {
				c.Bots[i].Version = "1.1.0"
				c.Bots[i].Definition.Commands = append(c.Bots[i].Definition.Commands, marketplace.Command{Name: "help", Description: "List the topics", Lookup: "entries", NotFound: "none"})
				c.Bots[i].Definition.Config = append(c.Bots[i].Definition.Config, marketplace.Field{Key: "signature", Type: marketplace.FieldString, Label: "Signature", Default: "Cove"})
			}
		}
	})
	m.catSrvRefresh(t)
	if got := m.list(t, ""); len(got.Items) == 0 {
		t.Fatal("empty list")
	}
	items := m.installed(t)
	if len(items) != 1 || !items[0].UpdateAvailable || items[0].LatestVersion != "1.1.0" || items[0].Version != "1.0.0" {
		t.Fatalf("installed = %+v", items)
	}
	resp := m.do(t, "POST", path, m.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	var out installedBot
	readJSON(t, resp, &out)
	if out.Version != "1.1.0" || out.UpdateAvailable || out.Config["entries"] != "wifi | Ask the desk" || out.Config["signature"] != "Cove" {
		t.Fatalf("updated = %+v", out)
	}
	if cmds, _ := m.store.ListBotCommands(faq.BotID, "global"); len(cmds) != 2 {
		t.Fatalf("commands after update = %d", len(cmds))
	}
	if b, _ := m.store.GetBot(faq.BotID); b.MarketplaceVersion != "1.1.0" {
		t.Fatalf("bot version = %s", b.MarketplaceVersion)
	}
	if !m.auditHas(t, "marketplace.update") {
		t.Error("no marketplace.update audit entry")
	}

	// A version that needs a newer server, or changes the kind, or adds a required setting is not applied.
	m.editCatalog(func(c *marketplace.Catalog) {
		for i := range c.Bots {
			if c.Bots[i].ID == "dev.covechat.faq" {
				c.Bots[i].Version = "1.2.0"
				c.Bots[i].MinServerVersion = "9.0.0"
			}
		}
	})
	msg, _ := errorOf(t, m.do(t, "POST", path, m.admin, nil), http.StatusConflict)
	if msg != "admin.errors.marketplace_server_too_old" {
		t.Fatalf("msg = %q", msg)
	}
	m.editCatalog(func(c *marketplace.Catalog) {
		for i := range c.Bots {
			if c.Bots[i].ID == "dev.covechat.faq" {
				c.Bots[i].MinServerVersion = "0.11.13"
				c.Bots[i].Definition.Config = append(c.Bots[i].Definition.Config, marketplace.Field{Key: "team", Type: marketplace.FieldString, Label: "Team", Required: true})
			}
		}
	})
	msg, details := errorOf(t, m.do(t, "POST", path, m.admin, nil), http.StatusBadRequest)
	if msg != "admin.errors.marketplace_config_invalid" || details["key"] != "team" {
		t.Fatalf("required new setting: %q %v", msg, details)
	}
	// Supplying it in the update request applies the update.
	resp = m.do(t, "POST", path, m.admin, map[string]any{"config": map[string]any{"team": "Docs"}})
	wantStatus(t, resp, http.StatusOK)
	in, _ := m.store.GetMarketplaceInstall(faq.BotID)
	if in.Version != "1.2.0" || in.Config["team"] != "Docs" {
		t.Fatalf("install = %+v", in)
	}
	m.editCatalog(func(c *marketplace.Catalog) {
		for i := range c.Bots {
			if c.Bots[i].ID == "dev.covechat.faq" {
				c.Bots[i].Version = "2.0.0"
				c.Bots[i].Kind = marketplace.KindWelcome
				c.Bots[i].Definition = marketplace.Definition{Template: "hi"}
			}
		}
	})
	msg, _ = errorOf(t, m.do(t, "POST", path, m.admin, nil), http.StatusConflict)
	if msg != "admin.errors.marketplace_kind_changed" {
		t.Fatalf("kind change: %q", msg)
	}
}

// catSrvRefresh makes the next catalog read fetch again (the cache would otherwise hide the test's catalog change).
// isPNGDataURL reports whether s is a data: URL holding a real PNG.
func isPNGDataURL(s string) bool {
	raw, ok := strings.CutPrefix(s, "data:image/png;base64,")
	if !ok {
		return false
	}
	b, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return false
	}
	_, err = png.DecodeConfig(bytes.NewReader(b))
	return err == nil
}

func TestMarketplace_AvatarsComeFromTheServer(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)

	// An entry whose avatar is on neither the site nor in the server gets no image (the screens draw a tile).
	m.editCatalog(func(c *marketplace.Catalog) { c.Bots[0].Avatar = "nowhere.png" })
	got := m.list(t, "?refresh=1")
	if got.Items[0].AvatarURL != "" || !isPNGDataURL(got.Items[1].AvatarURL) {
		t.Fatalf("avatars = %q / %q", got.Items[0].AvatarURL, got.Items[1].AvatarURL)
	}
	// Installing it still works, and the bot simply has no avatar.
	bot := m.installBot(t, m.catalog.Bots[0].ID, nil)
	if u, _ := m.store.GetUser(bot.BotID); u == nil || u.AvatarID != "" {
		t.Fatalf("user = %+v", u)
	}

	// The site is down: the last fetched image is kept for what was fetched, the embedded one covers the rest.
	m.setCatalogDown(true)
	got = m.list(t, "?refresh=1")
	if got.Source != marketplace.SourceStale || !isPNGDataURL(got.Items[1].AvatarURL) {
		t.Fatalf("stale avatars: %+v", got.Items[1])
	}
}

func TestMarketplace_InstalledBotWearsTheCatalogAvatar(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.faq", nil)
	u, err := m.store.GetUser(bot.BotID)
	if err != nil || u.AvatarID == "" {
		t.Fatalf("no avatar on %+v (%v)", u, err)
	}
	f, err := m.store.GetFile(u.AvatarID)
	if err != nil || f.MIMEType != "image/png" || f.OwnerID != m.userID(t, "admin") || f.ChannelID != "" {
		t.Fatalf("avatar file = %+v (%v)", f, err)
	}
	first := u.AvatarID

	newer := func() {
		m.editCatalog(func(c *marketplace.Catalog) {
			for i := range c.Bots {
				if c.Bots[i].ID == "dev.covechat.faq" {
					c.Bots[i].Version = "1.1.0"
					c.Bots[i].Avatar = "dice.png" // art changed
				}
			}
		})
		m.catSrvRefresh(t)
		wantStatus(t, m.do(t, "POST", "/api/admin/marketplace/installed/"+bot.BotID+"/update", m.admin, nil), http.StatusOK)
	}

	// An update refreshes the avatar while the bot still wears the one the server set; the old file is removed.
	newer()
	u, _ = m.store.GetUser(bot.BotID)
	if u.AvatarID == "" || u.AvatarID == first {
		t.Fatalf("avatar after update = %q (was %q)", u.AvatarID, first)
	}
	if _, err := m.store.GetFile(first); err == nil {
		t.Fatal("the replaced avatar file is still stored")
	}

	// An admin who picked their own avatar keeps it.
	own := m.uploadAvatar(t, "admin")
	u.AvatarID = own
	if err := m.store.UpdateUser(u); err != nil {
		t.Fatal(err)
	}
	m.editCatalog(func(c *marketplace.Catalog) {
		for i := range c.Bots {
			if c.Bots[i].ID == "dev.covechat.faq" {
				c.Bots[i].Version = "1.2.0"
				c.Bots[i].Avatar = "news.png"
			}
		}
	})
	m.catSrvRefresh(t)
	wantStatus(t, m.do(t, "POST", "/api/admin/marketplace/installed/"+bot.BotID+"/update", m.admin, nil), http.StatusOK)
	if u, _ = m.store.GetUser(bot.BotID); u.AvatarID != own {
		t.Fatalf("the admin's avatar was replaced: %q", u.AvatarID)
	}
}

func (m *mpEnv) catSrvRefresh(t *testing.T) {
	t.Helper()
	m.list(t, "?refresh=1")
}

func TestMarketplace_UninstallRemovesTheBotAndItsData(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)

	wantStatus(t, m.do(t, "DELETE", "/api/admin/marketplace/installed/"+bot.BotID, m.admin, nil), http.StatusOK)
	if _, err := m.store.GetBot(bot.BotID); err == nil {
		t.Fatal("the bot is still there")
	}
	if _, err := m.store.GetUser(bot.BotID); err == nil {
		t.Fatal("the bot account is still there")
	}
	if _, err := m.store.GetMarketplaceInstall(bot.BotID); err == nil {
		t.Fatal("the install record is still there")
	}
	if got := m.installed(t); len(got) != 0 {
		t.Fatalf("installed = %+v", got)
	}
	if installs, _ := m.store.ListChannelInstalls(ch); len(installs) != 0 {
		t.Fatalf("channel installs = %+v", installs)
	}
	if !m.auditHas(t, "marketplace.uninstall") {
		t.Error("no marketplace.uninstall audit entry")
	}
	// Gone is gone.
	wantStatus(t, m.do(t, "DELETE", "/api/admin/marketplace/installed/"+bot.BotID, m.admin, nil), http.StatusNotFound)
	// An ordinary bot is not removable through the marketplace.
	plain := m.createBot(t, m.admin, "plainbot", nil)
	wantStatus(t, m.do(t, "DELETE", "/api/admin/marketplace/installed/"+plain.ID, m.admin, nil), http.StatusNotFound)
	if _, err := m.store.GetBot(plain.ID); err != nil {
		t.Fatal("an ordinary bot was removed")
	}
}

func TestMarketplace_ChannelInstallScopesComeFromTheKind(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	ch := m.channel(t, "general")
	for id, want := range map[string][]string{
		"dev.covechat.dice":      {models.ScopeMessagesRead, models.ScopeMessagesSend},
		"dev.covechat.welcome":   {models.ScopeMessagesSend, models.ScopeMembersRead},
		"dev.covechat.standup":   {models.ScopeMessagesSend},
		"dev.covechat.quickpoll": {models.ScopeMessagesRead, models.ScopeMessagesSend},
	} {
		bot := m.installBot(t, id, nil)
		// Asking for more (or less) than the kind needs changes nothing.
		resp := m.do(t, "PUT", "/api/channels/"+ch+"/bots/"+bot.BotID, m.owner, map[string]any{"scopes": []string{models.ScopeMembersRead, models.ScopeMessagesRead, models.ScopeMessagesSend}})
		wantStatus(t, resp, http.StatusOK)
		in, err := m.store.GetBotInstall(ch, bot.BotID)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Join(in.Scopes, ",") != strings.Join(want, ",") {
			t.Errorf("%s scopes = %v, want %v", id, in.Scopes, want)
		}
		// There is no token to rotate: the server runs the bot.
		wantStatus(t, m.do(t, "POST", "/api/bots/"+bot.BotID+"/token", m.admin, nil), http.StatusConflict)
	}
}

func TestMarketplace_SettingsAreAdminSettings(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, admin, _ := e.seedRoles(t)
	// The address and signature settings change what the server trusts: owner only, with the password.
	resp := e.do(t, "PATCH", "/api/admin/config", admin, map[string]any{"changes": map[string]any{"marketplace.url": "https://example.com/c.json"}, "password": testPassword})
	wantStatus(t, resp, http.StatusForbidden)
	resp = e.do(t, "PATCH", "/api/admin/config", owner, map[string]any{"changes": map[string]any{"marketplace.url": "ftp://nope"}, "password": testPassword})
	wantStatus(t, resp, http.StatusBadRequest)
	resp = e.do(t, "PATCH", "/api/admin/config", owner, map[string]any{"changes": map[string]any{
		"marketplace.url": "https://example.com/c.json", "marketplace.require_signature": true, "marketplace.public_key": "AAAA",
	}, "password": testPassword})
	wantStatus(t, resp, http.StatusOK)
	if got := e.settings.Marketplace(); got.URL != "https://example.com/c.json" || !got.RequireSignature || got.PublicKey != "AAAA" || !got.Enabled {
		t.Fatalf("live settings = %+v", got)
	}
	// Turning it off needs no password.
	resp = e.do(t, "PATCH", "/api/admin/config", admin, map[string]any{"changes": map[string]any{"marketplace.enabled": false}})
	wantStatus(t, resp, http.StatusOK)
	if e.settings.Marketplace().Enabled {
		t.Fatal("marketplace.enabled was not applied live")
	}
}

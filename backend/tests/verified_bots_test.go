package tests

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
)

// Verified bots (docs/verified-bots.md): the server alone decides who gets the badge.

type verifiedView struct {
	Verified       bool   `json:"verified"`
	VerifiedSource string `json:"verified_source"`
}

// botVerified reads the verified state of a bot through the admin's bot endpoint.
func (e *botEnv) botVerified(t *testing.T, botID string) verifiedView {
	t.Helper()
	resp := e.do(t, "GET", "/api/bots/"+botID, e.admin, nil)
	wantStatus(t, resp, http.StatusOK)
	var out verifiedView
	readJSON(t, resp, &out)
	return out
}

// userVerified reads what ordinary members see of the account.
func (e *botEnv) userVerified(t *testing.T, userID string) bool {
	t.Helper()
	resp := e.do(t, "GET", "/api/users/"+userID, e.member, nil)
	wantStatus(t, resp, http.StatusOK)
	var out struct {
		IsBot    bool `json:"is_bot"`
		Verified bool `json:"verified"`
	}
	readJSON(t, resp, &out)
	return out.Verified
}

// rewriteTransport sends every request to the test catalog server, whatever host it names.
type rewriteTransport struct{ target *url.URL }

func (r rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c := req.Clone(req.Context())
	c.URL.Scheme, c.URL.Host = r.target.Scheme, r.target.Host
	return http.DefaultTransport.RoundTrip(c)
}

func TestVerified_CustomCatalogIsNotVerified(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	if got := m.botVerified(t, bot.BotID); got.Verified {
		t.Fatalf("a bot from a custom catalog is verified: %+v", got)
	}
	if m.userVerified(t, bot.BotID) {
		t.Fatal("the user object of a custom-catalog bot says verified")
	}
}

func TestVerified_OfficialCatalogOverHTTPSIsVerified(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	target, _ := url.Parse(m.catSrv.URL)
	m.settings.SetMarketplace(config.MarketplaceConfig{Enabled: true, URL: marketplace.DefaultURL})
	m.handler.Marketplace = &marketplace.Source{
		Settings: func() marketplace.Settings {
			c := m.settings.Marketplace()
			return marketplace.Settings{Enabled: c.Enabled, URL: c.URL, RequireSignature: c.RequireSignature, PublicKey: c.PublicKey}
		},
		Client: &http.Client{Transport: rewriteTransport{target}},
		Now:    m.clk.Now,
	}
	if got := m.list(t, ""); got.Source != marketplace.SourceRemote {
		t.Fatalf("catalog = %+v", got)
	}
	bot := m.installBot(t, "dev.covechat.dice", nil)
	got := m.botVerified(t, bot.BotID)
	if !got.Verified || got.VerifiedSource != models.VerifiedSourceMarketplace {
		t.Fatalf("official catalog bot = %+v", got)
	}
	if !m.userVerified(t, bot.BotID) {
		t.Fatal("members do not see the badge")
	}
}

func TestVerified_BuiltInSnapshotIsVerified(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	m.setCatalogDown(true) // the custom catalog cannot be reached: the embedded snapshot is shown
	m.settings.SetMarketplace(config.MarketplaceConfig{Enabled: true, URL: m.catSrv.URL + "/other/catalog.json"})
	if got := m.list(t, ""); got.Source != marketplace.SourceBuiltin {
		t.Fatalf("catalog = %+v", got)
	}
	bot := m.installBot(t, "dev.covechat.dice", nil)
	if got := m.botVerified(t, bot.BotID); !got.Verified || got.VerifiedSource != models.VerifiedSourceMarketplace {
		t.Fatalf("built-in bot = %+v", got)
	}
}

func TestVerified_PackageSignedWithTheOfficialKey(t *testing.T) {
	// Not parallel: it swaps the process-wide official key list.
	official, officialPriv, _ := ed25519.GenerateKey(rand.Reader)
	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	defer marketplace.SetOfficialPublicKeysForTest([]string{base64.StdEncoding.EncodeToString(official)})()

	e := newPkgEnv(t)
	files := func(id, username string) map[string][]byte {
		manifest := `{"schema":1,"id":"` + id + `","name":"Hello rules","version":"1.0.0","description":"Answers /hello.","author":"Test","kind":"rules","username":"` + username + `"}`
		rules := `{"kind":"commands","definition":{"commands":[{"name":"hello","description":"Say hello","reply":"Hello from rules"}]}}`
		return map[string][]byte{botpkg.FileManifest: []byte(manifest), botpkg.FileRules: []byte(rules)}
	}
	install := func(id, username string, key ed25519.PrivateKey) string {
		data, err := botpkg.Pack(files(id, username), key)
		if err != nil {
			t.Fatal(err)
		}
		resp := e.installPkg(t, e.admin, data, e.inspect(t, e.admin, data))
		wantStatus(t, resp, http.StatusCreated)
		var out struct {
			BotID string `json:"bot_id"`
		}
		readJSON(t, resp, &out)
		return out.BotID
	}

	if got := e.botVerified(t, install("test.official", "official_rules_bot", officialPriv)); !got.Verified || got.VerifiedSource != models.VerifiedSourceSignature {
		t.Fatalf("package signed with the official key = %+v", got)
	}
	if got := e.botVerified(t, install("test.other", "other_rules_bot", otherPriv)); got.Verified {
		t.Fatalf("package signed with another key is verified: %+v", got)
	}
	if got := e.botVerified(t, install("test.unsigned", "unsigned_rules_bot", nil)); got.Verified {
		t.Fatalf("unsigned package is verified: %+v", got)
	}
}

func TestVerified_SubBotsAreNotVerified(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	parent := e.createBot(t, e.admin, "officialparent", nil)
	e.setVerified(t, e.admin, parent.ID, true, http.StatusOK)

	sub, _ := e.createSub(t, parent.Token, "officialkid")
	if got := e.botVerified(t, sub.ID); got.Verified {
		t.Fatalf("sub-bot inherited the badge: %+v", got)
	}
	if e.userVerified(t, sub.ID) {
		t.Fatal("members see a badge on a sub-bot")
	}
	if !e.userVerified(t, parent.ID) {
		t.Fatal("the parent lost its badge")
	}
}

func (e *botEnv) setVerified(t *testing.T, token, botID string, on bool, want int) {
	t.Helper()
	resp := e.do(t, "PUT", "/api/admin/bots/"+botID+"/verified", token, map[string]any{"verified": on})
	wantStatus(t, resp, want)
	resp.Body.Close()
}

func TestVerified_AdminCanMarkAndUnmarkAndItIsAudited(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	bot := e.createBot(t, e.admin, "plainbot", nil)

	// Only server admins may.
	e.setVerified(t, e.member, bot.ID, true, http.StatusForbidden)
	e.setVerified(t, "", bot.ID, true, http.StatusUnauthorized)
	e.setVerified(t, e.admin, "no-such-bot", true, http.StatusNotFound)
	if e.botVerified(t, bot.ID).Verified {
		t.Fatal("a refused call changed the bot")
	}

	e.setVerified(t, e.admin, bot.ID, true, http.StatusOK)
	if got := e.botVerified(t, bot.ID); !got.Verified || got.VerifiedSource != models.VerifiedSourceAdmin {
		t.Fatalf("marked = %+v", got)
	}
	if !e.userVerified(t, bot.ID) {
		t.Fatal("members do not see the badge")
	}
	e.setVerified(t, e.admin, bot.ID, false, http.StatusOK)
	if e.botVerified(t, bot.ID).Verified || e.userVerified(t, bot.ID) {
		t.Fatal("the badge stayed after the admin removed it")
	}

	var out struct {
		Items []struct {
			Action string `json:"action"`
			Target string `json:"target"`
		} `json:"items"`
	}
	readJSON(t, e.do(t, "GET", "/api/admin/audit", e.owner, nil), &out)
	seen := map[string]bool{}
	for _, en := range out.Items {
		if strings.HasPrefix(en.Action, "bot.") && en.Target == "plainbot" {
			seen[en.Action] = true
		}
	}
	if !seen["bot.verify"] || !seen["bot.unverify"] {
		t.Fatalf("audit log = %+v", out.Items)
	}
}

func TestVerified_AdminCannotVerifyAPerson(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	e.setVerified(t, e.admin, e.userID(t, "member"), true, http.StatusNotFound)
}

func TestVerified_NoRequestCanSetItself(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)

	// Creating and editing a bot ignores a "verified" field, for its owner and for admins.
	made := e.createBot(t, e.admin, "sneakybot", map[string]any{"verified": true, "verified_source": "admin"})
	if e.botVerified(t, made.ID).Verified {
		t.Fatal("create accepted verified")
	}
	wantStatus(t, e.do(t, "PATCH", "/api/bots/"+made.ID, e.admin, map[string]any{"verified": true, "description": "x"}), http.StatusOK)
	if e.botVerified(t, made.ID).Verified {
		t.Fatal("PATCH /api/bots accepted verified")
	}

	// A bot cannot reach the admin call, and cannot change its own flag through the Bot API.
	wantStatus(t, e.asBot(t, "PUT", "/api/admin/bots/"+made.ID+"/verified", made.Token, map[string]any{"verified": true}), http.StatusUnauthorized)

	// Sub-bots are created unverified whatever the body says.
	resp := e.asBot(t, "POST", "/api/bots/me/sub-bots", made.Token, map[string]any{"username": "sneakykid", "verified": true})
	wantStatus(t, resp, http.StatusCreated)
	var sub struct {
		Bot subBot `json:"bot"`
	}
	readJSON(t, resp, &sub)
	if e.botVerified(t, sub.Bot.ID).Verified {
		t.Fatal("a sub-bot was created verified")
	}

	// A person's profile update has no such field either, and a person never shows verified.
	wantStatus(t, e.do(t, "PATCH", "/api/users/me", e.member, map[string]any{"verified": true, "custom_msg": "hi"}), http.StatusOK)
	if e.userVerified(t, e.userID(t, "member")) {
		t.Fatal("a person became verified")
	}
}

func TestVerified_StartupBackfillAndAdminDecisionWins(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	a := m.installBot(t, "dev.covechat.dice", nil)
	b := m.installBot(t, "dev.covechat.quickpoll", nil)
	if m.botVerified(t, a.BotID).Verified {
		t.Fatal("test catalog bot started verified")
	}
	// An admin decision made before the pass is kept.
	m.setVerified(t, m.admin, b.BotID, false, http.StatusOK)

	if n, err := m.store.BackfillVerifiedMarketplaceBots(false); err != nil || n != 0 {
		t.Fatalf("custom catalog backfill = %d, %v", n, err)
	}
	if n, err := m.store.BackfillVerifiedMarketplaceBots(true); err != nil || n != 1 {
		t.Fatalf("official catalog backfill = %d, %v", n, err)
	}
	if got := m.botVerified(t, a.BotID); !got.Verified || got.VerifiedSource != models.VerifiedSourceMarketplace {
		t.Fatalf("backfilled bot = %+v", got)
	}
	if got := m.botVerified(t, b.BotID); got.Verified || got.VerifiedSource != models.VerifiedSourceAdmin {
		t.Fatalf("admin-unmarked bot = %+v", got)
	}
	if n, _ := m.store.BackfillVerifiedMarketplaceBots(true); n != 0 {
		t.Fatalf("second pass marked %d", n)
	}
}

func TestVerified_RemoteAccountsNeverShowIt(t *testing.T) {
	t.Parallel()
	u := &models.User{Kind: models.UserKindRemote, Verified: true}
	if u.IsVerifiedBot() {
		t.Fatal("a remote account is verified")
	}
	if (&models.User{Verified: true}).IsVerifiedBot() {
		t.Fatal("a person is verified")
	}
}

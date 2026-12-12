package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/botrt"
	"cove/backend/internal/bots"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
)

// pkgEnv is a bot environment with the sandbox runtime wired in, the way cmd/server does it.
type pkgEnv struct {
	*botEnv
	rt *botrt.Manager
}

func newPkgEnv(t *testing.T) *pkgEnv {
	t.Helper()
	e := &pkgEnv{botEnv: newBotEnv(t)}
	e.rt = botrt.NewManager(botrt.Deps{
		Store: e.store, KEK: e.handler.KEK, Storage: e.handler.Storage,
		Services: &botrt.Actions{Store: e.store, KEK: e.handler.KEK, Bots: e.disp, Policy: e.settings.Bots},
		Policy:   func() config.BotUploadsConfig { return e.settings.Bots().Uploads },
		Enabled:  func() bool { return e.settings.Bots().Enabled },
	})
	e.rt.SetActive(true)
	t.Cleanup(e.rt.Close)
	e.handler.BotRT = e.rt
	e.disp.SetInternal(e.rt.Handle)
	return e
}

var (
	echoOnce sync.Once
	echoPkg  []byte
	echoErr  error
)

// echoPackage builds the echo example from source, as a developer would.
func echoPackage(t *testing.T) []byte {
	t.Helper()
	echoOnce.Do(func() {
		dir, _ := filepath.Abs("../../examples/bots/echo")
		echoPkg, echoErr = botpkg.PackDir(context.Background(), dir, nil)
	})
	if echoErr != nil {
		t.Fatalf("building the echo example: %v", echoErr)
	}
	return echoPkg
}

// rulesPackage is a package with declarative rules only.
func rulesPackage(t *testing.T) []byte {
	t.Helper()
	manifest := `{"schema":1,"id":"test.rules.hello","name":"Hello rules","version":"1.0.0","description":"Answers /hello.","author":"Test","kind":"rules","username":"hello_rules_bot"}`
	rules := `{"kind":"commands","definition":{"commands":[{"name":"hello","description":"Say hello","reply":"Hello from rules"}]}}`
	data, err := botpkg.Pack(map[string][]byte{botpkg.FileManifest: []byte(manifest), botpkg.FileRules: []byte(rules)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (e *pkgEnv) upload(t *testing.T, method, path, token string, file []byte, approval any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "bot.covebot")
	_, _ = fw.Write(file)
	if approval != nil {
		raw, _ := json.Marshal(approval)
		_ = mw.WriteField("approval", string(raw))
	}
	_ = mw.Close()
	req, err := http.NewRequest(method, e.srv.URL+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

type inspected struct {
	PackageSHA256 string                `json:"package_sha256"`
	Permissions   models.BotPermissions `json:"permissions"`
	Blocked       string                `json:"blocked"`
	Kind          string                `json:"kind"`
}

func (e *pkgEnv) inspect(t *testing.T, token string, file []byte) inspected {
	t.Helper()
	resp := e.upload(t, "POST", "/api/admin/bot-packages/inspect", token, file, nil)
	wantStatus(t, resp, http.StatusOK)
	var out inspected
	readJSON(t, resp, &out)
	return out
}

func (e *pkgEnv) installPkg(t *testing.T, token string, file []byte, in inspected, channels ...string) *http.Response {
	t.Helper()
	return e.upload(t, "POST", "/api/admin/bot-packages", token, file, map[string]any{
		"package_sha256": in.PackageSHA256, "permissions": in.Permissions, "channels": channels, "password": testPassword,
	})
}

func (e *pkgEnv) lastText(t *testing.T, channelID string, timeout time.Duration) (string, bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		msgs, err := e.store.ListMessages(channelID, "", 20)
		if err == nil {
			for _, m := range msgs {
				if m.SenderID == e.userID(t, "owner") || m.SenderID == e.userID(t, "member") || m.SenderID == e.userID(t, "admin") {
					continue
				}
				text, _ := bots.Open(e.store, e.handler.KEK, m)
				return text, true
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return "", false
}

func TestBotPackage_EchoBotRepliesToACommand(t *testing.T) {
	e := newPkgEnv(t)
	ch := e.channel(t, "pkgtest")
	file := echoPackage(t)

	in := e.inspect(t, e.owner, file)
	if in.Blocked != "" || in.Kind != "wasm" || len(in.Permissions.Actions) != 1 {
		t.Fatalf("inspect = %+v", in)
	}
	resp := e.installPkg(t, e.owner, file, in, ch)
	wantStatus(t, resp, http.StatusCreated)
	var item struct {
		BotID string `json:"bot_id"`
	}
	readJSON(t, resp, &item)

	e.userMessage(t, ch, e.userID(t, "member"), "/echo hello package")
	msg, err := e.store.ListMessages(ch, "", 1)
	if err != nil || len(msg) == 0 {
		t.Fatal("no message")
	}
	e.disp.EmitMessage(bots.EventMessageCreate, msg[0])

	got, ok := e.lastText(t, ch, 15*time.Second)
	if !ok {
		logs, _ := e.store.ListBotLogs(item.BotID, 20)
		t.Logf("bot logs: %+v", logs)
		ins, _ := e.store.ListChannelInstalls(ch)
		for _, i := range ins {
			t.Logf("install %+v", i)
		}
		rec, _ := e.store.GetBotPackage(item.BotID)
		t.Logf("usage %+v approved %+v limits %+v", e.store.GetBotUsage(item.BotID), rec.Approved, rec.Limits)
	}
	if !ok || got != "hello package" {
		t.Fatalf("the bot answered %q (ok=%v)", got, ok)
	}

	// The package shows up in the list with usage, and uninstalling removes it.
	list := e.do(t, "GET", "/api/admin/bot-packages", e.owner, nil)
	wantStatus(t, list, http.StatusOK)
	var l struct {
		Items []struct {
			BotID string `json:"bot_id"`
			Usage struct {
				Calls int `json:"calls"`
			} `json:"usage"`
		} `json:"items"`
	}
	readJSON(t, list, &l)
	if len(l.Items) != 1 || l.Items[0].BotID != item.BotID {
		t.Fatalf("list = %+v", l)
	}
	del := e.do(t, "DELETE", "/api/admin/bot-packages/"+item.BotID, e.owner, nil)
	wantStatus(t, del, http.StatusOK)
	if _, err := e.store.GetBot(item.BotID); err == nil {
		t.Fatal("the bot survived the uninstall")
	}
	if _, err := e.store.GetBotPackage(item.BotID); err == nil {
		t.Fatal("the package record survived the uninstall")
	}
}

func TestBotPackage_OnlyAdminsAndOwnerInstallCode(t *testing.T) {
	e := newPkgEnv(t)
	file := echoPackage(t)
	mod := e.seedModerator(t, e.owner)

	in := e.inspect(t, mod, file)
	if in.Blocked != "admin_required" {
		t.Fatalf("a moderator is told %q, want admin_required", in.Blocked)
	}
	wantStatus(t, e.installPkg(t, mod, file, in), http.StatusForbidden)
	wantStatus(t, e.installPkg(t, e.member, file, in), http.StatusForbidden)
	// An admin and the owner can; code still asks for the password (testPassword is sent by installPkg).
	in = e.inspect(t, e.admin, file)
	if in.Blocked != "" {
		t.Fatalf("an admin is blocked: %q", in.Blocked)
	}
	wantStatus(t, e.installPkg(t, e.admin, file, in), http.StatusCreated)
}

func TestBotPackage_OwnerInstallsCode(t *testing.T) {
	e := newPkgEnv(t)
	file := echoPackage(t)
	in := e.inspect(t, e.owner, file)
	wantStatus(t, e.installPkg(t, e.owner, file, in), http.StatusCreated)
}

func TestBotPackage_ModeratorIsBlockedForRulesToo(t *testing.T) {
	e := newPkgEnv(t)
	mod := e.seedModerator(t, e.owner)
	file := rulesPackage(t)
	if in := e.inspect(t, mod, file); in.Blocked != "admin_required" {
		t.Fatalf("a moderator is told %q for a rules package, want admin_required", in.Blocked)
	}
}

// A moderator reads the uploaded bots and may switch one off; nothing else about it.
func TestBotPackage_ModeratorReadsAndSwitchesOffOnly(t *testing.T) {
	e := newPkgEnv(t)
	mod := e.seedModerator(t, e.owner)
	ch := e.channel(t, "modtest")
	file := rulesPackage(t)
	in := e.inspect(t, e.admin, file)
	resp := e.installPkg(t, e.admin, file, in, ch)
	wantStatus(t, resp, http.StatusCreated)
	var item struct {
		BotID string `json:"bot_id"`
	}
	readJSON(t, resp, &item)

	list := e.do(t, "GET", "/api/admin/bot-packages", mod, nil)
	wantStatus(t, list, http.StatusOK)
	var lr struct {
		Policy struct {
			CanInstall bool `json:"can_install"`
		} `json:"policy"`
	}
	readJSON(t, list, &lr)
	if lr.Policy.CanInstall {
		t.Fatal("the policy tells a moderator they can install")
	}
	wantStatus(t, e.do(t, "PATCH", "/api/admin/bot-packages/"+item.BotID, mod, map[string]any{"enabled": true}), http.StatusForbidden)
	wantStatus(t, e.do(t, "PATCH", "/api/admin/bot-packages/"+item.BotID, mod, map[string]any{"enabled": false, "settings": map[string]any{"x": 1}}), http.StatusForbidden)
	wantStatus(t, e.do(t, "DELETE", "/api/admin/bot-packages/"+item.BotID, mod, nil), http.StatusForbidden)
	wantStatus(t, e.do(t, "PATCH", "/api/admin/bot-packages/"+item.BotID, mod, map[string]any{"enabled": false}), http.StatusOK)
}

func TestBotPackage_CodeNeedsThePasswordAgain(t *testing.T) {
	e := newPkgEnv(t)
	file := echoPackage(t)
	in := e.inspect(t, e.owner, file)
	resp := e.upload(t, "POST", "/api/admin/bot-packages", e.owner, file, map[string]any{
		"package_sha256": in.PackageSHA256, "permissions": in.Permissions, "password": "wrong password",
	})
	wantStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
}

func TestBotPackage_AdminInstallsRules(t *testing.T) {
	e := newPkgEnv(t)
	ch := e.channel(t, "rulestest")
	file := rulesPackage(t)
	in := e.inspect(t, e.admin, file)
	if in.Blocked != "" {
		t.Fatalf("blocked: %q", in.Blocked)
	}
	resp := e.installPkg(t, e.admin, file, in, ch)
	wantStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()
}

func TestBotPackage_PolicyAndApproval(t *testing.T) {
	e := newPkgEnv(t)
	file := echoPackage(t)
	in := e.inspect(t, e.owner, file)

	// Permissions that were not what the package asks for are refused.
	bad := in
	bad.Permissions.Actions = append([]string{"react"}, in.Permissions.Actions...)
	wantStatus(t, e.installPkg(t, e.owner, file, bad), http.StatusConflict)
	// A different file than the one reviewed is refused.
	other := in
	other.PackageSHA256 = "00"
	wantStatus(t, e.installPkg(t, e.owner, file, other), http.StatusConflict)

	// Code switched off: even the owner cannot install it; rules still work.
	e.setBots(func(c *config.BotsConfig) { c.Uploads.CodeEnabled = false })
	wantStatus(t, e.installPkg(t, e.owner, file, in), http.StatusForbidden)
	rules := rulesPackage(t)
	wantStatus(t, e.installPkg(t, e.owner, rules, e.inspect(t, e.owner, rules)), http.StatusCreated)

	// Uploads switched off: nothing.
	e.setBots(func(c *config.BotsConfig) { c.Uploads.Enabled = false })
	r := e.upload(t, "POST", "/api/admin/bot-packages/inspect", e.owner, file, nil)
	wantStatus(t, r, http.StatusForbidden)
	_ = r.Body.Close()
}

func TestBotPackage_RejectsBrokenPackages(t *testing.T) {
	e := newPkgEnv(t)
	for name, data := range map[string][]byte{
		"not a zip": []byte("hello"),
		"empty":     {},
	} {
		resp := e.upload(t, "POST", "/api/admin/bot-packages/inspect", e.owner, data, nil)
		if resp.StatusCode != http.StatusBadRequest {
			b, _ := io.ReadAll(resp.Body)
			t.Errorf("%s: status %d: %s", name, resp.StatusCode, b)
		}
		_ = resp.Body.Close()
	}
}

package tests

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/config"
	"cove/backend/internal/store"
)

const noticeVersion = "2026-01"

func privacyServer(t *testing.T, version string) (base string, st *store.Store) {
	t.Helper()
	srv := testServerWith(t, func(h *api.Handler) {
		st = h.Store
		h.PrivacyNoticeVersion = version
		if version != "" {
			h.PrivacyNoticeText = "# Privacy\n\nWe keep as little as we can."
		}
	})
	return srv.URL, st
}

func registerWithNotice(t *testing.T, base, name, version string) *http.Response {
	t.Helper()
	body := map[string]string{"username": name, "password": "password-123"}
	if version != "" {
		body["privacy_notice_version"] = version
	}
	return mustDo(t, newJSONReq(t, "POST", base+"/api/register", "", jsonBody(t, body)))
}

func TestPrivacyNotice_ServerInfoShowsTheNoticeOnlyWhenConfigured(t *testing.T) {
	t.Parallel()
	on, _ := privacyServer(t, noticeVersion)
	var info api.ServerInfoResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, "GET", on+"/api/server-info", "", nil)), &info)
	if info.PrivacyNotice == nil || info.PrivacyNotice.Version != noticeVersion || !strings.Contains(info.PrivacyNotice.Text, "Privacy") {
		t.Fatalf("privacy_notice = %+v", info.PrivacyNotice)
	}

	off, _ := privacyServer(t, "")
	resp := mustDo(t, newJSONReq(t, "GET", off+"/api/server-info", "", nil))
	var raw map[string]any
	decodeJSON(t, resp, &raw)
	if _, ok := raw["privacy_notice"]; ok {
		t.Fatalf("a server without a notice must not announce one: %v", raw)
	}
}

func TestPrivacyNotice_RegisterRefusedWithoutTheCurrentVersion(t *testing.T) {
	t.Parallel()
	base, st := privacyServer(t, noticeVersion)
	for name, version := range map[string]string{"missing": "", "stale": "2020-01", "wrong case": "2026-01 "} {
		r := registerWithNotice(t, base, "nobody", version)
		if r.StatusCode != http.StatusBadRequest || errorKey(t, r) != "auth.errors.privacy_notice_required" {
			t.Errorf("%s: want 400 privacy_notice_required, got %d", name, r.StatusCode)
		}
	}
	if u, _ := st.GetUserByUsername("nobody"); u != nil {
		t.Fatal("a refused sign-up must not create the account")
	}
}

func TestPrivacyNotice_AcceptedVersionAndTimeAreStoredAndAudited(t *testing.T) {
	t.Parallel()
	base, st := privacyServer(t, noticeVersion)
	if r := registerWithNotice(t, base, "owner1", noticeVersion); r.StatusCode != http.StatusCreated {
		t.Fatalf("sign-up with the notice accepted: %d, want 201", r.StatusCode)
	}
	u, err := st.GetUserByUsername("owner1")
	if err != nil || u == nil {
		t.Fatalf("user not stored: %v", err)
	}
	if u.PrivacyNoticeVersion != noticeVersion || u.PrivacyNoticeAcceptedAt == nil || u.PrivacyNoticeAcceptedAt.IsZero() {
		t.Fatalf("acceptance not recorded: version=%q at=%v", u.PrivacyNoticeVersion, u.PrivacyNoticeAcceptedAt)
	}

	// The first account is the owner, so it can read the audit trail.
	resp := mustDo(t, newJSONReq(t, "POST", base+"/api/login", "", jsonBody(t, api.LoginRequest{Username: "owner1", Password: "password-123"})))
	var login api.LoginResponse
	decodeJSON(t, resp, &login)
	var audit api.AuditListResponse
	decodeJSON(t, mustDo(t, newJSONReq(t, "GET", base+"/api/admin/audit", login.Token, nil)), &audit)
	found := false
	for _, en := range audit.Items {
		if en.Action == "user.privacy_notice_accepted" {
			found = true
			if en.Target != "version "+noticeVersion {
				t.Errorf("audit target = %q", en.Target)
			}
		}
	}
	if !found {
		t.Fatalf("audit trail has no user.privacy_notice_accepted entry: %+v", audit.Items)
	}
}

func TestPrivacyNotice_OffServerIgnoresTheFieldAndStoresNothing(t *testing.T) {
	t.Parallel()
	base, st := privacyServer(t, "")
	if r := registerWithNotice(t, base, "plain", ""); r.StatusCode != http.StatusCreated {
		t.Fatalf("sign-up on a server without a notice: %d, want 201", r.StatusCode)
	}
	if r := registerWithNotice(t, base, "plain2", "anything"); r.StatusCode != http.StatusCreated {
		t.Fatalf("an unneeded version must be ignored: %d, want 201", r.StatusCode)
	}
	if u, _ := st.GetUserByUsername("plain"); u == nil || u.PrivacyNoticeVersion != "" || u.PrivacyNoticeAcceptedAt != nil {
		t.Fatalf("nothing should be recorded without a notice: %+v", u)
	}
}

func TestPrivacyNotice_ConfigLoading(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("notice.md", "# Notice\n")
	write("empty.md", "  \n")

	off := &config.Config{}
	if text, err := off.LoadPrivacyNotice(cfgPath); err != nil || text != "" {
		t.Fatalf("feature off: text=%q err=%v", text, err)
	}

	on := &config.Config{Privacy: config.PrivacyConfig{NoticeVersion: "v1", NoticeFile: "notice.md"}}
	if text, err := on.LoadPrivacyNotice(cfgPath); err != nil || text != "# Notice\n" {
		t.Fatalf("relative file: text=%q err=%v", text, err)
	}

	for name, p := range map[string]config.PrivacyConfig{
		"version without file": {NoticeVersion: "v1"},
		"missing file":         {NoticeVersion: "v1", NoticeFile: "nope.md"},
		"empty file":           {NoticeVersion: "v1", NoticeFile: "empty.md"},
	} {
		c := &config.Config{Privacy: p}
		if _, err := c.LoadPrivacyNotice(cfgPath); err == nil {
			t.Errorf("%s: want an error so the server refuses to start with a broken notice", name)
		}
	}

	write("big.md", strings.Repeat("a", 70<<10))
	big := &config.Config{Privacy: config.PrivacyConfig{NoticeVersion: "v1", NoticeFile: "big.md"}}
	if _, err := big.LoadPrivacyNotice(cfgPath); err == nil {
		t.Error("an oversized notice must be refused")
	}
}

func TestPrivacyNotice_ErrorKeyExistsInEveryWebLocale(t *testing.T) {
	t.Parallel()
	for _, lang := range []string{"en", "fa", "ar", "ru", "tr"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "client-web", "src", "i18n", "locales", lang+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `"privacy_notice_required"`) {
			t.Errorf("%s.json is missing auth.errors.privacy_notice_required", lang)
		}
	}
}

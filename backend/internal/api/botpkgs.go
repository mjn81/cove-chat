package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"cove/backend/internal/apistd"
	"cove/backend/internal/botpkg"
	"cove/backend/internal/botrt"
	"cove/backend/internal/bots"
	"cove/backend/internal/config"
	"cove/backend/internal/logger"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Uploaded bot packages (docs/design/bot-packages.md). A server admin uploads a .covebot, reviews what it asks for and
// installs it. Installing, updating, configuring and removing uploaded bots (rules or code) is for server admins and the
// owner; a code bot also needs the caller's password. Moderators see the list read-only and may switch a bot off.

// uploadPolicy is the live policy for uploaded bots.
func (h *Handler) uploadPolicy() config.BotUploadsConfig { return h.botSettings().Uploads }

// mayInstall says whether the caller is a server admin or the owner.
func mayInstall(u *models.User) bool { return u != nil && models.CanInstallBots(u.ServerRole) }

// pkgOn answers 403 and returns false while the Bot API or uploads are switched off.
func (h *Handler) pkgOn(w http.ResponseWriter) bool {
	cfg := h.botSettings()
	if !cfg.Enabled || !cfg.Uploads.Enabled {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_uploads_disabled")
		return false
	}
	return true
}

// pkgFailure answers a refused package with its stable code, so the admin screen can say why.
func pkgFailure(w http.ResponseWriter, err error) {
	var pe *botpkg.Error
	if errors.As(err, &pe) {
		status := http.StatusBadRequest
		code := apistd.CodeValidationFailed
		if pe.Code == botpkg.CodeTooLarge {
			status, code = http.StatusRequestEntityTooLarge, apistd.CodePayloadTooLarge
		}
		apistd.WriteError(w, status, code, "admin.errors.bot_package_"+pe.Code, map[string]string{"detail": pe.Detail})
		return
	}
	writeError(w, http.StatusBadRequest, "admin.errors.bot_package_bad_zip")
}

// ---- Views -------------------------------------------------------------------------------------------------------- //

// BotPackageSetting is one setting of a package: its schema, and for an installed bot its value (a secret setting only
// says whether it has one).
type BotPackageSetting struct {
	marketplace.Field
	Secret   bool `json:"secret"`
	Value    any  `json:"value,omitempty"`
	HasValue bool `json:"has_value"`
}

// BotPackageCommand is a command the bot answers to.
type BotPackageCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// BotPackageItem is an uploaded bot on this server.
type BotPackageItem struct {
	BotID       string `json:"bot_id"`
	Username    string `json:"username"`
	AvatarID    string `json:"avatar_id,omitempty"`
	PackageID   string `json:"package_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Homepage    string `json:"homepage,omitempty"`
	Version     string `json:"version"`
	Kind        string `json:"kind"`
	HasCode     bool   `json:"has_code"`
	Signed      bool   `json:"signed"`
	Enabled     bool   `json:"enabled"`
	// Listed is true when every member can find and message the bot (PUT /api/admin/bots/{id}/listed changes it).
	Listed bool `json:"listed"`
	// DisabledReason is "crashes" or "timeouts" when the server switched the bot off itself.
	DisabledReason string                `json:"disabled_reason,omitempty"`
	Permissions    models.BotPermissions `json:"permissions"`
	Limits         models.BotLimits      `json:"limits"`
	Settings       []BotPackageSetting   `json:"settings"`
	Commands       []BotPackageCommand   `json:"commands"`
	Channels       []string              `json:"channels"`
	Usage          models.BotUsage       `json:"usage"`
	// StorageLimitBytes is the bot's storage quota, for the usage bar.
	StorageLimitBytes int64     `json:"storage_limit_bytes"`
	InstalledAt       time.Time `json:"installed_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// BotPackagePolicy tells the admin screen what this server allows and who may do it.
type BotPackagePolicy struct {
	Enabled          bool `json:"enabled"`
	CodeEnabled      bool `json:"code_enabled"`
	CanInstallCode   bool `json:"can_install_code"`
	// CanInstall is true for admins and the owner; moderators see the list read-only.
	CanInstall       bool `json:"can_install"`
	MaxPackageMB     int  `json:"max_package_mb"`
	MaxInstalled     int  `json:"max_installed"`
	Installed        int  `json:"installed"`
	RequireSignature bool `json:"require_signature"`
}

// BotPackageListResponse lists the uploaded bots.
type BotPackageListResponse struct {
	Policy BotPackagePolicy `json:"policy"`
	Items  []BotPackageItem `json:"items"`
}

func (h *Handler) policyView(actor *models.User, installed int) BotPackagePolicy {
	c := h.uploadPolicy()
	return BotPackagePolicy{
		Enabled: c.Enabled, CodeEnabled: c.CodeEnabled, CanInstallCode: c.CodeEnabled && mayInstall(actor), CanInstall: mayInstall(actor),
		MaxPackageMB: c.MaxPackageMB, MaxInstalled: c.MaxInstalled, Installed: installed, RequireSignature: c.RequireSignature,
	}
}

// packageSettings builds the settings list of a manifest (and its rules), with the values of an installed bot.
func packageSettings(m *botpkg.Manifest, rules *botpkg.Rules, values map[string]any) []BotPackageSetting {
	out := []BotPackageSetting{}
	secret := m.SecretKeys()
	add := func(f marketplace.Field) {
		s := BotPackageSetting{Field: f, Secret: secret[f.Key]}
		if values != nil {
			v, ok := values[f.Key]
			if s.Secret {
				s.HasValue = ok && v != nil && v != ""
			} else if ok {
				s.Value, s.HasValue = v, v != nil && v != ""
			}
		}
		out = append(out, s)
	}
	for _, s := range m.Settings {
		add(s.Field)
	}
	if rules != nil {
		for _, f := range rules.Definition.Config {
			add(f)
		}
	}
	return out
}

func manifestCommands(m *botpkg.Manifest, rules *botpkg.Rules) []BotPackageCommand {
	out := []BotPackageCommand{}
	for _, c := range m.Commands {
		out = append(out, BotPackageCommand{Name: c.Name, Description: c.Description})
	}
	if rules != nil {
		for _, c := range rules.Definition.Commands {
			out = append(out, BotPackageCommand{Name: c.Name, Description: c.Description})
		}
	}
	return out
}

// parseStored reads the manifest and rules kept in an install record.
func parseStored(rec *models.BotPackage) (*botpkg.Manifest, *botpkg.Rules, error) {
	m, err := botpkg.ParseManifest(rec.Manifest)
	if err != nil {
		return nil, nil, err
	}
	var rules *botpkg.Rules
	if len(rec.Rules) > 0 {
		if rules, err = botpkg.ParseRules(rec.Rules); err != nil {
			return nil, nil, err
		}
	}
	return m, rules, nil
}

func (h *Handler) packageView(rec *models.BotPackage) (BotPackageItem, bool) {
	b, err := h.Store.GetBot(rec.BotID)
	if err != nil {
		return BotPackageItem{}, false
	}
	u, err := h.Store.GetUser(rec.BotID)
	if err != nil {
		return BotPackageItem{}, false
	}
	m, rules, err := parseStored(rec)
	if err != nil {
		return BotPackageItem{}, false
	}
	values, _ := h.packageSettingValues(rec)
	item := BotPackageItem{
		BotID: rec.BotID, Username: u.Username, AvatarID: u.AvatarID, PackageID: rec.PackageID, Name: rec.Name,
		Description: rec.Description, Author: rec.Author, Homepage: rec.Homepage, Version: rec.Version, Kind: rec.Kind,
		HasCode: rec.HasCode(), Signed: rec.Signed, Enabled: !b.Disabled, Listed: b.Listed, DisabledReason: rec.DisabledReason,
		Permissions: rec.Approved, Limits: botrt.Clamp(rec.Limits, m.Limits, rec.Approved, h.uploadPolicy()),
		Settings: packageSettings(m, rules, values), Commands: manifestCommands(m, rules), Channels: []string{},
		InstalledAt: rec.InstalledAt, UpdatedAt: rec.UpdatedAt,
	}
	item.StorageLimitBytes = int64(item.Limits.StorageKB) << 10
	if h.BotRT != nil {
		item.Usage = h.BotRT.Usage(rec.BotID)
	} else {
		item.Usage = h.Store.GetBotUsage(rec.BotID)
	}
	if installs, err := h.Store.ListBotInstalls(rec.BotID); err == nil {
		for _, i := range installs {
			item.Channels = append(item.Channels, i.ChannelID)
		}
	}
	return item, true
}

// packageSettingValues decrypts the settings of an installed bot.
func (h *Handler) packageSettingValues(rec *models.BotPackage) (map[string]any, error) {
	return botrt.OpenSettings(h.KEK, rec.SettingsSealed)
}

// ---- List, get, schema, logs -------------------------------------------------------------------------------------- //

// BotPackageList godoc
//
//	@Summary     List uploaded bots
//	@Description The bots installed from uploaded packages (.covebot) with their approved permissions, limits, settings
//	@Description (secret values are never returned) and usage, plus what this server's policy allows.
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} BotPackageListResponse
//	@Router      /api/admin/bot-packages [get]
func (h *Handler) BotPackageList(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	recs, err := h.Store.ListBotPackages()
	if err != nil {
		writeInternal(w, "bot packages: list", err, "admin.errors.bot_package_failed")
		return
	}
	out := BotPackageListResponse{Items: []BotPackageItem{}}
	for _, rec := range recs {
		if item, ok := h.packageView(rec); ok {
			out.Items = append(out.Items, item)
		}
	}
	out.Policy = h.policyView(actor, len(out.Items))
	writeJSON(w, http.StatusOK, out)
}

// BotPackageGet godoc
//
//	@Summary     One uploaded bot
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Bot ID"
//	@Success     200 {object} BotPackageItem
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/bot-packages/{id} [get]
func (h *Handler) BotPackageGet(w http.ResponseWriter, r *http.Request) {
	rec, _, _ := h.loadPackageBot(w, r)
	if rec == nil {
		return
	}
	if item, ok := h.packageView(rec); ok {
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
}

// BotPackageSchema godoc
//
//	@Summary     The manifest JSON Schema
//	@Description The JSON Schema (draft 2020-12) of manifest.json, for bot authors' editors and CI.
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} map[string]any
//	@Router      /api/admin/bot-packages/manifest-schema [get]
func (h *Handler) BotPackageSchema(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/schema+json")
	_, _ = w.Write(botpkg.ManifestSchema)
}

// BotPackageLogsResponse is a bot's log, newest first.
type BotPackageLogsResponse struct {
	Items []models.BotLogLine `json:"items"`
}

// BotPackageLogs godoc
//
//	@Summary     A bot's log
//	@Description What the bot wrote with the log call, plus what the server recorded about it (crashes, timeouts,
//	@Description budget limits, switching off). Newest first, at most 300 lines are kept.
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id    path  string true  "Bot ID"
//	@Param       limit query int    false "Lines (1-300, default 100)"
//	@Success     200 {object} BotPackageLogsResponse
//	@Router      /api/admin/bot-packages/{id}/logs [get]
func (h *Handler) BotPackageLogs(w http.ResponseWriter, r *http.Request) {
	rec, _, _ := h.loadPackageBot(w, r)
	if rec == nil {
		return
	}
	limit := 100
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && n > 0 {
		limit = min(n, 300)
	}
	lines, err := h.Store.ListBotLogs(rec.BotID, limit)
	if err != nil {
		writeInternal(w, "bot packages: logs "+rec.BotID, err, "admin.errors.bot_package_failed")
		return
	}
	writeJSON(w, http.StatusOK, BotPackageLogsResponse{Items: lines})
}

// loadPackageBot resolves {id} to an uploaded bot; anything else is a 404.
func (h *Handler) loadPackageBot(w http.ResponseWriter, r *http.Request) (*models.BotPackage, *models.Bot, *models.User) {
	b, err := h.Store.GetBot(r.PathValue("id"))
	if err != nil || b.PackageID == "" {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil
	}
	rec, rerr := h.Store.GetBotPackage(b.ID)
	u, uerr := h.Store.GetUser(b.ID)
	if rerr != nil || uerr != nil {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil
	}
	return rec, b, u
}

// ---- Upload ------------------------------------------------------------------------------------------------------- //

// readUpload reads the multipart request: the package file, and the optional JSON field named jsonField.
func (h *Handler) readUpload(w http.ResponseWriter, r *http.Request, jsonField string, into any) ([]byte, bool) {
	maxBytes := int64(h.uploadPolicy().MaxPackageMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			apistd.WriteError(w, http.StatusRequestEntityTooLarge, apistd.CodePayloadTooLarge, "admin.errors.bot_package_too_large", nil)
		} else {
			writeError(w, http.StatusBadRequest, "admin.errors.bot_package_bad_zip")
		}
		return nil, false
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "admin.errors.bot_package_no_file")
		return nil, false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "admin.errors.bot_package_bad_zip")
		return nil, false
	}
	if int64(len(data)) > maxBytes {
		apistd.WriteError(w, http.StatusRequestEntityTooLarge, apistd.CodePayloadTooLarge, "admin.errors.bot_package_too_large", nil)
		return nil, false
	}
	if jsonField != "" {
		if raw := r.FormValue(jsonField); raw != "" {
			if err := json.Unmarshal([]byte(raw), into); err != nil {
				writeError(w, http.StatusBadRequest, "apiErrors.invalid_json")
				return nil, false
			}
		}
	}
	return data, true
}

// openPackage runs every check on the uploaded bytes: the package itself, the server version it needs, and that its
// code is a module the runtime can run. It answers the refusal itself.
func (h *Handler) openPackage(w http.ResponseWriter, r *http.Request, data []byte) *botpkg.Package {
	pol := h.uploadPolicy()
	opt := botpkg.Options{Limits: botpkg.DefaultLimits(pol.MaxPackageMB), RequireSignature: pol.RequireSignature}
	if strings.TrimSpace(pol.PublicKey) != "" {
		key, err := marketplace.ParsePublicKey(pol.PublicKey)
		if err != nil {
			writeError(w, http.StatusConflict, "admin.errors.bot_package_bad_public_key")
			return nil
		}
		opt.PublicKey = key
	}
	pkg, err := botpkg.Read(data, opt)
	if err != nil {
		pkgFailure(w, err)
		return nil
	}
	if m := pkg.Manifest; m.Cove != "" && !h.IsDev && marketplace.CompareVersions(h.serverVersion(), m.Cove) < 0 {
		apistd.WriteError(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_server_too_old", map[string]string{"min_server_version": m.Cove})
		return nil
	}
	if pkg.Manifest.HasCode() {
		if h.BotRT == nil {
			writeErrorCode(w, http.StatusServiceUnavailable, apistd.CodeUnavailable, "admin.errors.bot_code_unavailable")
			return nil
		}
		if _, err := h.BotRT.Compile(r.Context(), pkg.Wasm); err != nil {
			apistd.WriteError(w, http.StatusBadRequest, apistd.CodeValidationFailed, "admin.errors.bot_package_"+botpkg.CodeWasmInvalid, map[string]string{"detail": err.Error()})
			return nil
		}
	}
	return pkg
}

// ---- Inspect ------------------------------------------------------------------------------------------------------ //

// BotPackageExisting says an uploaded bot with the same package id is already installed.
type BotPackageExisting struct {
	BotID          string      `json:"bot_id"`
	Username       string      `json:"username"`
	Version        string      `json:"version"`
	IsUpdate       bool        `json:"is_update"`
	SameVersion    bool        `json:"same_version"`
	KindChanged    bool        `json:"kind_changed"`
	NewSettings    []string    `json:"new_settings"`
	PermissionDiff botpkg.Diff `json:"permission_diff"`
}

// BotPackageInspectResponse is what the admin reviews before installing.
type BotPackageInspectResponse struct {
	PackageSHA256    string                `json:"package_sha256"`
	ID               string                `json:"id"`
	Name             string                `json:"name"`
	Version          string                `json:"version"`
	Description      string                `json:"description"`
	Author           string                `json:"author"`
	Homepage         string                `json:"homepage,omitempty"`
	Kind             string                `json:"kind"`
	HasCode          bool                  `json:"has_code"`
	MinServerVersion string                `json:"min_server_version,omitempty"`
	Username         string                `json:"username"`
	AvatarURL        string                `json:"avatar_url,omitempty"`
	Permissions      models.BotPermissions `json:"permissions"`
	// Limits are what the bot would run under: what it asked for, capped by this server's maximum.
	Limits           botpkg.Limits       `json:"asked_limits"`
	Granted          models.BotLimits    `json:"limits"`
	Settings         []BotPackageSetting `json:"settings"`
	Commands         []BotPackageCommand `json:"commands"`
	Signed           bool                `json:"signed"`
	SignaturePresent bool                `json:"signature_present"`
	Checksummed      bool                `json:"checksummed"`
	// Blocked says why the caller cannot install it: admin_required, code_disabled, limit_reached.
	Blocked  string              `json:"blocked,omitempty"`
	Existing *BotPackageExisting `json:"existing,omitempty"`
}

func (h *Handler) installBlock(actor *models.User, m *botpkg.Manifest) string {
	pol := h.uploadPolicy()
	if !mayInstall(actor) {
		return "admin_required"
	}
	if m.HasCode() && !pol.CodeEnabled {
		return "code_disabled"
	}
	return ""
}

// BotPackageInspect godoc
//
//	@Summary     Check an uploaded package
//	@Description Multipart upload (`file`). Validates the package completely (zip structure, sizes, manifest, rules,
//	@Description code, checksums, signature) and returns what it asks for. Nothing is stored.
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Accept      mpfd
//	@Produce     json
//	@Security    BearerAuth
//	@Param       file formData file true "The .covebot file"
//	@Success     200 {object} BotPackageInspectResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     413 {object} ErrorResponse
//	@Router      /api/admin/bot-packages/inspect [post]
func (h *Handler) BotPackageInspect(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil || !h.pkgOn(w) {
		return
	}
	data, ok := h.readUpload(w, r, "", nil)
	if !ok {
		return
	}
	pkg := h.openPackage(w, r, data)
	if pkg == nil {
		return
	}
	m := pkg.Manifest
	perm := m.PermissionsOf()
	resp := BotPackageInspectResponse{
		PackageSHA256: pkg.SHA256, ID: m.ID, Name: m.Name, Version: m.Version, Description: m.Description, Author: m.Author,
		Homepage: m.Homepage, Kind: m.Kind, HasCode: m.HasCode(), MinServerVersion: m.Cove, Username: suggestedUsername(m),
		AvatarURL: dataURI(pkg.Avatar), Permissions: perm, Settings: packageSettings(m, pkg.Rules, nil),
		Commands: manifestCommands(m, pkg.Rules), Signed: pkg.Signed, SignaturePresent: pkg.SignaturePresent,
		Checksummed: pkg.Checksummed, Blocked: h.installBlock(actor, m),
	}
	if m.Limits != nil {
		resp.Limits = *m.Limits
	}
	if m.HasCode() {
		resp.Granted = botrt.Grant(m.Limits, perm, h.uploadPolicy())
	}
	if recs, err := h.Store.ListBotPackages(); err == nil {
		for _, rec := range recs {
			if rec.PackageID != m.ID {
				continue
			}
			ex := &BotPackageExisting{BotID: rec.BotID, Version: rec.Version, NewSettings: []string{}}
			if u, err := h.Store.GetUser(rec.BotID); err == nil {
				ex.Username = u.Username
			}
			cmp := marketplace.CompareVersions(m.Version, rec.Version)
			ex.IsUpdate, ex.SameVersion, ex.KindChanged = cmp > 0, cmp == 0, rec.Kind != m.Kind
			ex.PermissionDiff = botpkg.DiffPermissions(rec.Approved, perm)
			if old, _, err := parseStored(rec); err == nil {
				ex.NewSettings = newSettingKeys(old, m, pkg.Rules)
			}
			resp.Existing = ex
			break
		}
	} else if resp.Existing == nil {
		resp.Existing = nil
	}
	if resp.Blocked == "" {
		if recs, err := h.Store.ListBotPackages(); err == nil && len(recs) >= h.uploadPolicy().MaxInstalled && resp.Existing == nil {
			resp.Blocked = "limit_reached"
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

// newSettingKeys lists required settings the new version has that the installed one did not.
func newSettingKeys(old *botpkg.Manifest, m *botpkg.Manifest, rules *botpkg.Rules) []string {
	had := map[string]bool{}
	for _, s := range old.Settings {
		had[s.Key] = true
	}
	out := []string{}
	for _, s := range packageSettings(m, rules, nil) {
		if !had[s.Key] && s.Required && s.Default == nil {
			out = append(out, s.Key)
		}
	}
	return out
}

func suggestedUsername(m *botpkg.Manifest) string {
	if m.Username != "" {
		return m.Username
	}
	var b strings.Builder
	for _, r := range m.Name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '_' || r == '-':
			b.WriteRune('_')
		}
	}
	name := b.String()
	if len(name) < 3 {
		name += "_bot"
	}
	if len(name) > 28 {
		name = name[:28]
	}
	return name
}

// ---- Install ------------------------------------------------------------------------------------------------------ //

// BotPackageApproval is the admin's explicit approval, sent with the file: the permissions they reviewed, the
// settings they filled in and the chats to add the bot to.
type BotPackageApproval struct {
	// PackageSHA256 must be the digest of the file being installed, so the file reviewed is the file installed.
	PackageSHA256 string `json:"package_sha256"`
	// Permissions must be exactly what the package asks for.
	Permissions models.BotPermissions `json:"permissions"`
	Settings    map[string]any        `json:"settings"`
	Channels    []string              `json:"channels"`
	Username    string                `json:"username"`
	// Listed says whether every member can find and message the bot. Left out means yes.
	Listed *bool `json:"listed,omitempty"`
	// Password is the owner's current password. Code runs inside the server, so installing it is as sensitive as
	// installing a server update and asks for it again. Not needed for packages with rules only.
	Password string `json:"password,omitempty"`
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func samePermissions(a, b models.BotPermissions) bool {
	return sameSet(a.Events, b.Events) && sameSet(a.Actions, b.Actions) && sameSet(a.NetworkAllow, b.NetworkAllow) && a.StorageKB == b.StorageKB
}

// splitSettings returns the validated settings and the part that is not secret.
func splitSettings(m *botpkg.Manifest, all map[string]any) (public map[string]any) {
	secret := m.SecretKeys()
	public = map[string]any{}
	for k, v := range all {
		if !secret[k] {
			public[k] = v
		}
	}
	return public
}

// BotPackageInstall godoc
//
//	@Summary     Install an uploaded bot
//	@Description Multipart upload: `file` (the .covebot) and `approval` (JSON: `package_sha256`, `permissions` exactly as
//	@Description requested, `settings`, `channels`, `username`). Creates the bot account (owned by the caller), stores the
//	@Description package, seals the settings and adds the bot to the chosen group chats. A package with code needs the
//	@Description server owner and `bots.uploads.code_enabled`. 201 with the new bot.
//	@Description **Access:** Server Admin or Owner (code bots also need the caller's password).
//	@Tags        bot-packages
//	@Accept      mpfd
//	@Produce     json
//	@Security    BearerAuth
//	@Param       file     formData file   true "The .covebot file"
//	@Param       approval formData string true "Approval JSON"
//	@Success     201 {object} BotPackageItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/bot-packages [post]
func (h *Handler) BotPackageInstall(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil || !h.pkgOn(w) || !h.botsEnabled(w) {
		return
	}
	var appr BotPackageApproval
	data, ok := h.readUpload(w, r, "approval", &appr)
	if !ok {
		return
	}
	pkg := h.openPackage(w, r, data)
	if pkg == nil {
		return
	}
	m := pkg.Manifest
	switch h.installBlock(actor, m) {
	case "code_disabled":
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_code_disabled")
		return
	case "admin_required":
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_install_admin_only")
		return
	}
	if m.HasCode() && !h.confirmPassword(w, actor, appr.Password) {
		return
	}
	if appr.PackageSHA256 != pkg.SHA256 {
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_changed")
		return
	}
	perm := m.PermissionsOf()
	if !samePermissions(appr.Permissions, perm) {
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_permissions_not_approved")
		return
	}
	recs, err := h.Store.ListBotPackages()
	if err != nil {
		writeInternal(w, "bot packages: list", err, "admin.errors.bot_package_failed")
		return
	}
	if len(recs) >= h.uploadPolicy().MaxInstalled {
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_limit")
		return
	}
	for _, rec := range recs {
		if rec.PackageID == m.ID {
			writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_already_installed")
			return
		}
	}
	appr.Username = strings.TrimSpace(appr.Username)
	if appr.Username != "" && !bots.ValidBotName(appr.Username) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_name_invalid")
		return
	}
	def := m.SettingsDefinition(pkg.Rules)
	all, err := def.ValidateConfig(appr.Settings, h.botChannelOK)
	if err != nil {
		configFailure(w, err)
		return
	}
	channels := dedupe(appr.Channels)
	for _, ch := range channels {
		if !h.botChannelOK(ch) {
			apistd.WriteError(w, http.StatusBadRequest, apistd.CodeValidationFailed, "admin.errors.bot_package_channel_invalid", map[string]string{"channel": ch})
			return
		}
		if installs, _ := h.Store.ListChannelInstalls(ch); len(installs) >= maxBotsPerChannel {
			writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "apiErrors.bot_channel_limit")
			return
		}
	}
	limits := botrt.Grant(m.Limits, perm, h.uploadPolicy())
	if m.HasCode() {
		if err := h.BotRT.Check(r.Context(), pkg.Wasm, limits); err != nil {
			apistd.WriteError(w, http.StatusBadRequest, apistd.CodeValidationFailed, "admin.errors.bot_package_"+botpkg.CodeWasmInvalid, map[string]string{"detail": err.Error()})
			return
		}
	}

	// Everything checked: create things, and undo them all if a step fails.
	u, b, err := h.createMarketplaceBot(actor, marketplace.Entry{Username: suggestedUsername(m), Short: shortDescription(m.Description)}, appr.Username)
	switch {
	case errors.Is(err, store.ErrUsernameTaken):
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "apiErrors.username_taken")
		return
	case err != nil:
		writeInternal(w, "bot packages: create bot", err, "apiErrors.bot_create_failed")
		return
	}
	var wasmPath string
	rec := &models.BotPackage{
		BotID: b.ID, PackageID: m.ID, Name: m.Name, Version: m.Version, Description: m.Description, Author: m.Author,
		Homepage: m.Homepage, Kind: m.Kind, Manifest: pkg.ManifestRaw, Rules: pkg.RulesRaw, WasmSHA256: pkg.WasmSHA256,
		PackageSHA256: pkg.SHA256, Signed: pkg.Signed, Approved: perm, Limits: limits, InstalledBy: actor.ID, InstalledAt: time.Now().UTC(),
	}
	fail := func(op string, err error) {
		h.discardPackageBot(b, wasmPath, rec.AvatarFileID)
		writeInternal(w, "bot packages: "+op+" "+b.ID, err, "apiErrors.bot_create_failed")
	}
	if rec.SettingsSealed, err = botrt.SealSettings(h.KEK, all); err != nil {
		fail("seal settings", err)
		return
	}
	if m.HasCode() {
		if wasmPath, err = h.saveBlob(pkg.Wasm); err != nil {
			fail("store code", err)
			return
		}
		rec.WasmPath = wasmPath
	}
	rec.AvatarFileID = h.setPackageAvatar(actor, u, pkg.Avatar, "")
	b.PackageID, b.PackageVersion, b.Description = m.ID, m.Version, shortDescription(m.Description)
	b.Listed = appr.Listed == nil || *appr.Listed
	if pkg.Rules != nil {
		in := h.rulesInstall(b.ID, m, pkg.Rules, splitSettings(m, all))
		b.MarketplaceID, b.MarketplaceVersion = in.MarketplaceID, m.Version
		if err := h.Store.SaveMarketplaceInstall(in); err != nil {
			fail("save rules", err)
			return
		}
	}
	if err := h.Store.SaveBotPackage(rec); err != nil {
		fail("save package", err)
		return
	}
	if err := h.Store.SaveBot(b); err != nil {
		fail("save bot", err)
		return
	}
	if err := h.Store.ReplaceBotCommands(b.ID, store.GlobalScope, packageCommands(b.ID, m, pkg.Rules)); err != nil {
		fail("register commands", err)
		return
	}
	scopes := packageScopes(rec)
	for _, ch := range channels {
		h.installPackageBotInChannel(actor, b, ch, scopes)
	}
	h.syncPackageVerified(b.ID, pkg.Official)
	h.audit(actor, "botpkg.install", m.ID+"@"+m.Version+" "+u.Username+" "+m.Kind+listedNote(b.Listed))
	if rec.HasCode() && h.BotRT != nil {
		h.BotRT.Wake(b.ID)
	}
	item, _ := h.packageView(rec)
	writeJSON(w, http.StatusCreated, item)
}

func shortDescription(s string) string {
	r := []rune(s)
	if len(r) > bots.MaxDescriptionRunes {
		return string(r[:bots.MaxDescriptionRunes])
	}
	return s
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// packageCommands is every slash command of the package: the manifest's own (code) and the rules'.
func packageCommands(botID string, m *botpkg.Manifest, rules *botpkg.Rules) []*models.BotCommand {
	out := m.CommandsFor(botID)
	if rules != nil {
		seen := map[string]bool{}
		for _, c := range out {
			seen[c.Name] = true
		}
		for _, c := range marketplace.CommandsFor(botID, &rules.Definition) {
			if !seen[c.Name] {
				out = append(out, c)
			}
		}
	}
	return out
}

// packageScopes are the install scopes of an uploaded bot: what its approved events and actions, and its rules, need.
func packageScopes(rec *models.BotPackage) []string {
	set := map[string]bool{}
	if rec.HasCode() {
		for _, s := range botpkg.Scopes(rec.Approved) {
			set[s] = true
		}
	}
	if len(rec.Rules) > 0 {
		var rules struct {
			Kind string `json:"kind"`
		}
		if json.Unmarshal(rec.Rules, &rules) == nil {
			for _, s := range marketplace.ScopesFor(rules.Kind) {
				set[s] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// rulesInstall is the install record the marketplace engine runs a package's rules from.
func (h *Handler) rulesInstall(botID string, m *botpkg.Manifest, rules *botpkg.Rules, public map[string]any) *models.MarketplaceInstall {
	def := rules.Definition
	def.Config = m.SettingsDefinition(rules).Config
	raw, _ := json.Marshal(def)
	return &models.MarketplaceInstall{
		BotID: botID, MarketplaceID: marketplace.PackagePrefix + m.ID, Name: m.Name, Version: m.Version, Kind: rules.Kind,
		Definition: raw, Config: public, InstalledAt: time.Now().UTC(),
	}
}

func (h *Handler) saveBlob(data []byte) (string, error) {
	if h.Storage == nil {
		return "", errors.New("no blob storage")
	}
	path, _, err := h.Storage.Save(uuid.New().String(), bytes.NewReader(data))
	return path, err
}

// setPackageAvatar stores the package's avatar as a file owned by the admin and makes it the bot's avatar, through the
// same file store as an uploaded avatar. It returns the file id ("" when there is no usable image). A previous file
// that the bot still wears is replaced and removed.
func (h *Handler) setPackageAvatar(actor *models.User, u *models.User, png []byte, previous string) string {
	if len(png) == 0 || h.Storage == nil {
		return previous
	}
	path, size, err := h.Storage.Save(uuid.New().String(), bytes.NewReader(png))
	if err != nil {
		logger.Warnf("botpkg: save avatar of %s: %v", u.Username, err)
		return previous
	}
	f, err := h.Store.RegisterFile(actor.ID, "", "image/png", path, size, nil, nil)
	if err != nil {
		_ = h.Storage.Delete(path)
		logger.Warnf("botpkg: register avatar of %s: %v", u.Username, err)
		return previous
	}
	u.AvatarID = f.ID
	if err := h.Store.UpdateUser(u); err != nil {
		_ = h.Storage.Delete(path)
		_, _ = h.Store.DeleteFileRecord(f.ID)
		logger.Warnf("botpkg: set avatar of %s: %v", u.Username, err)
		return previous
	}
	h.dropFile(previous)
	return f.ID
}

func (h *Handler) dropFile(id string) {
	if id == "" || h.Storage == nil {
		return
	}
	if f, err := h.Store.DeleteFileRecord(id); err == nil && f != nil {
		_ = h.Storage.Delete(f.StoragePath)
	}
}

// discardPackageBot undoes a half-finished install.
func (h *Handler) discardPackageBot(b *models.Bot, wasmPath, avatarFileID string) {
	_ = h.removeBot(nil, b)
	if wasmPath != "" && h.Storage != nil {
		_ = h.Storage.Delete(wasmPath)
	}
	h.dropFile(avatarFileID)
}

// installPackageBotInChannel adds the bot to a chat the admin picked. A server admin may do this without being a
// member of the chat; the scopes are the package's, not chosen by anyone.
func (h *Handler) installPackageBotInChannel(actor *models.User, b *models.Bot, channelID string, scopes []string) {
	if err := h.Store.InstallBot(channelID, &models.BotInstall{BotID: b.ID, Scopes: scopes, InstalledBy: actor.ID}); err != nil {
		logger.Warnf("botpkg: could not add bot %s to %s: %v", b.ID, channelID, err)
		return
	}
	if h.Hub != nil {
		h.Hub.BroadcastMemberJoined(channelID, b.ID)
	}
	if h.Bots != nil {
		h.Bots.Deliver(b.ID, bots.EventBotInstall, bots.InstallEvent{ChannelID: channelID, Scopes: scopes})
	}
}

// ---- Patch: switch on or off, change settings --------------------------------------------------------------------- //

// BotPackagePatchRequest switches a bot on or off and/or changes its settings. A secret setting that is left out
// keeps its value; an empty string clears it.
type BotPackagePatchRequest struct {
	Enabled  *bool          `json:"enabled,omitempty"`
	Settings map[string]any `json:"settings,omitempty"`
	// Password is the owner's current password; switching a code bot on or changing its settings needs it.
	Password string `json:"password,omitempty"`
}

// BotPackagePatch godoc
//
//	@Summary     Switch an uploaded bot on or off, or change its settings
//	@Description Switching a bot off is allowed to every server moderator. Switching it on and changing its settings
//	@Description need an admin or the owner (and, for a code bot, their password).
//	@Description **Access:** Server Moderator to switch off; Server Admin for everything else.
//	@Tags        bot-packages
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string                  true "Bot ID"
//	@Param       body body BotPackagePatchRequest true "Changes"
//	@Success     200 {object} BotPackageItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/bot-packages/{id} [patch]
func (h *Handler) BotPackagePatch(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	rec, b, u := h.loadPackageBot(w, r)
	if rec == nil {
		return
	}
	var body BotPackagePatchRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	disabling := body.Enabled != nil && !*body.Enabled
	// A moderator may only switch a bot off; everything else needs an admin or the owner.
	if !mayInstall(actor) && (!disabling || body.Settings != nil) {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_install_admin_only")
		return
	}
	if body.Enabled != nil && *body.Enabled && !h.pkgOn(w) {
		return
	}
	if rec.HasCode() && (!disabling || body.Settings != nil) && !h.confirmPassword(w, actor, body.Password) {
		return
	}
	m, rules, err := parseStored(rec)
	if err != nil {
		writeInternal(w, "bot packages: read manifest "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	restart := false
	if body.Settings != nil {
		current, err := h.packageSettingValues(rec)
		if err != nil {
			writeInternal(w, "bot packages: open settings "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
		merged := map[string]any{}
		for k, v := range current {
			merged[k] = v
		}
		for k, v := range body.Settings {
			merged[k] = v
		}
		def := m.SettingsDefinition(rules)
		all, err := def.ValidateConfig(merged, h.botChannelOK)
		if err != nil {
			configFailure(w, err)
			return
		}
		if rec.SettingsSealed, err = botrt.SealSettings(h.KEK, all); err != nil {
			writeInternal(w, "bot packages: seal settings "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
		if in, err := h.Store.GetMarketplaceInstall(b.ID); err == nil {
			in.Config = splitSettings(m, all)
			if err := h.Store.SaveMarketplaceInstall(in); err != nil {
				writeInternal(w, "bot packages: save rules settings "+b.ID, err, "admin.errors.bot_package_failed")
				return
			}
		}
		h.audit(actor, "botpkg.config", u.Username)
		restart = true
	}
	if body.Enabled != nil && b.Disabled == *body.Enabled {
		b.Disabled = !*body.Enabled
		rec.DisabledReason = ""
		if err := h.Store.SaveBot(b); err != nil {
			writeInternal(w, "bot packages: save bot "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
		action := "botpkg.enable"
		if b.Disabled {
			action = "botpkg.disable"
			if h.Bots != nil {
				h.Bots.DisconnectBot(b.ID)
			}
		}
		h.audit(actor, action, u.Username)
		restart = true
	}
	if restart {
		if err := h.Store.SaveBotPackage(rec); err != nil {
			writeInternal(w, "bot packages: save package "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
		h.wakePackageBot(rec, b)
	}
	item, _ := h.packageView(rec)
	writeJSON(w, http.StatusOK, item)
}

// wakePackageBot makes the runtime pick up a change: a restart with the new settings, or a stop while the bot is off.
func (h *Handler) wakePackageBot(rec *models.BotPackage, b *models.Bot) {
	if !rec.HasCode() || h.BotRT == nil {
		return
	}
	if b.Disabled {
		h.BotRT.Invalidate(b.ID)
		return
	}
	h.BotRT.Wake(b.ID)
}

// ---- Update ------------------------------------------------------------------------------------------------------- //

// BotPackageUpdateApproval is the approval sent with a new version: a package whose permissions grew needs the
// admin to approve the full new set again.
type BotPackageUpdateApproval struct {
	PackageSHA256 string                `json:"package_sha256"`
	Permissions   models.BotPermissions `json:"permissions"`
	// Settings are values for settings that are new in this version.
	Settings map[string]any `json:"settings"`
	// Password is the owner's current password, needed for a package with code.
	Password string `json:"password,omitempty"`
}

// BotPackageUpdate godoc
//
//	@Summary     Update an uploaded bot to a new version
//	@Description Multipart upload: `file` (a package with the same id and a higher version) and `approval` (JSON). When
//	@Description the new version asks for permissions the approved set does not cover, the request is refused with 409
//	@Description `bot_package_permissions_changed` and the difference in `details`; send it again with `permissions` set to
//	@Description exactly what the package asks for to approve it. Settings keep their values; new required settings need
//	@Description a value in `settings`. The code, the avatar and the commands are replaced.
//	@Description **Access:** Server Admin or Owner (code bots also need the caller's password).
//	@Tags        bot-packages
//	@Accept      mpfd
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id       path     string true  "Bot ID"
//	@Param       file     formData file   true  "The new .covebot file"
//	@Param       approval formData string false "Approval JSON"
//	@Success     200 {object} BotPackageItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/bot-packages/{id}/update [post]
func (h *Handler) BotPackageUpdate(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil || !h.pkgOn(w) {
		return
	}
	rec, b, u := h.loadPackageBot(w, r)
	if rec == nil {
		return
	}
	var appr BotPackageUpdateApproval
	data, ok := h.readUpload(w, r, "approval", &appr)
	if !ok {
		return
	}
	pkg := h.openPackage(w, r, data)
	if pkg == nil {
		return
	}
	m := pkg.Manifest
	if !mayInstall(actor) {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_install_admin_only")
		return
	}
	if m.HasCode() && !h.uploadPolicy().CodeEnabled {
		writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.bot_code_disabled")
		return
	}
	switch {
	case m.ID != rec.PackageID:
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_other_bot")
		return
	case marketplace.CompareVersions(m.Version, rec.Version) <= 0:
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_not_newer")
		return
	case m.Kind != rec.Kind:
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_kind_changed")
		return
	}
	if m.HasCode() && !h.confirmPassword(w, actor, appr.Password) {
		return
	}
	perm := m.PermissionsOf()
	if diff := botpkg.DiffPermissions(rec.Approved, perm); !diff.Empty() {
		if appr.PackageSHA256 != pkg.SHA256 || !samePermissions(appr.Permissions, perm) {
			raw, _ := json.Marshal(diff)
			apistd.WriteError(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.bot_package_permissions_changed",
				map[string]string{"diff": string(raw), "package_sha256": pkg.SHA256})
			return
		}
	}
	current, err := h.packageSettingValues(rec)
	if err != nil {
		writeInternal(w, "bot packages: open settings "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	def := m.SettingsDefinition(pkg.Rules)
	merged := map[string]any{}
	for _, f := range def.Config { // keep what is still asked for
		if v, ok := current[f.Key]; ok {
			merged[f.Key] = v
		}
	}
	for k, v := range appr.Settings {
		merged[k] = v
	}
	all, err := def.ValidateConfig(merged, h.botChannelOK)
	if err != nil {
		configFailure(w, err)
		return
	}
	limits := botrt.Grant(m.Limits, perm, h.uploadPolicy())
	if m.HasCode() {
		if err := h.BotRT.Check(r.Context(), pkg.Wasm, limits); err != nil {
			apistd.WriteError(w, http.StatusBadRequest, apistd.CodeValidationFailed, "admin.errors.bot_package_"+botpkg.CodeWasmInvalid, map[string]string{"detail": err.Error()})
			return
		}
	}

	from, oldWasm := rec.Version, rec.WasmPath
	var newWasm string
	if m.HasCode() {
		if newWasm, err = h.saveBlob(pkg.Wasm); err != nil {
			writeInternal(w, "bot packages: store code "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
	}
	sealed, err := botrt.SealSettings(h.KEK, all)
	if err != nil {
		_ = h.deleteBlob(newWasm)
		writeInternal(w, "bot packages: seal settings "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	// The avatar follows the package only while the bot still wears the one the package gave it.
	if u.AvatarID == rec.AvatarFileID {
		rec.AvatarFileID = h.setPackageAvatar(actor, u, pkg.Avatar, rec.AvatarFileID)
	}
	rec.Name, rec.Version, rec.Description, rec.Author, rec.Homepage = m.Name, m.Version, m.Description, m.Author, m.Homepage
	rec.Manifest, rec.Rules, rec.WasmSHA256, rec.PackageSHA256, rec.Signed = pkg.ManifestRaw, pkg.RulesRaw, pkg.WasmSHA256, pkg.SHA256, pkg.Signed
	rec.Approved, rec.Limits, rec.SettingsSealed = perm, limits, sealed
	if m.HasCode() {
		rec.WasmPath = newWasm
	}
	b.PackageVersion, b.Description = m.Version, shortDescription(m.Description)
	if pkg.Rules != nil {
		in := h.rulesInstall(b.ID, m, pkg.Rules, splitSettings(m, all))
		if old, err := h.Store.GetMarketplaceInstall(b.ID); err == nil {
			in.State, in.InstalledAt = old.State, old.InstalledAt
		}
		b.MarketplaceVersion = m.Version
		if err := h.Store.SaveMarketplaceInstall(in); err != nil {
			writeInternal(w, "bot packages: save rules "+b.ID, err, "admin.errors.bot_package_failed")
			return
		}
	}
	if err := h.Store.SaveBotPackage(rec); err != nil {
		writeInternal(w, "bot packages: save package "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	if err := h.Store.SaveBot(b); err != nil {
		writeInternal(w, "bot packages: save bot "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	if err := h.Store.ReplaceBotCommands(b.ID, store.GlobalScope, packageCommands(b.ID, m, pkg.Rules)); err != nil {
		writeInternal(w, "bot packages: register commands "+b.ID, err, "admin.errors.bot_package_failed")
		return
	}
	if newWasm != "" && oldWasm != "" && oldWasm != newWasm {
		_ = h.deleteBlob(oldWasm)
	}
	h.syncPackageVerified(b.ID, pkg.Official)
	h.audit(actor, "botpkg.update", u.Username+" "+from+"->"+m.Version)
	h.wakePackageBot(rec, b)
	item, _ := h.packageView(rec)
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) deleteBlob(path string) error {
	if path == "" || h.Storage == nil {
		return nil
	}
	return h.Storage.Delete(path)
}

// ---- Uninstall ---------------------------------------------------------------------------------------------------- //

// BotPackageUninstall godoc
//
//	@Summary     Remove an uploaded bot
//	@Description Deletes the bot account with its installs in chats, its stored values, timers, log, settings, avatar and
//	@Description code. Messages it sent stay in the history.
//	@Description **Access:** Server Admin.
//	@Tags        bot-packages
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Bot ID"
//	@Success     200 {object} StatusResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/bot-packages/{id} [delete]
func (h *Handler) BotPackageUninstall(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	rec, b, u := h.loadPackageBot(w, r)
	if rec == nil {
		return
	}
	if h.BotRT != nil {
		h.BotRT.Invalidate(b.ID)
	}
	name := u.Username
	if err := h.removeBot(nil, b); err != nil {
		writeInternal(w, "bot packages: remove "+b.ID, err, "apiErrors.bot_delete_failed")
		return
	}
	_ = h.deleteBlob(rec.WasmPath)
	if rec.AvatarFileID != "" && u.AvatarID == rec.AvatarFileID {
		h.dropFile(rec.AvatarFileID)
	}
	h.audit(actor, "botpkg.uninstall", rec.PackageID+" "+name)
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// ---- Admin notice ------------------------------------------------------------------------------------------------- //

// NotifyAdmins messages the server's admins from the Cove account. The bot runtime uses it to say a bot was switched off.
func (h *Handler) NotifyAdmins(text string) {
	if _, err := h.notifyAdmins(text); err != nil {
		logger.Warnf("botpkg: could not notify the admins: %v", err)
	}
}

var _ = context.Background

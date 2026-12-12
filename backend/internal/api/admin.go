package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/federation"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/version"
)

// appVersion is reported by /api/version and the admin overview.
var appVersion = version.Version

// ---- DTOs ------------------------------------------------------------------ //

// AdminOverviewResponse is the dashboard shown at the top of the admin panel.
type AdminOverviewResponse struct {
	Version          string `json:"version" example:"0.9.0"`
	Domain           string `json:"domain" example:"chat.example.com"`
	Users            int    `json:"users" example:"42"`
	Channels         int    `json:"channels" example:"12"`
	Invites          int    `json:"active_invites" example:"3"`
	RegistrationMode string `json:"registration_mode" example:"invite_only"`
	UptimeSeconds    int64  `json:"uptime_seconds" example:"86400"`
	DataSizeBytes    int64  `json:"data_size_bytes" example:"10485760"`
	// RetentionMessagesDays is the server default message retention (0 = forever). The owner changes it in the admin
	// panel's settings (retention.messages_days) or in config.toml.
	RetentionMessagesDays int `json:"retention_messages_days" example:"0"`
	// DatabaseDriver and StorageBackend say which database ("badger" or "postgres") and file storage ("local" or "s3") the
	// server runs on. Read-only: they are set in config.toml.
	DatabaseDriver string `json:"database_driver" example:"badger"`
	StorageBackend string `json:"storage_backend" example:"local"`
	// Clustered is true with several servers: restore, reset, deleting the server, self-update and restart are
	// refused there, so panels hide them.
	Clustered bool `json:"clustered" example:"false"`
}

// ConfigSettingResponse is one editable setting with its current value.
type ConfigSettingResponse struct {
	config.Setting
	Value any `json:"value"`
}

// AdminConfigResponse lists every editable setting.
type AdminConfigResponse struct {
	Settings []ConfigSettingResponse `json:"settings"`
}

// UpdateConfigRequest edits one or more settings. `password` is only needed
// when a change touches an owner-only setting.
type UpdateConfigRequest struct {
	Changes  ConfigChanges `json:"changes"`
	Password string        `json:"password,omitempty"`
}

// ConfigChanges holds the settings a PATCH may change; only the fields present in the body are applied. The field
// names are the dotted "section.key" names of internal/config/schema.go (a test keeps the two in step) and ranges,
// enum values and owner-only rules are still enforced from that schema. Unknown keys and values of the wrong type
// fail to decode, so the request is rejected as a whole.
type ConfigChanges struct {
	RegistrationMode       *string `json:"registration.mode,omitempty" enums:"open,invite_only,closed"`
	ServerMaxFileSizeMB    *int    `json:"server.max_file_size_mb,omitempty"`
	ServerMaxVideoSizeMB   *int    `json:"server.max_video_size_mb,omitempty"`
	ServerMaxVideoDuration *int    `json:"server.max_video_duration_sec,omitempty"`
	RateLimitGlobalRPS     *int    `json:"rate_limit.global_rps,omitempty"`
	RateLimitAuthRPS       *int    `json:"rate_limit.auth_rps,omitempty"`
	VoiceMode              *string `json:"voice.mode,omitempty" enums:"webrtc,raw_udp"`
	VoiceMaxParticipants   *int    `json:"voice.max_participants_per_call,omitempty"`
	VoicePublicIP          *string `json:"voice.public_ip,omitempty"`
	VoiceEmbeddedTURN      *bool   `json:"voice.embedded_turn_enabled,omitempty"`
	ServerDomain           *string `json:"server.domain,omitempty"`
	ServerFrontendOrigin   *string `json:"server.frontend_origin,omitempty"`
	ServerTrustProxy       *bool   `json:"server.trust_proxy_headers,omitempty"`
	ServerHTTPPort         *int    `json:"server.http_port,omitempty"`
	ServerDev              *bool   `json:"server.dev,omitempty"`
	CaptchaEnabled         *bool   `json:"captcha.enabled,omitempty"`
	CaptchaDifficulty      *string `json:"captcha.difficulty,omitempty" enums:"low,medium,high"`
	UpdateManifestURL      *string `json:"update.manifest_url,omitempty"`
	UpdateGitHubFallback   *bool   `json:"update.github_fallback,omitempty"`
	UpdateNotifyAdmins     *bool   `json:"update.notify_admins,omitempty"`
	SecurityTokenExpire    *int    `json:"security.token_expire_hours,omitempty"`
	RetentionMessagesDays  *int    `json:"retention.messages_days,omitempty"`

	EmojiEnabledStyles    *[]string `json:"emoji.enabled_styles,omitempty" enums:"native,noto,twemoji,blobmoji,fluent,fxemoji"`
	EmojiDefaultStyle     *string   `json:"emoji.default_style,omitempty" enums:"native,noto,twemoji,blobmoji,fluent,fxemoji"`
	PacksUserUploads      *bool     `json:"packs.user_uploads_enabled,omitempty"`
	PacksMaxPerUser       *int      `json:"packs.max_packs_per_user,omitempty"`
	PacksMaxStickers      *int      `json:"packs.max_stickers_per_pack,omitempty"`
	PacksMaxUserStorageMB *int      `json:"packs.max_user_storage_mb,omitempty"`

	WhisperEnabled *bool `json:"whisper.enabled,omitempty"`

	BotsEnabled                       *bool   `json:"bots.enabled,omitempty"`
	BotsCreation                      *string `json:"bots.creation,omitempty" enums:"admins,users,disabled"`
	BotsMaxPerUser                    *int    `json:"bots.max_per_user,omitempty"`
	BotsMaxSubBotsPerBot              *int    `json:"bots.max_sub_bots_per_bot,omitempty"`
	BotsWebhookAllowPrivate           *bool   `json:"bots.webhook_allow_private,omitempty"`
	BotsRateLimitRPS                  *int    `json:"bots.rate_limit_rps,omitempty"`
	BotsUploadsEnabled                *bool   `json:"bots.uploads.enabled,omitempty"`
	BotsUploadsCodeEnabled            *bool   `json:"bots.uploads.code_enabled,omitempty"`
	BotsUploadsRequireSignature       *bool   `json:"bots.uploads.require_signature,omitempty"`
	BotsUploadsPublicKey              *string `json:"bots.uploads.public_key,omitempty"`
	BotsUploadsMaxPackageMB           *int    `json:"bots.uploads.max_package_mb,omitempty"`
	BotsUploadsMaxInstalled           *int    `json:"bots.uploads.max_installed,omitempty"`
	BotsUploadsDefaultCallMS          *int    `json:"bots.uploads.default_call_ms,omitempty"`
	BotsUploadsMaxCallMS              *int    `json:"bots.uploads.max_call_ms,omitempty"`
	BotsUploadsDefaultMemoryMB        *int    `json:"bots.uploads.default_memory_mb,omitempty"`
	BotsUploadsMaxMemoryMB            *int    `json:"bots.uploads.max_memory_mb,omitempty"`
	BotsUploadsDefaultCallsPerMinute  *int    `json:"bots.uploads.default_calls_per_minute,omitempty"`
	BotsUploadsMaxCallsPerMinute      *int    `json:"bots.uploads.max_calls_per_minute,omitempty"`
	BotsUploadsDefaultCPUSecPerMinute *int    `json:"bots.uploads.default_cpu_sec_per_minute,omitempty"`
	BotsUploadsMaxCPUSecPerMinute     *int    `json:"bots.uploads.max_cpu_sec_per_minute,omitempty"`
	BotsUploadsDefaultStorageKB       *int    `json:"bots.uploads.default_storage_kb,omitempty"`
	BotsUploadsMaxStorageKB           *int    `json:"bots.uploads.max_storage_kb,omitempty"`
	BotsUploadsDefaultHTTPPerMinute   *int    `json:"bots.uploads.default_http_per_minute,omitempty"`
	BotsUploadsMaxHTTPPerMinute       *int    `json:"bots.uploads.max_http_per_minute,omitempty"`
	BotsUploadsFetchTimeoutSec        *int    `json:"bots.uploads.fetch_timeout_sec,omitempty"`
	BotsUploadsMaxFetchResponseMB     *int    `json:"bots.uploads.max_fetch_response_mb,omitempty"`
	BotsUploadsMaxFetchRequestMB      *int    `json:"bots.uploads.max_fetch_request_mb,omitempty"`
	BotsUploadsMaxEventWallSec        *int    `json:"bots.uploads.max_event_wall_sec,omitempty"`
	BotsUploadsCrashLimit             *int    `json:"bots.uploads.crash_limit,omitempty"`
	BotsUploadsCrashWindowMin         *int    `json:"bots.uploads.crash_window_min,omitempty"`

	MarketplaceEnabled          *bool   `json:"marketplace.enabled,omitempty"`
	MarketplaceURL              *string `json:"marketplace.url,omitempty"`
	MarketplaceRequireSignature *bool   `json:"marketplace.require_signature,omitempty"`
	MarketplacePublicKey        *string `json:"marketplace.public_key,omitempty"`

	FederationEnabled *bool     `json:"federation.enabled,omitempty"`
	FederationMode    *string   `json:"federation.mode,omitempty" enums:"allowlist,open"`
	FederationAllow   *[]string `json:"federation.allow,omitempty"`
	FederationDeny    *[]string `json:"federation.deny,omitempty"`
}

// UnmarshalJSON decodes strictly: a key that is not an editable setting, or a value of the wrong type, is an error.
func (c *ConfigChanges) UnmarshalJSON(data []byte) error {
	type plain ConfigChanges // no methods, so decoding does not recurse
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*plain)(c))
}

// Map returns the set fields keyed by their "section.key" name, with numbers as float64 like decoded JSON, which is
// the shape config.ValidateChanges takes.
func (c ConfigChanges) Map() map[string]any {
	out := map[string]any{}
	v, t := reflect.ValueOf(c), reflect.TypeOf(c)
	for i := 0; i < t.NumField(); i++ {
		if v.Field(i).IsNil() {
			continue
		}
		val := v.Field(i).Elem()
		key := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if val.Kind() == reflect.Int {
			out[key] = float64(val.Int())
		} else {
			out[key] = val.Interface()
		}
	}
	return out
}

// UpdateConfigResponse tells the panel what took effect immediately.
type UpdateConfigResponse struct {
	Applied         []string `json:"applied"`
	RestartRequired []string `json:"restart_required"`
}

// CreateInviteRequest creates an invitation code.
type CreateInviteRequest struct {
	Code      string `json:"code,omitempty" example:"WELCOME-2026"`
	Note      string `json:"note,omitempty" example:"launch party"`
	MaxUses   int    `json:"max_uses" example:"10"` // 0 = unlimited
	ExpiresAt string `json:"expires_at,omitempty" example:"2026-12-31T23:59:59Z"`
}

// InviteResponse is an invitation with its computed status.
type InviteResponse struct {
	Code      string  `json:"code"`
	Note      string  `json:"note,omitempty"`
	CreatedBy string  `json:"created_by"`
	CreatedAt string  `json:"created_at"`
	ExpiresAt *string `json:"expires_at"`
	MaxUses   int     `json:"max_uses"`
	Uses      int     `json:"uses"`
	Revoked   bool    `json:"revoked"`
	Source    string  `json:"source"`
	// Status is "active", "expired", "exhausted" or "revoked".
	Status string `json:"status"`
}

// InviteListResponse is one page of invitation codes, newest first.
type InviteListResponse struct {
	Items      []InviteResponse `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

// AuditListResponse is one page of audit entries, newest first.
type AuditListResponse struct {
	Items      []*models.AuditEntry `json:"items"`
	NextCursor string               `json:"next_cursor,omitempty"`
}

// AdminAccountResponse is one account with a server role.
type AdminAccountResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// AdminListResponse wraps the admins.
type AdminListResponse struct {
	Admins []AdminAccountResponse `json:"admins"`
}

// PasswordRequest carries the step-up password.
type PasswordRequest struct {
	Password string `json:"password"`
}

// GrantRoleRequest gives an account a server role. Role is "admin" or "moderator" ("admin" when left out).
type GrantRoleRequest struct {
	Password string `json:"password"`
	Role     string `json:"role,omitempty"`
}

// TransferOwnerRequest hands the owner role to another account.
type TransferOwnerRequest struct {
	Username string `json:"username" example:"alice"`
	Password string `json:"password"`
	Confirm  string `json:"confirm" example:"TRANSFER"`
}

// ---- Overview --------------------------------------------------------------- //

// AdminOverview godoc
//
//	@Summary     Server overview
//	@Description Counts, uptime and registration mode for the admin dashboard.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} AdminOverviewResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/admin/overview [get]
func (h *Handler) AdminOverview(w http.ResponseWriter, r *http.Request) {
	users, err := h.Store.ListAllUsers()
	if err != nil {
		writeInternal(w, "admin overview: users", err, "admin.errors.internal")
		return
	}
	active := 0
	for _, u := range users {
		if u.Status != "deleted" {
			active++
		}
	}
	channels, err := h.Store.ListAllChannels()
	if err != nil {
		writeInternal(w, "admin overview: channels", err, "admin.errors.internal")
		return
	}
	invites, err := h.Store.ListInvites()
	if err != nil {
		writeInternal(w, "admin overview: invites", err, "admin.errors.internal")
		return
	}
	now := time.Now()
	liveInvites := 0
	for _, inv := range invites {
		if inviteStatus(inv, now) == "active" {
			liveInvites++
		}
	}
	var uptime int64
	if !h.StartedAt.IsZero() {
		uptime = int64(time.Since(h.StartedAt).Seconds())
	}
	writeJSON(w, http.StatusOK, AdminOverviewResponse{
		Version:               appVersion,
		RetentionMessagesDays: h.retentionDays(),
		Domain:                h.ServerDomain,
		Users:                 active,
		Channels:              len(channels),
		Invites:               liveInvites,
		RegistrationMode:      h.registrationMode(),
		UptimeSeconds:         uptime,
		DataSizeBytes:         dirSize(h.DataDir),
		DatabaseDriver:        h.Store.Driver(),
		StorageBackend:        h.storageKind(),
		Clustered:             h.cluster != nil,
	})
}

// dirSize adds up file sizes below dir; unreadable entries count as zero.
func dirSize(dir string) int64 {
	if dir == "" {
		return 0
	}
	var total int64
	_ = filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

// ---- Config ----------------------------------------------------------------- //

// AdminGetConfig godoc
//
//	@Summary     Editable server settings
//	@Description Lists the settings the panel may change with their saved values. Secrets and file paths are never included.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} AdminConfigResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     500 {object} ErrorResponse
//	@Router      /api/admin/config [get]
func (h *Handler) AdminGetConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.readConfig()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.config_unreadable")
		return
	}
	out := AdminConfigResponse{Settings: []ConfigSettingResponse{}}
	for _, s := range config.Schema() {
		out.Settings = append(out.Settings, ConfigSettingResponse{Setting: s, Value: s.Value(cfg)})
	}
	writeJSON(w, http.StatusOK, out)
}

// AdminUpdateConfig godoc
//
//	@Summary     Change server settings
//	@Description Validates every change, writes them into config.toml (comments are kept) and applies live-editable ones immediately. The whole request is rejected if any change is invalid.
//	@Description **Access:** Server Admin. Owner-only settings need the owner and their password.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body UpdateConfigRequest true "Settings to change"
//	@Success     200 {object} UpdateConfigResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/config [patch]
func (h *Handler) AdminUpdateConfig(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	var body UpdateConfigRequest
	if !decodeJSONLimit(w, r, &body, 1<<16, "admin.errors.invalid_json") {
		return
	}
	changes, err := config.ValidateChanges(body.Changes.Map())
	if err != nil {
		writeError(w, http.StatusBadRequest, "admin.errors.invalid_setting: "+err.Error())
		return
	}

	if cur, rerr := h.readConfig(); rerr == nil {
		if cerr := config.CheckEmojiChange(cur, changes); cerr != nil {
			writeError(w, http.StatusBadRequest, "admin.errors.invalid_setting: "+cerr.Error())
			return
		}
	}

	if cur, rerr := h.readConfig(); rerr == nil {
		if cerr := config.CheckFederationChange(cur, changes); cerr != nil {
			writeError(w, http.StatusBadRequest, "admin.errors.invalid_setting: "+cerr.Error())
			return
		}
	}

	for _, c := range changes {
		if strings.HasPrefix(c.Setting.Key, "bots.") && !models.CanInstallBots(actor.ServerRole) {
			writeError(w, http.StatusForbidden, "admin.errors.admin_only_setting")
			return
		}
	}
	needsOwner := false
	for _, c := range changes {
		if c.Setting.OwnerOnly {
			needsOwner = true
		}
	}
	if needsOwner {
		if actor.ServerRole != models.ServerRoleOwner {
			writeError(w, http.StatusForbidden, "admin.errors.owner_only_setting")
			return
		}
		if !h.confirmPassword(w, actor, body.Password) {
			return
		}
	}
	if len(changes) == 0 {
		writeJSON(w, http.StatusOK, UpdateConfigResponse{Applied: []string{}, RestartRequired: []string{}})
		return
	}
	if h.cluster != nil {
		// A setting that needs a restart lives in each server's own file, which one server cannot change for all.
		for _, c := range changes {
			if c.Setting.RestartRequired {
				writeError(w, http.StatusConflict, "admin.errors.cluster_restart_setting")
				return
			}
		}
		if err := h.saveClusterSettings(changes); err != nil {
			writeInternal(w, "config: save cluster settings", err, "admin.errors.config_write_failed")
			return
		}
	} else {
		if h.ConfigPath == "" {
			writeError(w, http.StatusInternalServerError, "admin.errors.config_unavailable")
			return
		}
		patch := make([]config.Change, len(changes))
		for i, c := range changes {
			patch[i] = c.Change
		}
		if err := config.PatchFile(h.ConfigPath, patch); err != nil {
			writeError(w, http.StatusInternalServerError, "admin.errors.config_write_failed")
			return
		}
	}

	resp := UpdateConfigResponse{Applied: []string{}, RestartRequired: []string{}}
	for _, c := range changes {
		if c.Setting.RestartRequired {
			resp.RestartRequired = append(resp.RestartRequired, c.Setting.Key)
		} else {
			resp.Applied = append(resp.Applied, c.Setting.Key)
		}
	}
	h.applyLiveSettings()
	for _, c := range changes {
		h.audit(actor, "config.update", c.Setting.Key)
	}
	writeJSON(w, http.StatusOK, resp)
}

// applyLiveSettings re-reads the saved config and pushes the live-editable
// values into the running server.
func (h *Handler) applyLiveSettings() {
	if h.Settings == nil || (h.ConfigPath == "" && h.cluster == nil) {
		return
	}
	cfg, err := h.readConfig()
	if err != nil {
		return
	}
	h.Settings.SetRegistrationMode(cfg.Registration.Mode)
	h.Settings.SetLimits(cfg.Server.MaxFileSizeMB, cfg.Server.MaxVideoSizeMB, cfg.Server.MaxVideoDurationSec)
	h.Settings.SetCaptcha(cfg.Captcha.Enabled, cfg.Captcha.Difficulty)
	h.Settings.SetEmoji(cfg.Emoji)
	h.Settings.SetPacks(cfg.Packs)
	oldBots := h.Settings.Bots()
	h.Settings.SetBots(cfg.Bots)
	if h.Hub != nil && (oldBots.Enabled != cfg.Bots.Enabled || oldBots.Uploads.Enabled != cfg.Bots.Uploads.Enabled || oldBots.Uploads.CodeEnabled != cfg.Bots.Uploads.CodeEnabled) {
		h.Hub.BroadcastCapabilities()
	}
	h.Settings.SetMarketplace(cfg.Marketplace)
	h.Settings.SetRetentionDays(cfg.Retention.MessagesDays)
	if h.Settings.SetWhisperEnabled(cfg.Whisper.Enabled) && h.Hub != nil {
		// Connected clients learn the new capability list at once (on every node: each runs this on a settings change).
		h.Hub.BroadcastCapabilities()
	}
	if h.Federation != nil {
		if err := h.Federation.Apply(federation.SettingsFrom(cfg)); err != nil {
			logger.Errorf("admin: federation could not be applied: %v", err)
		}
	}
}

// ---- Invites ---------------------------------------------------------------- //

var inviteCodeRe = regexp.MustCompile(`^[A-Za-z0-9_-]{6,64}$`)

func inviteStatus(inv *models.Invite, now time.Time) string {
	switch {
	case inv.Revoked:
		return "revoked"
	case inv.ExpiresAt != nil && !now.Before(*inv.ExpiresAt):
		return "expired"
	case inv.MaxUses > 0 && inv.Uses >= inv.MaxUses:
		return "exhausted"
	default:
		return "active"
	}
}

func inviteView(inv *models.Invite, now time.Time) InviteResponse {
	v := InviteResponse{
		Code:      inv.Code,
		Note:      inv.Note,
		CreatedBy: inv.CreatedBy,
		CreatedAt: inv.CreatedAt.UTC().Format(time.RFC3339),
		MaxUses:   inv.MaxUses,
		Uses:      inv.Uses,
		Revoked:   inv.Revoked,
		Source:    inv.Source,
		Status:    inviteStatus(inv, now),
	}
	if inv.ExpiresAt != nil {
		s := inv.ExpiresAt.UTC().Format(time.RFC3339)
		v.ExpiresAt = &s
	}
	return v
}

// AdminListInvites godoc
//
//	@Summary     List invitation codes
//	@Description Paged (`{items, next_cursor}`), newest first.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} InviteListResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/invites [get]
func (h *Handler) AdminListInvites(w http.ResponseWriter, r *http.Request) {
	limit, cursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	invites, err := h.Store.ListInvites()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	now := time.Now()
	views := make([]InviteResponse, 0, len(invites))
	for _, inv := range invites {
		views = append(views, inviteView(inv, now))
	}
	writePage(w, views, cursor, limit, func(items []InviteResponse, next string) InviteListResponse {
		return InviteListResponse{Items: items, NextCursor: next}
	})
}

// AdminCreateInvite godoc
//
//	@Summary     Create an invitation code
//	@Description Limited-use (max_uses > 0) or unlimited (max_uses = 0), with an optional expiry date. Leave `code` empty for a random one.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body CreateInviteRequest true "Invite settings"
//	@Success     201 {object} InviteResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/invites [post]
func (h *Handler) AdminCreateInvite(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	var body CreateInviteRequest
	if !decodeJSONLimit(w, r, &body, 1<<14, "admin.errors.invalid_json") {
		return
	}
	if body.MaxUses < 0 || body.MaxUses > 1_000_000 {
		writeError(w, http.StatusBadRequest, "admin.errors.invite_max_uses")
		return
	}
	if len(body.Note) > 200 {
		writeError(w, http.StatusBadRequest, "admin.errors.invite_note_too_long")
		return
	}
	body.Code = strings.TrimSpace(body.Code)
	if body.Code != "" && !inviteCodeRe.MatchString(body.Code) {
		writeError(w, http.StatusBadRequest, "admin.errors.invite_code_format")
		return
	}
	inv := &models.Invite{Code: body.Code, Note: body.Note, CreatedBy: actor.ID, MaxUses: body.MaxUses}
	if body.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, body.ExpiresAt)
		if err != nil || !t.After(time.Now()) {
			writeError(w, http.StatusBadRequest, "admin.errors.invite_expiry")
			return
		}
		inv.ExpiresAt = &t
	}
	if err := h.Store.CreateInvite(inv); err != nil {
		if errors.Is(err, db.ErrConflict) {
			writeError(w, http.StatusConflict, "admin.errors.invite_exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	h.audit(actor, "invite.create", inviteRef(inv.Code))
	writeJSON(w, http.StatusCreated, inviteView(inv, time.Now()))
}

// AdminRevokeInvite godoc
//
//	@Summary     Revoke an invitation code
//	@Description Codes declared in config.toml cannot be revoked here; remove them from the file.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Param       code path string true "Invite code"
//	@Success     200 {object} StatusResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/invites/{code} [delete]
func (h *Handler) AdminRevokeInvite(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	code := r.PathValue("code")
	inv, err := h.Store.GetInvite(code)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "admin.errors.invite_not_found")
		} else {
			writeInternal(w, "admin: load invite", err, "admin.errors.internal")
		}
		return
	}
	if inv.Source == models.InviteSourceConfig {
		writeError(w, http.StatusConflict, "admin.errors.invite_from_config")
		return
	}
	if err := h.Store.RevokeInvite(code); err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	h.audit(actor, "invite.revoke", inviteRef(code))
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// ---- Audit ------------------------------------------------------------------ //

// AdminAudit godoc
//
//	@Summary     Admin audit trail
//	@Description Paged (`{items, next_cursor}`), newest first. Every entry is reachable by following the cursor.
//	@Description **Access:** Server Admin.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Param       limit  query int    false "Page size (1-100, default 50)"
//	@Param       cursor query string false "Opaque cursor from the previous page's next_cursor"
//	@Success     200 {object} AuditListResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/audit [get]
func (h *Handler) AdminAudit(w http.ResponseWriter, r *http.Request) {
	limit, cursor, ok := pageParams(w, r)
	if !ok {
		return
	}
	off, err := apistd.DecodeOffsetCursor(cursor)
	if err != nil {
		writeBadCursor(w, err)
		return
	}
	// The audit key order is the newest-first order, so fetch just far enough for this page plus one to learn
	// whether another follows.
	entries, err := h.Store.ListAudit(off + limit + 1)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	writePage(w, entries, cursor, limit, func(items []*models.AuditEntry, next string) AuditListResponse {
		return AuditListResponse{Items: items, NextCursor: next}
	})
}

// ---- Admins and ownership --------------------------------------------------- //

// AdminListAdmins godoc
//
//	@Summary     List the server team (moderators, admins and the owner)
//	@Description **Access:** Server Moderator, Admin or Owner.
//	@Tags        admin
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} AdminListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/admins [get]
func (h *Handler) AdminListAdmins(w http.ResponseWriter, r *http.Request) {
	admins, err := h.Store.ListStaff()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	out := AdminListResponse{Admins: []AdminAccountResponse{}}
	for _, u := range admins {
		out.Admins = append(out.Admins, AdminAccountResponse{ID: u.ID, Username: u.Username, Role: u.ServerRole})
	}
	writeJSON(w, http.StatusOK, out)
}

// accountByUsername loads a live (not deleted) account, answering 404 when it does not exist and a logged 500 for a
// storage failure, so an outage is never reported as "no such user".
func (h *Handler) accountByUsername(w http.ResponseWriter, username string) (*models.User, bool) {
	u, err := h.Store.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "admin.errors.user_not_found")
		} else {
			writeInternal(w, "admin: look up account", err, "admin.errors.internal")
		}
		return nil, false
	}
	if u.Status == "deleted" {
		writeError(w, http.StatusNotFound, "admin.errors.user_not_found")
		return nil, false
	}
	return u, true
}

// findAccount resolves {username} for the admin-management routes.
func (h *Handler) findAccount(w http.ResponseWriter, r *http.Request) *models.User {
	u, ok := h.accountByUsername(w, r.PathValue("username"))
	if !ok {
		return nil
	}
	return u
}

// AdminGrantAdmin godoc
//
//	@Summary     Give an account a server role (admin or moderator)
//	@Description The owner can make admins and moderators. An admin can only make moderators, and cannot change an admin
//	@Description or the owner. Needs the caller's password. The affected user's apps get a `server_role_changed` event.
//	@Description **Access:** Server Admin or Owner, with their password.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       username path string true "Username"
//	@Param       body body GrantRoleRequest true "Role and the caller's password"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/admins/{username} [put]
func (h *Handler) AdminGrantAdmin(w http.ResponseWriter, r *http.Request) {
	h.setServerRole(w, r, "admin.grant")
}

// AdminRevokeAdmin godoc
//
//	@Summary     Remove an account's admin or moderator role
//	@Description The owner can remove admins and moderators; an admin can only remove moderators.
//	@Description **Access:** Server Admin or Owner, with their password.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       username path string true "Username"
//	@Param       body body PasswordRequest true "The caller's password"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/admins/{username} [delete]
func (h *Handler) AdminRevokeAdmin(w http.ResponseWriter, r *http.Request) {
	h.setServerRole(w, r, "admin.revoke")
}

// mayChangeRole says whether actor may turn target's role from its current value into next. The owner can set and
// remove admins and moderators; an admin only moderators, and never touches an admin or the owner; nobody else changes
// roles. The owner's role never changes here (it moves with a transfer).
func mayChangeRole(actor, target *models.User, next string) bool {
	if target.ServerRole == models.ServerRoleOwner || target.ID == actor.ID {
		return false
	}
	touched := func(role string) bool {
		switch actor.ServerRole {
		case models.ServerRoleOwner:
			return role == models.ServerRoleNone || role == models.ServerRoleModerator || role == models.ServerRoleAdmin
		case models.ServerRoleAdmin:
			return role == models.ServerRoleNone || role == models.ServerRoleModerator
		}
		return false
	}
	return touched(target.ServerRole) && touched(next)
}

// setServerRole serves PUT (grant) and DELETE (remove) on /api/admin/admins/{username}. The permission rules are
// checked on the server from the stored roles; the web and Android screens only mirror them.
func (h *Handler) setServerRole(w http.ResponseWriter, r *http.Request, action string) {
	actor := adminActor(r)
	var body GrantRoleRequest
	if !decodeJSONLimit(w, r, &body, 1<<12, "admin.errors.invalid_json") {
		return
	}
	role := models.ServerRoleNone
	if action == "admin.grant" {
		role = body.Role
		if role == "" {
			role = models.ServerRoleAdmin
		}
		if role != models.ServerRoleAdmin && role != models.ServerRoleModerator {
			writeError(w, http.StatusBadRequest, "admin.errors.invalid_role")
			return
		}
	}
	if !h.confirmPassword(w, actor, body.Password) {
		return
	}
	target := h.findAccount(w, r)
	if target == nil {
		return
	}
	if target.ServerRole == models.ServerRoleOwner {
		writeError(w, http.StatusBadRequest, "admin.errors.owner_role_fixed")
		return
	}
	if !mayChangeRole(actor, target, role) {
		writeError(w, http.StatusForbidden, "admin.errors.role_forbidden")
		return
	}
	old := target.ServerRole
	if err := h.Store.SetServerRole(target.ID, role); err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	if role == models.ServerRoleNone {
		h.audit(actor, action, target.Username+" ("+old+")")
	} else {
		h.audit(actor, action, target.Username+" "+role)
	}
	if b, ok := h.Hub.(interface{ NotifyServerRole(userID, role string) }); ok {
		b.NotifyServerRole(target.ID, role)
	}
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

// AdminTransferOwner godoc
//
//	@Summary     Hand the owner role to another account
//	@Description The previous owner stays on as an admin. Needs the owner's password and the confirmation phrase `TRANSFER`.
//	@Description **Access:** Server Owner.
//	@Tags        admin
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body TransferOwnerRequest true "New owner"
//	@Success     200 {object} StatusResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/owner/transfer [post]
func (h *Handler) AdminTransferOwner(w http.ResponseWriter, r *http.Request) {
	actor := adminActor(r)
	var body TransferOwnerRequest
	if !decodeJSONLimit(w, r, &body, 1<<12, "admin.errors.invalid_json") {
		return
	}
	if !h.confirmPassword(w, actor, body.Password) {
		return
	}
	if body.Confirm != "TRANSFER" {
		writeError(w, http.StatusBadRequest, "admin.errors.confirm_mismatch")
		return
	}
	target, ok := h.accountByUsername(w, body.Username)
	if !ok {
		return
	}
	if target.ID == actor.ID {
		writeError(w, http.StatusBadRequest, "admin.errors.transfer_to_self")
		return
	}
	if err := h.Store.TransferOwnership(actor.ID, target.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "admin.errors.internal")
		return
	}
	h.audit(actor, "owner.transfer", target.Username)
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

var _ = store.ErrInviteInvalid

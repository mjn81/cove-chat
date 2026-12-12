package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"cove/backend/internal/apistd"
	"cove/backend/internal/bots"
	"cove/backend/internal/logger"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
	"cove/backend/internal/version"
)

// Bot Marketplace (docs/marketplace.md). Server admins browse the catalog published on the official site and add
// ready-made bots. A marketplace bot is a normal bot account (BOT badge) owned by the installing admin whose behaviour
// is a declarative definition the server runs itself (internal/marketplace); nothing is downloaded or executed.

// maxMarketplaceInstalls bounds how many marketplace bots one server runs.
const maxMarketplaceInstalls = 50

var marketSources sync.Map // *Handler -> *marketplace.Source, for handlers built without one

// marketSource is the catalog source: the one the Handler was built with, else one reading the live settings.
func (h *Handler) marketSource() *marketplace.Source {
	if h.Marketplace != nil {
		return h.Marketplace
	}
	if v, ok := marketSources.Load(h); ok {
		return v.(*marketplace.Source)
	}
	src := NewMarketplaceSource(h.Settings)
	v, _ := marketSources.LoadOrStore(h, src)
	return v.(*marketplace.Source)
}

// marketplaceSettings is the live marketplace configuration in the shape the catalog source takes.
func marketplaceSettings(s *Settings) marketplace.Settings {
	var m = (&Settings{}).Marketplace()
	if s != nil {
		m = s.Marketplace()
	}
	return marketplace.Settings{Enabled: m.Enabled, URL: m.URL, RequireSignature: m.RequireSignature, PublicKey: m.PublicKey}
}

// NewMarketplaceSource builds the production catalog source, reading the live settings on every use.
func NewMarketplaceSource(s *Settings) *marketplace.Source {
	return &marketplace.Source{Settings: func() marketplace.Settings { return marketplaceSettings(s) }}
}

func (h *Handler) marketEnabled() bool { return marketplaceSettings(h.Settings).Enabled }

// marketOn answers 403 and returns false when the admin switched the marketplace off.
func (h *Handler) marketOn(w http.ResponseWriter) bool {
	if h.marketEnabled() {
		return true
	}
	writeErrorCode(w, http.StatusForbidden, apistd.CodeForbidden, "admin.errors.marketplace_disabled")
	return false
}

// botChannelOK says whether a bot may be pointed at the channel: a group chat of this server.
func (h *Handler) botChannelOK(id string) bool {
	ch, err := h.Store.GetChannel(id)
	if err != nil || ch.IsFederated() || ch.IsSaved() {
		return false
	}
	members, err := h.Store.GetChannelMembers(id)
	return err == nil && !ch.IsDM(len(members))
}

// ---- Responses ---------------------------------------------------------------------------------------------------- //

// MarketplaceCommand is a command a bot answers to.
type MarketplaceCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// MarketplaceInstallRef is one install of a catalog bot on this server.
type MarketplaceInstallRef struct {
	BotID           string `json:"bot_id"`
	Username        string `json:"username"`
	Version         string `json:"version"`
	UpdateAvailable bool   `json:"update_available"`
}

// MarketplaceItem is one bot of the catalog as the admin panel shows it.
type MarketplaceItem struct {
	ID               string                             `json:"id"`
	Name             string                             `json:"name"`
	Username         string                             `json:"username"`
	Short            string                             `json:"short"`
	Long             string                             `json:"long"`
	Translations     map[string]marketplace.Translation `json:"translations,omitempty"`
	Author           string                             `json:"author"`
	Version          string                             `json:"version"`
	Category         string                             `json:"category"`
	AvatarURL        string                             `json:"avatar_url"`
	MinServerVersion string                             `json:"min_server_version,omitempty"`
	Kind             string                             `json:"kind"`
	// Compatible is false when this server is older than min_server_version.
	Compatible bool                    `json:"compatible"`
	Config     []marketplace.Field     `json:"config"`
	Commands   []MarketplaceCommand    `json:"commands"`
	Installs   []MarketplaceInstallRef `json:"installs"`
}

// MarketplaceListResponse is the catalog with where it came from.
type MarketplaceListResponse struct {
	// Enabled is marketplace.enabled; when false Items is empty.
	Enabled bool `json:"enabled"`
	// Source is "remote", "stale" (the last good fetch, a refresh failed) or "builtin" (the list shipped with the
	// server). Error is the reason the remote catalog was not used: fetch_failed, bad_signature, no_public_key,
	// invalid_catalog or unsigned.
	Source        string            `json:"source"`
	Error         string            `json:"error,omitempty"`
	FetchedAt     string            `json:"fetched_at,omitempty"`
	Signed        bool              `json:"signed"`
	ServerVersion string            `json:"server_version"`
	Categories    []string          `json:"categories"`
	Items         []MarketplaceItem `json:"items"`
}

// MarketplaceInstalledItem is a marketplace bot on this server.
type MarketplaceInstalledItem struct {
	BotID         string         `json:"bot_id"`
	Username      string         `json:"username"`
	MarketplaceID string         `json:"marketplace_id"`
	Name          string         `json:"name"`
	AvatarURL     string         `json:"avatar_url,omitempty"`
	Version       string         `json:"version"`
	Kind          string         `json:"kind"`
	Config        map[string]any `json:"config"`
	// ConfigSchema is the schema of the installed version, which Config is validated against.
	ConfigSchema []marketplace.Field `json:"config_schema"`
	// Translations come from the catalog entry when it is still listed.
	Translations map[string]marketplace.Translation `json:"translations,omitempty"`
	// Channels are the chats the bot has been added to.
	Channels []string `json:"channels"`
	// Listed is true when every member can find and message the bot (PUT /api/admin/bots/{id}/listed changes it).
	Listed          bool      `json:"listed"`
	LatestVersion   string    `json:"latest_version,omitempty"`
	UpdateAvailable bool      `json:"update_available"`
	InstalledAt     time.Time `json:"installed_at"`
}

// MarketplaceInstalledListResponse lists the marketplace bots of this server.
type MarketplaceInstalledListResponse struct {
	Items []MarketplaceInstalledItem `json:"items"`
}

// MarketplaceInstallRequest installs a catalog bot.
type MarketplaceInstallRequest struct {
	ID string `json:"id"`
	// Config holds the settings; anything left out takes the catalog's default.
	Config map[string]any `json:"config"`
	// Username overrides the suggested bot username.
	Username string `json:"username,omitempty"`
	// Listed says whether every member can find and message the bot. Left out means yes.
	Listed *bool `json:"listed,omitempty"`
}

// MarketplaceConfigRequest changes settings of an install (and, on update, supplies settings new in the new version).
type MarketplaceConfigRequest struct {
	Config map[string]any `json:"config"`
}

func (h *Handler) marketResult(ctx context.Context, force bool) marketplace.Result {
	return h.marketSource().Get(ctx, force)
}

func marketCommands(def *marketplace.Definition) []MarketplaceCommand {
	out := make([]MarketplaceCommand, 0, len(def.Commands))
	for _, c := range def.Commands {
		out = append(out, MarketplaceCommand{Name: c.Name, Description: c.Description})
	}
	return out
}

func (h *Handler) serverVersion() string {
	if h.ServerVersion != "" {
		return h.ServerVersion
	}
	return version.Version
}

// compatible reports whether this server may install the entry. A development server (server.dev) accepts everything,
// since a build from source carries no release version.
func (h *Handler) compatible(e marketplace.Entry) bool { return h.IsDev || e.Compatible(h.serverVersion()) }

// installedList returns every marketplace install with its bot, skipping records whose bot is gone.
func (h *Handler) installedList() ([]*models.MarketplaceInstall, error) {
	list, err := h.Store.ListMarketplaceInstalls()
	if err != nil {
		return nil, err
	}
	out := list[:0]
	for _, in := range list {
		if strings.HasPrefix(in.MarketplaceID, marketplace.PackagePrefix) {
			continue // uploaded packages have their own screens
		}
		if _, err := h.Store.GetBot(in.BotID); err == nil {
			out = append(out, in)
		}
	}
	return out, nil
}

// MarketplaceList godoc
//
//	@Summary     Browse the Bot Marketplace
//	@Description The catalog of ready-made bots, fetched from `marketplace.url` and cached for an hour. When the site cannot
//	@Description be reached the last good copy (`source: stale`) or the list built into the server (`source: builtin`) is
//	@Description shown with the reason in `error`. `refresh=1` fetches again. Each item lists this server's installs of it.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Produce     json
//	@Security    BearerAuth
//	@Param       refresh query bool false "Fetch the catalog again now"
//	@Success     200 {object} MarketplaceListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/marketplace [get]
func (h *Handler) MarketplaceList(w http.ResponseWriter, r *http.Request) {
	resp := MarketplaceListResponse{
		Enabled: h.marketEnabled(), ServerVersion: h.serverVersion(), Categories: marketplace.Categories, Items: []MarketplaceItem{},
	}
	if !resp.Enabled {
		writeJSON(w, http.StatusOK, resp)
		return
	}
	res := h.marketResult(r.Context(), r.URL.Query().Get("refresh") == "1")
	resp.Source, resp.Error, resp.Signed = res.Source, res.Error, res.Signed
	if !res.FetchedAt.IsZero() {
		resp.FetchedAt = res.FetchedAt.UTC().Format(time.RFC3339)
	}
	installs, err := h.installedList()
	if err != nil {
		writeInternal(w, "marketplace: list installs", err, "admin.errors.marketplace_failed")
		return
	}
	byID := map[string][]MarketplaceInstallRef{}
	for _, in := range installs {
		name := in.BotID
		if u, err := h.Store.GetUser(in.BotID); err == nil {
			name = u.Username
		}
		ref := MarketplaceInstallRef{BotID: in.BotID, Username: name, Version: in.Version}
		if e, ok := res.Find(in.MarketplaceID); ok {
			ref.UpdateAvailable = marketplace.CompareVersions(e.Version, in.Version) > 0
		}
		byID[in.MarketplaceID] = append(byID[in.MarketplaceID], ref)
	}
	avatars := h.marketAvatars(r.Context(), res)
	for _, e := range res.Entries {
		cfg := e.Definition.Config
		if cfg == nil {
			cfg = []marketplace.Field{}
		}
		inst := byID[e.ID]
		if inst == nil {
			inst = []MarketplaceInstallRef{}
		}
		d := e.Definition
		resp.Items = append(resp.Items, MarketplaceItem{
			ID: e.ID, Name: e.Name, Username: e.Username, Short: e.Short, Long: e.Long, Translations: e.Translations,
			Author: e.Author, Version: e.Version, Category: e.Category, AvatarURL: avatars[e.Avatar],
			MinServerVersion: e.MinServerVersion, Kind: e.Kind, Compatible: h.compatible(e),
			Config: cfg, Commands: marketCommands(&d), Installs: inst,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// configFailure answers a settings problem: 400 with the setting and the reason, so the form can mark the field.
func configFailure(w http.ResponseWriter, err error) {
	var ce *marketplace.ConfigError
	if errors.As(err, &ce) {
		apistd.WriteError(w, http.StatusBadRequest, apistd.CodeValidationFailed, "admin.errors.marketplace_config_invalid",
			map[string]string{"key": ce.Key, "reason": ce.Reason})
		return
	}
	writeError(w, http.StatusBadRequest, "admin.errors.marketplace_config_invalid")
}

func (h *Handler) installedView(in *models.MarketplaceInstall, res *marketplace.Result) (MarketplaceInstalledItem, bool) {
	u, err := h.Store.GetUser(in.BotID)
	if err != nil {
		return MarketplaceInstalledItem{}, false
	}
	def, err := loadDef(in)
	if err != nil {
		return MarketplaceInstalledItem{}, false
	}
	item := MarketplaceInstalledItem{
		BotID: in.BotID, Username: u.Username, MarketplaceID: in.MarketplaceID, Name: in.Name, Version: in.Version, Kind: in.Kind,
		Config: in.Config, ConfigSchema: def.Config, Channels: []string{}, InstalledAt: in.InstalledAt,
	}
	if item.ConfigSchema == nil {
		item.ConfigSchema = []marketplace.Field{}
	}
	if item.Name == "" {
		item.Name = u.Username
	}
	if installs, err := h.Store.ListBotInstalls(in.BotID); err == nil {
		for _, i := range installs {
			item.Channels = append(item.Channels, i.ChannelID)
		}
	}
	if b, err := h.Store.GetBot(in.BotID); err == nil {
		item.Listed = b.Listed
	}
	if res != nil {
		if e, ok := res.Find(in.MarketplaceID); ok {
			item.Translations = e.Translations
			item.LatestVersion = e.Version
			item.UpdateAvailable = marketplace.CompareVersions(e.Version, in.Version) > 0
			item.AvatarURL = dataURI(h.marketSource().Avatar(context.Background(), *res, e.Avatar))
		}
	}
	return item, true
}

// MarketplaceInstalled godoc
//
//	@Summary     List the marketplace bots of this server
//	@Description Each with its settings, its settings schema, the chats it was added to and whether a newer version is listed.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} MarketplaceInstalledListResponse
//	@Failure     401 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Router      /api/admin/marketplace/installed [get]
func (h *Handler) MarketplaceInstalled(w http.ResponseWriter, r *http.Request) {
	installs, err := h.installedList()
	if err != nil {
		writeInternal(w, "marketplace: list installs", err, "admin.errors.marketplace_failed")
		return
	}
	var res *marketplace.Result
	if h.marketEnabled() {
		r := h.marketResult(r.Context(), false)
		res = &r
	}
	out := MarketplaceInstalledListResponse{Items: []MarketplaceInstalledItem{}}
	for _, in := range installs {
		if item, ok := h.installedView(in, res); ok {
			out.Items = append(out.Items, item)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func loadDef(in *models.MarketplaceInstall) (*marketplace.Definition, error) {
	var def marketplace.Definition
	if err := json.Unmarshal(in.Definition, &def); err != nil {
		return nil, err
	}
	return &def, nil
}

// createMarketplaceBot creates the bot account. It returns the username to create the bot with. A suggested name that is taken gets _2, _3, ... appended;
// a name the admin typed is used as it is.
func (h *Handler) createMarketplaceBot(actor *models.User, e marketplace.Entry, username string) (*models.User, *models.Bot, error) {
	explicit := username != ""
	if !explicit {
		username = e.Username
	}
	for n := 1; ; n++ {
		name := username
		if n > 1 {
			name = username + "_" + strconv.Itoa(n)
		}
		u, b, _, err := h.Store.CreateBot(actor.ID, name, e.Short, actor.Domain, 0)
		if errors.Is(err, store.ErrUsernameTaken) && !explicit && n < 20 {
			continue
		}
		return u, b, err
	}
}

// MarketplaceInstall godoc
//
//	@Summary     Install a bot from the marketplace
//	@Description Creates a bot account owned by the caller from a catalog entry, with the given settings (validated against
//	@Description the entry's settings schema). The bot has no token: the server runs it. Add it to a chat from the chat's Bots
//	@Description settings, like any bot. Refused with 409 when this server is older than the entry's `min_server_version`.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body MarketplaceInstallRequest true "Install"
//	@Success     201 {object} MarketplaceInstalledItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     403 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/marketplace/install [post]
func (h *Handler) MarketplaceInstall(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil || !h.marketOn(w) || !h.botsEnabled(w) {
		return
	}
	var body MarketplaceInstallRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	res := h.marketResult(r.Context(), false)
	e, ok := res.Find(body.ID)
	if !ok {
		writeError(w, http.StatusNotFound, "admin.errors.marketplace_bot_not_found")
		return
	}
	if !h.compatible(e) {
		apistd.WriteError(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.marketplace_server_too_old",
			map[string]string{"min_server_version": e.MinServerVersion})
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	if body.Username != "" && !bots.ValidBotName(body.Username) {
		writeErrorCode(w, http.StatusBadRequest, apistd.CodeValidationFailed, "apiErrors.bot_name_invalid")
		return
	}
	if all, err := h.Store.ListMarketplaceInstalls(); err == nil && len(all) >= maxMarketplaceInstalls {
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.marketplace_limit")
		return
	}
	cfg, err := e.Definition.ValidateConfig(body.Config, h.botChannelOK)
	if err != nil {
		configFailure(w, err)
		return
	}
	def, err := json.Marshal(e.Definition)
	if err != nil {
		writeInternal(w, "marketplace: encode definition", err, "admin.errors.marketplace_failed")
		return
	}
	u, b, err := h.createMarketplaceBot(actor, e, body.Username)
	switch {
	case errors.Is(err, store.ErrUsernameTaken):
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "apiErrors.username_taken")
		return
	case err != nil:
		writeInternal(w, "marketplace: create bot", err, "apiErrors.bot_create_failed")
		return
	}
	now := time.Now().UTC()
	in := &models.MarketplaceInstall{
		BotID: b.ID, MarketplaceID: e.ID, Name: e.Name, Avatar: e.Avatar, Version: e.Version, Kind: e.Kind,
		Definition: def, Config: cfg, InstalledAt: now,
	}
	b.MarketplaceID, b.MarketplaceVersion = e.ID, e.Version
	b.Listed = body.Listed == nil || *body.Listed
	h.setMarketplaceAvatar(r.Context(), res, actor, u, in, e.Avatar, true)
	fail := func(op string, err error) {
		_ = h.removeBot(nil, b)
		writeInternal(w, "marketplace: "+op+" "+b.ID, err, "apiErrors.bot_create_failed")
	}
	if err := h.Store.SaveMarketplaceInstall(in); err != nil {
		fail("save install", err)
		return
	}
	if err := h.Store.SaveBot(b); err != nil {
		fail("save bot", err)
		return
	}
	if cmds := marketplace.CommandsFor(b.ID, &e.Definition); len(cmds) > 0 {
		if err := h.Store.ReplaceBotCommands(b.ID, store.GlobalScope, cmds); err != nil {
			fail("register commands", err)
			return
		}
	}
	if res.Official { // the official catalog (or the built-in copy of it) vouches for the bot
		h.markBotVerified(b.ID, true, models.VerifiedSourceMarketplace)
	}
	h.audit(actor, "marketplace.install", e.ID+"@"+e.Version+" "+u.Username+listedNote(b.Listed))
	item, _ := h.installedView(in, &res)
	writeJSON(w, http.StatusCreated, item)
}

// dataURI is a PNG as a data: URL, or "" when there is no image (the screens then draw a tile with the initial).
func dataURI(png []byte) string {
	if len(png) == 0 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

// marketAvatars returns the avatar of every catalog entry as a data URL, keyed by the entry's avatar file name. The
// server fetches and caches them, so the screens never load an image from the catalog host.
func (h *Handler) marketAvatars(ctx context.Context, res marketplace.Result) map[string]string {
	out := make(map[string]string, len(res.Entries))
	var mu sync.Mutex
	var wg sync.WaitGroup
	src := h.marketSource()
	for _, e := range res.Entries {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			uri := dataURI(src.Avatar(ctx, res, name))
			mu.Lock()
			out[name] = uri
			mu.Unlock()
		}(e.Avatar)
	}
	wg.Wait()
	return out
}

// setMarketplaceAvatar stores the catalog avatar as a file owned by the admin and makes it the bot account's avatar,
// through the same file store as an uploaded avatar. replace is false when the admin changed or removed the avatar
// since the last time (their choice stays). A missing or broken image is not an error: the bot just has no avatar.
func (h *Handler) setMarketplaceAvatar(ctx context.Context, res marketplace.Result, actor *models.User, u *models.User, in *models.MarketplaceInstall, name string, replace bool) {
	if !replace || h.Storage == nil {
		return
	}
	data := h.marketSource().Avatar(ctx, res, name)
	if len(data) == 0 {
		return
	}
	path, size, err := h.Storage.Save(uuid.New().String(), bytes.NewReader(data))
	if err != nil {
		logger.Warnf("marketplace: save avatar of %s: %v", u.Username, err)
		return
	}
	f, err := h.Store.RegisterFile(actor.ID, "", "image/png", path, size, nil, nil)
	if err != nil {
		_ = h.Storage.Delete(path)
		logger.Warnf("marketplace: register avatar of %s: %v", u.Username, err)
		return
	}
	old := in.AvatarFileID
	u.AvatarID = f.ID
	if err := h.Store.UpdateUser(u); err != nil {
		_ = h.Storage.Delete(path)
		_, _ = h.Store.DeleteFileRecord(f.ID)
		u.AvatarID = old
		logger.Warnf("marketplace: set avatar of %s: %v", u.Username, err)
		return
	}
	in.AvatarFileID = f.ID
	if old != "" && old != f.ID {
		if of, err := h.Store.DeleteFileRecord(old); err == nil && of != nil {
			_ = h.Storage.Delete(of.StoragePath)
		}
	}
}

// loadMarketplaceBot resolves {id} to a marketplace bot; anything else is a 404.
func (h *Handler) loadMarketplaceBot(w http.ResponseWriter, r *http.Request) (*models.Bot, *models.User, *models.MarketplaceInstall) {
	b, err := h.Store.GetBot(r.PathValue("id"))
	if err != nil || b.MarketplaceID == "" || b.PackageID != "" {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil
	}
	u, uerr := h.Store.GetUser(b.ID)
	in, ierr := h.Store.GetMarketplaceInstall(b.ID)
	if uerr != nil || ierr != nil {
		writeError(w, http.StatusNotFound, "apiErrors.bot_not_found")
		return nil, nil, nil
	}
	return b, u, in
}

// MarketplaceConfigure godoc
//
//	@Summary     Change the settings of a marketplace bot
//	@Description Merges `config` into the bot's settings and validates the result against the schema of the installed version.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string                   true "Bot ID"
//	@Param       body body MarketplaceConfigRequest true "Settings"
//	@Success     200 {object} MarketplaceInstalledItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/marketplace/installed/{id} [patch]
func (h *Handler) MarketplaceConfigure(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	b, u, in := h.loadMarketplaceBot(w, r)
	if b == nil {
		return
	}
	var body MarketplaceConfigRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	def, err := loadDef(in)
	if err != nil {
		writeInternal(w, "marketplace: read definition "+b.ID, err, "admin.errors.marketplace_failed")
		return
	}
	merged := map[string]any{}
	for k, v := range in.Config {
		merged[k] = v
	}
	for k, v := range body.Config {
		merged[k] = v
	}
	cfg, err := def.ValidateConfig(merged, h.botChannelOK)
	if err != nil {
		configFailure(w, err)
		return
	}
	in.Config = cfg
	if err := h.Store.SaveMarketplaceInstall(in); err != nil {
		writeInternal(w, "marketplace: save config "+b.ID, err, "admin.errors.marketplace_failed")
		return
	}
	h.audit(actor, "marketplace.config", u.Username)
	res := h.currentResult(r)
	item, _ := h.installedView(in, res)
	writeJSON(w, http.StatusOK, item)
}

// currentResult is the cached catalog for building views (nil while the marketplace is off).
func (h *Handler) currentResult(r *http.Request) *marketplace.Result {
	if !h.marketEnabled() {
		return nil
	}
	res := h.marketResult(r.Context(), false)
	return &res
}

// MarketplaceUpdate godoc
//
//	@Summary     Update a marketplace bot to the newest catalog version
//	@Description Replaces the bot's definition with the listed newer version, keeping its settings (new settings take their
//	@Description defaults or the values in `config`). 409 when no newer version is listed, when the server is too old for it,
//	@Description or when the kind changed.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id   path string                   true "Bot ID"
//	@Param       body body MarketplaceConfigRequest false "Values for settings new in the update"
//	@Success     200 {object} MarketplaceInstalledItem
//	@Failure     400 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse
//	@Failure     409 {object} ErrorResponse
//	@Router      /api/admin/marketplace/installed/{id}/update [post]
func (h *Handler) MarketplaceUpdate(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil || !h.marketOn(w) {
		return
	}
	b, u, in := h.loadMarketplaceBot(w, r)
	if b == nil {
		return
	}
	var body MarketplaceConfigRequest
	if r.ContentLength != 0 && !decodeJSON(w, r, &body, "apiErrors.invalid_json") {
		return
	}
	res := h.marketResult(r.Context(), true)
	e, ok := res.Find(in.MarketplaceID)
	if !ok {
		writeError(w, http.StatusNotFound, "admin.errors.marketplace_bot_not_found")
		return
	}
	switch {
	case marketplace.CompareVersions(e.Version, in.Version) <= 0:
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.marketplace_up_to_date")
		return
	case !h.compatible(e):
		apistd.WriteError(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.marketplace_server_too_old",
			map[string]string{"min_server_version": e.MinServerVersion})
		return
	case e.Kind != in.Kind:
		writeErrorCode(w, http.StatusConflict, apistd.CodeConflict, "admin.errors.marketplace_kind_changed")
		return
	}
	merged := map[string]any{}
	for _, f := range e.Definition.Config { // keep what is still asked for
		if v, ok := in.Config[f.Key]; ok {
			merged[f.Key] = v
		}
	}
	for k, v := range body.Config {
		merged[k] = v
	}
	cfg, err := e.Definition.ValidateConfig(merged, h.botChannelOK)
	if err != nil {
		configFailure(w, err)
		return
	}
	def, err := json.Marshal(e.Definition)
	if err != nil {
		writeInternal(w, "marketplace: encode definition", err, "admin.errors.marketplace_failed")
		return
	}
	from := in.Version
	h.setMarketplaceAvatar(r.Context(), res, actor, u, in, e.Avatar, u.AvatarID == in.AvatarFileID)
	in.Definition, in.Config, in.Version, in.Name, in.Avatar = def, cfg, e.Version, e.Name, e.Avatar
	b.MarketplaceVersion, b.Description = e.Version, e.Short
	if err := h.Store.SaveMarketplaceInstall(in); err != nil {
		writeInternal(w, "marketplace: save update "+b.ID, err, "admin.errors.marketplace_failed")
		return
	}
	if err := h.Store.SaveBot(b); err != nil {
		writeInternal(w, "marketplace: save bot "+b.ID, err, "admin.errors.marketplace_failed")
		return
	}
	if err := h.Store.ReplaceBotCommands(b.ID, store.GlobalScope, marketplace.CommandsFor(b.ID, &e.Definition)); err != nil {
		writeInternal(w, "marketplace: register commands "+b.ID, err, "admin.errors.marketplace_failed")
		return
	}
	h.audit(actor, "marketplace.update", u.Username+" "+from+"->"+e.Version)
	item, _ := h.installedView(in, &res)
	writeJSON(w, http.StatusOK, item)
}

// MarketplaceUninstall godoc
//
//	@Summary     Remove a marketplace bot
//	@Description Deletes the bot account with its installs in chats and its settings. Messages it sent stay in the history.
//	@Description **Access:** Server Admin.
//	@Tags        marketplace
//	@Produce     json
//	@Security    BearerAuth
//	@Param       id path string true "Bot ID"
//	@Success     200 {object} StatusResponse
//	@Failure     404 {object} ErrorResponse
//	@Router      /api/admin/marketplace/installed/{id} [delete]
func (h *Handler) MarketplaceUninstall(w http.ResponseWriter, r *http.Request) {
	actor := h.caller(w, r)
	if actor == nil {
		return
	}
	b, u, in := h.loadMarketplaceBot(w, r)
	if b == nil {
		return
	}
	if err := h.removeBot(nil, b); err != nil {
		writeInternal(w, "marketplace: remove "+b.ID, err, "apiErrors.bot_delete_failed")
		return
	}
	h.audit(actor, "marketplace.uninstall", in.MarketplaceID+" "+u.Username)
	writeJSON(w, http.StatusOK, StatusResponse{Status: "success"})
}

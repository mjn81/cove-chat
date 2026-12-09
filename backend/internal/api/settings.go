package api

import (
	"sync"

	"cove/backend/internal/captcha"
	"cove/backend/internal/config"
)

// SettingsInit seeds Settings from the loaded config.
type SettingsInit struct {
	RegistrationMode    string
	MaxFileSizeMB       int
	MaxVideoSizeMB      int
	MaxVideoDurationSec int
	CaptchaEnabled      bool
	CaptchaDifficulty   string
	// RetentionMessagesDays is the server-wide message retention in days; 0 keeps messages for ever.
	RetentionMessagesDays int
	// Emoji and Packs are the live emoji-style and sticker-pack settings (zero values mean the config defaults).
	Emoji config.EmojiConfig
	Packs config.PacksConfig
	// Bots is the live Bot API policy (zero value means the safe defaults).
	Bots config.BotsConfig
	// Marketplace is the live Bot Marketplace configuration (zero value means the defaults).
	Marketplace config.MarketplaceConfig
	// WhisperDisabled switches Whisper off (the zero value keeps it on, so older callers are unaffected).
	WhisperDisabled bool
}

// Settings holds the configuration values that can change while the server
// runs (edited from the admin panel). Request handlers read them through the
// accessors, so a change applies to the very next request without a restart.
// Everything else in config.toml still needs a restart.
type Settings struct {
	mu   sync.RWMutex
	init SettingsInit
}

// NewSettings creates the live settings. An empty or unknown registration
// mode falls back to "open", matching the config default.
func NewSettings(init SettingsInit) *Settings {
	switch init.RegistrationMode {
	case config.RegistrationOpen, config.RegistrationInviteOnly, config.RegistrationClosed:
	default:
		init.RegistrationMode = config.RegistrationOpen
	}
	return &Settings{init: init}
}

// RegistrationMode returns "open", "invite_only" or "closed".
func (s *Settings) RegistrationMode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.init.RegistrationMode
}

// SetRegistrationMode updates the mode; invalid values are ignored and reported.
func (s *Settings) SetRegistrationMode(mode string) bool {
	switch mode {
	case config.RegistrationOpen, config.RegistrationInviteOnly, config.RegistrationClosed:
	default:
		return false
	}
	s.mu.Lock()
	s.init.RegistrationMode = mode
	s.mu.Unlock()
	return true
}

// Captcha returns whether sign-up needs a solved challenge and how large the search range is.
func (s *Settings) Captcha() (enabled bool, maxNumber int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.init.CaptchaEnabled, captcha.MaxNumberFor(s.init.CaptchaDifficulty)
}

// SetCaptcha updates the sign-up check; an unknown difficulty is ignored and the previous one kept.
func (s *Settings) SetCaptcha(enabled bool, difficulty string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init.CaptchaEnabled = enabled
	if captcha.ValidDifficulty(difficulty) {
		s.init.CaptchaDifficulty = difficulty
	}
}

// Limits returns the upload and video limits currently in force.
func (s *Settings) Limits() (maxFileMB, maxVideoMB, maxVideoSec int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.init.MaxFileSizeMB, s.init.MaxVideoSizeMB, s.init.MaxVideoDurationSec
}

// SetLimits replaces the upload and video limits; non-positive values are ignored.
func (s *Settings) SetLimits(maxFileMB, maxVideoMB, maxVideoSec int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if maxFileMB > 0 {
		s.init.MaxFileSizeMB = maxFileMB
	}
	if maxVideoMB > 0 {
		s.init.MaxVideoSizeMB = maxVideoMB
	}
	if maxVideoSec > 0 {
		s.init.MaxVideoDurationSec = maxVideoSec
	}
}

// registrationMode is the mode the handlers use; handlers built without
// Settings (older tests, tools) behave as an open server.
func (h *Handler) registrationMode() string {
	if h.Settings == nil {
		return config.RegistrationOpen
	}
	return h.Settings.RegistrationMode()
}

// limits returns the upload/video limits: live settings when present,
// otherwise the values the Handler was built with.
func (h *Handler) limits() (maxFileMB, maxVideoMB, maxVideoSec int) {
	if h.Settings != nil {
		return h.Settings.Limits()
	}
	return h.MaxFileSizeMB, h.MaxVideoSizeMB, h.MaxVideoDurationSec
}

// Bots returns the live Bot API policy; a Settings built without one reports the safe defaults.
func (s *Settings) Bots() config.BotsConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.init.Bots.Creation == "" {
		return config.DefaultBots()
	}
	return s.init.Bots
}

// Marketplace returns the live Bot Marketplace configuration; a Settings built without one reports the defaults.
func (s *Settings) Marketplace() config.MarketplaceConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.init.Marketplace.URL == "" {
		return config.DefaultMarketplace()
	}
	return s.init.Marketplace
}

// SetMarketplace replaces the Bot Marketplace configuration. An invalid one is ignored.
func (s *Settings) SetMarketplace(m config.MarketplaceConfig) {
	if config.ValidateMarketplace(m) != nil {
		return
	}
	s.mu.Lock()
	s.init.Marketplace = m
	s.mu.Unlock()
}

// RetentionDays returns the server-wide message retention in days (0 = keep for ever).
func (s *Settings) RetentionDays() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.init.RetentionMessagesDays
}

// SetRetentionDays changes the server-wide retention. Values outside 0..36500 are ignored.
func (s *Settings) SetRetentionDays(days int) {
	if days < 0 || days > 36500 {
		return
	}
	s.mu.Lock()
	s.init.RetentionMessagesDays = days
	s.mu.Unlock()
}

// SetBots replaces the Bot API policy. An invalid policy is ignored so a bad value never opens the API wider.
func (s *Settings) SetBots(b config.BotsConfig) {
	if config.ValidateBots(b) != nil {
		return
	}
	s.mu.Lock()
	s.init.Bots = b
	s.mu.Unlock()
}

// retentionDays is the server-wide retention the handlers report: the live setting when there is one, otherwise the
// value the Handler was built with.
func (h *Handler) retentionDays() int {
	if h.Settings == nil {
		return h.RetentionMessagesDays
	}
	return h.Settings.RetentionDays()
}

// botSettings is the policy the handlers use; a Handler built without live settings gets the defaults.
func (h *Handler) botSettings() config.BotsConfig {
	if h.Settings == nil {
		return config.DefaultBots()
	}
	return h.Settings.Bots()
}

// WhisperEnabled reports whether Whisper (end-to-end encrypted secret chats) is switched on.
func (s *Settings) WhisperEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.init.WhisperDisabled
}

// SetWhisperEnabled switches Whisper on or off and reports whether the value changed.
func (s *Settings) SetWhisperEnabled(on bool) (changed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed = s.init.WhisperDisabled == on
	s.init.WhisperDisabled = !on
	return changed
}

// whisperEnabled is what the handlers use; a Handler built without live settings has Whisper on.
func (h *Handler) whisperEnabled() bool {
	return h.Settings == nil || h.Settings.WhisperEnabled()
}

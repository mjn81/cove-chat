package api

import "net/http"

// ServerInfoResponse is the public description of this server that login and
// register screens need before anyone is signed in.
type ServerInfoResponse struct {
	// RegistrationMode is "open", "invite_only" or "closed".
	RegistrationMode string `json:"registration_mode" example:"invite_only"`
	// NeedsOwner is true on a fresh server: the next account created becomes the owner.
	NeedsOwner bool `json:"needs_owner" example:"false"`
	// Demo is true on a public demo instance; clients show a notice that data resets and is not private.
	Demo bool `json:"demo" example:"false"`
	// CaptchaRequired is true when sign-up needs a solved proof-of-work challenge (GET /api/captcha/challenge).
	// It is false while the server still has no owner, because that first account is always allowed.
	CaptchaRequired bool `json:"captcha_required" example:"false"`
	// EmojiStyles lists the emoji style ids users may pick ("native" is the device's own font). Additive.
	EmojiStyles []string `json:"emoji_styles"`
	// DefaultEmojiStyle is the style new devices start with; it is one of EmojiStyles.
	DefaultEmojiStyle string `json:"default_emoji_style" example:"noto"`
	// UserStickersEnabled is false when the admin switched user-made sticker packs off.
	UserStickersEnabled bool `json:"user_stickers_enabled" example:"true"`
	// PrivacyNotice is present when the server asks people to accept a privacy notice at sign-up.
	PrivacyNotice *PrivacyNoticeInfo `json:"privacy_notice,omitempty"`
	// FederationDomain is this server's name towards other servers (users' addresses are name@domain). Absent while
	// federation is off.
	FederationDomain string `json:"federation_domain,omitempty"`
	// LinkPreview is true when POST /api/link-preview is enabled. Off by default: enabling it means the server sees the
	// URLs people preview. Additive.
	LinkPreview bool `json:"link_preview" example:"false"`
	// Gifs is present when the GIF picker is enabled (config [gifs]): the picker button is shown only then. Additive.
	Gifs *GifInfo `json:"gifs,omitempty"`
	// Push is present when push notifications are enabled: the VAPID public key browsers subscribe with. Additive.
	Push *PushInfo `json:"push,omitempty"`
	// MaxFileSizeMB is the largest upload the server accepts, in MiB (config [server] max_file_size_mb). Additive.
	MaxFileSizeMB int `json:"max_file_size_mb" example:"100"`
	// MaxVideoSizeMB is the largest video message the server accepts, in MiB (config [server] max_video_size_mb). Clients
	// stop recording and refuse to send above it. Additive: clients of older servers fall back to 50.
	MaxVideoSizeMB int `json:"max_video_size_mb" example:"50"`
	// MaxVideoDurationSec is the longest video message in seconds (config [server] max_video_duration_sec). Additive:
	// clients of older servers fall back to 60.
	MaxVideoDurationSec int `json:"max_video_duration_sec" example:"60"`
	// BotUploads says whether admins can upload bot packages (.covebot) here. Present only while the Bot API and
	// bots.uploads.enabled are on; clients hide the upload screens without it. Additive.
	BotUploads *BotUploadsInfo `json:"bot_uploads,omitempty"`
}

// BotUploadsInfo is the bot upload policy clients need to decide what to show.
type BotUploadsInfo struct {
	// CodeEnabled is bots.uploads.code_enabled: packages with code may be installed, by the owner only.
	CodeEnabled bool `json:"code_enabled" example:"true"`
	// MaxPackageMB is the largest .covebot file accepted.
	MaxPackageMB int `json:"max_package_mb" example:"8"`
}

// PrivacyNoticeInfo is the privacy notice shown on the sign-up screen.
type PrivacyNoticeInfo struct {
	// Version identifies the text; send it back as privacy_notice_version when registering.
	Version string `json:"version" example:"2026-01"`
	// Text is the notice as Markdown.
	Text string `json:"text"`
}

// GetServerInfo godoc
//
//	@Summary     Public server information
//	@Description Tells clients whether sign-up is open, invite-only or closed, so the register screen can show the right form.
//	@Description **Access:** Public.
//	@Tags        system
//	@Produce     json
//	@Success     200 {object} ServerInfoResponse
//	@Router      /api/server-info [get]
func (h *Handler) GetServerInfo(w http.ResponseWriter, r *http.Request) {
	info := ServerInfoResponse{
		RegistrationMode: h.registrationMode(),
		NeedsOwner:       !h.Store.HasOwner(),
		Demo:             h.Demo.Enabled,
		FederationDomain: h.Federation.Domain(),
		LinkPreview:      h.LinkPreviews != nil,
	}
	if h.Gifs != nil {
		info.Gifs = &GifInfo{Provider: h.Gifs.Provider().Name(), Attribution: h.Gifs.Provider().Attribution()}
	}
	info.MaxFileSizeMB, info.MaxVideoSizeMB, info.MaxVideoDurationSec = h.limits()
	// The upload handler applies these same fallbacks when a limit is not set.
	if info.MaxVideoSizeMB <= 0 {
		info.MaxVideoSizeMB = 50
	}
	if info.MaxVideoDurationSec <= 0 {
		info.MaxVideoDurationSec = 60
	}
	info.CaptchaRequired = h.captchaOn() && !info.NeedsOwner
	emoji := h.emojiSettings()
	info.EmojiStyles, info.DefaultEmojiStyle = emoji.EnabledStyles, emoji.DefaultStyle
	info.UserStickersEnabled = h.packSettings().UserUploadsEnabled
	if cfg := h.botSettings(); cfg.Enabled && cfg.Uploads.Enabled {
		info.BotUploads = &BotUploadsInfo{CodeEnabled: cfg.Uploads.CodeEnabled, MaxPackageMB: cfg.Uploads.MaxPackageMB}
	}
	if h.Push != nil {
		info.Push = &PushInfo{VAPIDPublicKey: h.Push.VAPIDPublicKey, UnifiedPush: true}
	}
	if h.PrivacyNoticeVersion != "" {
		info.PrivacyNotice = &PrivacyNoticeInfo{Version: h.PrivacyNoticeVersion, Text: h.PrivacyNoticeText}
	}
	writeJSON(w, http.StatusOK, info)
}

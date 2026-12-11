package api

import (
	"time"

	"cove/backend/internal/models"
)

// ── Request / Response types (used in Swagger annotations) ──────────────────

type RegisterRequest struct {
	Username string `json:"username" example:"alice"`
	Password string `json:"password" example:"s3cur3P@ss!"`
	// InviteCode is required when the server runs in invite-only mode.
	InviteCode string `json:"invite_code,omitempty" example:"K7M2-X9QF"`
	// Captcha is the solved ALTCHA payload (base64 JSON) for a challenge from GET /api/captcha/challenge. It is
	// required when /api/server-info reports captcha_required.
	Captcha string `json:"captcha,omitempty" example:"eyJhbGdvcml0aG0iOiJTSEEtMjU2IiwuLi59"`
	// PrivacyNoticeVersion is the version of the privacy notice the person accepted. It must equal
	// privacy_notice.version from /api/server-info whenever that is present, otherwise sign-up fails with
	// auth.errors.privacy_notice_required.
	PrivacyNoticeVersion string `json:"privacy_notice_version,omitempty" example:"2026-01"`
}

type RegisterResponse struct {
	ID       string `json:"id"       example:"a3f4..."`
	Username string `json:"username" example:"alice"`
}

type LoginRequest struct {
	Username string `json:"username" example:"alice"`
	Password string `json:"password" example:"s3cur3P@ss!"`
}

type LoginResponse struct {
	ID                      string   `json:"id"       example:"a3f4..."`
	Username                string   `json:"username" example:"alice"`
	Domain                  string   `json:"domain"   example:"localhost"`
	Status                  string   `json:"status"   example:"online"`
	StatusPreference        string   `json:"status_preference" example:"auto"`
	AvatarID                string   `json:"avatar_id"`
	AvatarIDs               []string `json:"avatar_ids"`
	BannerColor             string   `json:"banner_color,omitempty"`
	CustomMsg               string   `json:"custom_msg,omitempty"`
	AllowChannelAdds        string   `json:"allow_channel_adds,omitempty"`
	DMPermission            string   `json:"dm_permission,omitempty"`
	FriendRequestPermission string   `json:"friend_request_permission,omitempty"`
	SendTypingIndicators    *bool    `json:"send_typing_indicators,omitempty"`
	SendReadReceipts        *bool    `json:"send_read_receipts,omitempty"`
	Token                   string   `json:"token"`
	// ServerRole is "owner" or "admin" for panel users, empty otherwise.
	ServerRole string `json:"server_role,omitempty"`
}

type ChannelResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	AvatarID    string `json:"avatar_id"`
	IsPrivate   bool   `json:"is_private"`
	InviteLink  string `json:"invite_link"`
	CreatorID   string `json:"creator_id"`
	// Kind is empty for a channel or direct message and "saved" for the caller's private Saved Messages chat
	// (see POST /api/me/saved). Clients show it with the localized title "Saved Messages" and a bookmark avatar.
	Kind     string `json:"kind,omitempty"`
	UserRole int    `json:"user_role"` // 0=Member, 10=Admin, 20=Owner
	// RetentionDays is the channel's own setting (0 inherit, -1 forever, 30/90/180/365); EffectiveRetentionDays is
	// what applies after the server default is taken into account (0 = messages are kept for ever).
	RetentionDays          int `json:"retention_days"`
	EffectiveRetentionDays int `json:"effective_retention_days"`
	// MembersCanPin is the channel's "members can pin" setting; CanPin is what the caller may do (direct chats and
	// Saved Messages: always; channels: admins, or members when the setting is on; false in a federated channel).
	MembersCanPin bool `json:"members_can_pin"`
	CanPin        bool `json:"can_pin"`
	// SlowModeSeconds is the channel's slow mode: plain members can send one message per this many seconds (0 = off;
	// 10, 30, 60, 300, 900 or 3600). Owners and admins are exempt. Always 0 in a direct chat.
	SlowModeSeconds int `json:"slow_mode_seconds"`
	// SlowModeRetryMS is how many milliseconds the caller still has to wait before they may send in this channel
	// (0 = now, also when there is no slow mode or the caller is exempt). Relative, so clock differences do not matter.
	SlowModeRetryMS int64             `json:"slow_mode_retry_ms"`
	Members         []string          `json:"members,omitempty"`
	MemberNames     map[string]string `json:"member_names,omitempty"`
	MemberAvatars   map[string]string `json:"member_avatars,omitempty"`
	MemberDomains   map[string]string `json:"member_domains,omitempty"`
	MemberStatuses  map[string]string `json:"member_statuses,omitempty"`
	// MemberSystem flags built-in system accounts (the server's Cove account) among the members.
	MemberSystem map[string]bool `json:"member_system,omitempty"`
	// MemberBots flags bot accounts among the members (clients show a BOT badge).
	MemberBots map[string]bool `json:"member_bots,omitempty"`
	// MemberVerified flags the verified (official) bots among the members: clients show the verified badge before the
	// BOT tag. Only the server sets it.
	MemberVerified map[string]bool `json:"member_verified,omitempty"`
	// MemberBotParents maps a sub-bot member's id to the username of the bot that created it (clients show "via @parent").
	MemberBotParents map[string]string `json:"member_bot_parents,omitempty"`
	MemberRoles      map[string]int    `json:"member_roles,omitempty"`
	// FederatedDomain is set on a direct message with a user of another server; MemberRemote flags that member.
	// FederatedDomains lists the other servers a channel is shared with (this server is its home).
	FederatedDomain  string          `json:"federated_domain,omitempty"`
	FederatedDomains []string        `json:"federated_domains,omitempty"`
	MemberRemote     map[string]bool `json:"member_remote,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UnreadCount      int             `json:"unread_count,omitempty"`
	// UnreadMentions counts the messages that mention the caller (by name, @everyone or @here) since they last read
	// the chat. It is included even when the chat is muted, and kept in sync by `channel_prefs` WebSocket events.
	UnreadMentions int `json:"unread_mentions,omitempty"`
	// LastReadAt is when the caller last read the chat (their own read marker). Clients use it to place the "New
	// messages" divider above the first unread message when the chat is opened.
	LastReadAt            *time.Time `json:"last_read_at,omitempty"`
	LastMessageAt         time.Time  `json:"last_message_at"`
	LastMessageCiphertext []byte     `json:"last_message_ciphertext,omitempty"`
	LastMessageNonce      []byte     `json:"last_message_nonce,omitempty"`
	LastMessageType       string     `json:"last_message_type,omitempty"`
	LastMessageSenderID   string     `json:"last_message_sender_id,omitempty"`
	LastMessageID         string     `json:"last_message_id,omitempty"`
	// The caller's own organisation of this chat (see PATCH /api/channels/{id}/me): mute end (null = not muted,
	// 9999-12-31 = always), pin and its position (1 = top), archive.
	MutedUntil *time.Time `json:"muted_until"`
	Pinned     bool       `json:"pinned"`
	PinOrder   int        `json:"pin_order"`
	Archived   bool       `json:"archived"`
}

// InvitePreviewResponse is what an invite link resolves to before the caller decides to join.
// It carries no invite link, member list or key material.
type InvitePreviewResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	AvatarID      string `json:"avatar_id"`
	IsPrivate     bool   `json:"is_private"`
	MemberCount   int    `json:"member_count"`
	AlreadyMember bool   `json:"already_member"`
}

type UpdateChannelRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	AvatarID    *string `json:"avatar_id,omitempty"`
	IsPrivate   *bool   `json:"is_private,omitempty"`
	// RetentionDays sets message retention: 0 inherit the server default, -1 forever, or 30, 90, 180, 365.
	RetentionDays *int `json:"retention_days,omitempty"`
	// MembersCanPin lets plain members pin messages in a group channel (default false: admins and the owner only).
	MembersCanPin *bool `json:"members_can_pin,omitempty"`
	// SlowModeSeconds sets slow mode in a group channel: 0 (off), 10, 30, 60, 300, 900 or 3600.
	SlowModeSeconds *int `json:"slow_mode_seconds,omitempty"`
}

type ExploreChannelResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	AvatarID    string    `json:"avatar_id"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserResponse struct {
	ID                      string   `json:"id" example:"user-1"`
	Username                string   `json:"username" example:"alice"`
	Domain                  string   `json:"domain" example:"localhost"`
	Status                  string   `json:"status" example:"online"`
	StatusPreference        string   `json:"status_preference" example:"auto"`
	AvatarID                string   `json:"avatar_id"`
	AvatarIDs               []string `json:"avatar_ids"`
	BannerColor             string   `json:"banner_color,omitempty"`
	CustomMsg               string   `json:"custom_msg,omitempty"`
	AllowChannelAdds        string   `json:"allow_channel_adds,omitempty"`
	DMPermission            string   `json:"dm_permission,omitempty"`
	FriendRequestPermission string   `json:"friend_request_permission,omitempty"`
	// SendTypingIndicators is only filled in for the caller's own account; false means typing indicators are off.
	SendTypingIndicators *bool `json:"send_typing_indicators,omitempty"`
	// SendReadReceipts is only filled in for the caller's own account; false means read receipts ("Seen") are off.
	SendReadReceipts *bool `json:"send_read_receipts,omitempty"`
	// LastReadAt is only filled in on the member list of a direct message or small group (up to 20 members, this
	// server only): when that member last read the chat. It is left out for the caller, for members who turned read
	// receipts off or who have a block with the caller in either direction, and for everyone when the caller turned them off.
	LastReadAt *time.Time `json:"last_read_at,omitempty"`
	// ServerRole is only filled in for the caller's own account (/api/me), never for other users.
	ServerRole string `json:"server_role,omitempty"`
	// IsBot marks bot accounts; clients show a BOT badge next to the name.
	IsBot bool `json:"is_bot,omitempty"`
	// Verified marks an official bot: clients show the verified badge between the name and the BOT tag. Set by the
	// server only; never true for a person, a remote account or (unless an admin marked it) a sub-bot.
	Verified bool `json:"verified,omitempty"`
	// ParentBotID and ParentUsername are set on a sub-bot (a bot created by another bot); clients show "via @parent".
	ParentBotID    string `json:"parent_bot_id,omitempty"`
	ParentUsername string `json:"parent_username,omitempty"`
	// IsRemote marks a user of another server: their address is name@domain.
	IsRemote bool `json:"is_remote,omitempty"`
}

type UpdateUserRequest struct {
	Username                string    `json:"username,omitempty"`
	Password                string    `json:"password,omitempty"`
	OldPassword             string    `json:"old_password,omitempty"`
	AvatarID                *string   `json:"avatar_id,omitempty"`
	AvatarIDs               *[]string `json:"avatar_ids,omitempty"`
	BannerColor             *string   `json:"banner_color,omitempty"`
	CustomMsg               *string   `json:"custom_msg,omitempty"`
	StatusPreference        *string   `json:"status_preference,omitempty"`
	AllowChannelAdds        *string   `json:"allow_channel_adds,omitempty"`
	DMPermission            *string   `json:"dm_permission,omitempty"`
	FriendRequestPermission *string   `json:"friend_request_permission,omitempty"`
	SendTypingIndicators    *bool     `json:"send_typing_indicators,omitempty"`
	SendReadReceipts        *bool     `json:"send_read_receipts,omitempty"`
}

// ErrorResponse is the standard error envelope (docs/api-standard.md section 4).
type ErrorResponse struct {
	// Error is a human-readable message (or an i18n key the client translates).
	Error string `json:"error" example:"invalid credentials"`
	// Code is a stable machine-readable code from the registry; clients branch on it, never on Error.
	Code string `json:"code" example:"unauthorized"`
	// Details carries optional code-specific data, e.g. min_client_version for client_outdated.
	Details map[string]string `json:"details,omitempty"`
}

type StatusResponse struct {
	Status string `json:"status" example:"success"`
}

// SessionResponse is one signed-in device in the active-devices list. It never carries the bearer token.
type SessionResponse struct {
	ID           string    `json:"id"`
	DeviceName   string    `json:"device_name" example:"Chrome on Windows"`
	AppName      string    `json:"app_name" example:"Cove Desktop 0.9.0"`
	Platform     string    `json:"platform" example:"Windows"`
	IP           string    `json:"ip" example:"203.0.113.7"`
	City         string    `json:"city,omitempty" example:"Tehran"`
	Country      string    `json:"country,omitempty" example:"Iran"`
	CreatedAt    time.Time `json:"created_at"`
	LastActiveAt time.Time `json:"last_active_at"`
	Current      bool      `json:"current"`
}

type CreateChannelRequest struct {
	Name        string   `json:"name"                  example:"Design Team"`
	Description string   `json:"description,omitempty" example:"A place for design discussions"`
	AvatarID    string   `json:"avatar_id,omitempty"`
	IsPrivate   bool     `json:"is_private"            example:"false"`
	Members     []string `json:"members"               example:"[\"user-id-1\",\"user-id-2\"]"`
}

type SkippedMember struct {
	UserID string `json:"user_id"`
	Reason string `json:"reason"`
}

type AddMembersRequest struct {
	UserIDs []string `json:"user_ids" example:"[\"user-1\",\"user-2\"]"`
}

type AddMembersResponse struct {
	Added   []string        `json:"added"`
	Skipped []SkippedMember `json:"skipped"`
}

// UpdateMemberRequest changes a channel member's role.
type UpdateMemberRequest struct {
	// Role is 0 (member) or 10 (admin). Ownership cannot be granted through this endpoint.
	Role int `json:"role" example:"10" enums:"0,10"`
}

// PresenceResponse is a user's live presence.
type PresenceResponse struct {
	LastSeen      time.Time `json:"last_seen"`
	CurrentStatus string    `json:"current_status" example:"online" enums:"online,away,dnd,offline"`
}

// UploadFileResponse describes a stored upload. It mirrors the stored file record minus the server-side storage
// path, which is never sent to clients.
type UploadFileResponse struct {
	ID               string    `json:"id"`
	OwnerID          string    `json:"owner_id"`
	ChannelID        string    `json:"channel_id"`
	Size             int64     `json:"size"`
	Mime             string    `json:"mime" example:"application/octet-stream"`
	ThumbCipher      []byte    `json:"thumb_ciphertext,omitempty"`
	ThumbNonce       []byte    `json:"thumb_nonce,omitempty"`
	ProcessingStatus string    `json:"processing_status,omitempty" enums:"ready,processing,failed"`
	DurationSec      float64   `json:"duration_sec,omitempty"`
	UploadedAt       time.Time `json:"uploaded_at"`
	// MessageID is the message that carries the file; set once it is sent and always present in the Files listing.
	MessageID string `json:"message_id,omitempty"`
}

// ChannelFilePageResponse is one page of a channel's files, newest first.
type ChannelFilePageResponse struct {
	Items      []ChannelFileResponse `json:"items"`
	NextCursor string                `json:"next_cursor,omitempty"`
}

// ChannelFileResponse is a file plus the still-encrypted message that carries it. Clients decrypt the message body
// with the channel key to get the file name, caption and thumbnail, exactly as they do in the chat.
type ChannelFileResponse struct {
	UploadFileResponse
	MessageType        string    `json:"message_type"`
	MessageSentAt      time.Time `json:"message_sent_at"`
	MessageCiphertext  []byte    `json:"message_ciphertext"`
	MessageNonce       []byte    `json:"message_nonce"`
	MessageCompression string    `json:"message_compression"`
}

// newUploadFileResponse copies the client-visible fields of a stored file.
func newUploadFileResponse(f *models.File) UploadFileResponse {
	return UploadFileResponse{
		ID: f.ID, OwnerID: f.OwnerID, ChannelID: f.ChannelID, Size: f.SizeBytes, Mime: f.MIMEType,
		ThumbCipher: f.ThumbCipher, ThumbNonce: f.ThumbNonce, ProcessingStatus: f.ProcessingStatus,
		DurationSec: f.DurationSec, UploadedAt: f.UploadedAt, MessageID: f.MessageID,
	}
}

// Relationship types
type RelationshipActionRequest struct {
	Action string `json:"action"` // "request" | "accept" | "decline" | "cancel" | "remove" | "block" | "unblock"
}

type RelationshipResponse struct {
	FromUserID string        `json:"from_user_id"`
	ToUserID   string        `json:"to_user_id"`
	Type       string        `json:"type"` // "none" | "requested" | "friend" | "blocked"
	User       *UserResponse `json:"user,omitempty"`
	CreatedAt  time.Time     `json:"created_at,omitempty"`
	UpdatedAt  time.Time     `json:"updated_at,omitempty"`
}

// ── Paged list envelopes (docs/api-standard.md section 9) ───────────────────
//
// Every unbounded list answers {"items": [...], "next_cursor": "<opaque>"}. next_cursor is empty on the last page.
// One named type per endpoint because swaggo cannot render generics.

// MessagePageResponse is one page of channel messages, newest first.
type MessagePageResponse struct {
	Items      []*models.Message `json:"items"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// PinnedMessage is one pinned message of a chat: the (still encrypted) message and who pinned it when.
type PinnedMessage struct {
	MessageID string          `json:"message_id"`
	PinnedBy  string          `json:"pinned_by"`
	PinnedAt  time.Time       `json:"pinned_at"`
	Message   *models.Message `json:"message"`
}

// PinListResponse is the pinned messages of a chat, newest pinned first.
type PinListResponse struct {
	Items []PinnedMessage `json:"items"`
}

// PinStatusResponse answers a pin or unpin: `changed` is false when the request was already true.
type PinStatusResponse struct {
	Status   string    `json:"status"`
	Changed  bool      `json:"changed"`
	PinnedBy string    `json:"pinned_by,omitempty"`
	PinnedAt time.Time `json:"pinned_at,omitempty"`
}

// ChannelPageResponse is one page of the caller's channels.
type ChannelPageResponse struct {
	Items      []ChannelResponse `json:"items"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// ExploreChannelPageResponse is one page of public channel search results.
type ExploreChannelPageResponse struct {
	Items      []ExploreChannelResponse `json:"items"`
	NextCursor string                   `json:"next_cursor,omitempty"`
}

// UserPageResponse is one page of users (channel members, user search).
type UserPageResponse struct {
	Items      []UserResponse `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
}

// RelationshipPageResponse is one page of relationships or incoming friend requests.
type RelationshipPageResponse struct {
	Items      []RelationshipResponse `json:"items"`
	NextCursor string                 `json:"next_cursor,omitempty"`
}

// DeleteAccountRequest confirms an account deletion with the caller's current password (step-up).
type DeleteAccountRequest struct {
	Password string `json:"password" example:"s3cur3P@ss!"`
}

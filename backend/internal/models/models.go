package models

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// ---- User ------------------------------------------------------------------ //

// User represents an authenticated account stored under u:{id}.
type User struct {
	ID                      string   `json:"id"`
	Username                string   `json:"username"`
	PwdHash                 []byte   `json:"pwd_hash"`                            // Argon2id SaltedHash JSON blob
	Domain                  string   `json:"domain"`                              // e.g. "localhost" or "chat.example.com"
	Status                  string   `json:"status"`                              // Active status: "online" | "away" | "dnd" | "offline"
	StatusPreference        string   `json:"status_preference"`                   // "online" | "away" | "dnd" | "offline" | "auto"
	AvatarID                string   `json:"avatar_id"`                           // Reference to file storage
	AvatarIDs               []string `json:"avatar_ids,omitempty"`                // History/gallery of avatar IDs (max 5)
	BannerColor             string   `json:"banner_color,omitempty"`              // Hex color code for profile banner (e.g. #5865F2)
	CustomMsg               string   `json:"custom_msg"`                          // Optional status message
	AllowChannelAdds        string   `json:"allow_channel_adds,omitempty"`        // "everyone" | "friends" | "nobody" (default: "everyone")
	DMPermission            string   `json:"dm_permission,omitempty"`             // "everyone" | "friends" | "nobody" (default: "everyone")
	FriendRequestPermission string   `json:"friend_request_permission,omitempty"` // "everyone" | "nobody" (default: "everyone")
	// TypingIndicatorsOff is true when the person switched "Send typing indicators" off (the default is on).
	TypingIndicatorsOff bool `json:"typing_indicators_off,omitempty"`
	// ReadReceiptsOff is true when the person switched "Send read receipts" off (the default is on). They then neither
	// share when they read a chat nor see when others did.
	ReadReceiptsOff bool   `json:"read_receipts_off,omitempty"`
	PublicKey       []byte `json:"pub_key"` // Reserved for future E2EE key exchange
	// ServerRole is the account's role on the server itself (not in a channel):
	// "" (member), "moderator", "admin" or "owner". It is only ever set by the server and is
	// never read from a client payload.
	ServerRole string `json:"server_role,omitempty"`
	// IsSystem marks the built-in Cove account that posts login notices and owner announcements. It has no
	// password and cannot be messaged, befriended or invited.
	IsSystem  bool      `json:"is_system,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	// PrivacyNoticeVersion and PrivacyNoticeAcceptedAt record which privacy notice the person accepted at sign-up and
	// when. They are empty for accounts created while the feature was off.
	PrivacyNoticeVersion    string     `json:"privacy_notice_version,omitempty"`
	PrivacyNoticeAcceptedAt *time.Time `json:"privacy_notice_accepted_at,omitempty"`
	// Kind is "" for a person and UserKindBot for a bot account. A bot has no password and no session; it signs in
	// only with its bot token (see Bot). Only the server sets it.
	Kind string `json:"kind,omitempty"`
	// OwnerID is the account that created the bot (bots only).
	OwnerID string `json:"owner_id,omitempty"`
	// ParentBotID is set on a sub-bot: the id of the bot that created it (bots only).
	ParentBotID string `json:"parent_bot_id,omitempty"`
	// Verified marks an official bot (the badge next to its name). Only the server sets it: from the official
	// marketplace catalog, from a package signed with an official Cove key, or by a server admin. VerifiedSource says
	// which (VerifiedSource*); "admin" is the admin's own decision, kept in both directions, and automatic checks never
	// overrule it. It is never read from a client or bot payload.
	Verified       bool   `json:"verified,omitempty"`
	VerifiedSource string `json:"verified_source,omitempty"`

	// The fields below are only set on a remote account (Kind UserKindRemote): a local record standing for a user of
	// another server, whose server is Domain. It has no password, cannot sign in and holds no server role.

	// RemoteID is the user's identifier on their own server.
	RemoteID string `json:"remote_id,omitempty"`
	// OriginDomain is set on a member of a third server, known only because the home of a shared channel named
	// them. Domain stays the home's (it vouches for the record); OriginDomain is only what is shown.
	OriginDomain string `json:"origin_domain,omitempty"`
	// RemoteAvatarID is the avatar the other server last named; AvatarID refers to the local copy.
	RemoteAvatarID string `json:"remote_avatar_id,omitempty"`
	// FetchedAt is when the profile was last read from the other server.
	FetchedAt time.Time `json:"fetched_at,omitempty,omitzero"`
}

// UserKindRemote marks an account that stands for a user of another server.
const UserKindRemote = "remote"

// IsRemote reports whether the account belongs to another server.
func (u *User) IsRemote() bool { return u != nil && u.Kind == UserKindRemote }

// ShownDomain is the server a user is shown as belonging to.
func (u *User) ShownDomain() string {
	if u.OriginDomain != "" {
		return u.OriginDomain
	}
	return u.Domain
}

// IsVouched reports whether the account is a member of a third server as a channel's home describes them. Such a
// record cannot be written to directly, invited or added: this server has never heard from them.
func (u *User) IsVouched() bool { return u.IsRemote() && u.OriginDomain != "" }

// Where a bot's verified badge came from (User.VerifiedSource).
const (
	VerifiedSourceMarketplace = "marketplace" // installed from the official catalog
	VerifiedSourceSignature   = "signature"   // an uploaded package signed with an official Cove publisher key
	VerifiedSourceAdmin       = "admin"       // marked (or unmarked) by a server admin
)

// IsVerifiedBot reports whether clients show the verified badge for the account: a local bot the server marked
// verified. Nothing but an admin makes a sub-bot verified (it shows "via @parent" only); people and remote accounts
// never are, so a remote server cannot vouch for its bots here.
func (u *User) IsVerifiedBot() bool {
	return u != nil && u.Kind == UserKindBot && u.Verified
}

// IsBot reports whether the account is a bot.
func (u *User) IsBot() bool { return u != nil && u.Kind == UserKindBot }

// The built-in Cove system account.
const (
	SystemUserID   = "system:cove"
	SystemUsername = "cove"
	// SystemAvatarID is a sentinel, not a file id: clients render the bundled brand icon for it.
	SystemAvatarID = "system:cove"
)

// ---- Channel --------------------------------------------------------------- //

// Channel represents a chat channel across the platform (group or direct message).
type Channel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	AvatarID    string `json:"avatar_id,omitempty"`
	IsPrivate   bool   `json:"is_private"`  // If true, hidden from public search
	InviteLink  string `json:"invite_link"` // Unique public/private join link
	CreatorID   string `json:"creator_id"`
	// Kind is empty for an ordinary channel or direct message and ChannelKindSaved for a user's private "Saved
	// Messages" chat. A saved chat has exactly one member (its owner), is never shared with another server, cannot
	// be joined, invited to, explored or deleted, and never reaches bots.
	Kind            string    `json:"kind,omitempty"`
	AESKeyEncrypted []byte    `json:"aes_key_enc"` // Channel AES-256 key encrypted with server KEK
	CreatedAt       time.Time `json:"created_at"`
	// RetentionDays is the channel's own message retention: 0 inherits the server default, -1 keeps messages
	// forever (only effective when the server default is also 0), otherwise 30, 90, 180 or 365. The stricter of
	// this and the server default applies; see the retention package.
	RetentionDays int `json:"retention_days,omitempty"`
	// MembersCanPin lets plain members pin and unpin messages in a group channel (default: only admins and the
	// owner). In a direct message and in Saved Messages everyone in the chat can pin regardless.
	MembersCanPin bool `json:"members_can_pin,omitempty"`
	// SlowModeSeconds is the least time a plain member must leave between two messages in a group channel (0 = off;
	// one of ValidSlowMode). Owners and admins are exempt. Direct chats never have it. See store/slowmode.go.
	SlowModeSeconds int `json:"slow_mode_seconds,omitempty"`
	// FedDomain is set on a direct message with a user of another server, and on a mirrored channel: that other
	// server's domain (of the peer, or of the home server). FedConvID is the identifier both servers use for the
	// conversation (the channel ID on the server that opened it).
	FedDomain string `json:"fed_domain,omitempty"`
	FedConvID string `json:"fed_conv_id,omitempty"`
	// FedDomains lists the other servers a group channel is shared with. It is set only on the home server — the
	// one whose user created the channel, which keeps membership, roles, the channel key and retention. The servers
	// in the list hold a mirror of the channel for each of their members.
	FedDomains    []string  `json:"fed_domains,omitempty"`
	UnreadCount   int       `json:"unread_count"`    // Ephemeral: Populated per-user in handlers
	LastMessageAt time.Time `json:"last_message_at"` // Ephemeral: Populated in ListUserChannels

	// Ephemeral, populated in ListUserChannels: the channel's most recent
	// message, still encrypted — lets the client render a sidebar preview
	// without a second round-trip. The server never sees the plaintext.
	LastMessageCiphertext []byte      `json:"last_message_ciphertext,omitempty"`
	LastMessageNonce      []byte      `json:"last_message_nonce,omitempty"`
	LastMessageType       MessageType `json:"last_message_type,omitempty"`
	LastMessageSenderID   string      `json:"last_message_sender_id,omitempty"`
	LastMessageID         string      `json:"last_message_id,omitempty"`
}

// ChannelKindSaved is the Channel.Kind of a user's private "Saved Messages" chat.
const ChannelKindSaved = "saved"

// IsSaved reports whether this is a user's private "Saved Messages" chat.
func (ch *Channel) IsSaved() bool { return ch != nil && ch.Kind == ChannelKindSaved }

// MaxSeenMembers is the largest chat in which "Seen" receipts are shared; above it they are off.
const MaxSeenMembers = 20

// SeenEligible reports whether "Seen" receipts exist in this chat: direct messages and small groups on this server.
// Saved Messages and chats shared with other servers (federation is local-only for receipts) never have them.
func (ch *Channel) SeenEligible(activeMembers int) bool {
	return ch != nil && !ch.IsSaved() && !ch.IsFederated() && activeMembers >= 2 && activeMembers <= MaxSeenMembers
}

func (ch *Channel) IsDM(memberCount int) bool {
	return strings.TrimSpace(ch.Name) == "" && memberCount == 2
}

// IsFedHome reports whether this server is the home of a group channel shared with other servers. The home keeps
// the membership, the roles, the channel key and the retention; everything else holds a mirror.
func (ch *Channel) IsFedHome() bool { return ch != nil && len(ch.FedDomains) > 0 }

// IsFedMirror reports whether this channel is another server's view of a channel whose home is elsewhere:
// a group channel (a DM is not) whose FedDomain names the home server.
func (ch *Channel) IsFedMirror() bool {
	return ch != nil && !ch.IsFedHome() && ch.FedDomain != "" && ch.FedConvID != "" && strings.TrimSpace(ch.Name) != ""
}

// IsFederated reports whether anything in the channel crosses to another server.
func (ch *Channel) IsFederated() bool { return !ch.IsSaved() && (ch.IsFedHome() || ch.FedDomain != "") }

// FedTargets lists the other servers the channel talks to: the peers of a home channel, or the home of a mirror.
func (ch *Channel) FedTargets() []string {
	if ch == nil {
		return nil
	}
	if ch.IsFedHome() {
		return ch.FedDomains
	}
	if ch.FedDomain != "" {
		return []string{ch.FedDomain}
	}
	return nil
}

// FedConv is the conversation identifier both servers use on the wire.
func (ch *Channel) FedConv() string {
	if ch.FedConvID != "" {
		return ch.FedConvID
	}
	return ch.ID
}

// SharesWithDomain reports whether domain is one of the servers the channel talks to.
func (ch *Channel) SharesWithDomain(domain string) bool {
	for _, d := range ch.FedTargets() {
		if d == domain {
			return true
		}
	}
	return false
}

// AddFedDomain records that the channel is now shared with domain as well, keeping the list sorted.
func (ch *Channel) AddFedDomain(domain string) {
	for _, d := range ch.FedDomains {
		if d == domain {
			return
		}
	}
	ch.FedDomains = append(ch.FedDomains, domain)
	slices.Sort(ch.FedDomains)
	if ch.FedConvID == "" {
		ch.FedConvID = ch.ID
	}
}

// DropFedDomain forgets that the channel was shared with domain.
func (ch *Channel) DropFedDomain(domain string) {
	kept := ch.FedDomains[:0]
	for _, d := range ch.FedDomains {
		if d != domain {
			kept = append(kept, d)
		}
	}
	ch.FedDomains = kept
	if len(ch.FedDomains) == 0 {
		ch.FedConvID = ""
	}
}

// ---- UserChannel (Junction Index) ------------------------------------------ //

const (
	RoleMember = 0
	RoleAdmin  = 10
	RoleOwner  = 20
)

const (
	StatusActive = "active"
	StatusKicked = "kicked"
	StatusBanned = "banned"
	StatusLeft   = "left"
)

// UserChannel is the secondary index stored under uc:{user_id}:{channel_id}.
// It enables O(1) lookup of all channels for a specific user.
type UserChannel struct {
	UserID     string    `json:"user_id"`
	ChannelID  string    `json:"channel_id"`
	Role       int       `json:"role"`   // 0=Member, 10=Admin, 20=Owner
	Status     string    `json:"status"` // "active", "kicked", "banned", "left"
	JoinedAt   time.Time `json:"joined_at"`
	LastReadAt time.Time `json:"last_read_at"`
	ClearedAt  time.Time `json:"cleared_at,omitempty"`
	// KeepListed keeps a cleared DM in the list ("Clear history"), unlike "delete for me" which hides it until a newer message arrives.
	KeepListed bool `json:"keep_listed,omitempty"`

	// Per-user chat organisation, local to this account and synced across its devices. They live on the membership
	// row, so a mirrored (federated) channel carries them too: they are never sent to another server.
	//
	// MutedUntil is the end of the mute (zero = not muted); MutedForever is stored as MuteForever.
	MutedUntil time.Time `json:"muted_until,omitempty"`
	// Pinned chats sort first, in PinOrder (1 = top). PinOrder is 0 for a chat that is not pinned.
	Pinned   bool `json:"pinned,omitempty"`
	PinOrder int  `json:"pin_order,omitempty"`
	// Archived chats leave the main list. A new message brings an archived chat back unless it is muted.
	Archived bool `json:"archived,omitempty"`
	// UnreadMentions counts the messages that mention this member (by name, or through @everyone / @here) since they
	// last read the chat. It is raised when such a message arrives and reset to 0 by a read receipt.
	UnreadMentions int `json:"unread_mentions,omitempty"`
}

// MaxPinnedChats is how many chats one user can pin.
const MaxPinnedChats = 10

// MuteForever is the MutedUntil value of a chat muted "always".
var MuteForever = time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)

// IsMuted reports whether the chat is muted at the given time.
func (uc *UserChannel) IsMuted(now time.Time) bool { return uc.MutedUntil.After(now) }

// ChannelPrefs is one user's mute / pin / archive state for one channel as clients see it: the body of the
// PATCH /api/channels/{id}/me answer and of the `channel_prefs` WebSocket event. MutedUntil is null when the chat is
// not muted; "always" is MuteForever.
type ChannelPrefs struct {
	ChannelID  string     `json:"channel_id"`
	MutedUntil *time.Time `json:"muted_until"`
	Pinned     bool       `json:"pinned"`
	PinOrder   int        `json:"pin_order"`
	Archived   bool       `json:"archived"`
	// UnreadMentions is the member's unread mention count for the chat; the event also carries it when it changes.
	UnreadMentions int `json:"unread_mentions"`
}

// Prefs returns the preferences of the membership at the given time; a mute that has run out reads as not muted.
func (uc *UserChannel) Prefs(now time.Time) ChannelPrefs {
	p := ChannelPrefs{ChannelID: uc.ChannelID, Pinned: uc.Pinned, PinOrder: uc.PinOrder, Archived: uc.Archived, UnreadMentions: uc.UnreadMentions}
	if uc.IsMuted(now) {
		t := uc.MutedUntil.UTC()
		p.MutedUntil = &t
	}
	return p
}

// ---- Message --------------------------------------------------------------- //

// MessageType enumerates the valid payload types for a message.
type MessageType string

const (
	MessageTypeText  MessageType = "text"
	MessageTypeFile  MessageType = "file"
	MessageTypeVoice MessageType = "voice"
	MessageTypeVideo MessageType = "video"
	// MessageTypeInvite carries a channel invitation (an encrypted JSON body with the invite code). It renders as a
	// card with a Join button and cannot be edited, so a shared invite always shows what the sender sent.
	MessageTypeInvite MessageType = "invite"
	// MessageTypeSticker carries a sticker (an encrypted JSON body `{pack_id, sticker_id, file_id}`). It renders as a
	// large image without a bubble and cannot be edited, so what was sent is what is shown.
	MessageTypeSticker MessageType = "sticker"
	// MessageTypePoll carries a poll. The question and the options are encrypted message content (a JSON body
	// `{q, o:[...]}` the server never reads); the settings the server must validate votes against travel as plaintext
	// `poll` metadata next to the ciphertext. It cannot be edited.
	MessageTypePoll MessageType = "poll"
)

// Valid reports whether t is one of the message types clients may send.
func (t MessageType) Valid() bool {
	switch t {
	case MessageTypeText, MessageTypeFile, MessageTypeVoice, MessageTypeVideo, MessageTypeInvite, MessageTypeSticker, MessageTypePoll:
		return true
	}
	return false
}

// Message is stored under m:{chan_id}:{time_nano}. The server only sees
// opaque ciphertext — it never decrypts message bodies.
type Message struct {
	ID          string      `json:"id"`
	ChannelID   string      `json:"channel_id"`
	SenderID    string      `json:"sender_id"`
	Type        MessageType `json:"type"`        // "text" | "file" | "voice" | "video" | "invite"
	Ciphertext  []byte      `json:"ciphertext"`  // AES-256-GCM encrypted payload
	Nonce       []byte      `json:"nonce"`       // GCM nonce (also prepended in ciphertext)
	Compression string      `json:"compression"` // "none", "zstd", etc.
	Sig         []byte      `json:"sig"`         // Reserved: future sender signature
	SentAt      time.Time   `json:"sent_at"`
	EditedAt    *time.Time  `json:"edited_at,omitempty"`
	ReplyToID   string      `json:"reply_to_id,omitempty"`
	// Delivery is set on a message sent to another server: "pending" until that server accepted it, then
	// "delivered", or "failed" with DeliveryError saying why. Empty for everything else.
	Delivery      string `json:"delivery,omitempty"`
	DeliveryError string `json:"delivery_error,omitempty"`
	// Reactions is filled in only when messages are listed, for the one reading them; it is never stored on the
	// message record (reactions live under their own keys, see internal/db/reactions.go).
	Reactions []ReactionSummary `json:"reactions,omitempty"`
	// Poll holds the settings of a poll message (plaintext metadata, stored with the message). PollState is filled in
	// only when messages are listed, for the one reading them; votes live under their own key (internal/db/polls.go).
	Poll      *PollSettings `json:"poll,omitempty"`
	PollState *PollState    `json:"poll_state,omitempty"`
	// Mentions, MentionEveryone and MentionHere say who the message mentions. They are plaintext metadata sent by the
	// author's client next to the ciphertext, validated by the server (members only, @everyone / @here only when the
	// sender may). The server therefore knows WHO is mentioned, like it knows the sender and the recipients, but still
	// cannot read the text.
	Mentions        []string `json:"mentions,omitempty"`
	MentionEveryone bool     `json:"mention_everyone,omitempty"`
	MentionHere     bool     `json:"mention_here,omitempty"`
	// Preview is an opaque blob only the sender's client and the readers' clients understand: nonce(12) followed by
	// the AES-256-GCM encryption, under the channel key, of a link preview (docs/api-standard.md, "Link previews").
	// The server stores and returns it untouched and never learns the URL. Text messages only; older clients ignore it.
	Preview []byte `json:"preview,omitempty"`
}

// MaxPreviewBytes caps Message.Preview (the encrypted preview JSON; the thumbnail is a separate file).
const MaxPreviewBytes = 16 << 10

// Mention limits, enforced by the server.
const (
	// MaxMentionsPerMessage caps the member ids one message can mention; the rest are dropped.
	MaxMentionsPerMessage = 50
	// MentionAllMaxMembers is the largest chat where any member may use @everyone / @here; in a bigger one only
	// admins and the owner may.
	MentionAllMaxMembers = 10
)

// MentionsUser reports whether the message mentions the user directly or through @everyone / @here. For @here the
// message does not say who was online, so it counts as mentioning every member.
func (m *Message) MentionsUser(userID string) bool {
	if m.MentionEveryone || m.MentionHere {
		return true
	}
	for _, id := range m.Mentions {
		if id == userID {
			return true
		}
	}
	return false
}

// Reaction limits, enforced by the server.
const (
	// MaxReactionsPerMessage is how many distinct emoji one message can carry.
	MaxReactionsPerMessage = 20
	// ReactionUserIDsShown is how many reactor ids a listed message carries per emoji (the count is always complete).
	ReactionUserIDsShown = 10
)

// MaxPinsPerChat is how many messages a chat can have pinned at once.
const MaxPinsPerChat = 50

// ReactionSummary is one emoji's reactions on a message, as listed for one viewer. Emoji is a unicode emoji or a
// custom emoji written `:name:`.
type ReactionSummary struct {
	Emoji   string   `json:"emoji"`
	Count   int      `json:"count"`
	Me      bool     `json:"me"`
	UserIDs []string `json:"user_ids"`
}

// Poll limits, enforced by the server.
const (
	MinPollOptions = 2
	MaxPollOptions = 10
	// MaxPollDuration is the furthest in the future a poll's close time can be.
	MaxPollDuration = 365 * 24 * time.Hour
	// PollVotersShown is how many voter ids a listed non-anonymous poll carries per option (counts are complete).
	PollVotersShown = 100
)

// PollSettings is the plaintext, server-validated part of a poll. Options is how many options the encrypted body
// lists; votes refer to them by index (0-based) so the server never sees option text.
type PollSettings struct {
	Options   int        `json:"options"`
	Multiple  bool       `json:"multiple"`
	Anonymous bool       `json:"anonymous"`
	ClosesAt  *time.Time `json:"closes_at,omitempty"`
}

// PollState is the vote tally of a poll as listed for one viewer. MyVotes are the viewer's own option indexes. Voters
// (per option, capped at PollVotersShown) is present only for a non-anonymous poll; an anonymous poll never exposes
// who voted for what, to anybody.
type PollState struct {
	Counts      []int      `json:"counts"`
	TotalVoters int        `json:"total_voters"`
	Closed      bool       `json:"closed"`
	MyVotes     []int      `json:"my_votes"`
	Voters      [][]string `json:"voters,omitempty"`
}

// Delivery states of a message sent to another server.
const (
	DeliveryPending   = "pending"
	DeliveryDelivered = "delivered"
	DeliveryFailed    = "failed"
)

// ---- Presence -------------------------------------------------------------- //

// Presence is an ephemeral record stored under p:{user_id}, updated on every
// WebSocket heartbeat. TTL is enforced by the WSS hub — stale entries are
// removed on disconnect.
type Presence struct {
	LastSeen      time.Time `json:"last_seen"`
	CurrentStatus string    `json:"current_status"` // "online" | "away" | "offline"
}

// ---- File / Media ---------------------------------------------------------- //

// File holds metadata for uploaded files, encrypted voice notes, and video messages,
// stored under f:{uuid}.
type File struct {
	ID               string    `json:"id"`
	OwnerID          string    `json:"owner_id"`
	ChannelID        string    `json:"channel_id"`
	SizeBytes        int64     `json:"size"`
	MIMEType         string    `json:"mime"` // e.g. "audio/webm", "video/webm", "image/png"
	StoragePath      string    `json:"storage_path"`
	ThumbCipher      []byte    `json:"thumb_ciphertext,omitempty"`  // Optional encrypted thumbnail
	ThumbNonce       []byte    `json:"thumb_nonce,omitempty"`       // Nonce for thumbnail
	ProcessingStatus string    `json:"processing_status,omitempty"` // "ready" | "processing" | "failed"
	DurationSec      float64   `json:"duration_sec,omitempty"`      // Duration in seconds (for audio/video)
	UploadedAt       time.Time `json:"uploaded_at"`
	// MessageID is the file, voice or video message that carries this file; empty until the message is sent.
	MessageID string `json:"message_id,omitempty"`
}

// ---- Relationship (Unified Friend / Block / Request) ----------------------- //

type RelationshipType string

const (
	RelNone      RelationshipType = "none"
	RelRequested RelationshipType = "requested"
	RelFriend    RelationshipType = "friend"
	RelBlocked   RelationshipType = "blocked"
)

// Relationship is stored under rel:{from_user_id}:{to_user_id}.
// For friends, it is bidirectional: rel:A:B = friend AND rel:B:A = friend.
// For block, it is directional: rel:A:B = blocked (A blocked B).
// For requests, from=Requester, to=Recipient: rel:A:B = requested.
// Secondary index reli:{to_user_id}:{from_user_id} provides fast inbox lookup.
type Relationship struct {
	FromUserID string           `json:"from_user_id"`
	ToUserID   string           `json:"to_user_id"`
	Type       RelationshipType `json:"type"` // "requested" | "friend" | "blocked"
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

// ---- WebSocket Wire Types -------------------------------------------------- //

// WSMessage is the envelope sent over the WebSocket connection.
type WSMessage struct {
	Type    string          `json:"type"`    // e.g. "message", "presence", "channel_key"
	Payload json.RawMessage `json:"payload"` // Type-specific JSON
}

// ---- Session --------------------------------------------------------------- //

// Session represents an authenticated session record stored under s:{token hash}.
// Token holds the SHA-256 hash of the bearer token, never the token itself.
type Session struct {
	Token        string    `json:"token"`
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastActiveAt time.Time `json:"last_active_at"`
	IP           string    `json:"ip,omitempty"`
	UserAgent    string    `json:"user_agent,omitempty"`
	DeviceName   string    `json:"device_name,omitempty"`
	AppName      string    `json:"app_name,omitempty"`
	Platform     string    `json:"platform,omitempty"`
	City         string    `json:"city,omitempty"`
	Country      string    `json:"country,omitempty"`
}

// ---- Server administration ------------------------------------------------- //

// Server-level roles (User.ServerRole), highest first: owner, admin, moderator, none.
//
//   - owner: everything.
//   - admin: everything a moderator can do, plus installing and managing every kind of bot, and making or removing
//     moderators.
//   - moderator: the admin panel (moderation, reports, invites, packs, audit ...) but no bot install, update,
//     configuration or removal.
//
// An unknown value (a role written by a newer server) carries no rights at all.
const (
	ServerRoleNone      = ""
	ServerRoleModerator = "moderator"
	ServerRoleAdmin     = "admin"
	ServerRoleOwner     = "owner"
)

// IsServerStaff reports whether the role may use the admin panel (moderator, admin or owner).
func IsServerStaff(role string) bool {
	return role == ServerRoleModerator || role == ServerRoleAdmin || role == ServerRoleOwner
}

// IsServerAdmin reports whether the role is admin or owner. It is the bar for everything that installs, changes or
// removes bots; use IsServerStaff for moderation and the admin panel.
func IsServerAdmin(role string) bool {
	return role == ServerRoleAdmin || role == ServerRoleOwner
}

// CanInstallBots reports whether the role may install, update, configure and remove bots (marketplace and uploaded).
func CanInstallBots(role string) bool { return IsServerAdmin(role) }

// Where an invitation came from.
const (
	InviteSourcePanel  = "panel"
	InviteSourceConfig = "config"
)

// Invite is a registration invitation code, stored under inv:{code}.
type Invite struct {
	Code      string     `json:"code"`
	Note      string     `json:"note,omitempty"`
	CreatedBy string     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"` // nil = never expires
	MaxUses   int        `json:"max_uses"`             // 0 = unlimited
	Uses      int        `json:"uses"`
	Revoked   bool       `json:"revoked"`
	Source    string     `json:"source"` // InviteSource*
}

// InviteSpec describes an invitation declared in config.toml.
type InviteSpec struct {
	Code      string
	Note      string
	ExpiresAt *time.Time
	MaxUses   int
}

// AuditEntry records one admin action, stored under aud:{time}:{id}.
type AuditEntry struct {
	ID        string    `json:"id"`
	At        time.Time `json:"at"`
	ActorID   string    `json:"actor_id"`
	ActorName string    `json:"actor_name"`
	Action    string    `json:"action"`           // e.g. "invite.create"
	Target    string    `json:"target,omitempty"` // e.g. a username or invite code (never a secret)
	// PrevHash is the Hash of the entry before this one (empty for the first). Hash is the hex SHA-256 over PrevHash
	// plus the canonical JSON of this entry without Hash, so changing or removing any entry breaks every link after it.
	PrevHash string `json:"prev_hash,omitempty"`
	Hash     string `json:"hash,omitempty"`
}

// ---- Push notifications ---------------------------------------------------- //

// Push providers (PushSubscription.Provider).
const (
	// PushProviderWebPush is a browser Push API subscription (endpoint at the browser vendor push service).
	PushProviderWebPush = "webpush"
	// PushProviderUnifiedPush is an endpoint handed out by the UnifiedPush distributor of an Android device.
	PushProviderUnifiedPush = "unifiedpush"
)

// PushSubscription is where to send the wake-up for one signed-in device (one session). It never holds message
// content. The endpoint is a bearer capability (anyone holding it can push to the device), so it is never logged
// and never returned by the API.
type PushSubscription struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	Provider  string `json:"provider"`
	Endpoint  string `json:"endpoint"`
	// P256dh and Auth are the RFC 8291 key material of the device (base64url). A UnifiedPush endpoint registered
	// without keys leaves them empty and gets the wake-up unencrypted (it carries no content either way).
	P256dh string `json:"p256dh,omitempty"`
	Auth   string `json:"auth,omitempty"`
	// NotifyAllInMuted mirrors the device switch "notify for @everyone in muted chats".
	NotifyAllInMuted bool      `json:"notify_all_in_muted,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// PushVAPID is the persisted VAPID key pair of the server. The private key is sealed with the server key.
type PushVAPID struct {
	Public        string `json:"public"`
	PrivateSealed []byte `json:"private_sealed"`
}

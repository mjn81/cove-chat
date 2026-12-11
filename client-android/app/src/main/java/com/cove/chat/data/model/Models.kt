package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonElement

/** Mirrors `LoginResponse` in backend/internal/api/types.go (login also returns the Bearer token). */
@Serializable
data class AuthUser(
    val id: String,
    val username: String,
    val domain: String = "localhost",
    val status: String = "online",
    @SerialName("status_preference") val statusPreference: String = "auto",
    @SerialName("avatar_id") val avatarId: String? = null,
    @SerialName("custom_msg") val customMsg: String? = null,
    @SerialName("avatar_ids") val avatarIds: List<String>? = null,
    @SerialName("banner_color") val bannerColor: String? = null,
    @SerialName("allow_channel_adds") val allowChannelAdds: String? = null,
    @SerialName("dm_permission") val dmPermission: String? = null,
    @SerialName("friend_request_permission") val friendRequestPermission: String? = null,
    /** Whether others see "typing..." from this account; absent on servers that predate the setting (= on). */
    @SerialName("send_typing_indicators") val sendTypingIndicators: Boolean? = null,
    /** Whether this account shares read receipts ("Seen"); absent on servers that predate the setting (= on). */
    @SerialName("send_read_receipts") val sendReadReceipts: Boolean? = null,
    /** "owner" or "admin" for server administrators, empty for everyone else. UI gating only; the server enforces it. */
    @SerialName("server_role") val serverRole: String? = null,
    val token: String? = null
)

/** Mirrors `RegisterResponse`. */
@Serializable
data class RegisteredUser(
    val id: String,
    val username: String
)

/** Mirrors `UserResponse` (search results, profiles). */
@Serializable
data class UserSummary(
    val id: String,
    val username: String,
    val domain: String = "localhost",
    val status: String = "offline",
    @SerialName("avatar_id") val avatarId: String? = null,
    @SerialName("avatar_ids") val avatarIds: List<String>? = null,
    @SerialName("custom_msg") val customMsg: String? = null,
    @SerialName("banner_color") val bannerColor: String? = null,
    /** True for bot accounts (they get a BOT badge). */
    @SerialName("is_bot") val isBot: Boolean = false,
    /** True for an official bot the server vouches for (the verified badge). Only the server sets it. */
    val verified: Boolean = false,
    /** Set on a sub-bot (a bot created by another bot): the parent bot's id and username ("via @parent"). */
    @SerialName("parent_bot_id") val parentBotId: String? = null,
    @SerialName("parent_username") val parentUsername: String? = null,
    /** True for an account of another server (federation); their address is `username@domain`. */
    @SerialName("is_remote") val isRemote: Boolean = false,
    /** On a direct message or small group's member list: when this member last read the chat (only if they share it with you). */
    @SerialName("last_read_at") val lastReadAt: String? = null
)

@Serializable
data class ErrorBody(
    val error: String = "",
    /** Stable machine code (docs/api-standard.md); empty on servers that predate it. */
    val code: String = "",
    val details: kotlinx.serialization.json.JsonObject? = null
)

@Serializable
data class LoginRequest(
    val username: String,
    val password: String
)

@Serializable
data class RegisterRequest(
    val username: String,
    val password: String,
    @SerialName("invite_code") val inviteCode: String? = null,
    /** Solved sign-up proof-of-work payload (see `solveCaptcha`); null when the server does not ask for one. */
    val captcha: String? = null,
    /** Version of the privacy notice the person accepted; null when the server has no notice. */
    @SerialName("privacy_notice_version") val privacyNoticeVersion: String? = null
)

@Serializable
data class ServerVersion(
    val version: String,
    @SerialName("udp_port") val udpPort: Int = 9090,
    // Added by the API standard; every field defaults so an older server (which omits them) still parses.
    @SerialName("api_version") val apiVersion: Int = 0,
    @SerialName("min_client_version") val minClientVersion: String = "",
    val capabilities: List<String> = emptyList()
)

/** Mirrors `ChannelResponse`. A DM is a channel with 2 members and an empty name. */
@Serializable
data class Channel(
    val id: String,
    val name: String = "",
    val description: String = "",
    @SerialName("is_private") val isPrivate: Boolean = false,
    @SerialName("invite_link") val inviteLink: String? = null,
    @SerialName("creator_id") val creatorId: String = "",
    @SerialName("user_role") val userRole: Int = 0,
    val members: List<String> = emptyList(),
    @SerialName("member_names") val memberNames: Map<String, String> = emptyMap(),
    @SerialName("member_avatars") val memberAvatars: Map<String, String> = emptyMap(),
    @SerialName("member_roles") val memberRoles: Map<String, Int> = emptyMap(),
    @SerialName("member_statuses") val memberStatuses: Map<String, String> = emptyMap(),
    /** Flags the server's built-in Cove account among the members (login notices, owner announcements). */
    @SerialName("member_system") val memberSystem: Map<String, Boolean> = emptyMap(),
    /** Flags bot accounts among the members (BOT badge). */
    @SerialName("member_bots") val memberBots: Map<String, Boolean> = emptyMap(),
    /** Maps a sub-bot member's id to the username of the bot that created it ("via @parent"). */
    @SerialName("member_bot_parents") val memberBotParents: Map<String, String> = emptyMap(),
    /** Flags the verified (official) bots among the members: the verified badge goes before the BOT tag. */
    @SerialName("member_verified") val memberVerified: Map<String, Boolean> = emptyMap(),
    /** The home server of each member (federation); members left out are on this server. */
    @SerialName("member_domains") val memberDomains: Map<String, String> = emptyMap(),
    /** Flags members whose account lives on another server (the `@domain` badge). */
    @SerialName("member_remote") val memberRemote: Map<String, Boolean> = emptyMap(),
    /** The other server in a direct message with one of its users; blank for local conversations. */
    @SerialName("federated_domain") val federatedDomain: String = "",
    /** The other servers a channel kept on this server is shared with; empty otherwise. */
    @SerialName("federated_domains") val federatedDomains: List<String> = emptyList(),
    /** Group photo (a file id), empty when the group has none. */
    @SerialName("avatar_id") val avatarId: String? = null,
    @SerialName("created_at") val createdAt: String = "",
    /** The channel's own message retention: 0 = server default, -1 = forever, or 30/90/180/365 days. */
    @SerialName("retention_days") val retentionDays: Int = 0,
    /** What applies once the server default is counted; 0 = messages are kept forever. */
    @SerialName("effective_retention_days") val effectiveRetentionDays: Int = 0,
    /** Channels only: plain members may pin and unpin messages (default: only admins and the owner). */
    @SerialName("members_can_pin") val membersCanPin: Boolean = false,
    /** Slow mode: plain members may send once per this many seconds (0 = off; 10, 30, 60, 300, 900 or 3600). */
    @SerialName("slow_mode_seconds") val slowModeSeconds: Int = 0,
    /** Milliseconds the caller still has to wait before sending here (0 = now); relative to when the channel was loaded. */
    @SerialName("slow_mode_retry_ms") val slowModeRetryMs: Long = 0,
    @SerialName("unread_count") val unreadCount: Int = 0,
    /** Messages that mention you since you last read; counted even in a muted chat. */
    @SerialName("unread_mentions") val unreadMentions: Int = 0,
    /** When you last read the chat (server value); places the "new messages" divider when the chat is opened. */
    @SerialName("last_read_at") val lastReadAt: String? = null,
    /** Your own per-chat prefs: RFC3339 end of a mute (9999-12-31T23:59:59Z = always), null when not muted. */
    @SerialName("muted_until") val mutedUntil: String? = null,
    val pinned: Boolean = false,
    /** Position among your pinned chats, 1 = top; 0 when not pinned. */
    @SerialName("pin_order") val pinOrder: Int = 0,
    val archived: Boolean = false,
    @SerialName("last_message_at") val lastMessageAt: String = "",
    @SerialName("last_message_ciphertext") val lastMessageCiphertext: String? = null,
    @SerialName("last_message_nonce") val lastMessageNonce: String? = null,
    @SerialName("last_message_type") val lastMessageType: String? = null,
    @SerialName("last_message_sender_id") val lastMessageSenderId: String? = null,
    /** "saved" for your private Saved Messages chat; empty for ordinary channels and DMs (and older servers). */
    val kind: String = ""
) {
    /** Your private Saved Messages chat: one member (you), no name (the title is localized by the client). */
    val isSaved: Boolean get() = kind == "saved"

    /** Same rule as `isDirectMessage` in client-web/src/utils/channel.ts. */
    val isDirectMessage: Boolean get() = members.size == 2 && name.isBlank()

    /** A chat with the Cove system account: read-only, no calls, nobody to reply to. */
    val isSystemChat: Boolean get() = memberSystem.values.any { it }

    /** A direct message or mirrored channel that another server takes part in: no calls, Whisper or friendship. */
    val isFederated: Boolean get() = federatedDomain.isNotBlank()

    /** Same rule as `otherServers` in client-web: every other server this conversation crosses to. */
    val otherServers: List<String>
        get() = federatedDomains.ifEmpty { if (isFederated) listOf(federatedDomain) else emptyList() }

    /** The member's home server when they are on another one (federation), else null. */
    fun remoteDomainOf(userId: String): String? =
        if (memberRemote[userId] == true) memberDomains[userId]?.takeIf { it.isNotBlank() } else null

    /** Same rule as `getChannelDisplayName` in client-web/src/utils/channel.ts. */
    fun displayName(currentUserId: String?): String {
        if (isSaved) return com.cove.chat.ui.components.t("Saved Messages")
        if (isDirectMessage) {
            val other = members.firstOrNull { it != currentUserId }
            return memberNames[other] ?: other ?: "Unknown"
        }
        return name.ifBlank { "Group (${members.size})" }
    }
}

@Serializable
data class ExploreChannel(
    val id: String,
    val name: String = "",
    val description: String = "",
    @SerialName("invite_link") val inviteLink: String = "",
    @SerialName("member_count") val memberCount: Int = 0
)

@Serializable
data class CreateChannelRequest(
    val name: String,
    val description: String = "",
    val members: List<String> = emptyList(),
    @SerialName("is_private") val isPrivate: Boolean = false
)

@Serializable
data class Message(
    val id: String,
    @SerialName("channel_id") val channelId: String,
    @SerialName("sender_id") val senderId: String,
    val type: String = "text", // "text", "file", "voice", "video"
    val ciphertext: String,     // Base64-encoded AES-256-GCM ciphertext
    val nonce: String,          // Base64-encoded 12-byte IV
    val compression: String = "none",
    @SerialName("sent_at") val sentAt: String = "",
    @SerialName("edited_at") val editedAt: String? = null,
    @SerialName("reply_to_id") val replyToId: String? = null,
    /** On one of your own messages in a federated DM: "pending" | "delivered" | "failed" on the other server. */
    val delivery: String = "",
    /** Why the other server refused the message (a short code); set only when [delivery] = "failed". */
    @SerialName("delivery_error") val deliveryError: String? = null,
    /** Emoji reactions, aggregated per emoji; only history and live `reaction_update` events fill it. */
    val reactions: List<Reaction> = emptyList(),
    /** Ids of the members this message mentions by name. */
    val mentions: List<String> = emptyList(),
    @SerialName("mention_everyone") val mentionEveryone: Boolean = false,
    @SerialName("mention_here") val mentionHere: Boolean = false,
    /** Encrypted link preview (base64 of nonce || AES-GCM, see LinkPreviewPayload); only on text messages, null otherwise. */
    val preview: String? = null,
    /** Settings of a `poll` message (plaintext; the question and options are in the ciphertext). */
    val poll: com.cove.chat.polls.PollSettings? = null,
    /** Vote tally of a poll as history lists it (live `poll_update` / `poll_me` events change it); null = no votes. */
    @SerialName("poll_state") val pollState: com.cove.chat.polls.PollState? = null
)

/** Payload of the `message_delete` WebSocket event. */
@Serializable
data class MessageDeletePayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String
)

/** Payload of the `message_delivery` WebSocket event: how far one of your messages got towards the other server. */
@Serializable
data class DeliveryUpdate(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    val delivery: String,
    val error: String? = null
)

/** Payload of the `message_edit` WebSocket request. */
@Serializable
data class OutboundEditPayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    val ciphertext: String,
    val nonce: String,
    val mentions: List<String> = emptyList(),
    @SerialName("mention_everyone") val mentionEveryone: Boolean = false,
    @SerialName("mention_here") val mentionHere: Boolean = false
)

@Serializable
data class OutboundDeletePayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String
)

@Serializable
data class OutboundWSMessage(
    val type: String,
    val payload: JsonElement
)

@Serializable
data class OutboundChatMessagePayload(
    @SerialName("channel_id") val channelId: String,
    val type: String = "text",
    val ciphertext: String,
    val nonce: String,
    val compression: String = "none",
    @SerialName("reply_to_id") val replyToId: String? = null,
    val mentions: List<String> = emptyList(),
    @SerialName("mention_everyone") val mentionEveryone: Boolean = false,
    @SerialName("mention_here") val mentionHere: Boolean = false,
    /** Encrypted link preview for a text message (see LinkPreviewPayload); omitted when null. */
    val preview: String? = null,
    /** Poll settings, set only for `type = "poll"`. */
    val poll: com.cove.chat.polls.PollSettings? = null
)

// ── WebRTC SFU Signaling Models ──────────────────────────────────────────────

@Serializable
data class IceServer(
    val urls: List<String>,
    val username: String? = null,
    val credential: String? = null
)

@Serializable
data class CallJoinedPayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("ice_servers") val iceServers: List<IceServer> = emptyList(),
    @SerialName("existing_publishers") val existingPublishers: List<String> = emptyList()
)

@Serializable
data class CallOfferPayload(
    @SerialName("channel_id") val channelId: String,
    val sdp: String,
    val kind: String = "offer",
    val target: String? = null
)

@Serializable
data class CallAnswerPayload(
    @SerialName("channel_id") val channelId: String,
    val sdp: String,
    val target: String? = null
)

@Serializable
data class CallCandidatePayload(
    @SerialName("channel_id") val channelId: String,
    val candidate: String,
    @SerialName("sdp_mid") val sdpMid: String? = null,
    @SerialName("sdp_mline_index") val sdpMLineIndex: Int = 0,
    val target: String? = null
)

@Serializable
data class ChannelKeyPayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("aes_key") val aesKey: String // Base64 32-byte key
)

// ── Friends / relationships (RelationshipResponse) ───────────────────────────

@Serializable
data class Relationship(
    @SerialName("from_user_id") val fromUserId: String,
    @SerialName("to_user_id") val toUserId: String,
    val type: String = "none", // none | requested | friend | blocked
    val user: UserSummary? = null
)

@Serializable
data class RelationshipActionRequest(val action: String)

// ── Channel management ──────────────────────────────────────────────────────

@Serializable
data class UpdateChannelRequest(
    val name: String? = null,
    val description: String? = null,
    @SerialName("is_private") val isPrivate: Boolean? = null,
    /** A file id to set the group photo, or "" to remove it. */
    @SerialName("avatar_id") val avatarId: String? = null,
    /** 0 = server default, -1 = forever, or 30/90/180/365 days (owners and admins only). */
    @SerialName("retention_days") val retentionDays: Int? = null,
    /** Lets plain members pin messages in a group channel (owners and admins only). */
    @SerialName("members_can_pin") val membersCanPin: Boolean? = null,
    /** Slow mode interval in a group channel: 0 (off), 10, 30, 60, 300, 900 or 3600 (owners and admins only). */
    @SerialName("slow_mode_seconds") val slowModeSeconds: Int? = null
)

/** Result of adding members: who joined and who was refused, with the server's reason. */
@Serializable
data class AddMembersResponse(
    val added: List<String> = emptyList(),
    val skipped: List<SkippedMember> = emptyList()
)

@Serializable
data class SkippedMember(@SerialName("user_id") val userId: String = "", val reason: String = "")

@Serializable
data class AddMembersRequest(@SerialName("user_ids") val userIds: List<String>)

@Serializable
data class UpdateMemberRequest(val role: Int)

// ── Files ───────────────────────────────────────────────────────────────────

@Serializable
data class UploadedFile(
    val id: String,
    val size: Long = 0,
    val mime: String = ""
)

/**
 * JSON carried (encrypted) in a `type = "file"` message; same shape the web client builds in
 * ChatInputArea. `size` is the size of the original bytes, needed to inflate the zstd payload.
 */
@Serializable
data class FileMeta(
    @SerialName("file_id") val fileId: String,
    val name: String = "file",
    val mime: String = "application/octet-stream",
    val size: Long = 0,
    val nonce: String,
    @SerialName("thumb_ciphertext") val thumbCiphertext: String? = null,
    @SerialName("thumb_nonce") val thumbNonce: String? = null,
    @SerialName("as_document") val asDocument: Boolean? = null,
    val duration: Int? = null,
    @SerialName("processing_status") val processingStatus: String? = null,
    /** A GIF picked from the GIF picker: shown as a looping animation (a first frame behind a tap under reduced motion). */
    val gif: Boolean? = null
)

/** Body of `PATCH /api/users/me`; only non-null fields are sent (backend treats them as optional). */
@Serializable
data class UpdateProfileRequest(
    val username: String? = null,
    val password: String? = null,
    @SerialName("old_password") val oldPassword: String? = null,
    @SerialName("avatar_id") val avatarId: String? = null,
    @SerialName("avatar_ids") val avatarIds: List<String>? = null,
    @SerialName("banner_color") val bannerColor: String? = null,
    @SerialName("custom_msg") val customMsg: String? = null,
    @SerialName("status_preference") val statusPreference: String? = null,
    @SerialName("allow_channel_adds") val allowChannelAdds: String? = null,
    @SerialName("dm_permission") val dmPermission: String? = null,
    @SerialName("friend_request_permission") val friendRequestPermission: String? = null,
    @SerialName("send_typing_indicators") val sendTypingIndicators: Boolean? = null,
    @SerialName("send_read_receipts") val sendReadReceipts: Boolean? = null
)

/** One signed-in device from `GET /api/sessions` (mirrors `SessionResponse`). Never carries the bearer token. */
@Serializable
data class SessionInfo(
    val id: String,
    @SerialName("device_name") val deviceName: String = "",
    @SerialName("app_name") val appName: String = "",
    val platform: String = "",
    val ip: String = "",
    val city: String = "",
    val country: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("last_active_at") val lastActiveAt: String = "",
    /** True for the session that made the request, i.e. this phone. */
    val current: Boolean = false
)

/** Public details behind an invite link (`GET /api/join/{link}`), so a card can show them before joining. */
@Serializable
data class InvitePreview(
    val id: String,
    val name: String = "",
    val description: String = "",
    @SerialName("avatar_id") val avatarId: String? = null,
    @SerialName("is_private") val isPrivate: Boolean = false,
    @SerialName("member_count") val memberCount: Int = 0,
    @SerialName("already_member") val alreadyMember: Boolean = false
)

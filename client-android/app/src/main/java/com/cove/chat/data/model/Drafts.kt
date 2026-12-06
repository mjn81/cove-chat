package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import java.time.Instant
import java.time.OffsetDateTime

/** One saved draft as the server holds it. The text is encrypted with the chat key, like a message body. */
@Serializable
data class DraftItem(
    @SerialName("channel_id") val channelId: String = "",
    val ciphertext: String = "",
    val nonce: String = "",
    @SerialName("reply_to_id") val replyToId: String? = null,
    @SerialName("updated_at") val updatedAt: String = ""
)

/** Answer of `GET /api/me/drafts`. */
@Serializable
data class DraftList(val items: List<DraftItem> = emptyList())

/** Body of `PUT /api/channels/{id}/draft`; byte fields are base64 strings. [updatedAt] is RFC 3339, set by this device. */
@Serializable
data class PutDraftRequest(
    val ciphertext: String,
    val nonce: String,
    @SerialName("reply_to_id") val replyToId: String? = null,
    @SerialName("updated_at") val updatedAt: String
)

/** Answer of the save: [applied] is false when the server already held a newer draft (then [item] is that one). */
@Serializable
data class PutDraftResult(val applied: Boolean = true, val item: DraftItem = DraftItem())

/** Payload of the `draft_update` WebSocket event (sent to the user's own connections only). */
@Serializable
data class DraftUpdate(
    val action: String,
    @SerialName("channel_id") val channelId: String,
    val item: DraftItem? = null
)

/**
 * The rules of synced drafts, free of Android so they can be unit-tested: what the user typed in a chat but has not
 * sent is kept locally at once and sent to the server, encrypted, a moment after typing stops. Drafts from the user's
 * other devices are taken unless the user is typing here.
 */
object DraftLogic {
    /** How long typing must pause before the draft is sent to the server. */
    const val SYNC_DELAY_MS = 1500L

    /** The longest preview in the chat list (characters); the row ellipsizes further by width. */
    const val PREVIEW_MAX = 80

    /**
     * Whether a draft that arrived from another device replaces the local text: never while the composer is focused
     * or a message is being edited ([busy]) or a local change has not reached the server yet ([dirty]), otherwise when
     * it is newer.
     */
    fun shouldTakeRemote(busy: Boolean, dirty: Boolean, localUpdatedAt: Long, remoteUpdatedAt: Long): Boolean =
        !busy && !dirty && remoteUpdatedAt > localUpdatedAt

    /** Whether another device's deletion (it sent the message, or emptied the box) empties the local draft. */
    fun shouldDropForRemoteDelete(busy: Boolean, dirty: Boolean): Boolean = !busy && !dirty

    /** The draft as a one-line preview: line breaks and runs of spaces collapse, long text is cut with an ellipsis. */
    fun preview(text: String?, max: Int = PREVIEW_MAX): String {
        val flat = (text ?: "").replace(Regex("\\s+"), " ").trim()
        if (flat.isEmpty()) return ""
        val cps = flat.codePointCount(0, flat.length)
        if (cps <= max) return flat
        val end = flat.offsetByCodePoints(0, max)
        return flat.substring(0, end).trimEnd() + "…"
    }

    /** What a chat row shows after "Draft:" or null when it shows the last message: someone typing takes the line first. */
    fun rowPreview(text: String?, someoneTyping: Boolean): String? =
        if (someoneTyping) null else preview(text).ifEmpty { null }

    /** RFC 3339 with millisecond precision: two edits in the same second must still be ordered. */
    fun toRfc3339(epochMillis: Long): String = Instant.ofEpochMilli(epochMillis).toString()

    fun parseMillis(s: String): Long? =
        runCatching { OffsetDateTime.parse(s).toInstant().toEpochMilli() }.getOrNull()
}

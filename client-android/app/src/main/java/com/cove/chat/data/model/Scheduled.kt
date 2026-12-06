package com.cove.chat.data.model

import kotlinx.serialization.EncodeDefault
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import java.time.Instant
import java.time.LocalTime
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.ZonedDateTime

/** One pending scheduled message as the server lists it. The body is still encrypted with the channel key. */
@Serializable
data class ScheduledItem(
    val id: String,
    @SerialName("channel_id") val channelId: String,
    val type: String = "text",
    val ciphertext: String = "",
    val nonce: String = "",
    val compression: String = "none",
    @SerialName("reply_to_id") val replyToId: String? = null,
    val mentions: List<String> = emptyList(),
    @SerialName("mention_everyone") val mentionEveryone: Boolean = false,
    @SerialName("mention_here") val mentionHere: Boolean = false,
    val preview: String? = null,
    @SerialName("send_at") val sendAt: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("updated_at") val updatedAt: String = ""
)

/** Answer of `GET /api/channels/{id}/scheduled` and `GET /api/me/scheduled`. */
@Serializable
data class ScheduledList(val items: List<ScheduledItem> = emptyList())

/** Body of `POST /api/channels/{id}/scheduled`; byte fields are base64 strings exactly like the WS `message` event. */
@OptIn(ExperimentalSerializationApi::class)
@Serializable
data class ScheduleRequest(
    @EncodeDefault val type: String = "text",
    val ciphertext: String,
    val nonce: String,
    val compression: String = "none",
    @SerialName("reply_to_id") val replyToId: String? = null,
    val mentions: List<String> = emptyList(),
    @SerialName("mention_everyone") val mentionEveryone: Boolean = false,
    @SerialName("mention_here") val mentionHere: Boolean = false,
    val preview: String? = null,
    @SerialName("send_at") val sendAt: String
)

/** Body of `PATCH /api/me/scheduled/{sid}`: only the set fields change; ciphertext and nonce go together. */
@Serializable
data class ScheduledPatch(
    val ciphertext: String? = null,
    val nonce: String? = null,
    val compression: String? = null,
    val mentions: List<String>? = null,
    @SerialName("mention_everyone") val mentionEveryone: Boolean? = null,
    @SerialName("mention_here") val mentionHere: Boolean? = null,
    val preview: String? = null,
    @SerialName("send_at") val sendAt: String? = null
)

/** Answer of `POST /api/me/scheduled/{sid}/send`. */
@Serializable
data class ScheduledSendResult(val status: String = "", @SerialName("message_id") val messageId: String = "")

/** Payload of the `scheduled_update` WebSocket event (sent to the author's devices only). */
@Serializable
data class ScheduledUpdate(
    val action: String,
    val id: String,
    @SerialName("channel_id") val channelId: String = "",
    val item: ScheduledItem? = null,
    @SerialName("message_id") val messageId: String? = null,
    val reason: String? = null
)

/** A quick time choice of the Schedule dialog. */
enum class QuickKind { InOneHour, Tonight, Tomorrow }

/** A quick choice with the moment it stands for. */
data class QuickChoice(val kind: QuickKind, val epochMillis: Long)

/** Pure scheduled-message logic, free of Android types so it is unit-tested directly. */
object ScheduledLogic {
    /** The client asks for more than the server's one minute so a time picked "now" never races the server check. */
    const val MIN_DELAY_SECONDS = 90L
    /** The server's furthest-ahead limit. */
    const val MAX_DAYS = 365L
    /** Mirrors the server's `MaxScheduledPerUser`. */
    const val MAX_PENDING = 100
    /** "Tonight" hides once it is less than this far away (it would be too close to schedule). */
    private const val TONIGHT_MARGIN_MINUTES = 5L

    enum class TimeError { TooSoon, TooFar }

    /** Why [sendAtMillis] cannot be used, or null when it is inside the window. */
    fun validate(sendAtMillis: Long, nowMillis: Long): TimeError? = when {
        sendAtMillis < nowMillis + MIN_DELAY_SECONDS * 1000 -> TimeError.TooSoon
        sendAtMillis > nowMillis + MAX_DAYS * 24 * 3600 * 1000 -> TimeError.TooFar
        else -> null
    }

    /**
     * The quick choices for [now]: in one hour; tonight at 20:00 (left out when it is already past 20:00 minus a
     * small margin); tomorrow at 09:00.
     */
    fun quickChoices(now: ZonedDateTime): List<QuickChoice> {
        val out = ArrayList<QuickChoice>(3)
        out += QuickChoice(QuickKind.InOneHour, now.plusHours(1).toInstant().toEpochMilli())
        val tonight = now.with(LocalTime.of(20, 0))
        if (now.plusMinutes(TONIGHT_MARGIN_MINUTES).isBefore(tonight)) out += QuickChoice(QuickKind.Tonight, tonight.toInstant().toEpochMilli())
        val tomorrow = now.plusDays(1).with(LocalTime.of(9, 0))
        out += QuickChoice(QuickKind.Tomorrow, tomorrow.toInstant().toEpochMilli())
        return out
    }

    fun quickChoices(nowMillis: Long, zone: ZoneId): List<QuickChoice> = quickChoices(Instant.ofEpochMilli(nowMillis).atZone(zone))

    /** The server wants RFC 3339 in UTC, whole seconds. */
    fun toRfc3339(epochMillis: Long): String = Instant.ofEpochMilli(epochMillis).truncatedTo(java.time.temporal.ChronoUnit.SECONDS).toString()

    /** [ScheduledItem.sendAt] as epoch millis (UTC "Z" or an offset); null when it does not parse. */
    fun sendAtMillis(item: ScheduledItem): Long? = parseMillis(item.sendAt)

    internal fun parseMillis(s: String): Long? =
        runCatching { Instant.parse(s).toEpochMilli() }.getOrNull()
            ?: runCatching { OffsetDateTime.parse(s).toInstant().toEpochMilli() }.getOrNull()

    /** Pending items of [channelId], soonest first (an unparseable time sorts last). */
    fun forChannel(items: List<ScheduledItem>, channelId: String): List<ScheduledItem> =
        sorted(items.filter { it.channelId == channelId })

    /** The management sheet closes once it has shown at least one message and none is left (sent now, deleted, or sent on time). */
    fun shouldCloseSheet(hadItems: Boolean, remaining: Int): Boolean = hadItems && remaining == 0

    /** [items] soonest first; ties and unparseable times fall back to the id so the order is stable. */
    fun sorted(items: List<ScheduledItem>): List<ScheduledItem> =
        items.sortedWith(compareBy<ScheduledItem> { sendAtMillis(it) ?: Long.MAX_VALUE }.thenBy { it.id })

    /** How many items are pending in each chat. */
    fun countByChannel(items: List<ScheduledItem>): Map<String, Int> = items.groupingBy { it.channelId }.eachCount()

    /** The list after one `scheduled_update`: created/updated put the item in (replacing the same id), the rest take it out. */
    fun apply(items: List<ScheduledItem>, u: ScheduledUpdate): List<ScheduledItem> = when (u.action) {
        "created", "updated" -> u.item?.let { upsert(items, it) } ?: items
        "deleted", "sent", "dropped" -> if (items.any { it.id == u.id }) items.filterNot { it.id == u.id } else items
        else -> items
    }

    /** [items] with [item] added, or replacing the entry of the same id. */
    fun upsert(items: List<ScheduledItem>, item: ScheduledItem): List<ScheduledItem> =
        if (items.any { it.id == item.id }) items.map { if (it.id == item.id) item else it } else items + item

    /** Whether the Schedule option is offered: not in a chat shared with another server, not in a system chat, not while editing, text only. */
    fun available(channel: Channel?, editing: Boolean, hasText: Boolean, textOnly: Boolean = true): Boolean =
        channel != null && channel.otherServers.isEmpty() && !channel.isSystemChat && !editing && hasText && textOnly

    /** The English text for a drop reason (translated by `t`); unknown reasons get the generic one. */
    fun dropText(reason: String?): String = when (reason) {
        "not_member" -> "A scheduled message wasn't sent: you are no longer in that chat."
        "channel_deleted" -> "A scheduled message wasn't sent: that chat was deleted."
        "key_changed" -> "A scheduled message wasn't sent: the chat's encryption key changed."
        "federated" -> "A scheduled message wasn't sent: that chat is now shared with another server."
        "not_allowed" -> "A scheduled message wasn't sent: you are no longer allowed to post there."
        "slow_mode" -> "A scheduled message wasn't sent: the chat is in slow mode and you had sent a message there too recently."
        else -> "A scheduled message couldn't be sent."
    }
}

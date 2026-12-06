package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** One pinned message as `GET /api/channels/{id}/pins` lists it (newest pinned first; the body is still encrypted). */
@Serializable
data class PinnedMessage(
    @SerialName("message_id") val messageId: String,
    @SerialName("pinned_by") val pinnedBy: String = "",
    @SerialName("pinned_at") val pinnedAt: String = "",
    val message: Message
)

/** Answer of `GET /api/channels/{id}/pins`. */
@Serializable
data class PinList(val items: List<PinnedMessage> = emptyList())

/** Payload of the `pins_update` WebSocket event. */
@Serializable
data class PinsUpdate(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    val pinned: Boolean,
    @SerialName("pinned_by") val pinnedBy: String = "",
    @SerialName("pinned_at") val pinnedAt: String = "",
    @SerialName("actor_id") val actorId: String = ""
)

/** Pure pinned-message logic, free of Android types so it is unit-tested directly. */
object PinLogic {
    /** Mirrors the server's `models.MaxPinsPerChat`. */
    const val MAX_PINS = 50

    /**
     * Whether the user may pin and unpin in [channel]: in a direct message and in Saved Messages everyone; in a
     * channel admins and the owner (role >= 10), and plain members only when "members can pin" is on. A chat shared
     * with another server has no pins (the server refuses them with `pin_unsupported`).
     *
     * @param myRole the user's role in the channel (0 member, 10 admin, 20 owner).
     */
    fun canPin(channel: Channel, myRole: Int): Boolean = when {
        channel.otherServers.isNotEmpty() -> false
        channel.isSaved || channel.isDirectMessage -> true
        else -> myRole >= 10 || channel.membersCanPin
    }

    /** Whether the chat can have pins at all (it is not shared with another server): decides if the bar and the action show. */
    fun available(channel: Channel): Boolean = channel.otherServers.isEmpty()

    /**
     * The index the bar shows after a tap: the next older pin, wrapping to the newest after the oldest. The bar starts
     * on the newest pin (index 0).
     */
    fun nextIndex(current: Int, count: Int): Int = if (count <= 0) 0 else (current + 1) % count

    /** Keeps a remembered index inside the list after pins came or went. */
    fun clamp(index: Int, count: Int): Int = if (count <= 0) 0 else index.coerceIn(0, count - 1)

    /** The 1-based position and the total for the "Pinned 2/5" counter. */
    fun position(index: Int, count: Int): Pair<Int, Int> = (if (count <= 0) 0 else clamp(index, count) + 1) to count

    /** [pins] without the pin of [messageId] (a deleted message, or an unpin); the same list when it was not pinned. */
    fun without(pins: List<PinnedMessage>, messageId: String): List<PinnedMessage> =
        if (pins.any { it.messageId == messageId }) pins.filterNot { it.messageId == messageId } else pins

    /**
     * Where to draw each "X pinned a message" line: under the newest message that is not newer than the pin (a pin
     * always comes after its message, so that is the pinned message or a later one). The lines are client-drawn from
     * the pin list, not stored messages, so they vanish when the message is unpinned. A pin older than every loaded
     * message is left out (it belongs to history that is not loaded).
     *
     * @param messagesNewestFirst the loaded history, newest first.
     * @return message id to the pins drawn after it, newest pin first.
     */
    fun eventsByMessage(messagesNewestFirst: List<Message>, pins: List<PinnedMessage>): Map<String, List<PinnedMessage>> {
        if (pins.isEmpty() || messagesNewestFirst.isEmpty()) return emptyMap()
        val times = messagesNewestFirst.map { instant(it.sentAt) }
        val out = LinkedHashMap<String, MutableList<PinnedMessage>>()
        for (pin in pins.sortedByDescending { instant(it.pinnedAt) }) {
            val at = instant(pin.pinnedAt)
            val i = times.indexOfFirst { it <= at }
            if (i >= 0) out.getOrPut(messagesNewestFirst[i].id) { mutableListOf() }.add(pin)
        }
        return out
    }

    private fun instant(s: String): Long = runCatching { java.time.Instant.parse(s).toEpochMilli() }.getOrDefault(0L)

    /** One line of a text message for the bar and the list: line breaks collapsed and cut at 90 characters. */
    fun snippet(text: String): String {
        val flat = text.replace(Regex("\\s+"), " ").trim()
        return if (flat.length > 90) flat.take(89).trimEnd() + "…" else flat
    }
}

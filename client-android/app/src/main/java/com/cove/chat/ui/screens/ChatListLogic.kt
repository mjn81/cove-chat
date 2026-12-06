package com.cove.chat.ui.screens

import com.cove.chat.data.model.Channel
import java.time.OffsetDateTime

/**
 * Pure list-organisation rules of the chat list (mute, pin, archive). No Android dependencies, so they are unit tested
 * (ChatListLogicTest). Every time-dependent rule takes `now` (epoch millis) instead of reading the clock.
 */
object ChatListLogic {
    /** Most chats a person can pin (the server enforces the same cap and answers 409 pin_limit). */
    const val MAX_PINNED = 10

    /** What the server stores for "mute always". */
    const val MUTED_ALWAYS = "9999-12-31T23:59:59Z"

    private const val ALWAYS_EPOCH_MILLIS = 253_402_300_799_000L // 9999-12-31T23:59:59Z

    /** End of a mute as epoch millis, or null for no/unparseable value. */
    fun mutedUntilMillis(mutedUntil: String?): Long? {
        if (mutedUntil.isNullOrBlank()) return null
        return runCatching { OffsetDateTime.parse(mutedUntil).toInstant().toEpochMilli() }.getOrNull()
    }

    /** A mute counts only while its end lies in the future; an expired one (muted_until <= now) means unmuted. */
    fun isMuted(mutedUntil: String?, now: Long): Boolean {
        val until = mutedUntilMillis(mutedUntil) ?: return false
        return until > now
    }

    fun isMuted(ch: Channel, now: Long): Boolean = isMuted(ch.mutedUntil, now)

    /** True for the open-ended "always" mute. */
    fun isMutedAlways(mutedUntil: String?): Boolean {
        val until = mutedUntilMillis(mutedUntil) ?: return false
        return until >= ALWAYS_EPOCH_MILLIS
    }

    /** `muted_until` value (RFC3339, UTC) for a mute of [durationMillis] starting at [now]. */
    fun muteUntil(now: Long, durationMillis: Long): String = java.time.Instant.ofEpochMilli(now + durationMillis).toString()

    /**
     * The one place that decides whether a new message may notify (notification and sound). A muted chat stays quiet.
     * A future "mentions still notify while muted" rule plugs in here: [mentionsUser] bypasses the mute. Mentions are
     * not implemented yet, so callers pass false.
     */
    fun shouldNotifyForChannel(ch: Channel?, mentionsUser: Boolean = false, now: Long): Boolean {
        if (ch == null) return true
        if (mentionsUser) return true
        return !isMuted(ch, now)
    }

    private fun lastActivity(ch: Channel): String = ch.lastMessageAt.ifBlank { ch.createdAt }

    /** Chats of the main list: not archived; pinned first by pin_order (ties by id), then the rest by last message, newest first. */
    fun mainList(channels: List<Channel>): List<Channel> {
        val live = channels.filter { !it.archived }
        val pinned = live.filter { it.pinned }.sortedWith(compareBy<Channel> { if (it.pinOrder > 0) it.pinOrder else Int.MAX_VALUE }.thenBy { it.id })
        val rest = live.filter { !it.pinned }.sortedByDescending { lastActivity(it) }
        return pinned + rest
    }

    /** Archived chats, newest activity first. */
    fun archivedList(channels: List<Channel>): List<Channel> =
        channels.filter { it.archived }.sortedByDescending { lastActivity(it) }

    fun archivedCount(channels: List<Channel>): Int = channels.count { it.archived }

    /** Unread messages summed over archived chats that are not muted (the aggregate on the "Archived" row). */
    fun archivedUnread(channels: List<Channel>, now: Long): Int =
        channels.filter { it.archived && !isMuted(it, now) }.sumOf { it.unreadCount }

    fun pinnedCount(channels: List<Channel>): Int = channels.count { it.pinned && !it.archived }

    /** Whether one more chat can be pinned (cap [MAX_PINNED]). */
    fun canPin(channels: List<Channel>): Boolean = pinnedCount(channels) < MAX_PINNED

    /** Ids of the pinned chats, top first. */
    fun pinnedIds(channels: List<Channel>): List<String> =
        channels.filter { it.pinned && !it.archived }.sortedWith(compareBy<Channel> { it.pinOrder }.thenBy { it.id }).map { it.id }

    /**
     * New full pinned id order after moving [id] by [delta] places (-1 = up, +1 = down), or null when [id] is not pinned
     * or already at that edge.
     */
    fun movePinned(pinnedIds: List<String>, id: String, delta: Int): List<String>? {
        val i = pinnedIds.indexOf(id)
        if (i < 0) return null
        val j = i + delta
        if (j < 0 || j >= pinnedIds.size) return null
        val out = pinnedIds.toMutableList()
        out.removeAt(i)
        out.add(j, id)
        return out
    }

    fun canMoveUp(pinnedIds: List<String>, id: String): Boolean = movePinned(pinnedIds, id, -1) != null
    fun canMoveDown(pinnedIds: List<String>, id: String): Boolean = movePinned(pinnedIds, id, 1) != null

    /** Pin order values 1..n for [order], applied to the chats (optimistic update before the server answers). */
    fun applyPinOrder(channels: List<Channel>, order: List<String>): List<Channel> {
        val pos = order.withIndex().associate { it.value to it.index + 1 }
        return channels.map { ch -> pos[ch.id]?.let { ch.copy(pinned = true, pinOrder = it) } ?: ch }
    }
}

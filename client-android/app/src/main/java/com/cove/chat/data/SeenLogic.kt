package com.cove.chat.data

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import java.time.Instant

/**
 * Pure logic of the "New messages" divider and the "Seen" receipts (no Android dependencies, so it is unit-testable).
 * Protocol: docs/api-standard.md (`read_update` event, `last_read_at` on the channel and on member-list entries).
 * The web client (client-web/src/domains/messages/utils/seen.ts and unread-divider.ts) follows the same rules.
 */
object SeenLogic {
    /** Chats with more active members than this have no "Seen" receipts (the server enforces the same limit). */
    const val MAX_MEMBERS = 20

    /** How many names "Seen by" lists before it falls back to a count. */
    const val MAX_NAMES = 3

    /** One member who has read a message, [at] in epoch milliseconds. */
    data class Reader(val userId: String, val at: Long)

    /** [seenBy] is empty while the message is only "sent". Earliest reader first. */
    data class Info(val seenBy: List<Reader>)

    private fun millis(iso: String?): Long? = iso?.let { runCatching { Instant.parse(it).toEpochMilli() }.getOrNull() }

    /**
     * Whether "Seen" receipts exist for the chat on this device: direct messages and small groups on this server, and
     * only while the user shares their own read receipts (turning them off hides everyone else's too).
     */
    fun enabled(channel: Channel?, sendReadReceipts: Boolean): Boolean {
        if (channel == null || !sendReadReceipts || channel.isSaved) return false
        if (channel.federatedDomain.isNotBlank() || channel.federatedDomains.isNotEmpty()) return false
        return channel.members.size in 2..MAX_MEMBERS
    }

    /**
     * The sent / seen state of the user's own messages.
     *
     * @param messages newest first.
     * @param reads when each member last read the chat (user id -> ISO time); the user's own entry is ignored.
     * @return message id -> state, for the user's own messages only.
     */
    fun compute(messages: List<Message>, me: String, reads: Map<String, String>): Map<String, Info> {
        val readers = reads.entries
            .filter { it.key != me }
            .mapNotNull { (id, iso) -> millis(iso)?.let { Reader(id, it) } }
            .sortedBy { it.at }
        val out = HashMap<String, Info>()
        for (m in messages) {
            if (m.senderId != me) continue
            val sent = millis(m.sentAt)
            val seenBy = if (sent == null) emptyList() else readers.filter { it.at >= sent }
            out[m.id] = Info(seenBy)
        }
        return out
    }

    /** A member's read time only ever moves forward, so a late or repeated event cannot un-see a message. */
    fun noteRead(state: Map<String, Map<String, String>>, channelId: String, userId: String, iso: String): Map<String, Map<String, String>> {
        val chat = state[channelId] ?: emptyMap()
        val prev = chat[userId]?.let(::millis)
        val next = millis(iso) ?: return state
        if (prev != null && prev >= next) return state
        return state + (channelId to (chat + (userId to iso)))
    }

    /** Applies a loaded member list, keeping anything newer that a live event delivered while it was loading. */
    fun loadReads(state: Map<String, Map<String, String>>, channelId: String, loaded: Map<String, String>): Map<String, Map<String, String>> {
        var merged = state + (channelId to loaded)
        for ((user, iso) in state[channelId].orEmpty()) merged = noteRead(merged, channelId, user, iso)
        return merged
    }

    /** Source text of the menu row of a message nobody has seen yet (the UI translates it). */
    const val NOT_SEEN = "Not seen yet"

    /**
     * The "Seen by ..." row of the message menu in English source text (the UI translates it): the names for up to
     * [MAX_NAMES] readers, a count above that; [NOT_SEEN] for none. Names are passed in already isolated for
     * bidirectional text.
     */
    fun seenByLabel(names: List<String>): String =
        if (names.isEmpty()) NOT_SEEN
        else if (names.size <= MAX_NAMES) "Seen by ${names.joinToString(", ")}"
        else "Seen by ${names.size} people"

    /**
     * The menu row of a direct message in English source text: "Seen today at 14:32", "Seen yesterday at ..." or
     * "Seen <date> at ..."; [NOT_SEEN] while nobody has read it. [time] and [date] format in the UI language.
     */
    fun directLabel(info: Info, now: Long, zone: java.time.ZoneId, time: (java.time.ZonedDateTime) -> String, date: (java.time.LocalDate) -> String): String {
        val at = info.seenBy.firstOrNull()?.at ?: return NOT_SEEN
        val z = java.time.Instant.ofEpochMilli(at).atZone(zone)
        val today = java.time.Instant.ofEpochMilli(now).atZone(zone).toLocalDate()
        return when (z.toLocalDate()) {
            today -> "Seen today at ${time(z)}"
            today.minusDays(1) -> "Seen yesterday at ${time(z)}"
            else -> "Seen ${date(z.toLocalDate())} at ${time(z)}"
        }
    }

    // ── New messages divider ────────────────────────────────────────────────────────────────────────────────────

    /** The chat's read marker as it was when it was opened; frozen while the chat stays open. */
    data class Anchor(val channelId: String, val lastReadAt: String, val count: Int)

    /** The anchor for a chat that had unread messages and a known read marker; null otherwise. */
    fun anchor(channel: Channel?): Anchor? {
        val at = channel?.lastReadAt?.takeIf { it.isNotBlank() } ?: return null
        return if (channel.unreadCount > 0) Anchor(channel.id, at, channel.unreadCount) else null
    }

    /**
     * [id] is the oldest message from someone else sent after the read marker (null when none is loaded); [settled]
     * is false while the loaded history still ends in unread messages and older pages exist, i.e. the real first
     * unread message may be further back and more pages must be loaded first.
     */
    data class FirstUnread(val id: String?, val settled: Boolean)

    /**
     * Finds the first unread message. Own messages never count as unread (matching the server's unread count) but
     * do not end the search either.
     *
     * @param messages newest first.
     */
    fun findFirstUnread(messages: List<Message>, lastReadAt: String, me: String, hasMore: Boolean): FirstUnread {
        val read = millis(lastReadAt) ?: return FirstUnread(null, true)
        var id: String? = null
        for (m in messages) {
            val sent = millis(m.sentAt) ?: continue
            if (sent <= read) return FirstUnread(id, true)
            if (m.senderId != me) id = m.id
        }
        return FirstUnread(id, !hasMore)
    }

    /** Position of the divider's message in a newest-first list, or -1. */
    fun dividerIndex(messages: List<Message>, firstUnreadId: String?): Int =
        if (firstUnreadId == null) -1 else messages.indexOfFirst { it.id == firstUnreadId }
}

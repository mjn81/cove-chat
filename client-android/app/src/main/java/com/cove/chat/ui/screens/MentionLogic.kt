package com.cove.chat.ui.screens

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message

/** What a message's mention fields mean for the reader. */
enum class MentionKind { NONE, DIRECT, EVERYONE }

/**
 * Pure mention rules (no Android dependencies, unit tested in MentionLogicTest): which members, @everyone and @here a
 * composer text addresses, who may use @everyone / @here, and whether a message mentions the reader.
 */
object MentionLogic {
    /** Most mentioned people one message carries (the server enforces the same cap). */
    const val MAX_MENTIONS = 50

    /** In a chat with more members than this, @everyone and @here are for admins and owners only. */
    const val EVERYONE_FREE_MEMBERS = 10

    const val ROLE_ADMIN = 10

    /** Anyone may use @everyone / @here in a chat of up to 10 members (DMs included); larger chats need role >= admin. */
    fun canMentionAll(memberCount: Int, userRole: Int): Boolean =
        memberCount <= EVERYONE_FREE_MEMBERS || userRole >= ROLE_ADMIN

    fun canMentionAll(ch: Channel?): Boolean = ch != null && canMentionAll(ch.members.size, ch.userRole)

    /** Whether [m] mentions [selfId]: named, @everyone or @here, and not written by them. */
    fun kindFor(m: Message, selfId: String): MentionKind = when {
        selfId.isBlank() || m.senderId == selfId -> MentionKind.NONE
        selfId in m.mentions -> MentionKind.DIRECT
        m.mentionEveryone || m.mentionHere -> MentionKind.EVERYONE
        else -> MentionKind.NONE
    }

    fun mentionsMe(m: Message, selfId: String): Boolean = kindFor(m, selfId) != MentionKind.NONE

    /**
     * The new notification rule. A direct mention notifies even in a muted chat; @everyone / @here follow the mute unless
     * [notifyAllInMuted] is on; a message without a mention follows the mute. Own messages never notify (callers pass
     * [MentionKind.NONE] for them, see [kindFor]; they are dropped before this point).
     */
    fun mentionNotifyDecision(channel: Channel?, kind: MentionKind, notifyAllInMuted: Boolean, now: Long): Boolean = when (kind) {
        MentionKind.DIRECT -> true
        MentionKind.EVERYONE -> ChatListLogic.shouldNotifyForChannel(channel, mentionsUser = notifyAllInMuted, now = now)
        MentionKind.NONE -> ChatListLogic.shouldNotifyForChannel(channel, mentionsUser = false, now = now)
    }

    /** Lower-case names that mean the reader inside a message: their username plus everyone and here. */
    fun strongNames(username: String?): Set<String> =
        setOfNotNull(username?.takeIf { it.isNotBlank() }?.lowercase(), "everyone", "here")
}

/** What the composer text addresses, sent as `mentions`, `mention_everyone` and `mention_here`. */
object MentionExtractor {
    data class Result(val userIds: List<String>, val everyone: Boolean, val here: Boolean) {
        companion object { val NONE = Result(emptyList(), false, false) }
    }

    /**
     * Every `@username` token matching a member (case-insensitive, whole word, never [selfId]) gives that member's id,
     * once, in order of first appearance and capped at [MentionLogic.MAX_MENTIONS]. `@everyone` / `@here` set their
     * flag only when [canMentionAll]. A member literally named "everyone" or "here" still counts as a person.
     */
    fun extract(text: String, members: List<MentionMember>, selfId: String, canMentionAll: Boolean): Result {
        if (!text.contains('@')) return Result.NONE
        val byName = HashMap<String, String>()
        for (m in members) if (m.id != selfId) byName.putIfAbsent(m.username.lowercase(), m.id)
        val ids = LinkedHashSet<String>()
        var everyone = false
        var here = false
        for (match in TOKEN_FINDER.findAll(text)) {
            val name = match.groupValues[1].lowercase()
            val id = byName[name]
            if (id != null) {
                if (ids.size < MentionLogic.MAX_MENTIONS) ids.add(id)
            } else if (canMentionAll) {
                if (name == "everyone") everyone = true else if (name == "here") here = true
            }
        }
        return Result(ids.toList(), everyone, here)
    }

    /** Same `@name` token rule as the message renderer (Linkify TOKEN_RE); an `@` glued to a word (an email) is not one. */
    private val TOKEN_FINDER =Regex("""(?<![\p{L}\p{M}\p{N}_.%+-])@([\p{L}\p{M}\p{N}_]+)""")
}

/**
 * The "jump to next mention" list of one open chat: message ids of unread mentions, oldest first. [seed] takes the ids
 * the server lists newest first; [add] appends a live mention; [next] gives the id to jump to; [reached] drops it.
 * The count shown on the button is [count].
 */
class MentionCycler {
    private val ids = ArrayList<String>()
    private var cursor = 0

    val count: Int get() = ids.size

    val snapshot: List<String> get() = ids.toList()

    /** Fills the list from [newestFirst] (what `GET /mentions` answers), keeping live ones added so far; duplicates are dropped. */
    fun seed(newestFirst: List<String>) {
        val live = ids.toList() // mentions that arrived before the server's list did are newer than all of it
        ids.clear()
        cursor = 0
        for (id in newestFirst.asReversed()) if (id !in ids) ids.add(id)
        for (id in live) if (id !in ids) ids.add(id)
    }

    /** A mention that arrived while the chat is open; it goes last (newest). */
    fun add(id: String) {
        if (id !in ids) ids.add(id)
    }

    /** The id the next tap jumps to, cycling through the list; null when empty. Does not remove it. */
    fun next(): String? {
        if (ids.isEmpty()) return null
        if (cursor >= ids.size) cursor = 0
        val id = ids[cursor]
        cursor = (cursor + 1) % ids.size
        return id
    }

    /** The jump to [id] landed: it is no longer unread. */
    fun reached(id: String) {
        val i = ids.indexOf(id)
        if (i < 0) return
        ids.removeAt(i)
        if (i < cursor) cursor--
        if (cursor >= ids.size) cursor = 0
    }

    fun clear() {
        ids.clear()
        cursor = 0
    }
}

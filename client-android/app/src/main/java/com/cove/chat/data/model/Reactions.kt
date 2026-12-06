package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** One emoji on a message: how many reacted, whether you did, and the first reactors the server listed. */
@Serializable
data class Reaction(
    /** A unicode emoji, or a custom emoji as `:name:` (the form it has in message text). */
    val emoji: String,
    val count: Int = 0,
    val me: Boolean = false,
    @SerialName("user_ids") val userIds: List<String> = emptyList()
)

/** Payload of the `reaction_update` WebSocket event. */
@Serializable
data class ReactionUpdate(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    val emoji: String,
    @SerialName("user_id") val userId: String,
    val added: Boolean,
    val count: Int = 0
)

/** Payload of the `reaction_error` WebSocket event (only the requester gets it). */
@Serializable
data class ReactionError(
    @SerialName("channel_id") val channelId: String = "",
    @SerialName("message_id") val messageId: String = "",
    val emoji: String = "",
    val code: String = ""
)

/** Payload of the `reaction_add` / `reaction_remove` WebSocket requests. */
@Serializable
data class OutboundReactionPayload(
    @SerialName("channel_id") val channelId: String,
    @SerialName("message_id") val messageId: String,
    val emoji: String
)

/** Pure reaction state handling, kept free of Android types so it is unit-tested directly. */
object ReactionLogic {
    const val MAX_REACTIONS_PER_MESSAGE = 20

    /** How many reactor ids the server lists per emoji (and the most the client keeps). */
    const val MAX_LISTED_USERS = 10

    /** The quick bar offered on long-press. */
    val QUICK_EMOJI = listOf("👍", "❤️", "😂", "😮", "😢", "🙏")

    /** Applies one `reaction_update` to the reactions of a message. [me] is this account's user id. */
    fun apply(current: List<Reaction>, u: ReactionUpdate, me: String): List<Reaction> {
        val existing = current.firstOrNull { it.emoji == u.emoji }
        val base = existing ?: Reaction(u.emoji)
        val ids = if (u.added) (base.userIds.filter { it != u.userId } + u.userId).take(MAX_LISTED_USERS)
        else base.userIds.filter { it != u.userId }
        val mine = if (u.userId == me) u.added else base.me
        // The count in the event is authoritative.
        val count = maxOf(u.count, 0)
        if (count == 0) return current.filterNot { it.emoji == u.emoji }
        val next = base.copy(count = count, me = mine, userIds = ids)
        return if (existing == null) current + next else current.map { if (it.emoji == u.emoji) next else it }
    }

    /** My one reaction on the message (the server keeps one per user and message), or null. */
    fun mine(current: List<Reaction>): String? = current.firstOrNull { it.me }?.emoji

    /**
     * True when tapping [emoji] should remove my reaction (it is the one I already have), false when it should send
     * `reaction_add`, which makes the server replace whatever I had with [emoji].
     */
    fun shouldRemove(current: List<Reaction>, emoji: String): Boolean = current.any { it.emoji == emoji && it.me }

    /** The refusal a client can detect before sending, or null: a 21st distinct emoji on the message. */
    fun blockedCode(current: List<Reaction>, emoji: String): String? {
        if (shouldRemove(current, emoji)) return null
        if (current.none { it.emoji == emoji } && current.size >= MAX_REACTIONS_PER_MESSAGE) return "reaction_limit"
        return null
    }

    /** An edited message (`message_update`) carries no reactions: keep the ones already known. */
    fun keepReactions(old: Message?, updated: Message): Message =
        if (updated.reactions.isEmpty() && old != null && old.reactions.isNotEmpty()) updated.copy(reactions = old.reactions) else updated

    /**
     * Merges a freshly loaded history page into the messages shown: the server's reactions win for the messages it
     * returned, messages not on the page are kept as they are.
     */
    fun mergeHistory(shown: List<Message>, page: List<Message>): List<Message> {
        val byId = page.associateBy { it.id }
        return shown.map { m -> byId[m.id]?.let { m.copy(reactions = it.reactions) } ?: m }
    }

    /** Names to list for a chip: known reactors by display name, plus how many more reacted than the ids listed. */
    fun whoReacted(r: Reaction, nameOf: (String) -> String): Pair<List<String>, Int> {
        val names = r.userIds.map(nameOf)
        return names to (r.count - names.size).coerceAtLeast(0)
    }
}

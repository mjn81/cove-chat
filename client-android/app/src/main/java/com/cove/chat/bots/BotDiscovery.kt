package com.cove.chat.bots

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/*
 * Bot discovery: the bot profile (`GET /api/bots/{id}/profile`) and the
 * rules the screens share. Mirrors client-web `domains/bots` and the backend `BotCardResponse`. Every field has a
 * default so an older or newer server still parses.
 */

@Serializable
data class BotCardCommand(val name: String, val description: String = "")

/** What a member sees of a bot: a row of the directory and the body of the profile. */
@Serializable
data class BotCard(
    val id: String,
    val username: String,
    val name: String = "",
    val description: String = "",
    @SerialName("avatar_id") val avatarId: String? = null,
    val verified: Boolean = false,
    @SerialName("verified_source") val verifiedSource: String? = null,
    @SerialName("parent_bot_id") val parentBotId: String? = null,
    @SerialName("parent_username") val parentUsername: String? = null,
    /** "marketplace", "package" or "user". */
    val kind: String = "user",
    val listed: Boolean = false,
    val online: Boolean = false,
    val commands: List<BotCardCommand> = emptyList(),
    @SerialName("can_add_to_chat") val canAddToChat: Boolean = false,
    @SerialName("can_message") val canMessage: Boolean = true,
    val author: String = "",
    @SerialName("added_by") val addedBy: String = "",
    val version: String = "",
    val homepage: String = ""
) {
    /** The display name, or the username when the bot has none. */
    val title: String get() = name.ifBlank { username }
}

@Serializable
data class SetBotListedRequest(val listed: Boolean)

/** A profile opened by tapping a name: who to look up, and how. */
sealed interface ProfileRef {
    /** An account on this server, by username. */
    data class Local(val username: String) : ProfileRef

    /** An account on another server, `name@domain` (written `name~domain` in some places). */
    data class Remote(val name: String, val domain: String) : ProfileRef {
        val address: String get() = "$name@$domain"
    }
}

object BotDiscoveryLogic {
    /** Reads a mention or sender name as a local username or a federated address (`name@domain` or `name~domain`). */
    fun refOf(text: String): ProfileRef? {
        val t = text.trim().removePrefix("@")
        if (t.isEmpty()) return null
        val sep = t.lastIndexOfAny(charArrayOf('@', '~'))
        if (sep < 0) return ProfileRef.Local(t)
        val name = t.substring(0, sep)
        val domain = t.substring(sep + 1).lowercase()
        if (name.isEmpty() || !domain.contains('.')) return null
        return ProfileRef.Remote(name, domain)
    }

    /** One line under a bot in Explore: how many commands it has, then its description (or that it has none). */
    fun exploreSubtitle(description: String, commandCount: Int): String =
        (if (commandCount == 1) "1 command" else "$commandCount commands") + " · " + description.trim().ifBlank { "No description" }

    /** "Add to a chat" is offered only when the server allows it for this caller and they administer a group chat. */
    fun showAddToChat(card: BotCard, administeredGroups: Int): Boolean = card.canAddToChat && administeredGroups > 0
}

/** Payload of the `bot_listed` WebSocket event. */
@Serializable
data class BotListedEvent(@SerialName("user_id") val userId: String, val listed: Boolean = true)

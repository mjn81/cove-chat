package com.cove.chat.bots

/**
 * Sub-bots: bots created by another bot through the Bot API. They show the BOT badge plus a small "via @parent" label,
 * are grouped under their parent in Settings > Bots, and are deleted together with it. Pure logic, no Android types.
 */
object SubBotLogic {
    /** The "via @parent" label of a sub-bot (English source text; the UI translates it), or null for an ordinary bot. */
    fun viaLabel(parentUsername: String?): String? =
        parentUsername?.trim()?.takeIf { it.isNotEmpty() }?.let { "via @$it" }

    /** A top-level bot with the sub-bots it created. */
    data class Group(val bot: Bot, val subs: List<Bot>)

    /**
     * Groups a flat list: bots without a parent (or whose parent is not in the list) become rows and the sub-bots of a
     * listed parent are nested under it. The order of [items] is kept.
     */
    fun group(items: List<Bot>): List<Group> {
        val ids = items.map { it.id }.toSet()
        val top = items.filter { it.parentBotId.isNullOrEmpty() || it.parentBotId !in ids }
        return top.map { parent -> Group(parent, items.filter { it.parentBotId == parent.id }) }
    }

    /** How many of [items] count toward the person's own bot limit: sub-bots belong to their parent's limit. */
    fun ownCount(items: List<Bot>): Int = items.count { it.parentBotId.isNullOrEmpty() }

    /** The text of the "delete this bot" confirmation; a bot with sub-bots says how many go with it. */
    fun deleteMessage(bot: Bot): String =
        if (bot.subBotCount > 0)
            "Delete ${bot.username}? It is removed from every channel and its token stops working. Its sub-bots are deleted too (${bot.subBotCount}). Its past messages stay."
        else
            "Delete ${bot.username}? It is removed from every channel and its token stops working. Its past messages stay."
}

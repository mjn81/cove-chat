package com.cove.chat.data.model

/**
 * The position in the in-chat search results, as the Telegram-style navigator shows it ("3 of 12"). Results are newest
 * first, so index 0 is the newest hit: the up arrow goes to an older hit (a higher index), the down arrow to a newer one.
 * Pure, so it is unit tested.
 */
object SearchNavLogic {
    /** [index] kept inside the results; 0 when there are none. */
    fun clamp(index: Int, total: Int): Int = if (total <= 0) 0 else index.coerceIn(0, total - 1)

    /** Index after the up arrow (towards older messages), staying on the oldest hit. */
    fun older(index: Int, total: Int): Int = clamp(index + 1, total)

    /** Index after the down arrow (towards newer messages), staying on the newest hit. */
    fun newer(index: Int, total: Int): Int = clamp(index - 1, total)

    fun canGoOlder(index: Int, total: Int): Boolean = total > 0 && clamp(index, total) < total - 1

    fun canGoNewer(index: Int, total: Int): Boolean = total > 0 && clamp(index, total) > 0

    /** "3 of 12" (English source text; the app translates it). */
    fun label(index: Int, total: Int): String = "${clamp(index, total) + 1} of $total"

    /** What the navigator shows. */
    enum class Status { Idle, Searching, Empty, Results }

    /** [active] is whether a query or filter is set; [scanning] whether the history scan is still running. */
    fun status(active: Boolean, total: Int, scanning: Boolean): Status = when {
        !active -> Status.Idle
        total > 0 -> Status.Results
        scanning -> Status.Searching
        else -> Status.Empty
    }

    /** Index of [id] in the results, or 0 when it is gone (a changed query). */
    fun indexOfOrZero(ids: List<String>, id: String?): Int = if (id == null) 0 else ids.indexOf(id).coerceAtLeast(0)
}

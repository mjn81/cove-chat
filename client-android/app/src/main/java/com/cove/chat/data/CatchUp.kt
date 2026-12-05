package com.cove.chat.data

import com.cove.chat.data.model.Message

/**
 * Lays the newest page from the server (newest first) over the loaded messages, after the socket was down and events
 * may have been missed. Returns null when the two share no message: more was missed than one page holds, so the
 * history has to start over from that page.
 */
fun mergeLatestPage(loaded: List<Message>, latest: List<Message>): List<Message>? {
    if (latest.isEmpty()) return loaded
    val fetched = latest.mapTo(HashSet()) { it.id }
    if (loaded.isNotEmpty() && loaded.none { it.id in fetched }) return null
    // Message ids sort by time. Within the span of the page the server is right (edits, deletions); what is older
    // stays, and so is what arrived live while the page was being fetched.
    val newest = latest.first().id
    val oldest = latest.last().id
    return loaded.filter { it.id > newest } + latest + loaded.filter { it.id < oldest }
}

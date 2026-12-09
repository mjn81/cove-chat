package com.cove.chat.data.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** One decrypted message the reporter chose to share with the moderators. */
@Serializable
data class ReportLine(
    val text: String,
    @SerialName("message_id") val messageId: String? = null,
    @SerialName("sender_id") val senderId: String? = null,
    @SerialName("sent_at") val sentAt: String? = null
)

/** The decrypted text attached to a message report: the reported message and up to 5 around it (oldest first). */
@Serializable
data class ReportEvidence(
    val message: ReportLine? = null,
    val context: List<ReportLine>? = null
)

/** Body of `POST /api/reports`. */
@Serializable
data class ReportRequest(
    val kind: String,
    @SerialName("channel_id") val channelId: String? = null,
    @SerialName("message_id") val messageId: String? = null,
    @SerialName("user_id") val userId: String? = null,
    val reason: String,
    val note: String? = null,
    val evidence: ReportEvidence? = null
)

/** Answer of `POST /api/reports` (201). */
@Serializable
data class ReportResult(val status: String = "", val id: String = "")

/** Pure report logic, free of Android types so it is unit-tested directly. */
object ReportLogic {
    /** The server's note limit, in characters. */
    const val NOTE_MAX = 500
    /** Each shared text is cut to this many characters. */
    const val TEXT_MAX = 4000
    /** The server accepts at most this many context messages. */
    const val CONTEXT_MAX = 5
    /** Messages shared on each side of the reported one (before and after). */
    const val AROUND = 3

    /** A reason the reporter can pick: the server's code and the English label (translated by the UI). */
    data class Reason(val code: String, val label: String)

    val REASONS: List<Reason> = listOf(
        Reason("spam", "Spam"),
        Reason("harassment", "Harassment"),
        Reason("illegal", "Illegal content"),
        Reason("other", "Other")
    )

    val DEFAULT_REASON: String = REASONS.first().code

    fun isValidReason(code: String): Boolean = REASONS.any { it.code == code }

    /** Whether "Report" is offered on [m]: not on your own messages and not on messages of the Cove system account. */
    fun canReportMessage(m: Message, me: String, channel: Channel?): Boolean =
        m.senderId.isNotEmpty() && m.senderId != me && channel?.memberSystem?.get(m.senderId) != true

    /** Whether "Report user" is offered for [userId]: not yourself and not the system account. */
    fun canReportUser(userId: String, me: String, isSystem: Boolean): Boolean = userId.isNotEmpty() && userId != me && !isSystem

    /** The "reports stay on this server" note shows in a chat shared with another server. */
    fun showFederatedNote(channel: Channel?): Boolean = channel != null && channel.otherServers.isNotEmpty()

    /** [s] trimmed and cut to [max] characters (by code point, so no emoji is split). */
    fun clean(s: String, max: Int): String {
        val t = s.trim()
        if (t.codePointCount(0, t.length) <= max) return t
        return t.substring(0, t.offsetByCodePoints(0, max)).trim()
    }

    /** The note to send: trimmed, cut to [NOTE_MAX]; null when empty. */
    fun cleanNote(note: String): String? = clean(note, NOTE_MAX).ifEmpty { null }

    /**
     * The evidence for reporting [targetId], from the messages the chat screen holds ([newestFirst], the order the API
     * returns). [textOf] gives the decrypted text of a message, or null when it is not a text message or could not be
     * decrypted. The reported message goes in `message`; of the [AROUND] messages on each side only the readable,
     * non-empty text ones go in `context`, oldest first, and when that is more than [CONTEXT_MAX] the nearest are kept.
     * Null when the reported message itself has no readable text (nothing to share).
     */
    fun buildEvidence(newestFirst: List<Message>, targetId: String, textOf: (Message) -> String?): ReportEvidence? {
        val i = newestFirst.indexOfFirst { it.id == targetId }
        if (i < 0) return null
        val target = newestFirst[i]
        val targetText = textOf(target)?.let { clean(it, TEXT_MAX) }?.takeIf { it.isNotEmpty() } ?: return null

        // Index distance from the reported message; at the same distance the newer one is kept first.
        data class Near(val index: Int, val distance: Int, val newer: Boolean, val line: ReportLine)
        val near = ArrayList<Near>()
        for (d in 1..AROUND) {
            for (idx in listOf(i - d, i + d)) {
                val m = newestFirst.getOrNull(idx) ?: continue
                val text = textOf(m)?.let { clean(it, TEXT_MAX) }?.takeIf { it.isNotEmpty() } ?: continue
                near += Near(idx, d, idx < i, line(m, text))
            }
        }
        val kept = near.sortedWith(compareBy<Near> { it.distance }.thenByDescending { it.newer }).take(CONTEXT_MAX)
        // Oldest first = the highest list index first.
        val context = kept.sortedByDescending { it.index }.map { it.line }
        return ReportEvidence(message = line(target, targetText), context = context.ifEmpty { null })
    }

    private fun line(m: Message, text: String) = ReportLine(
        text = text,
        messageId = m.id.ifBlank { null },
        senderId = m.senderId.ifBlank { null },
        sentAt = m.sentAt.ifBlank { null }
    )

    /** The body for reporting one message. */
    fun messageRequest(channelId: String, messageId: String, reason: String, note: String, evidence: ReportEvidence?) =
        ReportRequest(kind = "message", channelId = channelId, messageId = messageId, reason = reason, note = cleanNote(note), evidence = evidence)

    /** The body for reporting a person; [channelId] is the chat the profile was opened from (optional). */
    fun userRequest(userId: String, channelId: String?, reason: String, note: String) =
        ReportRequest(kind = "user", userId = userId, channelId = channelId?.ifBlank { null }, reason = reason, note = cleanNote(note))

    /**
     * The English toast for a refused report. A duplicate (409) and the rate limit (429) have their own wording; any
     * other refusal shows the server's (already localized) [message], or a generic line when it has none.
     */
    fun errorText(status: Int, code: String?, message: String?): String = when {
        code == "report_duplicate" || status == 409 -> "You already reported this."
        code == "report_rate_limited" || status == 429 -> "You are sending too many reports. Try again later."
        !message.isNullOrBlank() -> message
        else -> "Couldn't send the report."
    }
}

/** A person named in a report (the reporter, the reported one or whoever closed it). */
@Serializable
data class ReportPerson(val id: String = "", val username: String = "")

/** One report as the moderators' queue lists it (`GET /api/admin/reports`, `GET /api/channels/{id}/reports`). */
@Serializable
data class ReportItem(
    val id: String,
    val kind: String = "message",
    val reporter: ReportPerson = ReportPerson(),
    val target: ReportPerson = ReportPerson(),
    @SerialName("channel_id") val channelId: String? = null,
    @SerialName("channel_name") val channelName: String? = null,
    @SerialName("message_id") val messageId: String? = null,
    val reason: String = "other",
    val note: String? = null,
    val evidence: ReportEvidence? = null,
    val status: String = "open",
    val action: String? = null,
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("resolved_by") val resolvedBy: ReportPerson? = null,
    @SerialName("resolved_at") val resolvedAt: String? = null
)

/** A page of a moderation queue; [openCount] is the number of open reports in all. */
@Serializable
data class ReportPage(
    val items: List<ReportItem> = emptyList(),
    @SerialName("next_cursor") val nextCursor: String? = null,
    @SerialName("open_count") val openCount: Int = 0
)

/** Body of `POST /api/reports/{id}/close`. */
@Serializable
data class ReportCloseRequest(val action: String, val note: String? = null)

/** What the moderation queue offers for a report; pure so it is unit-tested directly. */
object ReportQueueLogic {
    const val WARN_NOTE_MAX = 300

    /** Deleting needs a message report; warning needs a person who can be written to (every report has one). */
    fun canDeleteMessage(r: ReportItem): Boolean = r.kind == "message"

    /** The translation path of what a closed report was closed with. */
    fun actionLabelPath(action: String?): String = "reports.queue.actions.${action ?: "resolved"}"

    /** The warning note to send: trimmed, cut to [WARN_NOTE_MAX]; null when empty. */
    fun warnNote(note: String): String? = ReportLogic.clean(note, WARN_NOTE_MAX).ifEmpty { null }
}

package com.cove.chat.data

import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneId

/**
 * Pure helpers of the "Save to Saved Messages" action. The attribution line must be byte-for-byte what the web client
 * builds in client-web `saved-attribution.ts`: `↪ <label> <sourceLabel> · YYYY-MM-DD`.
 */
object SavedMessages {
    /** `YYYY-MM-DD` of the ORIGINAL message's sent time in [zone] (the device time zone by default), zero padded. */
    fun localDate(sentAt: String, zone: ZoneId = ZoneId.systemDefault()): String {
        val instant = runCatching { OffsetDateTime.parse(sentAt).toInstant() }.getOrNull()
            ?: runCatching { Instant.parse(sentAt) }.getOrNull()
            ?: Instant.now()
        val d = instant.atZone(zone).toLocalDate()
        return "%04d-%02d-%02d".format(d.year, d.monthValue, d.dayOfMonth)
    }

    /** The attribution line; [label] is the localized "Saved from". */
    fun header(label: String, sourceLabel: String, sentAt: String, zone: ZoneId = ZoneId.systemDefault()): String =
        "↪ $label $sourceLabel · ${localDate(sentAt, zone)}"

    /** `#name` for a named channel, the other person's username for a direct message. */
    fun sourceLabel(channelName: String, isDirectMessage: Boolean, peerName: String?): String =
        if (isDirectMessage) peerName.orEmpty() else if (channelName.isBlank()) "" else "#$channelName"

    /** What to send for one saved message: either one combined text, or a header line followed by the verbatim copy. */
    sealed interface Plan {
        /** One text message holding the header, a newline and the original text. */
        data class Combined(val text: String) : Plan

        /** A plain text message with just the header, then the copy of the original (file, voice, sticker, ...). */
        data class HeaderThenCopy(val header: String) : Plan
    }

    fun plan(type: String, header: String, originalText: String?): Plan =
        if (type == "text") Plan.Combined(header + "\n" + originalText.orEmpty()) else Plan.HeaderThenCopy(header)
}

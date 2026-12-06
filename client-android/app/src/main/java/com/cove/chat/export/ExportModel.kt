package com.cove.chat.export

import com.cove.chat.bots.BotLogic
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import com.cove.chat.emoji.StickerLogic
import com.cove.chat.polls.PollLogic
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

/*
 * Chat export (the same feature as client-web/src/domains/export): the device pages through the history, decrypts
 * locally and writes the file; the server never produces plaintext. This file is the pure model: Android-free, so the
 * serializers and the rules are unit-tested directly (ChatExportTest).
 */

enum class ExportFormat { HTML, JSON }

/** What the user picked: the day range is inclusive and in local time; null = open end. */
data class ExportOptions(
    val format: ExportFormat = ExportFormat.HTML,
    val from: LocalDate? = null,
    val to: LocalDate? = null,
    val includeAttachments: Boolean = false
)

/** Already-translated labels the HTML writer prints (the screen fills them through `t(...)`). */
data class ExportLabels(
    val exportedAt: String = "Exported",
    val range: String = "Range",
    val messages: String = "Messages",
    val edited: String = "edited",
    val replyTo: String = "Reply to",
    val pinned: String = "Pinned",
    val poll: String = "Poll",
    val pollClosed: String = "closed",
    val pollVotes: String = "Voters",
    val system: String = "system",
    val sticker: String = "Sticker",
    val invite: String = "Channel invite",
    val attachmentOmitted: String = "not included",
    val undecryptable: String = "This message could not be decrypted on this device.",
    val reactions: String = "Reactions",
    val noMessages: String = "No messages in this range.",
    val fromStart: String = "beginning",
    val untilNow: String = "now"
)

data class ExportSender(val id: String, val name: String, val username: String, val system: Boolean = false, val bot: Boolean = false)

data class ExportAttachment(
    val kind: String,
    val name: String,
    val mime: String,
    val size: Long,
    val durationSec: Int? = null,
    /** Path inside the ZIP, e.g. `files/00001_photo.jpg`; null when the bytes are not part of the export. */
    val path: String? = null,
    /** "not_requested", "size_cap" or "failed" when [path] is null. */
    val omitted: String? = null
)

data class ExportPoll(
    val question: String,
    val options: List<Pair<String, Int>>,
    val totalVoters: Int,
    val closed: Boolean,
    val multiple: Boolean,
    val anonymous: Boolean,
    val closesAt: String?
)

data class ExportReaction(val emoji: String, val count: Int, val by: List<String>)

data class ExportReply(val id: String, val sender: String? = null, val preview: String? = null)

data class ExportPin(val by: String?, val at: String)

data class ExportMessage(
    val id: String,
    val sentAt: String,
    val sentAtLocal: String,
    val day: String,
    val sender: ExportSender,
    val type: String,
    val text: String? = null,
    val editedAt: String? = null,
    val replyTo: ExportReply? = null,
    val attachment: ExportAttachment? = null,
    val poll: ExportPoll? = null,
    val sticker: Pair<String, String>? = null,
    val invite: String? = null,
    val reactions: List<ExportReaction> = emptyList(),
    val pinned: ExportPin? = null,
    val system: Boolean = false,
    val undecryptable: Boolean = false
)

data class ExportChatInfo(val id: String, val name: String, val type: String, val description: String?, val createdAt: String?)

data class ExportStats(val messages: Int = 0, val attachments: Int = 0, val attachmentBytes: Long = 0, val omittedAttachments: Int = 0)

/** Pure rules of the export. */
object ChatExportLogic {
    /** Total decrypted attachment bytes one export holds; further files are listed but left out. */
    const val MAX_ATTACHMENT_BYTES: Long = 500L * 1024 * 1024

    private val json = Json { ignoreUnknownKeys = true }

    /** The first instant of [day] in [zone]. */
    fun startOf(day: LocalDate, zone: ZoneId): Instant = day.atStartOfDay(zone).toInstant()

    /** The instant after the last moment of [day] in [zone] (exclusive upper bound). */
    fun endExclusive(day: LocalDate, zone: ZoneId): Instant = day.plusDays(1).atStartOfDay(zone).toInstant()

    /** A file name that is safe in a ZIP and on every file system: no path parts or reserved characters. */
    fun safeFileName(name: String): String {
        var n = name.replace(Regex("[\\u0000-\\u001f<>:\"/\\\\|?*\\u007f]"), "_").replace(Regex("^\\.+"), "_").trim()
        if (n.length > 80) {
            val dot = n.lastIndexOf('.')
            val ext = if (dot > 0 && n.length - dot <= 10) n.substring(dot) else ""
            n = n.take(80 - ext.length) + ext
        }
        return n.ifEmpty { "file" }
    }

    /** `Name 2026-12-06.zip` / `.html` / `.json`. */
    fun fileName(chatName: String, options: ExportOptions, today: LocalDate): String {
        val ext = if (options.includeAttachments) "zip" else if (options.format == ExportFormat.JSON) "json" else "html"
        return "${safeFileName(chatName)} $today.$ext"
    }

    fun mimeType(options: ExportOptions): String =
        if (options.includeAttachments) "application/zip" else if (options.format == ExportFormat.JSON) "application/json" else "text/html"

    /** One line of a message body for a reply reference. */
    fun preview(m: ExportMessage, max: Int = 120): String {
        var s = m.text.orEmpty()
        if (m.poll != null) s = m.poll.question
        else if (m.attachment != null) s = m.text?.takeIf { it.isNotBlank() } ?: m.attachment.name
        else if (m.sticker != null) s = m.sticker.second
        s = s.replace(Regex("\\s+"), " ").trim()
        return if (s.length > max) s.take(max - 1) + "…" else s
    }

    /** The `↪ Saved from ...` attribution first line of a forwarded or saved message, or null. */
    fun forwardHeader(text: String?): String? {
        if (text == null || !text.startsWith("↪ ")) return null
        return text.lineSequence().first().takeIf { it.length > 1 }
    }

    fun sender(channel: Channel, id: String): ExportSender {
        val name = channel.memberNames[id].orEmpty()
        val domain = channel.remoteDomainOf(id)
        return ExportSender(
            id = id,
            name = name.ifEmpty { id },
            username = if (name.isEmpty()) id else if (!domain.isNullOrEmpty()) "$name@$domain" else name,
            system = channel.memberSystem[id] == true,
            bot = channel.memberBots[id] == true
        )
    }

    /**
     * Turns a history message into its export form.
     *
     * @param text the decrypted body (`[encrypted]` / `[decryption failed]` when it could not be read).
     * @param pin pin facts for this message, if pinned.
     */
    fun toExportMessage(
        msg: Message,
        text: String,
        channel: Channel,
        pin: ExportPin?,
        zone: ZoneId,
        locale: Locale
    ): ExportMessage {
        val instant = runCatching { Instant.parse(msg.sentAt) }.getOrDefault(Instant.EPOCH)
        val local = DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM).withLocale(locale).withZone(zone).format(instant)
        val sender = sender(channel, msg.senderId)
        val undecryptable = text == "[encrypted]" || text == "[decryption failed]"
        val reactions = msg.reactions.map { r -> ExportReaction(r.emoji, r.count, r.userIds.map { sender(channel, it).name }) }
        var base = ExportMessage(
            id = msg.id,
            sentAt = instant.toString(),
            sentAtLocal = local,
            day = instant.atZone(zone).toLocalDate().toString(),
            sender = sender,
            type = msg.type,
            editedAt = msg.editedAt?.let { runCatching { Instant.parse(it).toString() }.getOrNull() },
            replyTo = msg.replyToId?.let { ExportReply(it) },
            reactions = reactions,
            pinned = pin,
            system = sender.system,
            undecryptable = undecryptable
        )
        if (undecryptable) return base
        base = when (msg.type) {
            "text" -> base.copy(text = text)
            "bot" -> base.copy(text = BotLogic.preview(text))
            "poll" -> {
                val body = PollLogic.decodeBody(text)
                if (body == null) base else base.copy(
                    poll = ExportPoll(
                        question = body.question,
                        options = body.options.mapIndexed { i, o -> o to (msg.pollState?.counts?.getOrNull(i) ?: 0) },
                        totalVoters = msg.pollState?.totalVoters ?: 0,
                        closed = msg.pollState?.closed == true,
                        multiple = msg.poll?.multiple == true,
                        anonymous = msg.poll?.anonymous == true,
                        closesAt = msg.poll?.closesAt
                    )
                )
            }
            "sticker" -> StickerLogic.parse(text)?.let { base.copy(sticker = it.packId to it.stickerId) } ?: base
            "invite" -> base.copy(invite = inviteName(text).orEmpty())
            else -> base
        }
        return base
    }

    private fun inviteName(text: String): String? =
        ((runCatching { json.parseToJsonElement(text) }.getOrNull() as? JsonObject)?.get("name") as? JsonPrimitive)?.contentOrNull

    /** Fills in the reply references from the exported messages (a reply to a message outside the range keeps only the id). */
    fun resolveReplies(messages: List<ExportMessage>): List<ExportMessage> {
        val byId = messages.associateBy { it.id }
        return messages.map { m ->
            val r = m.replyTo ?: return@map m
            val target = byId[r.id] ?: return@map m
            m.copy(replyTo = r.copy(sender = target.sender.name, preview = preview(target)))
        }
    }
}

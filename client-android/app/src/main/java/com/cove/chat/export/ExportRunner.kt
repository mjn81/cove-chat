package com.cove.chat.export

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.PageResponse
import com.cove.chat.data.remote.ApiException
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.ensureActive
import java.io.OutputStream
import java.time.Instant
import java.time.ZoneId
import java.util.Locale
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream

/** Progress report; [fraction] is an estimate in 0..1. */
data class ExportProgress(
    val phase: Phase = Phase.Messages,
    val fraction: Float = 0f,
    val stats: ExportStats = ExportStats()
) {
    enum class Phase { Messages, Attachments, Writing, Done }
}

/** The outside world of an export, injectable so the runner is a plain JVM unit test. */
class ExportDeps(
    val channel: Channel,
    val chatName: String,
    val exportedBy: String,
    val labels: ExportLabels,
    val rtl: Boolean,
    val lang: String,
    val zone: ZoneId,
    val locale: Locale,
    val now: Instant,
    /** One page of history, newest first; the cursor is the previous page's `nextCursor`, null for the first. */
    val fetchPage: suspend (cursor: String?) -> PageResponse<Message>,
    /** Decrypts a message body (`[encrypted]` / `[decryption failed]` on failure). */
    val decrypt: (Message) -> String,
    val fetchPins: suspend () -> List<Pair<String, ExportPin>>,
    /** Downloads, decrypts and inflates one attachment; null on any failure. */
    val fetchAttachment: suspend (FileMeta) -> ByteArray?,
    val parseFileMeta: (String) -> FileMeta?,
    val maxAttachmentBytes: Long = ChatExportLogic.MAX_ATTACHMENT_BYTES,
    val sleep: suspend (Long) -> Unit = { delay(it) }
)

private const val MAX_RETRIES = 6

/**
 * Exports a chat: pages through the history (newest first), keeps the messages in the day range, writes each
 * attachment into a ZIP stream as soon as it is decrypted (so memory holds text only), then writes the document
 * oldest first. Cancelling the coroutine stops it at the next step; the caller discards the partial output.
 *
 * @param out receives the file: the document itself, or a ZIP with `chat.html` / `chat.json` and `files/`.
 * @return the final numbers.
 */
suspend fun runChatExport(
    options: ExportOptions,
    deps: ExportDeps,
    out: OutputStream,
    onProgress: (ExportProgress) -> Unit = {}
): ExportStats {
    val from = options.from?.let { ChatExportLogic.startOf(it, deps.zone) }
    val toExclusive = options.to?.let { ChatExportLogic.endExclusive(it, deps.zone) }
    val createdAt = runCatching { Instant.parse(deps.channel.createdAt) }.getOrNull()
    val hi = (toExclusive ?: deps.now).toEpochMilli()

    var stats = ExportStats()
    var phase = ExportProgress.Phase.Messages
    var fraction = 0f
    fun report() = onProgress(ExportProgress(phase, fraction, stats))

    val zip = if (options.includeAttachments) ZipOutputStream(out) else null
    val pins = runCatching { deps.fetchPins().toMap() }.getOrDefault(emptyMap())

    val collected = ArrayList<ExportMessage>()
    val seen = HashSet<String>()
    val usedPaths = HashSet<String>()
    var fileSeq = 0

    suspend fun fetchPage(cursor: String?): PageResponse<Message> {
        var attempt = 0
        while (true) {
            currentCoroutineContext().ensureActive()
            try {
                return deps.fetchPage(cursor)
            } catch (e: ApiException) {
                if (e.status != 429 || attempt >= MAX_RETRIES) throw e
                deps.sleep(minOf(1000L shl attempt, 15_000L))
                attempt++
            }
        }
    }

    suspend fun withAttachment(m: ExportMessage, msg: Message, text: String, sentAt: Instant): ExportMessage {
        val meta = deps.parseFileMeta(text) ?: return m.copy(undecryptable = true)
        fun att(patch: ExportAttachment.() -> ExportAttachment) =
            m.copy(attachment = ExportAttachment(msg.type, meta.name, meta.mime, meta.size, meta.duration).patch())
        if (zip == null) return att { copy(omitted = "not_requested") }
        if (stats.attachmentBytes + meta.size > deps.maxAttachmentBytes) {
            stats = stats.copy(omittedAttachments = stats.omittedAttachments + 1)
            return att { copy(omitted = "size_cap") }
        }
        phase = ExportProgress.Phase.Attachments
        report()
        val bytes = deps.fetchAttachment(meta)
        currentCoroutineContext().ensureActive()
        phase = ExportProgress.Phase.Messages
        if (bytes == null) {
            stats = stats.copy(omittedAttachments = stats.omittedAttachments + 1)
            return att { copy(omitted = "failed") }
        }
        var path: String
        do {
            path = "files/${(++fileSeq).toString().padStart(5, '0')}_${ChatExportLogic.safeFileName(meta.name)}"
        } while (!usedPaths.add(path))
        zip.putNextEntry(ZipEntry(path).apply { time = sentAt.toEpochMilli() })
        zip.write(bytes)
        zip.closeEntry()
        stats = stats.copy(attachments = stats.attachments + 1, attachmentBytes = stats.attachmentBytes + bytes.size)
        return att { copy(path = path, size = if (meta.size > 0) meta.size else bytes.size.toLong()) }
    }

    var cursor: String? = null
    var reachedStart = false
    while (true) {
        val page = fetchPage(cursor)
        for (msg in page.items) {
            currentCoroutineContext().ensureActive()
            if (!seen.add(msg.id)) continue
            val sent = runCatching { Instant.parse(msg.sentAt) }.getOrDefault(Instant.EPOCH)
            if (toExclusive != null && !sent.isBefore(toExclusive)) { seen.remove(msg.id); continue }
            if (from != null && sent.isBefore(from)) { reachedStart = true; break } // newest first: the rest is older still
            val text = deps.decrypt(msg)
            var em = ChatExportLogic.toExportMessage(msg, text, deps.channel, pins[msg.id], deps.zone, deps.locale)
            if ((msg.type == "file" || msg.type == "voice" || msg.type == "video") && !em.undecryptable) {
                em = withAttachment(em, msg, text, sent)
            }
            collected.add(em)
            stats = stats.copy(messages = stats.messages + 1)
        }
        val oldest = page.items.lastOrNull()?.let { runCatching { Instant.parse(it.sentAt).toEpochMilli() }.getOrNull() } ?: hi
        val lo = (from ?: createdAt)?.toEpochMilli()
        fraction = if (lo != null && hi > lo) ((hi - oldest).toFloat() / (hi - lo) * 0.9f).coerceIn(0f, 0.9f) else 0f
        cursor = page.nextCursor?.takeIf { it.isNotEmpty() }
        report()
        if (reachedStart || cursor == null) break
    }

    fraction = 0.9f
    phase = ExportProgress.Phase.Writing
    report()

    val ordered = ChatExportLogic.resolveReplies(collected.asReversed())
    val ctx = ExportDocContext(
        chat = ExportChatInfo(
            id = deps.channel.id,
            name = deps.chatName,
            type = if (deps.channel.isSaved) "saved" else if (deps.channel.isDirectMessage) "direct" else "channel",
            description = deps.channel.description.ifBlank { null },
            createdAt = deps.channel.createdAt.ifBlank { null }
        ),
        options = options,
        exportedAt = deps.now.toString(),
        labels = deps.labels,
        rtl = deps.rtl,
        lang = deps.lang
    )
    val writer = exportWriter(options.format)
    val sink: OutputStream = if (zip != null) { zip.putNextEntry(ZipEntry("chat.${writer.extension}").apply { time = deps.now.toEpochMilli() }); zip } else out
    fun emit(text: String) { if (text.isNotEmpty()) sink.write(text.toByteArray(Charsets.UTF_8)) }

    emit(writer.begin(ctx))
    ordered.forEachIndexed { i, m ->
        emit(writer.message(m, ctx))
        if ((i + 1) % 200 == 0) {
            currentCoroutineContext().ensureActive()
            fraction = 0.9f + 0.1f * ((i + 1).toFloat() / ordered.size)
            report()
        }
    }
    emit(writer.end(stats, ctx))
    if (zip != null) { zip.closeEntry(); zip.finish() }
    out.flush()

    phase = ExportProgress.Phase.Done
    fraction = 1f
    report()
    return stats
}

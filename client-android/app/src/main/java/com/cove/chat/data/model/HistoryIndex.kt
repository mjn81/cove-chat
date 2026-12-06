package com.cove.chat.data.model

import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.ZoneId
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import com.cove.chat.ui.components.foldForSearch

/*
 * A searchable, on-device index of one chat's history (the Android counterpart of client-web `lib/history-index.ts`).
 * Message bodies are only ever ciphertext on the server, so link lists and message search cannot be done there: this
 * pages backwards through the normal message history API, decrypts each message with the channel key and keeps just
 * what the Links tab and the search filters need. Nothing here is ever sent to the server. The result is cached in
 * `cacheDir` (wiped on sign-out) so reopening is instant and only newer messages are scanned.
 */

/** What a message "has", for the search filter; [wire] is the name stored in the cache. */
enum class HasKind(val wire: String) { Link("link"), File("file"), Media("media"), Voice("voice") }

@Serializable
data class IndexedMessage(
    val id: String,
    @SerialName("sender_id") val senderId: String,
    @SerialName("sent_at") val sentAt: String,
    val type: String,
    /** Message text, or file name plus caption; capped at [MAX_INDEX_TEXT]. */
    val text: String,
    val links: List<String> = emptyList(),
    val kinds: List<String> = emptyList()
) {
    fun has(kind: HasKind) = kind.wire in kinds
}

@Serializable
data class HistoryIndexState(
    val v: Int = 1,
    /** Newest first. */
    val entries: List<IndexedMessage> = emptyList(),
    /** Id of the newest message seen at the last scan, whatever its type: where the next scan stops. */
    @SerialName("newest_id") val newestId: String? = null,
    /** Cursor of the next older page not scanned yet; null once the start of the chat was reached. */
    @SerialName("back_cursor") val backCursor: String? = null,
    /** The start of the chat was reached. */
    val complete: Boolean = false
)

const val MAX_INDEX_TEXT = 2000
/** Messages per request: the server maximum. */
const val SCAN_PAGE_SIZE = MAX_PAGE_LIMIT
/** Pages per scan run: 10,000 messages. A further run continues from the stored cursor. */
const val SCAN_MAX_PAGES = 100

private val bodyJson = Json { ignoreUnknownKeys = true }
private val UNREADABLE = setOf("[encrypted]", "[decryption failed]")

/**
 * Turns one decrypted message into an index entry.
 *
 * @param plain its decrypted body: the text, or the JSON description of a file.
 * @return the entry, or null for message types with nothing to find (invites, stickers, bot cards).
 */
fun indexMessage(id: String, senderId: String, sentAt: String, type: String, plain: String): IndexedMessage? {
    val kinds = mutableListOf<String>()
    val text: String
    val linkSource: String
    when (type) {
        "text" -> { text = plain; linkSource = plain }
        "voice" -> { text = ""; linkSource = ""; kinds += HasKind.Voice.wire }
        "video" -> { text = ""; linkSource = ""; kinds += HasKind.Media.wire }
        "file" -> {
            val body: JsonObject? = runCatching { bodyJson.parseToJsonElement(plain).jsonObject }.getOrNull()
            fun str(key: String) = body?.get(key)?.let { runCatching { it.jsonPrimitive.contentOrNull }.getOrNull() }
            val mime = str("mime").orEmpty()
            val caption = str("caption") ?: str("text") ?: ""
            val asDocument = body?.get("as_document")?.let { runCatching { it.jsonPrimitive.booleanOrNull }.getOrNull() } == true
            text = listOf(str("name").orEmpty(), caption).filter { it.isNotEmpty() }.joinToString(" ")
            // Links count in the caption only, not in the file name.
            linkSource = caption
            kinds += when {
                !asDocument && (mime.startsWith("image/") || mime.startsWith("video/")) -> HasKind.Media.wire
                mime.startsWith("audio/") -> HasKind.Voice.wire
                else -> HasKind.File.wire
            }
        }
        else -> return null
    }
    val links = extractLinks(linkSource).map { it.url }
    if (links.isNotEmpty()) kinds += HasKind.Link.wire
    return IndexedMessage(id, senderId, sentAt, type, text.take(MAX_INDEX_TEXT), links, kinds)
}

/** Where a scan gets messages and bodies from, so it can be tested without a network or channel keys. */
interface HistorySource {
    suspend fun fetchPage(cursor: String?): PageResponse<Message>
    /** The plaintext body, or "[encrypted]" / "[decryption failed]" when it cannot be read. */
    fun decrypt(message: Message): String
}

/** Where the index is kept between runs. */
interface HistoryStore {
    fun load(): HistoryIndexState?
    fun save(state: HistoryIndexState)
}

// Newest first; ISO timestamps of one server sort as text, the id breaks ties.
private val newestFirst = Comparator<IndexedMessage> { a, b ->
    val c = b.sentAt.compareTo(a.sentAt)
    if (c != 0) c else b.id.compareTo(a.id)
}

/**
 * Brings the index up to date. First the newest pages are read until they reach a message the cache already knows
 * (so reopening only costs the new messages), then, if the start of the chat was not reached before, the older pages
 * from where the last scan stopped, up to [maxPages]. A message that cannot be decrypted (its channel key has not
 * arrived) is skipped and nothing is saved, so the next scan retries it.
 *
 * @return the up-to-date state; `complete` is false when the cap was hit or the scan was cancelled.
 */
suspend fun scanHistory(
    source: HistorySource,
    store: HistoryStore,
    maxPages: Int = SCAN_MAX_PAGES,
    isCancelled: () -> Boolean = { false },
    onProgress: (HistoryIndexState) -> Unit = {}
): HistoryIndexState {
    val cached = runCatching { store.load() }.getOrNull()?.takeIf { it.v == 1 }
    val byId = LinkedHashMap<String, IndexedMessage>()
    cached?.entries?.forEach { byId[it.id] = it }
    var newestId = cached?.newestId
    var backCursor: String? = cached?.backCursor
    var complete = cached?.complete ?: false
    fun snapshot() = HistoryIndexState(1, byId.values.sortedWith(newestFirst), newestId, backCursor, complete)
    if (cached != null) onProgress(snapshot())

    var unreadable = false
    var pages = 0

    fun ingest(items: List<Message>) {
        for (m in items) {
            if (m.id in byId) continue
            val plain = if (m.type == "text" || m.type == "file") source.decrypt(m) else ""
            if (plain in UNREADABLE) { unreadable = true; continue }
            indexMessage(m.id, m.senderId, m.sentAt, m.type, plain)?.let { byId[it.id] = it }
        }
        onProgress(snapshot())
    }

    // Phase 1: from the newest message back to what the cache already has.
    val hadCache = cached != null && (cached.newestId != null || cached.entries.isNotEmpty())
    var cursor: String? = null
    var reachedKnown = false
    var reachedStart = false
    var first = true
    while (pages < maxPages && !isCancelled()) {
        val page = source.fetchPage(cursor)
        pages++
        if (first) { first = false; page.items.firstOrNull()?.let { newestId = it.id } }
        val knownHit = hadCache && page.items.any { it.id == cached?.newestId || it.id in byId }
        ingest(page.items)
        cursor = page.nextCursor?.takeIf { it.isNotEmpty() }
        if (cursor == null) { reachedStart = true; break }
        if (knownHit) { reachedKnown = true; break }
        backCursor = cursor // only matters when nothing was cached: this is how far back we are
    }

    when {
        reachedStart -> { complete = true; backCursor = null }
        reachedKnown -> {
            // Keep the earlier backward position (or completeness), then continue where a capped scan stopped.
            backCursor = cached?.backCursor
            complete = cached?.complete ?: false
            var back = if (complete) null else backCursor
            while (back != null && pages < maxPages && !isCancelled()) {
                val page = source.fetchPage(back)
                pages++
                ingest(page.items)
                back = page.nextCursor?.takeIf { it.isNotEmpty() }
                backCursor = back
                if (back == null) complete = true
            }
        }
    }

    val result = snapshot()
    if (!unreadable && !isCancelled()) runCatching { store.save(result) }
    return result
}

/** The state without one message (it was deleted). */
fun HistoryIndexState.without(id: String) = copy(entries = entries.filter { it.id != id })

/** The state with one entry added or replaced (a live message or an edit), keeping newest-first order. */
fun HistoryIndexState.with(entry: IndexedMessage) = copy(entries = (entries.filter { it.id != entry.id } + entry).sortedWith(newestFirst))

/** The in-chat search filters. All parts combine: a message must match every one that is set. */
data class SearchFilters(
    val query: String = "",
    /** User id, or null for anyone. */
    val senderId: String? = null,
    /** First day to include, in the user's local time. */
    val from: LocalDate? = null,
    /** Last day to include (the whole day), in the user's local time. */
    val to: LocalDate? = null,
    val has: HasKind? = null
) {
    /** Whether anything is set, i.e. whether the results list should replace the plain chat view. */
    val isActive: Boolean get() = query.isNotBlank() || senderId != null || from != null || to != null || has != null

    /** Number of filters set besides the text query (for a badge on the filter button). */
    val count: Int get() = listOf(senderId != null, from != null, to != null, has != null).count { it }
}

private fun epochMillis(sentAt: String): Long? =
    runCatching { OffsetDateTime.parse(sentAt).toInstant().toEpochMilli() }.getOrNull()

/**
 * Applies the filters to an index, keeping its order (newest first). The text query is accent- and case-insensitive
 * and matches the message text and its links. A date range with `from` after `to` matches nothing.
 */
fun filterIndexed(entries: List<IndexedMessage>, f: SearchFilters, zone: ZoneId = ZoneId.systemDefault()): List<IndexedMessage> {
    val q = foldForSearch(f.query.trim())
    val from = f.from?.atStartOfDay(zone)?.toInstant()?.toEpochMilli()
    // The end is exclusive: midnight after the chosen day, computed on the calendar so DST days are 23 or 25 hours.
    val to = f.to?.plusDays(1)?.atStartOfDay(zone)?.toInstant()?.toEpochMilli()
    return entries.filter { e ->
        if (f.senderId != null && e.senderId != f.senderId) return@filter false
        if (f.has != null && !e.has(f.has)) return@filter false
        if (from != null || to != null) {
            val t = epochMillis(e.sentAt) ?: return@filter false
            if ((from != null && t < from) || (to != null && t >= to)) return@filter false
        }
        q.isEmpty() || foldForSearch(e.text + " " + e.links.joinToString(" ")).contains(q)
    }
}

/** One link of one message, for the Links tab. */
data class LinkRow(val message: IndexedMessage, val url: String, val domain: String)

/** Every link of every message, newest message first (links of one message keep their order). */
fun linkRows(entries: List<IndexedMessage>): List<LinkRow> =
    entries.flatMap { m -> m.links.map { LinkRow(m, it, domainOf(it)) } }

/** The Links tab's search: matches the domain, the url and the message text. */
fun filterLinkRows(rows: List<LinkRow>, query: String): List<LinkRow> {
    val q = foldForSearch(query.trim())
    return if (q.isEmpty()) rows else rows.filter { foldForSearch("${it.domain} ${it.url} ${it.message.text}").contains(q) }
}

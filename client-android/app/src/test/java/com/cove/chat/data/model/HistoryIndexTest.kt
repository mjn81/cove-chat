package com.cove.chat.data.model

import java.time.LocalDate
import java.time.ZoneId
import java.time.ZonedDateTime
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class HistoryIndexTest {
    private val zone = ZoneId.of("Europe/Istanbul")

    // ── building entries ────────────────────────────────────────────────────────────────────────────────────

    @Test fun textKeepsItsLinksAndIsMarkedAsHavingOne() {
        val e = indexMessage("x", "u", "2026-01-01T00:00:00Z", "text", "look: https://a.com/x.")!!
        assertEquals(listOf("https://a.com/x"), e.links)
        assertEquals(listOf("link"), e.kinds)
    }

    @Test fun filesAreClassifiedByMimeAndLinksCountInTheCaptionOnly() {
        fun file(body: String) = indexMessage("x", "u", "2026-01-01T00:00:00Z", "file", body)!!
        assertEquals(listOf("media"), file("""{"name":"a.png","mime":"image/png"}""").kinds)
        assertEquals(listOf("file"), file("""{"name":"a.png","mime":"image/png","as_document":true}""").kinds)
        assertEquals(listOf("voice"), file("""{"name":"a.mp3","mime":"audio/mpeg"}""").kinds)
        val doc = file("""{"name":"https://not-a-link.com.pdf","mime":"application/pdf","caption":"spec https://a.com"}""")
        assertEquals(listOf("file", "link"), doc.kinds)
        assertEquals(listOf("https://a.com"), doc.links)
        assertTrue(doc.text.contains("spec"))
        assertEquals(listOf("file"), file("not json").kinds)
    }

    @Test fun voiceAndVideoAreIndexedCardsAreSkipped() {
        assertEquals(listOf("voice"), indexMessage("x", "u", "t", "voice", "")!!.kinds)
        assertEquals(listOf("media"), indexMessage("x", "u", "t", "video", "")!!.kinds)
        assertNull(indexMessage("x", "u", "t", "sticker", "{}"))
        assertNull(indexMessage("x", "u", "t", "invite", "{}"))
    }

    // ── scanning ────────────────────────────────────────────────────────────────────────────────────────────

    private fun msg(n: Int, type: String = "text", body: String = "text $n") = Message(
        id = "m$n", channelId = "c1", senderId = if (n % 2 == 1) "alice" else "bob", type = type,
        ciphertext = body, nonce = "n", compression = "none",
        sentAt = java.time.Instant.parse("2026-01-01T00:00:00Z").plusSeconds(n * 60L).toString()
    )

    /** A chat of [total] messages served newest first in pages of [size]; the cursor is the next offset. */
    private class FakeChat(total: Int, private val size: Int, made: (Int) -> Message, val unreadable: Set<String> = emptySet()) : HistorySource {
        val all = (total downTo 1).map(made)
        val calls = mutableListOf<String?>()
        var decrypts = 0
        override suspend fun fetchPage(cursor: String?): PageResponse<Message> {
            calls += cursor
            val from = cursor?.toInt() ?: 0
            return PageResponse(all.drop(from).take(size), if (from + size < all.size) (from + size).toString() else null)
        }
        override fun decrypt(message: Message): String { decrypts++; return if (message.id in unreadable) "[encrypted]" else message.ciphertext }
    }

    private class MemoryStore(var stored: HistoryIndexState? = null) : HistoryStore {
        var saves = 0
        override fun load() = stored
        override fun save(state: HistoryIndexState) { stored = state; saves++ }
    }

    @Test fun readsTheWholeChatPageByPageNewestFirstAndCachesIt() = runBlocking {
        val chat = FakeChat(25, 10, { msg(it) })
        val store = MemoryStore()
        val s = scanHistory(chat, store)
        assertEquals(25, s.entries.size)
        assertEquals("m25", s.entries.first().id)
        assertEquals("m1", s.entries.last().id)
        assertTrue(s.complete)
        assertNull(s.backCursor)
        assertEquals(listOf<String?>(null, "10", "20"), chat.calls)
        assertEquals(1, store.saves)
    }

    @Test fun aSecondScanOnlyFetchesTheNewMessages() = runBlocking {
        val store = MemoryStore()
        scanHistory(FakeChat(25, 10, { msg(it) }), store)
        val grown = FakeChat(27, 10, { msg(it) })
        val s = scanHistory(grown, store)
        assertEquals(listOf<String?>(null), grown.calls) // the first page overlaps what is cached
        assertEquals(2, grown.decrypts) // m26 and m27 only
        assertEquals(listOf("m27", "m26", "m25"), s.entries.take(3).map { it.id })
        assertEquals(27, s.entries.size)
        assertTrue(s.complete)
    }

    @Test fun stopsAtThePageCapAndALaterScanContinuesFurtherBack() = runBlocking {
        val chat = FakeChat(55, 10, { msg(it) })
        val store = MemoryStore()
        val first = scanHistory(chat, store, maxPages = 2)
        assertEquals(20, first.entries.size)
        assertFalse(first.complete)
        assertEquals("20", first.backCursor)

        chat.calls.clear()
        val second = scanHistory(chat, store, maxPages = 2)
        assertEquals(listOf<String?>(null, "20"), chat.calls)
        assertEquals(30, second.entries.size)
        assertEquals("30", second.backCursor)

        var s = second
        repeat(5) { if (!s.complete) s = scanHistory(chat, store, maxPages = 2) }
        assertTrue(s.complete)
        assertEquals(55, s.entries.size)
    }

    @Test fun showsCachedEntriesFirstThenProgress() = runBlocking {
        val store = MemoryStore()
        val chat = FakeChat(15, 10, { msg(it) })
        scanHistory(chat, store)
        val seen = mutableListOf<Int>()
        scanHistory(chat, store, onProgress = { seen += it.entries.size })
        assertEquals(15, seen.first())
    }

    @Test fun doesNotSaveWhenAMessageCouldNotBeDecrypted() = runBlocking {
        val chat = FakeChat(5, 10, { msg(it) }, unreadable = setOf("m3"))
        val store = MemoryStore()
        val s = scanHistory(chat, store)
        assertEquals(listOf("m5", "m4", "m2", "m1"), s.entries.map { it.id })
        assertEquals(0, store.saves)
    }

    @Test fun stopsWhenCancelledAndSavesNothing() = runBlocking {
        val chat = FakeChat(50, 10, { msg(it) })
        val store = MemoryStore()
        val s = scanHistory(chat, store, isCancelled = { chat.calls.isNotEmpty() })
        assertEquals(10, s.entries.size)
        assertEquals(0, store.saves)
    }

    @Test fun indexesLinksOfTextAndTheKindOfMediaMessages() = runBlocking {
        val chat = FakeChat(3, 10, { n -> when (n) { 3 -> msg(3, "text", "x https://a.com/p"); 2 -> msg(2, "voice", ""); else -> msg(1, "sticker", "{}") } })
        val s = scanHistory(chat, MemoryStore())
        assertEquals(listOf("m3" to listOf("link"), "m2" to listOf("voice")), s.entries.map { it.id to it.kinds })
    }

    @Test fun appliesADeletionAndAnEditToAStoredState() {
        val b = indexMessage("b", "u", "2026-01-02T00:00:00Z", "text", "b")!!
        val a = indexMessage("a", "u", "2026-01-01T00:00:00Z", "text", "a")!!
        val state = HistoryIndexState(entries = listOf(b, a), complete = true)
        assertEquals(listOf("a"), state.without("b").entries.map { it.id })
        val edited = state.with(indexMessage("a", "u", "2026-01-01T00:00:00Z", "text", "https://new.com")!!)
        assertEquals(listOf("b", "a"), edited.entries.map { it.id })
        assertEquals(listOf("https://new.com"), edited.entries[1].links)
    }

    @Test fun theStoredStateRoundTripsThroughJson() {
        val state = HistoryIndexState(entries = listOf(indexMessage("a", "u", "2026-01-01T00:00:00Z", "text", "https://a.com")!!), newestId = "a", backCursor = "c", complete = false)
        val json = kotlinx.serialization.json.Json { ignoreUnknownKeys = true }
        assertEquals(state, json.decodeFromString(HistoryIndexState.serializer(), json.encodeToString(HistoryIndexState.serializer(), state)))
    }

    // ── filters ─────────────────────────────────────────────────────────────────────────────────────────────

    private fun at(y: Int, m: Int, d: Int, h: Int = 12) = ZonedDateTime.of(y, m, d, h, 0, 0, 0, zone).toInstant().toString()
    private fun entry(id: String, sender: String, sentAt: String, text: String, kinds: List<String> = emptyList(), links: List<String> = emptyList()) =
        IndexedMessage(id, sender, sentAt, "text", text, links, kinds)

    // Newest first.
    private val data = listOf(
        entry("5", "bob", at(2026, 3, 10), "Cağrı raporu https://docs.example.com/a", listOf("link"), listOf("https://docs.example.com/a")),
        entry("4", "alice", at(2026, 3, 9, 23), "voice", listOf("voice")),
        entry("3", "alice", at(2026, 3, 9, 0), "photo.png", listOf("media")),
        entry("2", "bob", at(2026, 3, 8), "budget.pdf", listOf("file")),
        entry("1", "alice", at(2026, 3, 1), "Hello there")
    )
    private fun ids(f: SearchFilters) = filterIndexed(data, f, zone).map { it.id }

    @Test fun noFiltersKeepEverythingInOrder() = assertEquals(listOf("5", "4", "3", "2", "1"), ids(SearchFilters()))

    @Test fun textMatchesWithoutAccentsOrCaseAndAlsoMatchesLinks() {
        assertEquals(listOf("5"), ids(SearchFilters(query = "CAGRI")))
        assertEquals(listOf("5"), ids(SearchFilters(query = "docs.example")))
        assertEquals(listOf("1"), ids(SearchFilters(query = "  hello ")))
    }

    @Test fun filtersBySenderAndByWhatTheMessageHas() {
        assertEquals(listOf("5", "2"), ids(SearchFilters(senderId = "bob")))
        assertEquals(listOf("5"), ids(SearchFilters(has = HasKind.Link)))
        assertEquals(listOf("2"), ids(SearchFilters(has = HasKind.File)))
        assertEquals(listOf("3"), ids(SearchFilters(has = HasKind.Media)))
        assertEquals(listOf("4"), ids(SearchFilters(has = HasKind.Voice)))
    }

    @Test fun dateRangeIncludesBothWholeDaysInLocalTime() {
        val nine = LocalDate.of(2026, 3, 9)
        assertEquals(listOf("4", "3"), ids(SearchFilters(from = nine, to = nine)))
        assertEquals(listOf("5", "4", "3"), ids(SearchFilters(from = nine)))
        assertEquals(listOf("2", "1"), ids(SearchFilters(to = LocalDate.of(2026, 3, 8))))
    }

    @Test fun aReversedRangeMatchesNothing() =
        assertEquals(emptyList<String>(), ids(SearchFilters(from = LocalDate.of(2026, 3, 10), to = LocalDate.of(2026, 3, 1))))

    @Test fun combinesEveryFilter() {
        assertEquals(listOf("3"), ids(SearchFilters(query = "photo", senderId = "alice", from = LocalDate.of(2026, 3, 2), has = HasKind.Media)))
        assertEquals(emptyList<String>(), ids(SearchFilters(senderId = "bob", has = HasKind.Voice)))
    }

    @Test fun reportsWhetherAnythingIsSetAndCountsTheNonTextFilters() {
        assertFalse(SearchFilters().isActive)
        assertFalse(SearchFilters(query = "  ").isActive)
        assertTrue(SearchFilters(has = HasKind.Link).isActive)
        assertEquals(2, SearchFilters(query = "x", senderId = "a", has = HasKind.File).count)
    }

    @Test fun linkRowsListOneRowPerLinkAndSearchDomainUrlAndText() {
        val entries = listOf(
            entry("9", "bob", at(2026, 3, 10), "two links", listOf("link"), listOf("https://a.com/x", "https://www.b.org")),
            entry("8", "alice", at(2026, 3, 9), "read this https://docs.example.com/guide", listOf("link"), listOf("https://docs.example.com/guide"))
        )
        val rows = linkRows(entries)
        assertEquals(listOf("9" to "a.com", "9" to "b.org", "8" to "docs.example.com"), rows.map { it.message.id to it.domain })
        assertEquals(listOf("https://www.b.org"), filterLinkRows(rows, "B.ORG").map { it.url })
        assertEquals(listOf("8"), filterLinkRows(rows, "read this").map { it.message.id })
        assertEquals(3, filterLinkRows(rows, "").size)
    }
}

package com.cove.chat.export

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.PageResponse
import com.cove.chat.data.model.Reaction
import com.cove.chat.polls.PollSettings
import com.cove.chat.polls.PollState
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Translations
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.boolean
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZoneOffset
import java.util.Locale
import java.util.zip.ZipInputStream

class ChatExportTest {
    private val zone: ZoneId = ZoneOffset.UTC
    private val now = Instant.parse("2026-12-06T10:00:00Z")

    private val channel = Channel(
        id = "c1", name = "Team <b>room</b>", createdAt = "2026-01-01T00:00:00Z",
        members = listOf("u1", "u2", "u3"),
        memberNames = mapOf("u1" to "Alice", "u2" to "<img src=x onerror=alert(1)>", "u3" to "Cove"),
        memberDomains = mapOf("u1" to "localhost", "u2" to "other.example"),
        memberRemote = mapOf("u2" to true),
        memberSystem = mapOf("u3" to true)
    )

    @After fun resetLanguage() { AppLanguage.code = "en" }

    private fun msg(id: String, sentAt: String, type: String = "text", sender: String = "u1", extra: (Message) -> Message = { it }) =
        extra(Message(id = id, channelId = "c1", senderId = sender, type = type, ciphertext = "", nonce = "", sentAt = sentAt))

    private fun deps(
        all: List<Message>,
        bodies: Map<String, String> = emptyMap(),
        pageSize: Int = 10,
        calls: MutableList<String?> = mutableListOf(),
        fetchAttachment: suspend (FileMeta) -> ByteArray? = { byteArrayOf(1, 2, 3) },
        maxBytes: Long = ChatExportLogic.MAX_ATTACHMENT_BYTES,
        fetchPage: (suspend (String?) -> PageResponse<Message>)? = null
    ) = ExportDeps(
        channel = channel, chatName = "Team <b>room</b>", exportedBy = "Alice", labels = ExportLabels(), rtl = false, lang = "en",
        zone = zone, locale = Locale.ENGLISH, now = now,
        fetchPage = fetchPage ?: { cursor ->
            calls.add(cursor)
            val start = cursor?.toInt() ?: 0
            val items = all.drop(start).take(pageSize)
            PageResponse(items, if (start + pageSize < all.size) (start + pageSize).toString() else null)
        },
        decrypt = { bodies[it.id] ?: "text of ${it.id}" },
        fetchPins = { emptyList() },
        fetchAttachment = fetchAttachment,
        parseFileMeta = { runCatching { Json { ignoreUnknownKeys = true }.decodeFromString<FileMeta>(it) }.getOrNull() },
        maxAttachmentBytes = maxBytes,
        sleep = {}
    )

    private fun fileBody(id: String, name: String, mime: String = "image/png") =
        """{"file_id":"file-$id","name":${kotlinx.serialization.json.JsonPrimitive(name)},"mime":"$mime","size":3,"nonce":"AAAA"}"""

    private fun runToBytes(options: ExportOptions, deps: ExportDeps): Pair<ByteArray, ExportStats> {
        val out = ByteArrayOutputStream()
        val stats = runBlocking { runChatExport(options, deps, out) }
        return out.toByteArray() to stats
    }

    private fun unzip(bytes: ByteArray): Map<String, ByteArray> {
        val files = linkedMapOf<String, ByteArray>()
        ZipInputStream(ByteArrayInputStream(bytes)).use { zin ->
            generateSequence { zin.nextEntry }.forEach { files[it.name] = zin.readBytes() }
        }
        return files
    }

    // ── HTML ─────────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun escapeHtmlEscapesTheFiveMarkupCharacters() {
        assertEquals("&lt;a href=&quot;x&quot; onclick=&#39;y&#39;&gt;&amp;&lt;/a&gt;", escapeHtml("<a href=\"x\" onclick='y'>&</a>"))
    }

    @Test fun userTextNeverBecomesMarkup() {
        val evil = "<script>alert(\"xss\")</script><img src=x onerror=alert(1)>"
        val all = listOf(
            msg("m3", "2026-03-03T12:00:00Z", sender = "u2") { it.copy(replyToId = "m1", reactions = listOf(Reaction("<svg onload=1>", 2, false, listOf("u2")))) },
            msg("m2", "2026-03-02T12:00:00Z", type = "poll") { it.copy(poll = PollSettings(2), pollState = PollState(listOf(2, 1), 3, true)) },
            msg("m1", "2026-03-01T12:00:00Z"),
            msg("f1", "2026-03-01T13:00:00Z", type = "file")
        )
        val bodies = mapOf(
            "m1" to evil,
            "m2" to """{"q":"<script>q</script>","o":["<b>one</b>","two"]}""",
            "f1" to fileBody("f1", "\"><script>bad()</script>.png")
        )
        val (bytes, _) = runToBytes(ExportOptions(ExportFormat.HTML, includeAttachments = true), deps(all, bodies))
        val html = String(unzip(bytes).getValue("chat.html"), Charsets.UTF_8)

        assertFalse(html.contains("<script"))
        assertFalse(html.contains("<img src=x"))
        assertFalse(html.contains("<svg"))
        assertFalse(html.contains("<b>"))
        // No tag carries an event handler attribute (quoted attribute values are inert text, so they are blanked first).
        assertFalse(Regex("<[a-z][^>]*\\son(error|load|click)=").containsMatchIn(html.replace(Regex("\"[^\"]*\""), "\"\"")))
        // The text itself is all there, as text.
        assertTrue(html.contains(escapeHtml(evil)))
        assertTrue(html.contains("&lt;b&gt;one&lt;/b&gt;"))
        assertTrue(html.contains("<title>Team &lt;b&gt;room&lt;/b&gt;</title>"))
        assertTrue(html.contains("default-src &#39;none&#39;"))
    }

    @Test fun htmlMarksEditsRepliesPinsSystemMessagesAndDays() {
        val all = listOf(
            msg("m3", "2026-03-03T12:00:00Z", sender = "u3"),
            msg("m2", "2026-03-03T09:00:00Z") { it.copy(replyToId = "m1", editedAt = "2026-03-03T10:00:00Z") },
            msg("m1", "2026-03-01T12:00:00Z")
        )
        val d = deps(all).let { base ->
            ExportDeps(
                base.channel, base.chatName, base.exportedBy, base.labels, rtl = true, lang = "ar", zone = base.zone, locale = base.locale, now = base.now,
                fetchPage = base.fetchPage, decrypt = base.decrypt,
                fetchPins = { listOf("m1" to ExportPin("Alice", "2026-03-04T00:00:00Z")) },
                fetchAttachment = base.fetchAttachment, parseFileMeta = base.parseFileMeta
            )
        }
        val (bytes, _) = runToBytes(ExportOptions(), d)
        val html = String(bytes, Charsets.UTF_8)
        assertTrue(html.contains("<html lang=\"ar\" dir=\"rtl\">"))
        assertEquals(listOf("2026-03-01", "2026-03-03"), Regex("<div class=\"day\">([^<]+)</div>").findAll(html).map { it.groupValues[1] }.toList())
        assertEquals(listOf("m-m1", "m-m2", "m-m3"), Regex("<article class=\"msg(?: system)?\" id=\"([^\"]+)\"").findAll(html).map { it.groupValues[1] }.toList())
        assertTrue(html.contains("<span class=\"badge\" title=\"2026-03-03T10:00:00Z\">edited</span>"))
        assertTrue(html.contains("<div class=\"flags\">Pinned - Alice</div>"))
        assertTrue(html.contains("<article class=\"msg system\" id=\"m-m3\">"))
        assertTrue(html.contains("<a href=\"#m-m1\">Reply to</a> Alice: text of m1"))
        assertTrue(html.contains("<div class=\"body\" dir=\"auto\">"))
    }

    // ── JSON ─────────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun jsonHasAStableShapeOldestFirst() {
        val all = listOf(
            msg("m2", "2026-03-02T12:00:00Z", sender = "u2") {
                it.copy(replyToId = "m1", editedAt = "2026-03-02T13:00:00Z", reactions = listOf(Reaction("👍", 2, true, listOf("u1", "u2"))))
            },
            msg("p1", "2026-03-01T15:00:00Z", type = "poll") {
                it.copy(poll = PollSettings(2, multiple = true, closesAt = "2026-03-05T00:00:00Z"), pollState = PollState(listOf(3, 1), 3))
            },
            msg("m1", "2026-03-01T12:00:00Z")
        )
        val bodies = mapOf("p1" to """{"q":"Lunch?","o":["Pizza","Soup"]}""")
        val d = deps(all, bodies, pageSize = 2).let { base ->
            ExportDeps(
                base.channel, base.chatName, base.exportedBy, base.labels, base.rtl, base.lang, base.zone, base.locale, base.now,
                base.fetchPage, base.decrypt, { listOf("m1" to ExportPin("<img src=x onerror=alert(1)>", "2026-03-06T00:00:00Z")) },
                base.fetchAttachment, base.parseFileMeta
            )
        }
        val (bytes, stats) = runToBytes(ExportOptions(ExportFormat.JSON), d)
        val doc = Json.parseToJsonElement(String(bytes, Charsets.UTF_8)).jsonObject

        assertEquals("cove-chat-export", doc["format"]!!.jsonPrimitive.content)
        assertEquals(1, doc["version"]!!.jsonPrimitive.int)
        assertEquals("channel", doc["chat"]!!.jsonObject["type"]!!.jsonPrimitive.content)
        assertTrue(doc["range"]!!.jsonObject["from"] is kotlinx.serialization.json.JsonNull)
        val messages = doc["messages"]!!.jsonArray.map { it.jsonObject }
        assertEquals(listOf("m1", "p1", "m2"), messages.map { it["id"]!!.jsonPrimitive.content })
        assertEquals(3, stats.messages)
        assertEquals(3, doc["stats"]!!.jsonObject["messages"]!!.jsonPrimitive.int)

        val (m1, p1, m2) = messages
        assertEquals("2026-03-01T12:00:00Z", m1["sent_at"]!!.jsonPrimitive.content)
        assertEquals("text of m1", m1["text"]!!.jsonPrimitive.content)
        assertFalse(m1["edited"]!!.jsonPrimitive.boolean)
        assertEquals("Alice", m1["sender"]!!.jsonObject["username"]!!.jsonPrimitive.content)
        assertEquals("<img src=x onerror=alert(1)>", m1["pinned"]!!.jsonObject["by"]!!.jsonPrimitive.content)
        val poll = p1["poll"]!!.jsonObject
        assertEquals("Lunch?", poll["question"]!!.jsonPrimitive.content)
        assertEquals(listOf(3, 1), poll["options"]!!.jsonArray.map { it.jsonObject["votes"]!!.jsonPrimitive.int })
        assertTrue(poll["multiple"]!!.jsonPrimitive.boolean)
        assertEquals("2026-03-05T00:00:00Z", poll["closes_at"]!!.jsonPrimitive.content)
        assertEquals("<img src=x onerror=alert(1)>@other.example", m2["sender"]!!.jsonObject["username"]!!.jsonPrimitive.content)
        assertTrue(m2["edited"]!!.jsonPrimitive.boolean)
        assertEquals("Alice", m2["reply_to"]!!.jsonObject["sender"]!!.jsonPrimitive.content)
        assertEquals("text of m1", m2["reply_to"]!!.jsonObject["preview"]!!.jsonPrimitive.content)
        assertEquals("👍", m2["reactions"]!!.jsonArray[0].jsonObject["emoji"]!!.jsonPrimitive.content)
    }

    @Test fun emptyRangeIsStillValidJson() {
        val (bytes, _) = runToBytes(ExportOptions(ExportFormat.JSON), deps(emptyList()))
        val doc = Json.parseToJsonElement(String(bytes, Charsets.UTF_8)).jsonObject
        assertEquals(0, doc["messages"]!!.jsonArray.size)
    }

    // ── Range, paging, cancel ───────────────────────────────────────────────────────────────────────────────────

    @Test fun rangeKeepsWholeLocalDaysAndStopsPagingAtTheStart() {
        val all = listOf(
            msg("a", "2026-03-05T12:00:00Z"), msg("late", "2026-03-04T23:59:59Z"), msg("b", "2026-03-03T12:00:00Z"),
            msg("early", "2026-03-02T00:00:00Z"), msg("c", "2026-03-01T23:59:59Z"), msg("d", "2026-02-20T12:00:00Z")
        )
        val calls = mutableListOf<String?>()
        val (bytes, _) = runToBytes(
            ExportOptions(ExportFormat.JSON, LocalDate.parse("2026-03-02"), LocalDate.parse("2026-03-04")),
            deps(all, pageSize = 2, calls = calls)
        )
        val ids = Json.parseToJsonElement(String(bytes)).jsonObject["messages"]!!.jsonArray.map { it.jsonObject["id"]!!.jsonPrimitive.content }
        assertEquals(listOf("early", "b", "late"), ids)
        // Page 3 (c, d) is never needed: page 2 already reached the start of the range.
        assertEquals(listOf(null, "2", "4"), calls)
    }

    @Test fun pagesThroughEverythingAndDeduplicates() {
        val all = (23 downTo 1).map { msg("m%02d".format(it), Instant.parse("2026-03-01T12:00:00Z").plusSeconds(it * 60L).toString()) }
        val calls = mutableListOf<String?>()
        val fractions = mutableListOf<Float>()
        val out = ByteArrayOutputStream()
        runBlocking { runChatExport(ExportOptions(ExportFormat.JSON), deps(all, pageSize = 10, calls = calls), out) { fractions.add(it.fraction) } }
        assertEquals(listOf(null, "10", "20"), calls)
        val ids = Json.parseToJsonElement(out.toString("UTF-8")).jsonObject["messages"]!!.jsonArray.map { it.jsonObject["id"]!!.jsonPrimitive.content }
        assertEquals(23, ids.size)
        assertEquals("m01", ids.first())
        assertEquals(1f, fractions.last(), 0f)
        assertEquals(fractions.sorted(), fractions)
    }

    @Test fun rateLimitedPageIsRetried() {
        var first = true
        val base = deps(listOf(msg("m1", "2026-03-01T12:00:00Z")))
        val d = deps(emptyList(), fetchPage = { c ->
            if (first) { first = false; throw com.cove.chat.data.remote.ApiException("slow down", 429) }
            base.fetchPage(c)
        })
        val (bytes, _) = runToBytes(ExportOptions(ExportFormat.JSON), d)
        assertEquals(1, Json.parseToJsonElement(String(bytes)).jsonObject["messages"]!!.jsonArray.size)
    }

    @Test fun cancellingStopsFetchingAndThrows() {
        val all = (40 downTo 1).map { msg("m$it", Instant.parse("2026-03-01T12:00:00Z").plusSeconds(it * 60L).toString()) }
        val calls = mutableListOf<String?>()
        val started = CompletableDeferred<Unit>()
        val gate = CompletableDeferred<Unit>()
        var cancelled = false
        runBlocking {
            val base = deps(all, pageSize = 10, calls = calls)
            val d = deps(emptyList(), fetchPage = { c ->
                if (c == "10") { started.complete(Unit); gate.await() }
                base.fetchPage(c)
            })
            val job = launch {
                try { runChatExport(ExportOptions(ExportFormat.JSON), d, ByteArrayOutputStream()) } catch (e: CancellationException) { cancelled = true; throw e }
            }
            started.await()
            job.cancel()
            gate.complete(Unit)
            job.join()
        }
        assertTrue(cancelled)
        assertEquals(listOf(null), calls) // the second page was requested through the gate, but no third one
    }

    // ── ZIP ──────────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun zipHoldsTheDocumentAndAFilesFolderLinkedRelatively() {
        val all = listOf(
            msg("v1", "2026-03-03T12:00:00Z", type = "voice"),
            msg("f2", "2026-03-02T12:00:00Z", type = "file"),
            msg("f1", "2026-03-01T12:00:00Z", type = "file")
        )
        val bodies = mapOf(
            "v1" to fileBody("v1", "voice.ogg", "audio/ogg"),
            "f2" to fileBody("f2", "report ../final.pdf", "application/pdf"),
            "f1" to fileBody("f1", "photo.png")
        )
        val (bytes, stats) = runToBytes(ExportOptions(ExportFormat.HTML, includeAttachments = true), deps(all, bodies, pageSize = 2, fetchAttachment = { byteArrayOf(*it.fileId.toByteArray()) }))
        assertEquals(3, stats.attachments)
        val files = unzip(bytes)
        assertEquals(4, files.size)
        assertTrue(files.containsKey("chat.html"))
        assertTrue(files.containsKey("files/00002_report .._final.pdf"))
        assertTrue(files.keys.none { name -> name.split('/').any { it == ".." } })
        val html = String(files.getValue("chat.html"), Charsets.UTF_8)
        val hrefs = Regex("""(?:href|src)="(files/[^"]+)"""").findAll(html).map { java.net.URLDecoder.decode(it.groupValues[1].replace("+", "%2B"), "UTF-8") }.toList()
        assertTrue(hrefs.isNotEmpty())
        hrefs.forEach { assertTrue("missing $it", files.containsKey(it)) }
        assertTrue(html.contains("<audio controls"))
        assertEquals("file-f1", String(files.entries.first { it.key.endsWith("photo.png") }.value))
    }

    @Test fun attachmentsOffKeepsAPlainDocumentAndFetchesNothing() {
        var fetched = 0
        val all = listOf(msg("f1", "2026-03-01T12:00:00Z", type = "file"))
        val (bytes, _) = runToBytes(
            ExportOptions(ExportFormat.JSON),
            deps(all, mapOf("f1" to fileBody("f1", "photo.png")), fetchAttachment = { fetched++; null })
        )
        assertEquals(0, fetched)
        val att = Json.parseToJsonElement(String(bytes)).jsonObject["messages"]!!.jsonArray[0].jsonObject["attachment"]!!.jsonObject
        assertEquals("not_requested", att["omitted"]!!.jsonPrimitive.content)
        assertNull(att["path"])
    }

    @Test fun sizeCapAndFailedDownloadsAreRecordedNotFatal() {
        val all = listOf(msg("f3", "2026-03-03T12:00:00Z", type = "file"), msg("f2", "2026-03-02T12:00:00Z", type = "file"), msg("f1", "2026-03-01T12:00:00Z", type = "file"))
        val bodies = all.associate { it.id to fileBody(it.id, "${it.id}.bin", "x/y") }
        val (bytes, stats) = runToBytes(
            ExportOptions(ExportFormat.JSON, includeAttachments = true),
            deps(all, bodies, maxBytes = 6, fetchAttachment = { if (it.fileId == "file-f2") null else byteArrayOf(1, 2, 3) })
        )
        // Newest first: f3 fits, f2 fails to download, f1 would be the 2nd file stored (3 + 3 = 6) and fits too.
        assertEquals(2, stats.attachments)
        assertEquals(1, stats.omittedAttachments)
        val doc = Json.parseToJsonElement(String(unzip(bytes).getValue("chat.json"))).jsonObject
        val byId = doc["messages"]!!.jsonArray.associate { it.jsonObject["id"]!!.jsonPrimitive.content to it.jsonObject["attachment"]!!.jsonObject }
        assertEquals("failed", byId.getValue("f2")["omitted"]!!.jsonPrimitive.content)
        assertTrue(byId.getValue("f3")["path"]!!.jsonPrimitive.content.startsWith("files/"))

        val (_, capped) = runToBytes(ExportOptions(ExportFormat.JSON, includeAttachments = true), deps(all, bodies, maxBytes = 5))
        assertEquals(1, capped.attachments)
        assertEquals(2, capped.omittedAttachments)
    }

    // ── Rules ────────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun safeFileNameStripsPathPartsAndReservedCharacters() {
        assertFalse(ChatExportLogic.safeFileName("../../etc/passwd").contains('/'))
        assertFalse(ChatExportLogic.safeFileName("../../etc/passwd").startsWith("."))
        assertEquals("a_b__c.txt", ChatExportLogic.safeFileName("a<b>:c.txt"))
        assertEquals("file", ChatExportLogic.safeFileName(""))
        assertTrue(ChatExportLogic.safeFileName("x".repeat(200) + ".png").length <= 80)
    }

    @Test fun fileNameAndMimeFollowTheOptions() {
        val day = LocalDate.parse("2026-12-06")
        assertEquals("Team 2026-12-06.zip", ChatExportLogic.fileName("Team", ExportOptions(includeAttachments = true), day))
        assertEquals("Team 2026-12-06.json", ChatExportLogic.fileName("Team", ExportOptions(ExportFormat.JSON), day))
        assertEquals("text/html", ChatExportLogic.mimeType(ExportOptions()))
        assertEquals("application/zip", ChatExportLogic.mimeType(ExportOptions(includeAttachments = true)))
    }

    // ── Translations ─────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun everyExportStringIsTranslatedInAllFourLanguages() {
        val keys = listOf(
            "Export chat", "Chat options", "Format", "HTML (readable page)", "JSON (for programs)", "Date range", "Include attachments",
            "Cancel export", "Export", "Export again", "Writing the file...", "Export finished", "Exported", "Range", "edited", "Reply to",
            "closed", "Voters", "system", "Sticker", "Channel invite", "not included", "beginning", "now",
            "Export cancelled. Nothing was saved.", "No messages in this range.", "This message could not be decrypted on this device."
        )
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { k -> assertTrue("$lang is missing \"$k\"", table[k]?.isNotBlank() == true) }
        }
    }

    @Test fun progressLinesWithNumbersAreTranslated() {
        listOf("fa", "ar", "ru", "tr").forEach { lang ->
            AppLanguage.code = lang
            listOf("Reading messages: 12", "Saving attachments: 3 (1.5 MB)", "Messages: 5, attachments: 2").forEach {
                assertNotEquals("$lang $it", it, AppLanguage.translate(it))
            }
        }
    }

    @Test fun failingTestsAreNotSilentlyIgnored() {
        try {
            runBlocking { runChatExport(ExportOptions(), deps(emptyList(), fetchPage = { throw IllegalStateException("boom") }), ByteArrayOutputStream()) }
            fail("the error must surface")
        } catch (e: IllegalStateException) {
            assertEquals("boom", e.message)
        }
    }
}

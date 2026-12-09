package com.cove.chat.data

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Translations
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant

class SeenLogicTest {
    @After fun resetLanguage() { AppLanguage.code = "en" }

    private val t0 = Instant.parse("2026-01-10T12:00:00Z").toEpochMilli()
    private fun at(min: Int): String = Instant.ofEpochMilli(t0 + min * 60_000L).toString()
    private fun msg(id: String, sender: String, min: Int) =
        Message(id = id, channelId = "c", senderId = sender, ciphertext = "", nonce = "", sentAt = at(min))
    private fun chat(n: Int, name: String = "", kind: String = "", federated: String = "", unread: Int = 0, lastRead: String? = null) =
        Channel(
            id = "c", name = name, members = List(n) { "u$it" }, federatedDomain = federated,
            kind = kind, unreadCount = unread, lastReadAt = lastRead
        )

    // Newest first: m5 (bob) ... m1 (bob); alice (me) wrote m3.
    private val list = listOf(msg("m5", "bob", 50), msg("m4", "bob", 40), msg("m3", "alice", 30), msg("m2", "bob", 20), msg("m1", "bob", 10))

    // ── enabled ────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun onForDirectMessagesAndGroupsUpToTheLimit() {
        assertTrue(SeenLogic.enabled(chat(2), true))
        assertTrue(SeenLogic.enabled(chat(SeenLogic.MAX_MEMBERS, name = "team"), true))
    }

    @Test fun offAboveTheLimitAloneInSavedAndInFederatedChats() {
        assertFalse(SeenLogic.enabled(chat(SeenLogic.MAX_MEMBERS + 1, name = "big"), true))
        assertFalse(SeenLogic.enabled(chat(1), true))
        assertFalse(SeenLogic.enabled(chat(2, kind = "saved"), true))
        assertFalse(SeenLogic.enabled(chat(2, federated = "b.example"), true))
        assertFalse(SeenLogic.enabled(null, true))
    }

    @Test fun offForSomeoneWhoTurnedReadReceiptsOff() {
        assertFalse(SeenLogic.enabled(chat(2), false))
    }

    // ── compute ────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun onlyOwnMessagesGetAnEntry() {
        assertEquals(setOf("m3"), SeenLogic.compute(list, "alice", emptyMap()).keys)
    }

    @Test fun sentUntilAMemberHasReadPastTheMessage() {
        val own = listOf(msg("m4", "alice", 40), msg("m2", "alice", 20), msg("m1", "alice", 10))
        val out = SeenLogic.compute(own, "alice", mapOf("bob" to at(15)))
        assertEquals(listOf("bob"), out.getValue("m1").seenBy.map { it.userId })
        assertTrue(out.getValue("m2").seenBy.isEmpty())
        assertTrue(out.getValue("m4").seenBy.isEmpty())
    }

    @Test fun aReadAtExactlyTheSendTimeCountsAsSeen() {
        val own = listOf(msg("m2", "alice", 20))
        assertEquals(1, SeenLogic.compute(own, "alice", mapOf("bob" to at(20))).getValue("m2").seenBy.size)
    }

    @Test fun everyOwnMessageHasItsOwnReadersEarliestFirst() {
        val own = listOf(msg("m4", "alice", 40), msg("m2", "alice", 20))
        val out = SeenLogic.compute(own, "alice", mapOf("bob" to at(45), "carol" to at(25)))
        assertEquals(listOf("bob"), out.getValue("m4").seenBy.map { it.userId })
        assertEquals(listOf("carol", "bob"), out.getValue("m2").seenBy.map { it.userId })
    }

    @Test fun theOwnEntryAndUnparseableTimesAreIgnored() {
        val own = listOf(msg("m1", "alice", 10))
        val out = SeenLogic.compute(own, "alice", mapOf("alice" to at(99), "bob" to "garbage"))
        assertTrue(out.getValue("m1").seenBy.isEmpty())
    }

    // ── read state ─────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun aReadTimeOnlyMovesForward() {
        val a = SeenLogic.noteRead(emptyMap(), "c", "bob", at(10))
        assertTrue(SeenLogic.noteRead(a, "c", "bob", at(5)) === a)
        assertEquals(at(20), SeenLogic.noteRead(a, "c", "bob", at(20))["c"]?.get("bob"))
        assertEquals(setOf("bob", "carol"), SeenLogic.noteRead(a, "c", "carol", at(1))["c"]?.keys)
    }

    @Test fun aLoadedListKeepsANewerLiveEvent() {
        val live = SeenLogic.noteRead(emptyMap(), "c", "bob", at(30))
        val merged = SeenLogic.loadReads(live, "c", mapOf("bob" to at(10), "carol" to at(5)))
        assertEquals(at(30), merged["c"]?.get("bob"))
        assertEquals(at(5), merged["c"]?.get("carol"))
    }

    // ── divider ────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun firstUnreadIsTheOldestMessageFromSomeoneElseAfterTheMarker() {
        assertEquals(SeenLogic.FirstUnread("m4", true), SeenLogic.findFirstUnread(list, at(25), "alice", false))
        assertEquals(SeenLogic.FirstUnread("m2", true), SeenLogic.findFirstUnread(list, at(15), "alice", true))
    }

    @Test fun ownMessagesNeverCountAsUnreadButDoNotEndTheSearch() {
        assertEquals(SeenLogic.FirstUnread(null, true), SeenLogic.findFirstUnread(listOf(msg("m3", "alice", 30), msg("m2", "bob", 20)), at(25), "alice", false))
        assertEquals(SeenLogic.FirstUnread("m1", true), SeenLogic.findFirstUnread(list, at(5), "alice", false))
    }

    @Test fun notSettledWhileTheLoadedHistoryIsAllUnreadAndOlderPagesExist() {
        assertEquals(SeenLogic.FirstUnread("m1", false), SeenLogic.findFirstUnread(list, at(0), "alice", true))
        assertEquals(SeenLogic.FirstUnread("m1", true), SeenLogic.findFirstUnread(list, at(0), "alice", false))
    }

    @Test fun nothingUnreadOrAnUnusableMarkerFindsNothing() {
        assertEquals(SeenLogic.FirstUnread(null, true), SeenLogic.findFirstUnread(list, at(60), "alice", true))
        assertEquals(SeenLogic.FirstUnread(null, true), SeenLogic.findFirstUnread(list, "not a date", "alice", true))
    }

    @Test fun theAnchorExistsOnlyForAChatWithUnreadMessagesAndAMarker() {
        assertEquals(SeenLogic.Anchor("c", at(1), 3), SeenLogic.anchor(chat(2, unread = 3, lastRead = at(1))))
        assertNull(SeenLogic.anchor(chat(2, unread = 0, lastRead = at(1))))
        assertNull(SeenLogic.anchor(chat(2, unread = 3)))
        assertNull(SeenLogic.anchor(null))
    }

    @Test fun dividerIndexIsThePositionInTheNewestFirstList() {
        assertEquals(1, SeenLogic.dividerIndex(list, "m4"))
        assertEquals(-1, SeenLogic.dividerIndex(list, null))
        assertEquals(-1, SeenLogic.dividerIndex(list, "nope"))
    }

    // ── text ───────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun menuLabelListsNamesForFewReadersAndACountForMany() {
        assertEquals("Seen by Alice", SeenLogic.seenByLabel(listOf("Alice")))
        assertEquals("Seen by Alice, Bob, Carol", SeenLogic.seenByLabel(listOf("Alice", "Bob", "Carol")))
        assertEquals("Seen by 5 people", SeenLogic.seenByLabel(listOf("a", "b", "c", "d", "e")))
        assertEquals("Seen by 4 people", SeenLogic.seenByLabel(listOf("a", "b", "c", "d")))
    }

    @Test fun menuLabelOfAnUnseenMessage() {
        assertEquals("Not seen yet", SeenLogic.seenByLabel(emptyList()))
        assertEquals("Not seen yet", SeenLogic.directLabel(SeenLogic.Info(emptyList()), t0, java.time.ZoneOffset.UTC, { "x" }, { "d" }))
    }

    private fun direct(readMin: Int, nowMin: Int, zone: java.time.ZoneId = java.time.ZoneOffset.UTC): String =
        SeenLogic.directLabel(
            SeenLogic.Info(listOf(SeenLogic.Reader("bob", t0 + readMin * 60_000L))), t0 + nowMin * 60_000L, zone,
            { it.format(java.time.format.DateTimeFormatter.ofPattern("HH:mm")) }, { it.toString() }
        )

    @Test fun directLabelSaysTodayYesterdayOrTheDate() {
        assertEquals("Seen today at 12:32", direct(32, 60))
        assertEquals("Seen yesterday at 12:32", direct(32, 60 + 24 * 60))
        assertEquals("Seen 2026-01-10 at 12:32", direct(32, 60 + 5 * 24 * 60))
    }

    @Test fun directLabelUsesTheDeviceTimeZoneForTheDay() {
        // 12:32 UTC is 07:32 in New York, the same day as 12:00 UTC.
        assertEquals("Seen today at 07:32", direct(32, 0, java.time.ZoneId.of("America/New_York")))
    }

    private fun tr(lang: String, s: String): String { AppLanguage.code = lang; return AppLanguage.translate(s) }

    @Test fun menuRowsAreTranslated() {
        assertEquals("هنوز دیده نشده", tr("fa", "Not seen yet"))
        assertEquals("Henüz görülmedi", tr("tr", "Not seen yet"))
        assertEquals("دیده‌شده توسط Alice، Bob", tr("fa", "Seen by Alice, Bob"))
        assertEquals("شاهدها Alice، Bob", tr("ar", "Seen by Alice, Bob"))
        assertEquals("Прочитали: Alice, Bob", tr("ru", "Seen by Alice, Bob"))
        assertEquals("امروز ساعت 02:32 PM دیده شد", tr("fa", "Seen today at 02:32 PM"))
        assertEquals("Dün 14:32'de görüldü", tr("tr", "Seen yesterday at 14:32"))
        assertEquals("Прочитано Mon, Jan 12 в 14:32", tr("ru", "Seen Mon, Jan 12 at 14:32"))
        assertEquals("دیده‌شده توسط Alice at Cafe", tr("fa", "Seen by Alice at Cafe"))
    }

    @Test fun russianPluralsOfTheDividerAndTheSeenCount() {
        assertEquals("1 новое сообщение", tr("ru", "1 new message"))
        assertEquals("3 новых сообщения", tr("ru", "3 new messages"))
        assertEquals("5 новых сообщений", tr("ru", "5 new messages"))
        assertEquals("11 новых сообщений", tr("ru", "11 new messages"))
        assertEquals("21 новое сообщение", tr("ru", "21 new messages"))
        assertEquals("Прочитали 5 человек", tr("ru", "Seen by 5 people"))
        assertEquals("Прочитали 22 человека", tr("ru", "Seen by 22 people"))
    }

    @Test fun arabicPluralsOfTheDividerAndTheSeenCount() {
        assertEquals("رسالة جديدة واحدة", tr("ar", "1 new message"))
        assertEquals("رسالتان جديدتان", tr("ar", "2 new messages"))
        assertEquals("5 رسائل جديدة", tr("ar", "5 new messages"))
        assertEquals("12 رسالة جديدة", tr("ar", "12 new messages"))
        assertEquals("شاهدها 4 أشخاص", tr("ar", "Seen by 4 people"))
    }

    @Test fun namesAndTheSwitchTranslateInEveryLanguage() {
        assertEquals("Прочитали: Alice, Bob", tr("ru", "Seen by Alice, Bob"))
        assertEquals("Alice, Bob gördü", tr("tr", "Seen by Alice, Bob"))
        assertEquals("دیده شد", tr("fa", "Seen"))
        assertEquals("تم الإرسال", tr("ar", "Sent"))
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            assertTrue(lang, Translations.table(lang)!!.containsKey("Send read receipts"))
            assertTrue(lang, Translations.table(lang)!!.containsKey("Jump to first unread message"))
        }
    }
}

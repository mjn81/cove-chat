package com.cove.chat.polls

import com.cove.chat.data.model.Message
import com.cove.chat.ui.components.AppLanguage
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant
import java.time.ZoneId
import java.time.ZoneOffset

class PollLogicTest {
    private val single = PollSettings(options = 3)
    private val multi = PollSettings(options = 4, multiple = true)
    private val publicPoll = PollSettings(options = 3)
    private val anonPoll = PollSettings(options = 3, anonymous = true)
    private val now = Instant.parse("2026-12-06T10:00:00Z").toEpochMilli()

    @After fun resetLanguage() { AppLanguage.code = "en" }

    // ── Body ────────────────────────────────────────────────────────────────

    @Test fun bodyRoundTripsQuestionAndOptions() {
        val body = PollLogic.encodeBody("Lunch? \"now\"", listOf("Pizza", "سوشی", "Ramen 🍜"))
        assertEquals(PollBody("Lunch? \"now\"", listOf("Pizza", "سوشی", "Ramen 🍜")), PollLogic.decodeBody(body))
    }

    @Test fun bodyUsesTheWireKeys() {
        val obj = Json.parseToJsonElement(PollLogic.encodeBody("Q", listOf("a", "b"))).toString()
        assertEquals("""{"q":"Q","o":["a","b"]}""", obj)
    }

    @Test fun badBodiesDecodeToNull() {
        assertNull(PollLogic.decodeBody("not json"))
        assertNull(PollLogic.decodeBody("[]"))
        assertNull(PollLogic.decodeBody("""{"o":["a","b"]}"""))
        assertNull(PollLogic.decodeBody("""{"q":"x"}"""))
        assertNull(PollLogic.decodeBody("""{"q":"x","o":["a",2]}"""))
        assertNull(PollLogic.decodeBody("""{"q":5,"o":["a","b"]}"""))
    }

    // ── Create form ─────────────────────────────────────────────────────────

    @Test fun cleanOptionsTrimsDropsBlanksAndRepeats() {
        assertEquals(listOf("a", "b"), PollLogic.cleanOptions(listOf(" a ", "", "  ", "b", "a")))
    }

    @Test fun draftNeedsAQuestionAndTwoOptions() {
        fun err(q: String, o: List<String>) = (PollLogic.buildDraft(q, o, false, false, null, now) as? PollLogic.Draft.Invalid)?.error
        assertEquals(PollLogic.DraftError.EmptyQuestion, err("  ", listOf("a", "b")))
        assertEquals(PollLogic.DraftError.TooFewOptions, err("Q", listOf("a", " ")))
        assertEquals(PollLogic.DraftError.TooFewOptions, err("Q", listOf("a", "a")))
        assertEquals(PollLogic.DraftError.TooManyOptions, err("Q", (1..11).map { "o$it" }))
    }

    @Test fun draftBuildsBodyAndSettings() {
        val closes = now + 3_600_000L
        val d = PollLogic.buildDraft(" Q ", listOf("a", "", "b", "c"), multiple = true, anonymous = true, closesAtMillis = closes, now = now)
        d as PollLogic.Draft.Ok
        assertEquals(PollBody("Q", listOf("a", "b", "c")), PollLogic.decodeBody(d.body))
        assertEquals(PollSettings(options = 3, multiple = true, anonymous = true, closesAt = "2026-12-06T11:00:00Z"), d.settings)
        // No close time: the field is left out of the JSON.
        val open = PollLogic.buildDraft("Q", listOf("a", "b"), false, false, null, now) as PollLogic.Draft.Ok
        assertNull(open.settings.closesAt)
    }

    @Test fun closeTimeMustBeFutureAndWithinAYear() {
        assertEquals(PollLogic.DraftError.CloseInPast, PollLogic.closeTimeError(now - 1, now))
        assertEquals(PollLogic.DraftError.CloseInPast, PollLogic.closeTimeError(now, now))
        assertNull(PollLogic.closeTimeError(now + 60_000, now))
        assertNull(PollLogic.closeTimeError(now + 365L * 86_400_000L, now))
        assertEquals(PollLogic.DraftError.CloseTooFar, PollLogic.closeTimeError(now + 366L * 86_400_000L, now))
        assertTrue(PollLogic.buildDraft("Q", listOf("a", "b"), false, false, now - 5, now) is PollLogic.Draft.Invalid)
    }

    @Test fun pickedDayAndTimeCombineInTheLocalZone() {
        val zone = ZoneId.of("Asia/Tehran") // UTC+3:30, no daylight saving since 2022
        val pickerDay = Instant.parse("2026-12-10T00:00:00Z").toEpochMilli()
        val at = PollLogic.combineDateTime(pickerDay, 14, 30, zone)
        assertEquals(Instant.parse("2026-12-10T11:00:00Z").toEpochMilli(), at)
        assertEquals(pickerDay, PollLogic.dayPickerMillis(at, zone))
    }

    // ── Voting ──────────────────────────────────────────────────────────────

    @Test fun singleChoiceReplacesAndRetracts() {
        assertEquals(listOf(1), PollLogic.toggle(emptyList(), 1, single))
        assertEquals(listOf(2), PollLogic.toggle(listOf(1), 2, single))
        assertEquals(emptyList<Int>(), PollLogic.toggle(listOf(2), 2, single))
    }

    @Test fun multipleChoiceToggles() {
        var sel = emptyList<Int>()
        sel = PollLogic.toggle(sel, 2, multi)
        sel = PollLogic.toggle(sel, 0, multi)
        assertEquals(listOf(0, 2), sel)
        sel = PollLogic.toggle(sel, 2, multi)
        assertEquals(listOf(0), sel)
        sel = PollLogic.toggle(sel, 0, multi)
        assertEquals(emptyList<Int>(), sel)
    }

    @Test fun selectionNeverExceedsWhatThePollAllows() {
        // Out-of-range taps change nothing.
        assertEquals(listOf(1), PollLogic.toggle(listOf(1), 3, single))
        assertEquals(listOf(1), PollLogic.toggle(listOf(1), -1, multi))
        assertEquals(listOf(1), PollLogic.toggle(listOf(1), 4, multi))
        // A single-choice poll keeps one index even from a bad selection; several answers at most one per option.
        assertEquals(listOf(0), PollLogic.sanitizeSelection(listOf(2, 0, 0), single))
        assertEquals(1, PollLogic.sanitizeSelection(listOf(2, 0, 1), single).size)
        assertEquals(listOf(0, 1, 3), PollLogic.sanitizeSelection(listOf(3, 3, 1, 0, 9, -2), multi))
        val all = (0 until 4).fold(emptyList<Int>()) { acc, i -> PollLogic.toggle(acc, i, multi) }
        assertEquals(listOf(0, 1, 2, 3), all)
        assertEquals(listOf(0, 1, 2, 3), PollLogic.toggle(all, 9, multi))
    }

    // ── Events on the state ─────────────────────────────────────────────────

    private fun upd(counts: List<Int>, total: Int, closed: Boolean = false, voter: String? = null, opts: List<Int>? = null) =
        PollUpdate("c1", "m1", counts, total, closed, voter, opts)

    @Test fun noStateMeansNoVotes() {
        val v = PollLogic.view(null, single)
        assertEquals(listOf(0, 0, 0), v.counts)
        assertEquals(0, v.totalVoters)
        assertFalse(v.closed)
        assertTrue(v.myVotes.isEmpty())
        assertNull(v.voters)
    }

    @Test fun anonymousUpdateCarriesNoVoters() {
        // Even if a voter id arrived, an anonymous poll keeps no voters list.
        val s = PollLogic.applyUpdate(null, anonPoll, upd(listOf(1, 0, 0), 1, voter = "u2", opts = listOf(0)))
        assertEquals(listOf(1, 0, 0), s.counts)
        assertEquals(1, s.totalVoters)
        assertNull(s.voters)
        val s2 = PollLogic.applyUpdate(s, anonPoll, upd(listOf(1, 1, 0), 2))
        assertNull(s2.voters)
        assertEquals(listOf(1, 1, 0), s2.counts)
    }

    @Test fun updateDoesNotTouchMyVotes() {
        val mine = PollState(counts = listOf(0, 1, 0), totalVoters = 1, myVotes = listOf(1))
        val s = PollLogic.applyUpdate(mine, single, upd(listOf(2, 1, 0), 3))
        assertEquals(listOf(1), s.myVotes)
        assertEquals(listOf(2, 1, 0), s.counts)
    }

    @Test fun voterOptionsMoveTheVoterBetweenLists() {
        var s: PollState? = PollState(counts = listOf(1, 0, 0), totalVoters = 1, voters = listOf(listOf("u1"), emptyList(), emptyList()))
        s = PollLogic.applyUpdate(s, publicPoll, upd(listOf(1, 1, 0), 2, voter = "u2", opts = listOf(1)))
        assertEquals(listOf(listOf("u1"), listOf("u2"), emptyList()), s.voters)
        // u2 changes their mind: moves from option 1 to 2.
        s = PollLogic.applyUpdate(s, publicPoll, upd(listOf(1, 0, 1), 2, voter = "u2", opts = listOf(2)))
        assertEquals(listOf(listOf("u1"), emptyList(), listOf("u2")), s.voters)
        assertEquals(listOf(1, 0, 1), s.counts)
        // u1 retracts.
        s = PollLogic.applyUpdate(s, publicPoll, upd(listOf(0, 0, 1), 1, voter = "u1", opts = emptyList()))
        assertEquals(listOf(emptyList(), emptyList(), listOf("u2")), s.voters)
        assertEquals(1, s.totalVoters)
    }

    @Test fun multipleSelectionListsTheVoterUnderEachOption() {
        val s = PollLogic.applyUpdate(null, publicPoll, upd(listOf(1, 0, 1), 1, voter = "u3", opts = listOf(0, 2)))
        assertEquals(listOf(listOf("u3"), emptyList(), listOf("u3")), s.voters)
    }

    @Test fun votersListStaysWithinTheServerCap() {
        val full = List(PollLogic.MAX_VOTERS_SHOWN) { "u$it" }
        val start = PollState(counts = listOf(150, 0, 0), totalVoters = 150, voters = listOf(full, emptyList(), emptyList()))
        val s = PollLogic.applyUpdate(start, publicPoll, upd(listOf(151, 0, 0), 151, voter = "late", opts = listOf(0)))
        assertEquals(PollLogic.MAX_VOTERS_SHOWN, s.voters!![0].size)
        assertEquals(151, s.counts[0])
    }

    @Test fun updateClosesButNeverReopens() {
        val closed = PollLogic.applyUpdate(null, single, upd(listOf(1, 0, 0), 1, closed = true))
        assertTrue(closed.closed)
        assertTrue(PollLogic.applyUpdate(closed, single, upd(listOf(1, 0, 0), 1, closed = false)).closed)
    }

    @Test fun pollMeSetsMyVotesOnly() {
        val s = PollLogic.applyMe(PollState(counts = listOf(1, 1, 0), totalVoters = 2), single, listOf(1))
        assertEquals(listOf(1), s.myVotes)
        assertEquals(listOf(1, 1, 0), s.counts)
        // Bad data is made to fit.
        assertEquals(listOf(0), PollLogic.applyMe(null, single, listOf(0, 1, 7)).myVotes)
    }

    @Test fun pollClosedErrorMarksClosedOtherErrorsDoNot() {
        assertTrue(PollLogic.applyError(null, single, "poll_closed").closed)
        assertFalse(PollLogic.applyError(null, single, "forbidden").closed)
        assertFalse(PollLogic.applyError(null, single, "not_found").closed)
    }

    @Test fun localVoteShowsAtOnce() {
        val s = PollLogic.applyLocalVote(PollState(counts = listOf(0, 0, 0)), single, listOf(2))
        assertEquals(listOf(2), s.myVotes)
        assertEquals(listOf(0, 0, 0), s.counts)
    }

    // ── The same on messages ────────────────────────────────────────────────

    private fun poll(id: String, settings: PollSettings = publicPoll, state: PollState? = null) =
        Message(id = id, channelId = "c1", senderId = "s", type = "poll", ciphertext = "", nonce = "", poll = settings, pollState = state)

    @Test fun eventsOnlyChangeTheirOwnPollMessage() {
        val msgs = listOf(poll("m1"), poll("m2"), Message(id = "t", channelId = "c1", senderId = "s", ciphertext = "", nonce = ""))
        val after = PollLogic.applyUpdate(msgs, upd(listOf(1, 0, 0), 1))
        assertEquals(listOf(1, 0, 0), after[0].pollState!!.counts)
        assertNull(after[1].pollState)
        assertNull(after[2].pollState)
        val me = PollLogic.applyMe(after, PollMe("c1", "m1", listOf(0)))
        assertEquals(listOf(0), me[0].pollState!!.myVotes)
        val err = PollLogic.applyError(me, PollError("c1", "m2", "poll_closed"))
        assertTrue(err[1].pollState!!.closed)
        assertFalse(err[0].pollState!!.closed)
    }

    @Test fun historyMergeBringsTheServerTallies() {
        val shown = listOf(poll("m1", state = PollState(counts = listOf(0, 0, 0), myVotes = listOf(1))), poll("m2"))
        val page = listOf(poll("m1", state = PollState(counts = listOf(3, 0, 0), totalVoters = 3, myVotes = emptyList())))
        val merged = PollLogic.mergeHistory(shown, page)
        assertEquals(3, merged[0].pollState!!.totalVoters)
        assertNull(merged[1].pollState)
    }

    @Test fun messageJsonCarriesSettingsAndState() {
        val json = Json { ignoreUnknownKeys = true }
        val m = json.decodeFromString<Message>(
            """{"id":"m","channel_id":"c","sender_id":"s","type":"poll","ciphertext":"x","nonce":"n",
               "poll":{"options":2,"multiple":true,"anonymous":false,"closes_at":"2027-01-01T00:00:00Z"},
               "poll_state":{"counts":[2,1],"total_voters":2,"closed":false,"my_votes":[0],"voters":[["a","b"],["a"]]}}"""
        )
        assertEquals(PollSettings(2, true, false, "2027-01-01T00:00:00Z"), m.poll)
        assertEquals(PollState(listOf(2, 1), 2, false, listOf(0), listOf(listOf("a", "b"), listOf("a"))), m.pollState)
        val bare = json.decodeFromString<Message>("""{"id":"m","channel_id":"c","sender_id":"s","type":"poll","ciphertext":"x","nonce":"n","poll":{"options":2}}""")
        assertNull(bare.pollState)
        assertNotNull(bare.poll)
    }

    // ── Numbers and labels ──────────────────────────────────────────────────

    @Test fun fractionAndPercent() {
        assertEquals(0f, PollLogic.fraction(0, 0), 0f)
        assertEquals(0f, PollLogic.fraction(5, 0), 0f)
        assertEquals(0, PollLogic.percent(0, 0))
        assertEquals(0.5f, PollLogic.fraction(1, 2), 0f)
        assertEquals(1f, PollLogic.fraction(9, 3), 0f)
        assertEquals(33, PollLogic.percent(1, 3))
        assertEquals(67, PollLogic.percent(2, 3))
        assertEquals(100, PollLogic.percent(3, 3))
        assertEquals(3, PollLogic.percent(1, 30)) // 3.33 rounds down
        assertEquals(17, PollLogic.percent(1, 6)) // 16.67 rounds up
    }

    @Test fun countLabelSingularAndPlural() {
        assertEquals("0 votes", PollLogic.countLabel(0, false))
        assertEquals("1 vote", PollLogic.countLabel(1, false))
        assertEquals("5 votes", PollLogic.countLabel(5, false))
        assertEquals("1 voter", PollLogic.countLabel(1, true))
        assertEquals("2 voters", PollLogic.countLabel(2, true))
    }

    @Test fun countLabelsTranslateWithPluralForms() {
        AppLanguage.code = "ru"
        assertEquals("1 голос", AppLanguage.translate("1 vote"))
        assertEquals("3 голоса", AppLanguage.translate("3 votes"))
        assertEquals("5 голосов", AppLanguage.translate("5 votes"))
        assertEquals("21 голос", AppLanguage.translate("21 votes"))
        assertEquals("12 голосов", AppLanguage.translate("12 votes"))
        AppLanguage.code = "ar"
        assertEquals("صوتان", AppLanguage.translate("2 votes"))
        assertEquals("5 أصوات", AppLanguage.translate("5 votes"))
        assertEquals("12 صوتًا", AppLanguage.translate("12 votes"))
        assertEquals("مصوّت واحد", AppLanguage.translate("1 voter"))
        AppLanguage.code = "tr"
        assertEquals("4 oy", AppLanguage.translate("4 votes"))
        AppLanguage.code = "fa"
        assertEquals("4 رأی", AppLanguage.translate("4 votes"))
    }

    // ── Closed ──────────────────────────────────────────────────────────────

    @Test fun closedFlagOrPassedCloseTime() {
        val timed = PollSettings(options = 2, closesAt = "2026-12-06T12:00:00Z")
        assertFalse(PollLogic.isClosed(timed, null, now))
        assertTrue(PollLogic.isClosed(timed, null, now + 2 * 3_600_000L))
        assertTrue(PollLogic.isClosed(timed, null, Instant.parse("2026-12-06T12:00:00Z").toEpochMilli()))
        assertTrue(PollLogic.isClosed(PollSettings(options = 2), PollState(closed = true), now))
        assertFalse(PollLogic.isClosed(PollSettings(options = 2), PollState(), now))
        // A close time that does not parse is ignored.
        assertFalse(PollLogic.isClosed(PollSettings(options = 2, closesAt = "soon"), null, now))
        assertEquals(Instant.parse("2026-12-06T12:00:00Z").toEpochMilli(), PollLogic.closesAtMillis(timed))
    }

    @Test fun whoMayCloseAndRetract() {
        assertTrue(PollLogic.canClose("me", "me", 0, closed = false))
        assertTrue(PollLogic.canClose("other", "me", 10, closed = false))
        assertTrue(PollLogic.canClose("other", "me", 20, closed = false))
        assertFalse(PollLogic.canClose("other", "me", 0, closed = false))
        assertFalse(PollLogic.canClose("me", "me", 20, closed = true))
        assertTrue(PollLogic.canRetract(PollState(myVotes = listOf(0)), closed = false))
        assertFalse(PollLogic.canRetract(PollState(myVotes = listOf(0)), closed = true))
        assertFalse(PollLogic.canRetract(PollState(), closed = false))
        assertTrue(PollLogic.canViewVotes(publicPoll))
        assertFalse(PollLogic.canViewVotes(anonPoll))
    }

    // ── Previews ────────────────────────────────────────────────────────────

    @Test fun chatListPreviewShowsTheQuestion() {
        val body = PollLogic.encodeBody("Where to eat?", listOf("a", "b"))
        assertEquals("📊 Poll: Where to eat?", PollLogic.previewText(body))
        assertEquals("📊 Poll: two lines", PollLogic.previewText(PollLogic.encodeBody("two\nlines", listOf("a", "b"))))
        assertEquals("📊 Poll", PollLogic.previewText("garbage"))
        assertEquals("📊 Poll", PollLogic.previewText(null))
    }

    @Test fun previewIsLocalized() {
        val en = PollLogic.previewText(PollLogic.encodeBody("Where?", listOf("a", "b")))
        AppLanguage.code = "ru"
        assertEquals("📊 Опрос: Where?", AppLanguage.translate(en))
        AppLanguage.code = "tr"
        assertEquals("📊 Anket: Where?", AppLanguage.translate(en))
        AppLanguage.code = "ar"
        assertNotEquals(en, AppLanguage.translate(en))
        AppLanguage.code = "fa"
        assertNotEquals(en, AppLanguage.translate(en))
    }

    @Test fun everyPollStringIsTranslatedInAllLanguages() {
        val keys = com.cove.chat.ui.components.PollsFa.keys
        assertEquals(keys, com.cove.chat.ui.components.PollsAr.keys)
        assertEquals(keys, com.cove.chat.ui.components.PollsRu.keys)
        assertEquals(keys, com.cove.chat.ui.components.PollsTr.keys)
    }

    @Test fun closeTimeFormatsInTheUiLanguage() {
        val at = Instant.parse("2026-12-10T11:00:00Z").toEpochMilli()
        val en = PollLogic.formatCloseTime(at, "en", ZoneOffset.UTC)
        assertTrue(en, en.contains("2026"))
        assertNotEquals(en, PollLogic.formatCloseTime(at, "ru", ZoneOffset.UTC))
    }
}

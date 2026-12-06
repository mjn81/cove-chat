package com.cove.chat.data.model

import com.cove.chat.ui.components.Translations
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.ZoneId
import java.time.ZonedDateTime

class ScheduledLogicTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true }
    private val zone = ZoneId.of("Europe/Istanbul")

    private fun at(h: Int, m: Int = 0) = ZonedDateTime.of(2026, 12, 6, h, m, 0, 0, zone)
    private fun item(id: String, ch: String, sendAt: String) = ScheduledItem(id = id, channelId = ch, sendAt = sendAt)

    @Test fun quickChoicesBeforeEvening() {
        val q = ScheduledLogic.quickChoices(at(10))
        assertEquals(listOf(QuickKind.InOneHour, QuickKind.Tonight, QuickKind.Tomorrow), q.map { it.kind })
        assertEquals(at(11).toInstant().toEpochMilli(), q[0].epochMillis)
        assertEquals(at(20).toInstant().toEpochMilli(), q[1].epochMillis)
        assertEquals(at(9).plusDays(1).toInstant().toEpochMilli(), q[2].epochMillis)
    }

    @Test fun tonightHidesWhenTooCloseOrPast() {
        assertTrue(ScheduledLogic.quickChoices(at(19, 54)).any { it.kind == QuickKind.Tonight })
        assertFalse(ScheduledLogic.quickChoices(at(19, 56)).any { it.kind == QuickKind.Tonight })
        assertFalse(ScheduledLogic.quickChoices(at(20, 30)).any { it.kind == QuickKind.Tonight })
        assertFalse(ScheduledLogic.quickChoices(at(23, 0)).any { it.kind == QuickKind.Tonight })
    }

    @Test fun tomorrowIsNextDayEvenAfterMidnight() {
        val q = ScheduledLogic.quickChoices(at(0, 30)).single { it.kind == QuickKind.Tomorrow }
        assertEquals(at(9).plusDays(1).toInstant().toEpochMilli(), q.epochMillis)
    }

    @Test fun quickChoicesAreInsideTheWindow() {
        val now = at(19, 54)
        for (q in ScheduledLogic.quickChoices(now)) assertNull(ScheduledLogic.validate(q.epochMillis, now.toInstant().toEpochMilli()))
    }

    @Test fun windowIsNinetySecondsToOneYear() {
        val now = 1_000_000_000_000L
        assertEquals(ScheduledLogic.TimeError.TooSoon, ScheduledLogic.validate(now + 89_000, now))
        assertEquals(ScheduledLogic.TimeError.TooSoon, ScheduledLogic.validate(now - 1, now))
        assertNull(ScheduledLogic.validate(now + 90_000, now))
        assertNull(ScheduledLogic.validate(now + 365L * 24 * 3600 * 1000, now))
        assertEquals(ScheduledLogic.TimeError.TooFar, ScheduledLogic.validate(now + 365L * 24 * 3600 * 1000 + 1, now))
    }

    @Test fun rfc3339IsUtcWholeSeconds() {
        assertEquals("2026-12-06T10:00:01Z", ScheduledLogic.toRfc3339(java.time.Instant.parse("2026-12-06T10:00:01.999Z").toEpochMilli()))
        assertTrue(ScheduledLogic.toRfc3339(1_700_000_000_123L).endsWith("Z"))
        assertFalse(ScheduledLogic.toRfc3339(1_700_000_000_123L).contains('.'))
    }

    @Test fun parsesUtcAndOffsetTimes() {
        val z = ScheduledLogic.sendAtMillis(item("a", "c", "2026-12-06T10:00:00Z"))
        val o = ScheduledLogic.sendAtMillis(item("a", "c", "2026-12-06T13:00:00+03:00"))
        assertEquals(z, o)
        assertNull(ScheduledLogic.sendAtMillis(item("a", "c", "soon")))
    }

    @Test fun channelListIsSoonestFirstAndFiltered() {
        val items = listOf(
            item("late", "c1", "2026-12-08T10:00:00Z"),
            item("other", "c2", "2026-12-06T10:00:00Z"),
            item("soon", "c1", "2026-12-07T10:00:00Z"),
            item("bad", "c1", "oops")
        )
        assertEquals(listOf("soon", "late", "bad"), ScheduledLogic.forChannel(items, "c1").map { it.id })
        assertEquals(mapOf("c1" to 3, "c2" to 1), ScheduledLogic.countByChannel(items))
    }

    @Test fun eventsKeepTheListInSync() {
        var list = emptyList<ScheduledItem>()
        val a = item("a", "c1", "2026-12-07T10:00:00Z")
        list = ScheduledLogic.apply(list, ScheduledUpdate("created", "a", "c1", item = a))
        assertEquals(listOf("a"), list.map { it.id })
        // The same event twice (REST answer plus socket) does not duplicate.
        list = ScheduledLogic.apply(list, ScheduledUpdate("created", "a", "c1", item = a))
        assertEquals(1, list.size)
        list = ScheduledLogic.apply(list, ScheduledUpdate("updated", "a", "c1", item = a.copy(sendAt = "2026-12-09T10:00:00Z")))
        assertEquals("2026-12-09T10:00:00Z", list.single().sendAt)
        // created/updated without an item changes nothing.
        assertEquals(list, ScheduledLogic.apply(list, ScheduledUpdate("updated", "a", "c1")))
        assertEquals(list, ScheduledLogic.apply(list, ScheduledUpdate("mystery", "a", "c1")))
        for (action in listOf("sent", "dropped", "deleted")) {
            assertTrue(action, ScheduledLogic.apply(list, ScheduledUpdate(action, "a", "c1")).isEmpty())
        }
        assertEquals(list, ScheduledLogic.apply(list, ScheduledUpdate("deleted", "zzz", "c1")))
    }

    @Test fun updateEventDecodesFromTheServerShape() {
        val u = json.decodeFromString<ScheduledUpdate>(
            """{"action":"created","id":"s1","channel_id":"c1","item":{"id":"s1","channel_id":"c1","type":"text","ciphertext":"YQ==","nonce":"Yg==",
            "compression":"none","mentions":["u2"],"mention_everyone":true,"send_at":"2026-12-07T10:00:00Z","created_at":"x","updated_at":"y"}}"""
        )
        assertEquals("s1", u.item?.id)
        assertEquals(listOf("u2"), u.item?.mentions)
        assertTrue(u.item!!.mentionEveryone)
        val d = json.decodeFromString<ScheduledUpdate>("""{"action":"dropped","id":"s1","channel_id":"c1","reason":"key_changed"}""")
        assertEquals("key_changed", d.reason)
    }

    @Test fun requestsEncodeLikeTheWsMessageEvent() {
        val enc = Json { encodeDefaults = false }
        val body = enc.encodeToString(ScheduleRequest.serializer(), ScheduleRequest(ciphertext = "Yw==", nonce = "bg==", replyToId = "m1", mentions = listOf("u"), sendAt = "2026-12-07T10:00:00Z"))
        assertTrue(body.contains("\"type\":\"text\""))
        assertTrue(body.contains("\"reply_to_id\":\"m1\""))
        assertTrue(body.contains("\"send_at\":\"2026-12-07T10:00:00Z\""))
        val patch = enc.encodeToString(ScheduledPatch.serializer(), ScheduledPatch(sendAt = "2026-12-07T10:00:00Z"))
        assertEquals("""{"send_at":"2026-12-07T10:00:00Z"}""", patch)
    }

    @Test fun scheduleIsOfferedOnlyForPlainTextInOwnServerChats() {
        val plain = Channel(id = "c", name = "team")
        assertTrue(ScheduledLogic.available(plain, editing = false, hasText = true))
        assertFalse(ScheduledLogic.available(plain, editing = false, hasText = false))
        assertFalse(ScheduledLogic.available(plain, editing = true, hasText = true))
        assertFalse(ScheduledLogic.available(plain, editing = false, hasText = true, textOnly = false))
        assertFalse(ScheduledLogic.available(null, editing = false, hasText = true))
        assertFalse(ScheduledLogic.available(Channel(id = "m", name = "t", federatedDomain = "a.fed.test"), editing = false, hasText = true))
    }

    @Test fun everyDropReasonHasItsOwnTextInEveryLanguage() {
        val reasons = listOf("not_member", "channel_deleted", "key_changed", "federated", "not_allowed", "failed", null, "something_new")
        val texts = reasons.map { ScheduledLogic.dropText(it) }
        assertEquals(6, texts.toSet().size) // five specific reasons plus the generic text shared by "failed" and unknown ones
        assertEquals(ScheduledLogic.dropText("failed"), ScheduledLogic.dropText("something_new"))
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            val table = Translations.table(lang)!!
            for (t in texts.toSet()) assertTrue("$lang: $t", table[t]?.isNotBlank() == true && table[t] != t)
        }
        assertNotEquals(ScheduledLogic.dropText("not_member"), ScheduledLogic.dropText("channel_deleted"))
    }

    @Test fun uiTextIsTranslatedInEveryLanguage() {
        val keys = listOf(
            "Schedule message", "Schedule", "In 1 hour", "Tonight 20:00", "Tomorrow 09:00", "Pick date & time", "Send at",
            "Scheduled messages", "No scheduled messages", "Send now", "Delete scheduled message", "Edit scheduled message",
            "Message scheduled for", "This message can't be shown.", "Pick a time at least 2 minutes from now.", "Pick a time within the next year."
        )
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            val table = Translations.table(lang)!!
            for (k in keys) assertTrue("$lang: $k", table[k]?.isNotBlank() == true)
        }
    }

    @Test fun sheetClosesOnlyAfterTheLastMessageIsGone() {
        assertTrue(ScheduledLogic.shouldCloseSheet(hadItems = true, remaining = 0))
        assertFalse(ScheduledLogic.shouldCloseSheet(hadItems = true, remaining = 2))
        assertFalse(ScheduledLogic.shouldCloseSheet(hadItems = false, remaining = 0))
    }
}

package com.cove.chat.data.model

import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Translations
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class SlowModeLogicTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private fun channel(
        name: String = "team", members: List<String> = listOf("a", "b", "c"), kind: String = "",
        slow: Int = 0, federatedDomains: List<String> = emptyList(), federatedDomain: String = ""
    ) = Channel(
        id = "c1", name = name, members = members, kind = kind, slowModeSeconds = slow,
        federatedDomains = federatedDomains, federatedDomain = federatedDomain
    )

    @Test fun intervalLabels() {
        assertEquals(listOf("10s", "30s", "1m", "5m", "15m", "1h"), SlowModeLogic.INTERVALS.drop(1).map { SlowModeLogic.intervalLabel(it) })
        assertEquals("90s", SlowModeLogic.intervalLabel(90))
    }

    @Test fun optionLabels() {
        assertEquals(
            listOf("Off", "10 seconds", "30 seconds", "1 minute", "5 minutes", "15 minutes", "1 hour"),
            SlowModeLogic.INTERVALS.map { SlowModeLogic.optionLabel(it) }
        )
    }

    @Test fun adminsAndOwnersAreExempt() {
        assertFalse(SlowModeLogic.isExempt(0))
        assertTrue(SlowModeLogic.isExempt(10))
        assertTrue(SlowModeLogic.isExempt(20))
        assertTrue(SlowModeLogic.appliesTo(channel(slow = 30), myRole = 0))
        assertFalse(SlowModeLogic.appliesTo(channel(slow = 30), myRole = 10))
        assertFalse(SlowModeLogic.appliesTo(channel(slow = 0), myRole = 0))
        assertFalse(SlowModeLogic.appliesTo(null, myRole = 0))
    }

    @Test fun pickerOnlyForAdminsInPlainGroupChannels() {
        assertTrue(SlowModeLogic.canConfigure(channel(), myRole = 10))
        assertTrue(SlowModeLogic.canConfigure(channel(), myRole = 20))
        assertFalse(SlowModeLogic.canConfigure(channel(), myRole = 0))
        assertFalse(SlowModeLogic.canConfigure(channel(name = "", members = listOf("a", "b")), myRole = 20))
        assertFalse(SlowModeLogic.canConfigure(channel(name = "", members = listOf("a"), kind = "saved"), myRole = 20))
        assertFalse(SlowModeLogic.canConfigure(channel(federatedDomains = listOf("other.example")), myRole = 20))
        assertFalse(SlowModeLogic.canConfigure(channel(federatedDomain = "other.example"), myRole = 20))
    }

    @Test fun remainingRoundsUpAndNeverGoesNegative() {
        assertEquals(0, SlowModeLogic.remainingSeconds(0, 5_000))
        assertEquals(0, SlowModeLogic.remainingSeconds(5_000, 5_000))
        assertEquals(0, SlowModeLogic.remainingSeconds(4_000, 5_000))
        assertEquals(1, SlowModeLogic.remainingSeconds(5_001, 5_000))
        assertEquals(1, SlowModeLogic.remainingSeconds(6_000, 5_000))
        assertEquals(2, SlowModeLogic.remainingSeconds(6_001, 5_000))
        assertEquals(30, SlowModeLogic.remainingSeconds(35_000, 5_000))
    }

    @Test fun countdownLabels() {
        assertEquals("0s", SlowModeLogic.countdownLabel(0))
        assertEquals("45s", SlowModeLogic.countdownLabel(45))
        assertEquals("01:00", SlowModeLogic.countdownLabel(60))
        assertEquals("04:59", SlowModeLogic.countdownLabel(299))
        assertEquals("15:00", SlowModeLogic.countdownLabel(900))
        assertEquals("60:00", SlowModeLogic.countdownLabel(3600))
    }

    @Test fun ownMessageStartsAFullInterval() {
        assertEquals(1_000L + 30_000L, SlowModeLogic.deadlineAfterOwnMessage(1_000, 30, myRole = 0))
        assertEquals(0L, SlowModeLogic.deadlineAfterOwnMessage(1_000, 30, myRole = 10))
        assertEquals(0L, SlowModeLogic.deadlineAfterOwnMessage(1_000, 0, myRole = 0))
    }

    @Test fun refusalStartsTheServersWait() {
        assertEquals(1_000L + 12_345L, SlowModeLogic.deadlineAfterRefusal(1_000, 12_345))
        assertEquals(1_001L, SlowModeLogic.deadlineAfterRefusal(1_000, 0))
    }

    @Test fun loadedChannelTakesTheServersRetryAndKeepsTheLocalOneOtherwise() {
        assertEquals(10_000L + 7_000L, SlowModeLogic.deadlineAfterLoad(current = 0, now = 10_000, retryMs = 7_000, intervalSeconds = 30))
        assertEquals(15_000L, SlowModeLogic.deadlineAfterLoad(current = 15_000, now = 10_000, retryMs = 0, intervalSeconds = 30))
        assertEquals(0L, SlowModeLogic.deadlineAfterLoad(current = 15_000, now = 10_000, retryMs = 0, intervalSeconds = 0))
    }

    @Test fun waitPhraseUsesTheNearestWholeUnit() {
        assertEquals("1 second", SlowModeLogic.waitPhrase(1))
        assertEquals("30 seconds", SlowModeLogic.waitPhrase(30_000))
        assertEquals("30 seconds", SlowModeLogic.waitPhrase(29_001))
        assertEquals("1 minute", SlowModeLogic.waitPhrase(60_000))
        assertEquals("5 minutes", SlowModeLogic.waitPhrase(300_000))
        assertEquals("1 hour", SlowModeLogic.waitPhrase(3_600_000))
        assertEquals("Slow mode is on: wait 30 seconds before sending again", SlowModeLogic.refusalText(30_000))
    }

    @Test fun channelJsonCarriesSlowModeAndOldServersDefaultToOff() {
        val json = Json { ignoreUnknownKeys = true; isLenient = true }
        val c = json.decodeFromString<Channel>("""{"id":"c1","slow_mode_seconds":60,"slow_mode_retry_ms":4200}""")
        assertEquals(60, c.slowModeSeconds)
        assertEquals(4200L, c.slowModeRetryMs)
        val old = json.decodeFromString<Channel>("""{"id":"c1"}""")
        assertEquals(0, old.slowModeSeconds)
        assertEquals(0L, old.slowModeRetryMs)
        val e = json.decodeFromString<com.cove.chat.polls.MessageError>("""{"channel_id":"c1","code":"slow_mode","error":"x","retry_after_ms":9000}""")
        assertEquals(9000L, e.retryAfterMs)
    }

    @Test fun updateRequestSendsOnlyTheSetField() {
        val json = Json { encodeDefaults = false }
        assertEquals("""{"slow_mode_seconds":30}""", json.encodeToString(UpdateChannelRequest.serializer(), UpdateChannelRequest(slowModeSeconds = 30)))
        assertEquals("""{"slow_mode_seconds":0}""", json.encodeToString(UpdateChannelRequest.serializer(), UpdateChannelRequest(slowModeSeconds = 0)))
    }

    @Test fun everyLanguageTranslatesTheSlowModeStrings() {
        val keys = listOf("Slow mode", "Off", "10 seconds", "30 seconds", "1 minute", "5 minutes", "15 minutes", "1 hour")
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            AppLanguage.code = lang
            val table = Translations.table(lang)!!
            keys.forEach { assertTrue("$lang is missing $it", table.containsKey(it)) }
            assertNotEquals("hint in $lang", "Slow mode: 30s", AppLanguage.translate("Slow mode: 30s"))
            assertNotEquals("toast in $lang", SlowModeLogic.refusalText(30_000), AppLanguage.translate(SlowModeLogic.refusalText(30_000)))
        }
        AppLanguage.code = "ru"
        assertEquals("Медленный режим: 1 минута", AppLanguage.translate("Slow mode: 1m"))
        assertTrue(AppLanguage.translate("Slow mode is on: wait 5 minutes before sending again").contains("5 минут"))
        AppLanguage.code = "tr"
        assertEquals("Yavaş mod: 30 saniye", AppLanguage.translate("Slow mode: 30s"))
    }

    @Test fun scheduledDropReasonForSlowModeIsKnownAndTranslated() {
        val text = ScheduledLogic.dropText("slow_mode")
        assertNotEquals(ScheduledLogic.dropText("something_else"), text)
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            assertTrue("$lang lacks the slow mode drop text", Translations.table(lang)!!.containsKey(text))
        }
    }
}

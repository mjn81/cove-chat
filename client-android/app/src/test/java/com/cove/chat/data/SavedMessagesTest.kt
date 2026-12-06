package com.cove.chat.data

import com.cove.chat.data.model.Channel
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Translations
import com.cove.chat.ui.screens.isForwardable
import com.cove.chat.ui.screens.SelectedMessage
import com.cove.chat.ui.screens.isSaveable
import com.cove.chat.ui.screens.selectionActions
import java.time.ZoneId
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test

class SavedMessagesTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }
    private val utc = ZoneId.of("UTC")

    @After fun resetLanguage() { AppLanguage.code = "en" }

    // ── attribution header (must match client-web saved-attribution.ts) ────────────────────────────────────────

    @Test fun headerFormatForGroup() {
        assertEquals("↪ Saved from #general · 2026-03-07", SavedMessages.header("Saved from", "#general", "2026-03-07T10:15:00Z", utc))
    }

    @Test fun headerFormatForDm() {
        assertEquals("↪ Saved from alice · 2026-12-25", SavedMessages.header("Saved from", "alice", "2026-12-25T00:00:01Z", utc))
    }

    @Test fun dateIsZeroPadded() {
        assertEquals("2026-01-02", SavedMessages.localDate("2026-01-02T12:00:00Z", utc))
        assertEquals("0999-01-01", SavedMessages.localDate("0999-01-01T12:00:00Z", utc))
    }

    @Test fun dateUsesTheLocalZoneAroundMidnight() {
        val sent = "2026-03-07T23:30:00Z"
        assertEquals("2026-03-07", SavedMessages.localDate(sent, utc))
        assertEquals("2026-03-08", SavedMessages.localDate(sent, ZoneId.of("Asia/Tehran")))
        assertEquals("2026-03-07", SavedMessages.localDate(sent, ZoneId.of("America/Los_Angeles")))
        assertEquals("2026-03-07", SavedMessages.localDate("2026-03-08T00:30:00+02:00", utc))
    }

    @Test fun dateParsesOffsetsAndFractions() {
        assertEquals("2026-03-07", SavedMessages.localDate("2026-03-07T23:30:00.123456+00:00", utc))
        assertEquals("2026-03-08", SavedMessages.localDate("2026-03-08T01:00:00+02:00", ZoneId.of("Asia/Tehran")))
    }

    @Test fun headerUsesTheLocalizedLabel() {
        AppLanguage.code = "ru"
        val label = com.cove.chat.ui.components.t("Saved from")
        assertEquals("↪ Сохранено из #общий · 2026-03-07", SavedMessages.header(label, "#общий", "2026-03-07T10:00:00Z", utc))
    }

    @Test fun sourceLabelForDmAndChannel() {
        assertEquals("alice", SavedMessages.sourceLabel("", true, "alice"))
        assertEquals("#general", SavedMessages.sourceLabel("general", false, null))
    }

    // ── planning ────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun textBecomesOneCombinedMessage() {
        val h = "↪ Saved from #a · 2026-01-01"
        assertEquals(SavedMessages.Plan.Combined("$h\nhello\nworld"), SavedMessages.plan("text", h, "hello\nworld"))
    }

    @Test fun everyOtherTypeIsHeaderThenCopy() {
        val h = "↪ Saved from bob · 2026-01-01"
        for (type in listOf("file", "image", "voice", "video", "sticker", "invite")) {
            assertEquals(type, SavedMessages.Plan.HeaderThenCopy(h), SavedMessages.plan(type, h, null))
        }
    }

    @Test fun stickersAndInvitesAreSaveable() {
        assertTrue(isSaveable("sticker"))
        assertTrue(isSaveable("invite"))
        assertTrue(isSaveable("text") && isSaveable("file") && isSaveable("voice") && isSaveable("video"))
        assertFalse(isForwardable("sticker"))
        assertFalse(isSaveable("bot"))
    }

    @Test fun selectionBarSavesStickersButDoesNotForwardThem() {
        val sticker = listOf(SelectedMessage("a", "sticker"))
        assertTrue(selectionActions(sticker, false).canSave)
        assertFalse(selectionActions(sticker, false).canForward)
        assertTrue(selectionActions(sticker + SelectedMessage("b", "text"), false).canSave)
        assertFalse(selectionActions(sticker + SelectedMessage("b", "bot"), false).canSave)
    }

    // ── channel model ───────────────────────────────────────────────────────────────────────────────────────

    @Test fun kindParsesWithAndWithoutTheField() {
        val saved = json.decodeFromString<Channel>("""{"id":"c1","kind":"saved","members":["me"],"pinned":true,"pin_order":1}""")
        assertTrue(saved.isSaved)
        assertFalse(saved.isDirectMessage)
        val plain = json.decodeFromString<Channel>("""{"id":"c2","name":"general","members":["a","b","c"]}""")
        assertEquals("", plain.kind)
        assertFalse(plain.isSaved)
    }

    @Test fun savedTitleIsLocalized() {
        val ch = Channel(id = "c1", kind = "saved", members = listOf("me"))
        assertEquals("Saved Messages", ch.displayName("me"))
        AppLanguage.code = "tr"
        assertEquals("Kayıtlı Mesajlar", ch.displayName("me"))
        AppLanguage.code = "ar"
        assertEquals("الرسائل المحفوظة", ch.displayName("me"))
    }

    @Test fun savedChatIsNotADirectMessage() {
        val ch = Channel(id = "c1", kind = "saved", members = listOf("me", "x"))
        assertTrue(ch.isSaved)
        assertEquals("Saved Messages", ch.displayName("me"))
    }

    // ── i18n ────────────────────────────────────────────────────────────────────────────────────────────────

    @Test fun stringsExistInEveryLanguage() {
        val keys = listOf(
            "Saved Messages", "Saved from", "Save", "Saved to Saved Messages", "Couldn't save the message.",
            "Save messages here", "Forward or save messages, files and notes here. Only you can see them.",
            "This isn't available in Saved Messages.", "Saved Messages options"
        )
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            val table = Translations.table(lang)
            assertNotNull(lang, table)
            for (k in keys) assertTrue("$lang is missing \"$k\"", table!![k]?.isNotBlank() == true)
        }
    }
}

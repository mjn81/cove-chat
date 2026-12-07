package com.cove.chat.ui.components

import com.cove.chat.ui.screens.MuteChoices
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** The strings of the mute sheet and the in-chat search redesign exist in all four languages. */
class OwnerUiStringsTest {
    private val keys = listOf(
        "Mute notifications", "Mute…", "No results", "Previous result", "Next result", "Show results as a list", "Show in chat",
        "Date", "Media type", "Done", "Search filters", "Close search",
        // Reused by the redesign, must stay translated.
        "Uploaded", "of", "left", "sec", "Tap to choose an image", "Close", "Download", "Pause", "Play",
        "Filters", "Sender", "Anyone", "From", "To", "Link", "File", "Media", "Voice", "Clear filters", "Searching…",
        "Type a word or pick a filter to search this chat.", "No messages match.", "Search older messages", "Load more", "Clear"
    )

    @After fun reset() { AppLanguage.code = "en" }

    @Test fun everyStringIsTranslated() {
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true) }
        }
    }

    @Test fun everyMuteLengthIsTranslated() {
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            MuteChoices.all.forEach { (label, _) -> assertTrue("$lang is missing \"$label\"", table[label]?.isNotBlank() == true) }
        }
    }

    @Test fun resultPositionIsTranslatedByPattern() {
        AppLanguage.code = "ru"
        assertEquals("3 из 12", AppLanguage.translate("3 of 12"))
        AppLanguage.code = "ar"
        assertEquals("3 من 12", AppLanguage.translate("3 of 12"))
        AppLanguage.code = "tr"
        assertEquals("3 / 12", AppLanguage.translate("3 of 12"))
        AppLanguage.code = "en"
        assertEquals("3 of 12", AppLanguage.translate("3 of 12"))
    }

    @Test fun profileTileLabelsAreShortEnoughForFiveTiles() {
        // Five equal tiles on a 360dp phone leave about 10 characters at 12sp; the long Russian and Turkish words are cut.
        val tiles = listOf("Message", "Call", "Mute", "Unmute", "Search", "More")
        listOf("ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            tiles.forEach { key ->
                val label = table[key] ?: key
                assertTrue("$lang \"$key\" -> \"$label\" is too long for a tile", label.length <= 10)
            }
        }
    }

    @Test fun ltrIsolateKeepsTheTextAndWrapsItInIsolates() {
        val wrapped = ltr("@sara")
        assertTrue(wrapped.endsWith("@sara" + Char(0x2069)))
        assertTrue(wrapped.startsWith(Char(0x2066).toString()))
        assertEquals("@sara", wrapped.removePrefix(Char(0x2066).toString()).removeSuffix(Char(0x2069).toString()))
    }
}

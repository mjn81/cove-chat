package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Every string of the GIF picker must be translated in all four non-English languages. */
class GifStringsTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private val keys = listOf(
        "GIFs", "Search GIFs", "Clear search", "Trending", "No GIFs found. Try other words.", "GIFs could not be loaded.",
        "Try again", "Send this GIF", "Play GIF", "Pause GIF", "Couldn't send the GIF.",
    )

    @Test fun everyStringIsTranslated() {
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true) }
        }
    }

    @Test fun titleSentenceIsAPattern() {
        AppLanguage.code = "ru"
        assertEquals("Отправить GIF: happy cat", AppLanguage.translate("Send GIF: happy cat"))
        AppLanguage.code = "tr"
        assertEquals("GIF gönder: happy cat", AppLanguage.translate("Send GIF: happy cat"))
        AppLanguage.code = "en"
        assertEquals("Send GIF: happy cat", AppLanguage.translate("Send GIF: happy cat"))
    }
}

package com.cove.chat.ui.components

import org.junit.Assert.assertTrue
import org.junit.Test

/** The direct-message header button for shared files and links must be translated in every non-English language. */
class SharedFilesStringsTest {
    @Test
    fun sharedFilesLabelIsTranslated() {
        val key = "Shared files and links"
        listOf(
            "fa" to Translations.fa,
            "ar" to Translations.ar,
            "ru" to Translations.ru,
            "tr" to Translations.tr,
        ).forEach { (lang, table) ->
            assertTrue("$lang is missing \"$key\"", table[key]?.isNotBlank() == true)
        }
    }
}

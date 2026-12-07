package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** Layout direction is its own setting, independent of the language: Left to right (default) or Right to left. */
class DirectionTest {
    @After fun reset() { AppLanguage.code = "en"; AppLanguage.direction = "ltr" }

    @Test fun resolveRtlIsExactlyTheSetting() {
        assertTrue(AppLanguage.resolveRtl("rtl"))
        assertFalse(AppLanguage.resolveRtl("ltr"))
    }

    @Test fun storedAutoAndUnknownValuesMapToLeftToRight() {
        assertEquals("ltr", AppLanguage.normalizeDirection("auto"))
        assertEquals("ltr", AppLanguage.normalizeDirection("language"))
        assertEquals("ltr", AppLanguage.normalizeDirection("sideways"))
        assertEquals("ltr", AppLanguage.normalizeDirection(""))
        assertEquals("ltr", AppLanguage.normalizeDirection(null))
    }

    @Test fun explicitChoicesAreKept() {
        assertEquals("ltr", AppLanguage.normalizeDirection("ltr"))
        assertEquals("rtl", AppLanguage.normalizeDirection("rtl"))
    }

    @Test fun theLanguageNeverFlipsTheLayout() {
        listOf("ar", "fa", "en", "ru", "tr").forEach { lang ->
            AppLanguage.code = lang; AppLanguage.direction = "ltr"
            assertFalse("$lang with Left to right", AppLanguage.isRtl)
            AppLanguage.direction = "rtl"
            assertTrue("$lang with Right to left", AppLanguage.isRtl)
        }
    }

    @Test fun languageTextDirectionOnlyFeedsMismatchDetection() {
        listOf("ar", "fa", "he", "ur").forEach { assertTrue(it, AppLanguage.languageTextIsRtl(it)) }
        listOf("en", "ru", "tr").forEach { assertFalse(it, AppLanguage.languageTextIsRtl(it)) }
    }

    @Test fun directionStringsAreTranslated() {
        val keys = listOf("LAYOUT DIRECTION", "Left to right", "Right to left", "Changes the layout only. Messages always follow their own language.")
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true) }
            assertFalse("$lang still has the removed option", table.containsKey("Match language"))
        }
    }
}

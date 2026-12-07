package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** Layout direction is its own setting: Auto follows the language, LTR and RTL override it. */
class DirectionTest {
    @After fun reset() { AppLanguage.code = "en"; AppLanguage.direction = "auto" }

    @Test fun autoFollowsTheLanguageAndFarsiStaysLeftToRight() {
        assertTrue(AppLanguage.resolveRtl("auto", "ar"))
        assertFalse(AppLanguage.resolveRtl("auto", "fa"))
        assertFalse(AppLanguage.resolveRtl("auto", "en"))
        assertFalse(AppLanguage.resolveRtl("auto", "ru"))
        assertFalse(AppLanguage.resolveRtl("auto", "tr"))
    }

    @Test fun anExplicitChoiceWinsOverTheLanguage() {
        assertTrue(AppLanguage.resolveRtl("rtl", "en"))
        assertTrue(AppLanguage.resolveRtl("rtl", "fa"))
        assertFalse(AppLanguage.resolveRtl("ltr", "ar"))
    }

    @Test fun anUnknownValueBehavesAsAuto() {
        assertTrue(AppLanguage.resolveRtl("sideways", "ar"))
        assertFalse(AppLanguage.resolveRtl("", "en"))
    }

    @Test fun isRtlUsesTheCurrentLanguageAndDirection() {
        AppLanguage.code = "en"; AppLanguage.direction = "rtl"
        assertTrue(AppLanguage.isRtl)
        AppLanguage.code = "ar"; AppLanguage.direction = "ltr"
        assertFalse(AppLanguage.isRtl)
        AppLanguage.direction = "auto"
        assertTrue(AppLanguage.isRtl)
    }

    @Test fun directionStringsAreTranslated() {
        val keys = listOf("LAYOUT DIRECTION", "Match language", "Left to right", "Right to left", "Changes the layout only. Messages always follow their own language.")
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true) }
        }
        assertEquals("Match language", AppLanguage.translate("Match language"))
    }
}

package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class IsolateTest {
    @After fun reset() { AppLanguage.code = "en" }

    @Test fun isolateWrapsInFirstStrongIsolates() {
        val s = isolate("See you tomorrow!")
        assertEquals(Char(0x2068), s.first())
        assertEquals(Char(0x2069), s.last())
        assertEquals("See you tomorrow!", s.drop(1).dropLast(1))
    }

    @Test fun youPrefixIsTranslatedAndTheBodyIsIsolatedInArabicAndFarsi() {
        AppLanguage.code = "ar"
        val ar = AppLanguage.translate("You: See you tomorrow!")
        assertTrue(ar, ar.startsWith("أنت: " + Char(0x2068)))
        assertTrue(ar, ar.endsWith("See you tomorrow!" + Char(0x2069)))
        AppLanguage.code = "fa"
        assertTrue(AppLanguage.translate("You: Hi!").startsWith("شما: " + Char(0x2068)))
    }

    @Test fun otherLanguagesAreUnchanged() {
        AppLanguage.code = "ru"
        assertEquals("Вы: Hi!", AppLanguage.translate("You: Hi!"))
    }
}

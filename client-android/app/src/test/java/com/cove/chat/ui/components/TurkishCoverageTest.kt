package com.cove.chat.ui.components

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class TurkishCoverageTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    @Test fun sentencesWithNamesAndNumbersAreTranslated() {
        AppLanguage.code = "tr"
        val samples = listOf(
            "3 conversations",
            "Forwarded 3 messages",
            "Delete 3 messages?",
            "No matches found for \"x\". Try another query or explore public channels.",
            "Couldn't download the style: x",
            "Join general on Cove: http://a",
            "Block bob?",
            "3 members · Private",
            "3 members · Public",
            "3 stickers",
            "Installed Nord",
            "Previewing Nord",
            "Reverts in 5s",
            "Checking a.covetheme…",
            "Delete Nord from this device?",
            "Minimum supported version: 1.0",
        )
        samples.forEach { assertNotEquals(it, AppLanguage.translate(it)) }
        assertEquals("3 sohbet", AppLanguage.translate("3 conversations"))
    }

    @Test fun turkishOnlyPatternsLeaveOtherLanguagesAlone() {
        AppLanguage.code = "ru"
        assertEquals("Reverts in 5s", AppLanguage.translate("Reverts in 5s"))
    }

    @Test fun upperCaseKeepsTheTurkishDot() {
        AppLanguage.code = "tr"
        assertEquals("GİZLİLİK", AppLanguage.uppercase("Gizlilik"))
        AppLanguage.code = "en"
        assertEquals("PRIVACY", AppLanguage.uppercase("privacy"))
    }

    @Test fun searchTreatsAllFourLettersAlike() {
        assertEquals(foldForSearch("istanbul"), foldForSearch("İstanbul"))
        assertEquals(foldForSearch("ışık"), foldForSearch("IŞIK"))
    }

    @Test fun searchIgnoresAccentsAndMarks() {
        assertEquals(foldForSearch("cagri"), foldForSearch("Çağrı"))
        assertEquals(foldForSearch("islem"), foldForSearch("İŞLEM"))
        assertEquals(foldForSearch("ogrenci"), foldForSearch("Öğrenci"))
        assertEquals(foldForSearch("елка"), foldForSearch("ёлка"))
        assertEquals(foldForSearch("كتب"), foldForSearch("كَتَبَ"))
        assertEquals("فارسی", foldForSearch("فارسی"))
    }
}

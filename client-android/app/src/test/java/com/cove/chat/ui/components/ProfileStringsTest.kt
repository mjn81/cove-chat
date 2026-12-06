package com.cove.chat.ui.components

import org.junit.Assert.assertTrue
import org.junit.Test

/** The strings of the full-screen direct message profile and its shared tabs must be translated in all four languages. */
class ProfileStringsTest {
    private val keys = listOf(
        "More", "Info", "Actions", "About", "Media", "Files", "Links", "GIFs", "Message", "Call", "Mute", "Unmute", "Search",
        "Video", "Whisper", "Username", "Export chat", "Block user", "Unblock", "Report user", "Clear history", "Remove conversation",
        "No files here yet.", "No links shared in this chat yet.", "Couldn't load the files.", "Unnamed file", "Search by name",
        "Search links", "Jump to message", "Load more", "Scanning messages…", "Scan older messages",
    )

    @Test fun everyStringIsTranslated() {
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            keys.forEach { assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true) }
        }
    }
}

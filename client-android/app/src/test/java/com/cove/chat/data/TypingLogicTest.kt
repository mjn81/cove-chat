package com.cove.chat.data

import com.cove.chat.ui.components.AppLanguage
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class TypingLogicTest {
    @After fun resetLanguage() { AppLanguage.code = "en" }

    private var now = 1_000L
    private var enabled = true
    private fun sender() = TypingLogic.Sender({ now }, { enabled })

    @Test fun firstKeystrokeSendsTyping() {
        assertEquals(TypingLogic.Action.Typing, sender().onTextChanged("h"))
    }

    @Test fun typingIsThrottledToOncePerThreeSeconds() {
        val s = sender()
        assertEquals(TypingLogic.Action.Typing, s.onTextChanged("h"))
        now += 2_999
        assertEquals(TypingLogic.Action.None, s.onTextChanged("he"))
        now += 1
        assertEquals(TypingLogic.Action.Typing, s.onTextChanged("hel"))
    }

    @Test fun clearingTheComposerSendsStopOnlyIfTypingWasSent() {
        val s = sender()
        assertEquals(TypingLogic.Action.None, s.onTextChanged(""))
        assertEquals(TypingLogic.Action.Typing, s.onTextChanged("a"))
        assertEquals(TypingLogic.Action.Stop, s.onTextChanged(""))
        assertEquals(TypingLogic.Action.None, s.stop())
    }

    @Test fun stopResetsTheThrottle() {
        val s = sender()
        s.onTextChanged("a")
        assertEquals(TypingLogic.Action.Stop, s.stop())
        now += 100
        assertEquals(TypingLogic.Action.Typing, s.onTextChanged("b"))
    }

    @Test fun nothingIsSentWhenDisabled() {
        enabled = false
        val s = sender()
        assertEquals(TypingLogic.Action.None, s.onTextChanged("hello"))
        assertEquals(TypingLogic.Action.None, s.stop())
    }

    @Test fun disablingMidwayStopsOnce() {
        val s = sender()
        s.onTextChanged("a")
        enabled = false
        assertEquals(TypingLogic.Action.Stop, s.onTextChanged("ab"))
        assertEquals(TypingLogic.Action.None, s.onTextChanged("abc"))
    }

    @Test fun nothingIsSentInBackgroundOrForSlashAndBlankDrafts() {
        val s = sender()
        assertEquals(TypingLogic.Action.None, s.onTextChanged("hello", active = false))
        assertEquals(TypingLogic.Action.None, s.onTextChanged("/help"))
        assertEquals(TypingLogic.Action.None, s.onTextChanged("   "))
    }

    @Test fun backgroundingAfterTypingSendsStop() {
        val s = sender()
        s.onTextChanged("a")
        assertEquals(TypingLogic.Action.Stop, s.onTextChanged("a", active = false))
    }

    @Test fun entryExpiresSixSecondsAfterTheLastEvent() {
        var st = TypingLogic.onTyping(TypingLogic.State(), "c", "u", 0)
        assertEquals(listOf("u"), TypingLogic.active(st, "c", 5_999))
        assertTrue(TypingLogic.active(st, "c", 6_000).isEmpty())
        st = TypingLogic.onTyping(st, "c", "u", 4_000)
        assertEquals(listOf("u"), TypingLogic.active(st, "c", 9_999))
        assertTrue(TypingLogic.prune(st, 10_000).isEmpty)
    }

    @Test fun pruneKeepsLiveEntriesAndReturnsSameInstanceWhenNothingExpired() {
        var st = TypingLogic.onTyping(TypingLogic.State(), "c", "old", 0)
        st = TypingLogic.onTyping(st, "c", "new", 5_000)
        assertEquals(listOf("new"), TypingLogic.active(TypingLogic.prune(st, 6_500), "c", 6_500))
        assertTrue(st === TypingLogic.prune(st, 1_000))
    }

    @Test fun stopOrMessageClearsOnlyThatUser() {
        var st = TypingLogic.onTyping(TypingLogic.State(), "c", "a", 0)
        st = TypingLogic.onTyping(st, "c", "b", 1)
        st = TypingLogic.onTyping(st, "d", "a", 2)
        st = TypingLogic.onCleared(st, "c", "a")
        assertEquals(listOf("b"), TypingLogic.active(st, "c", 10))
        assertEquals(listOf("a"), TypingLogic.active(st, "d", 10))
        st = TypingLogic.onCleared(st, "c", "b")
        assertTrue("c" !in st.byChannel)
        assertTrue(st === TypingLogic.onCleared(st, "c", "zzz"))
    }

    @Test fun typersAreListedOldestEventFirst() {
        var st = TypingLogic.onTyping(TypingLogic.State(), "c", "b", 5)
        st = TypingLogic.onTyping(st, "c", "a", 1)
        assertEquals(listOf("a", "b"), TypingLogic.active(st, "c", 6))
    }

    @Test fun summaryByNameCount() {
        assertEquals("", TypingLogic.summary(emptyList()))
        assertEquals("Alice is typing", TypingLogic.summary(listOf("Alice")))
        assertEquals("Alice and Bob are typing", TypingLogic.summary(listOf("Alice", "Bob")))
        assertEquals("3 people are typing", TypingLogic.summary(listOf("Alice", "Bob", "Cy")))
    }

    @Test fun summaryFallsBackToCountWhenANameIsUnknown() {
        assertEquals("Someone is typing", TypingLogic.summary(listOf<String?>(null)))
        assertEquals("2 people are typing", TypingLogic.summary(listOf("Alice", null)))
    }

    @Test fun summaryIsTranslated() {
        AppLanguage.code = "ru"
        assertEquals("Alice печатает", AppLanguage.translate("Alice is typing"))
        assertEquals("Alice и Bob печатают", AppLanguage.translate("Alice and Bob are typing"))
        assertEquals("Печатает 21 человек", AppLanguage.translate("21 people are typing"))
        assertEquals("Печатают 3 человека", AppLanguage.translate("3 people are typing"))
        assertEquals("Печатают 5 человек", AppLanguage.translate("5 people are typing"))
        AppLanguage.code = "ar"
        assertEquals("3 أشخاص يكتبون", AppLanguage.translate("3 people are typing"))
        assertEquals("11 شخصًا يكتبون", AppLanguage.translate("11 people are typing"))
        assertEquals("100 شخص يكتبون", AppLanguage.translate("100 people are typing"))
        AppLanguage.code = "tr"
        assertEquals("Alice yazıyor", AppLanguage.translate("Alice is typing"))
        assertEquals("yazıyor…", AppLanguage.translate("typing…"))
        AppLanguage.code = "fa"
        assertEquals("Alice و Bob در حال نوشتن هستند", AppLanguage.translate("Alice and Bob are typing"))
    }
}

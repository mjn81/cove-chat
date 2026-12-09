package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class InviteLinksTest {
    @Test
    fun findsTheCodeInAnyHostsJoinLink() {
        assertEquals("da316326-6fc71f5e628a82d", InviteLinks.code("http://localhost:5173/join/da316326-6fc71f5e628a82d"))
        assertEquals("abc123", InviteLinks.code("Join us: https://chat.example.com/join/abc123 see you!"))
    }

    @Test
    fun ignoresTextWithoutAJoinLink() {
        assertNull(InviteLinks.code("https://example.com/docs/join-us"))
        assertNull(InviteLinks.code("hello"))
    }

    @Test
    fun usesTheFirstLinkWhenThereAreSeveral() {
        assertEquals("one", InviteLinks.code("/join/one and /join/two"))
    }

    @Test
    fun shareTextNamesTheChannelAndCarriesTheUrl() {
        assertEquals("Join Design on Cove: https://x/join/c", InviteLinks.shareText("Design", "https://x/join/c"))
    }

    @Test
    fun pastedLinkIsTheWholeText() {
        assertEquals("abc-123", InviteLinks.codeOfPastedLink("https://chat.example.org/join/abc-123"))
        assertEquals("abc123", InviteLinks.codeOfPastedLink("  http://x.org/join/abc123/?ref=1 "))
        assertNull(InviteLinks.codeOfPastedLink("alice"))
        assertNull(InviteLinks.codeOfPastedLink("join the /join/ page"))
    }

    @Test
    fun joinFieldTakesALinkOrABareCode() {
        assertEquals("abc-12345678", InviteLinks.codeOfPastedInput("https://x.org/join/abc-12345678"))
        assertEquals("849df5ad-21117453193e260", InviteLinks.codeOfPastedInput(" 849df5ad-21117453193e260 "))
        assertNull(InviteLinks.codeOfPastedInput("alice"))
        assertNull(InviteLinks.codeOfPastedInput(""))
    }
}

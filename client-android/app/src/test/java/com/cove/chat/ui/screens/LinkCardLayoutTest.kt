package com.cove.chat.ui.screens

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LinkCardLayoutTest {
    @Test fun wideImagesSpanTheCardAndSquareOnesBecomeThumbnails() {
        assertTrue(LinkCardLayout.isWide(1200, 630))
        assertFalse(LinkCardLayout.isWide(400, 400))
        assertFalse(LinkCardLayout.isWide(200, 100))
        assertFalse(LinkCardLayout.isWide(1200, 0))
    }

    @Test fun videoLinksAreRecognisedByHost() {
        assertTrue(LinkCardLayout.isVideoLink("https://www.youtube.com/watch?v=abc"))
        assertTrue(LinkCardLayout.isVideoLink("https://youtu.be/abc"))
        assertTrue(LinkCardLayout.isVideoLink("https://m.vimeo.com/1"))
        assertFalse(LinkCardLayout.isVideoLink("https://example.com/youtube.com"))
    }
}

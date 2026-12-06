package com.cove.chat.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class DraftLogicTest {
    @Test fun `sync delay is about a second and a half`() {
        assertEquals(1500L, DraftLogic.SYNC_DELAY_MS)
    }

    @Test fun `a newer remote draft is taken when the composer is idle`() {
        assertTrue(DraftLogic.shouldTakeRemote(busy = false, dirty = false, localUpdatedAt = 0, remoteUpdatedAt = 100))
        assertTrue(DraftLogic.shouldTakeRemote(busy = false, dirty = false, localUpdatedAt = 50, remoteUpdatedAt = 100))
    }

    @Test fun `a focused or edited composer is never overwritten`() {
        assertFalse(DraftLogic.shouldTakeRemote(busy = true, dirty = false, localUpdatedAt = 0, remoteUpdatedAt = Long.MAX_VALUE))
        assertFalse(DraftLogic.shouldDropForRemoteDelete(busy = true, dirty = false))
    }

    @Test fun `text with a change still waiting to be sent is never overwritten`() {
        assertFalse(DraftLogic.shouldTakeRemote(busy = false, dirty = true, localUpdatedAt = 0, remoteUpdatedAt = Long.MAX_VALUE))
        assertFalse(DraftLogic.shouldDropForRemoteDelete(busy = false, dirty = true))
    }

    @Test fun `newer or equal local text wins`() {
        assertFalse(DraftLogic.shouldTakeRemote(false, false, 100, 100))
        assertFalse(DraftLogic.shouldTakeRemote(false, false, 200, 100))
    }

    @Test fun `an idle composer follows another device's deletion`() {
        assertTrue(DraftLogic.shouldDropForRemoteDelete(busy = false, dirty = false))
    }

    @Test fun `preview flattens whitespace and trims`() {
        assertEquals("hello world again", DraftLogic.preview("  hello\n\n  world   again "))
        assertEquals("", DraftLogic.preview(null))
        assertEquals("", DraftLogic.preview(" \n\t "))
    }

    @Test fun `preview cuts long text by characters not code units`() {
        val long = "😀".repeat(DraftLogic.PREVIEW_MAX + 20)
        val out = DraftLogic.preview(long)
        assertEquals(DraftLogic.PREVIEW_MAX + 1, out.codePointCount(0, out.length))
        assertTrue(out.endsWith("…"))
        assertEquals("x".repeat(DraftLogic.PREVIEW_MAX), DraftLogic.preview("x".repeat(DraftLogic.PREVIEW_MAX)))
    }

    @Test fun `a chat row shows the draft unless someone is typing`() {
        assertEquals("see you at 6", DraftLogic.rowPreview("see you at 6", someoneTyping = false))
        assertNull(DraftLogic.rowPreview("see you at 6", someoneTyping = true))
        assertNull(DraftLogic.rowPreview(null, someoneTyping = false))
        assertNull(DraftLogic.rowPreview("  ", someoneTyping = false))
    }

    @Test fun `times keep milliseconds so two edits in one second stay ordered`() {
        val a = DraftLogic.toRfc3339(1_700_000_000_123)
        val b = DraftLogic.toRfc3339(1_700_000_000_456)
        assertEquals(1_700_000_000_123, DraftLogic.parseMillis(a))
        assertEquals(1_700_000_000_456, DraftLogic.parseMillis(b))
        assertNull(DraftLogic.parseMillis("not a time"))
    }
}

package com.cove.chat.crypto

import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ZstdFrameTest {
    private val magic = byteArrayOf(0x28, 0xB5.toByte(), 0x2F, 0xFD.toByte(), 1, 2)

    @Test fun detectsTheFrameMagic() {
        assertTrue(ZstdFrame.isFrame(magic))
        assertFalse(ZstdFrame.isFrame(byteArrayOf(0x89.toByte(), 0x50, 0x4E, 0x47)))
        assertFalse(ZstdFrame.isFrame(byteArrayOf(0x28, 0xB5.toByte())))
        assertFalse(ZstdFrame.isFrame(ByteArray(0)))
    }

    @Test fun rawBodiesAreReturnedWithoutInflating() {
        val png = byteArrayOf(0x89.toByte(), 0x50, 0x4E, 0x47, 9, 9)
        val out = ZstdFrame.inflateIfCompressed(png) { error("must not inflate a raw body") }
        assertArrayEquals(png, out)
    }

    @Test fun framedBodiesAreInflated() {
        var called = false
        val out = ZstdFrame.inflateIfCompressed(magic) { called = true; byteArrayOf(7) }
        assertTrue(called)
        assertEquals(1, out.size)
    }
}

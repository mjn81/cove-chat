package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class UploadLogicTest {
    @Test fun sizesAndRates() {
        assertEquals("8.4", UploadLogic.mb(8_808_038))
        assertEquals("1.6 MB", UploadLogic.sizeLabel(1_677_722))
        assertEquals("12 KB", UploadLogic.sizeLabel(12_288))
        assertEquals("900 B", UploadLogic.sizeLabel(900))
        assertEquals("2.4", UploadLogic.speedLabel(2.4 * 1048576))
    }

    @Test fun timeLeftNeverNegative() {
        assertEquals(3, UploadLogic.secondsLeft(1_000_000, 8_000_000, 2_400_000.0))
        assertEquals(0, UploadLogic.secondsLeft(8, 8, 100.0))
        assertEquals(0, UploadLogic.secondsLeft(0, 8, 0.0))
    }

    @Test fun fractionIsClamped() {
        assertEquals(0f, UploadLogic.fraction(5, 0), 0f)
        assertEquals(1f, UploadLogic.fraction(20, 10), 0f)
        assertEquals(50, UploadLogic.percent(0.5f))
    }

    @Test fun imageDevelopsFromCoarseToFine() {
        assertEquals(32, UploadLogic.blockSize(0f))
        assertEquals(1, UploadLogic.blockSize(1f))
        var last = Int.MAX_VALUE
        for (i in 0..20) { val b = UploadLogic.blockSize(i / 20f); assertTrue(b <= last); last = b }
        assertTrue(UploadLogic.saturation(0f) < UploadLogic.saturation(0.5f))
        assertEquals(1f, UploadLogic.saturation(1f), 0f)
    }

    @Test fun amberOnlyNearTheEnd() {
        assertFalse(UploadLogic.isAmber(0.5f))
        assertTrue(UploadLogic.isAmber(0.72f))
        assertFalse(UploadLogic.isAmber(1f))
    }

    @Test fun documentBadges() {
        assertEquals("PDF", UploadLogic.badge("Q3-report.pdf"))
        assertEquals("FILE", UploadLogic.badge("README"))
        assertEquals("XLSX", UploadLogic.badge("a.b.XLSX"))
        assertEquals(0xFFC62828, UploadLogic.typeColor("x.pdf"))
        assertEquals(0xFF5F6B7A, UploadLogic.typeColor("x.unknown"))
    }
}

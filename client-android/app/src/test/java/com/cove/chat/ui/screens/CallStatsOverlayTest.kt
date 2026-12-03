package com.cove.chat.ui.screens

import com.cove.chat.data.udpmedia.UdpMediaStats
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CallStatsOverlayTest {
    @Test fun formatsRatesRoundTripAndLoss() {
        assertEquals("0.0 KB/s", formatKBps(0.0))
        assertEquals("1.5 KB/s", formatKBps(1536.0))
        assertNull(formatRtt(0.0))
        assertEquals("12 ms", formatRtt(12.4))
        assertEquals("1 ms", formatRtt(0.2))
        assertEquals("0.0", lossPercent(0, 0))
        assertEquals("5.0", lossPercent(5, 95))
    }

    @Test fun rowsListEveryCounter() {
        val s = UdpMediaStats("AES-256-GCM", 2, 2, 1200, 950, 50, 7, 6, 100, 90, 2048.0, 4096.0, 0.0, 0)
        val rows = statRows(s).toMap()
        assertEquals("AES-256-GCM", rows["Encryption"])
        assertEquals("50 (5.0%)", rows["Packets lost"])
        assertEquals("2.0 KB/s", rows["Upload"])
        assertEquals("4.0 KB/s", rows["Download"])
        assertEquals("–", rows["Round trip"])
    }
}

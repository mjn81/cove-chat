package com.cove.chat.data.udpmedia

import org.junit.Assert.assertEquals
import org.junit.Test

class UdpMediaStatsTest {
    @Test fun seqTrackerCountsOnlyPacketsThatNeverArrive() {
        val t = SeqTracker()
        for (s in listOf(0L, 1L, 4L)) t.record(0, s) // 2 and 3 are missing
        assertEquals(2L, t.lost())
        t.record(0, 3) // reordered, arrives late
        assertEquals(1L, t.lost())
        t.record(0, 2)
        assertEquals(0L, t.lost())
    }

    @Test fun seqTrackerTracksEpochsSeparatelyAndKeepsLossOfOldOnes() {
        val t = SeqTracker()
        t.record(0, 0); t.record(0, 2) // one lost in epoch 0
        t.record(1, 0); t.record(1, 1)
        assertEquals(1L, t.lost())
        t.record(2, 0); t.record(3, 0) // epoch 0 is folded away but its loss stays
        t.record(4, 0)
        assertEquals(1L, t.lost())
    }

    @Test fun rateTrackerNeedsAnIntervalAndReusesRatesInsideTheMinimumWindow() {
        val r = RateTracker()
        assertEquals(0.0 to 0.0, r.update(1_000, 0, 0)) // first call: no interval
        assertEquals(2048.0 to 4096.0, r.update(2_000, 2048, 4096)) // one second later
        assertEquals(2048.0 to 4096.0, r.update(2_100, 9999, 9999)) // too soon: previous rates
        assertEquals(1000.0 to 0.0, r.update(3_000, 2048 + 1000, 4096)) // measured from the last accepted snapshot
    }
}

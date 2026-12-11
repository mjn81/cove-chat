package com.cove.chat.data

import com.cove.chat.data.remote.ReconnectBackoff
import org.junit.Assert.assertEquals
import org.junit.Test

class ReconnectBackoffTest {
    @Test
    fun theFirstRetryIsNearlyImmediateThenDoublesUpToTheCap() {
        val b = ReconnectBackoff()
        val seen = List(10) { b.next() }
        assertEquals(listOf(250L, 500L, 1_000L, 2_000L, 4_000L, 8_000L, 16_000L, 30_000L, 30_000L, 30_000L), seen)
    }

    @Test
    fun doublesUpToTheCap() {
        val b = ReconnectBackoff(3_000, 30_000)
        val seen = List(7) { b.next() }
        assertEquals(listOf(3_000L, 6_000L, 12_000L, 24_000L, 30_000L, 30_000L, 30_000L), seen)
    }

    @Test
    fun resetStartsOverAfterAConnection() {
        val b = ReconnectBackoff()
        repeat(4) { b.next() }
        b.reset()
        assertEquals(250L, b.next())
    }
}

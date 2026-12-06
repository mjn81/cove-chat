package com.cove.chat.data

import com.cove.chat.data.remote.ReconnectBackoff
import org.junit.Assert.assertEquals
import org.junit.Test

class ReconnectBackoffTest {
    @Test
    fun doublesUpToTheCap() {
        val b = ReconnectBackoff(3_000, 30_000)
        val seen = List(7) { b.next() }
        assertEquals(listOf(3_000L, 6_000L, 12_000L, 24_000L, 30_000L, 30_000L, 30_000L), seen)
    }

    @Test
    fun resetStartsOverAfterAConnection() {
        val b = ReconnectBackoff(3_000, 30_000)
        repeat(4) { b.next() }
        b.reset()
        assertEquals(3_000L, b.next())
    }
}

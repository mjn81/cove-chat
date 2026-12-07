package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class MuteChoicesTest {
    @Test fun offersTheFourLengthsEveryEntryPointShares() {
        assertEquals(listOf("Mute for 1 hour", "Mute for 8 hours", "Mute for 1 day", "Mute always"), MuteChoices.all.map { it.first })
    }

    @Test fun lengthsAreInHoursAndAlwaysIsOpenEnded() {
        val hour = 3_600_000L
        assertEquals(listOf<Long?>(hour, 8 * hour, 24 * hour, null), MuteChoices.all.map { it.second })
        assertNull(MuteChoices.all.last().second)
    }

    @Test fun aPickedLengthBecomesAFutureMuteAndAlwaysIsTheServerSentinel() {
        val now = 1_000_000_000_000L
        MuteChoices.all.forEach { (_, d) ->
            val until = if (d == null) ChatListLogic.MUTED_ALWAYS else ChatListLogic.muteUntil(now, d)
            assertTrue(ChatListLogic.isMuted(until, now))
        }
        assertTrue(ChatListLogic.isMutedAlways(ChatListLogic.MUTED_ALWAYS))
    }
}

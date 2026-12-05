package com.cove.chat.data

import com.cove.chat.data.model.Message
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CatchUpTest {
    private fun m(id: String) = Message(id = id, channelId = "c", senderId = "u", ciphertext = "", nonce = "")
    private fun merged(loaded: List<String>, latest: List<String>) =
        mergeLatestPage(loaded.map(::m), latest.map(::m))?.map { it.id }

    @Test fun addsMissedMessagesAndKeepsOlderOnes() =
        assertEquals(listOf("5", "4", "3", "2", "1"), merged(listOf("3", "2", "1"), listOf("5", "4", "3")))

    @Test fun removesWhatWasDeletedMeanwhile() =
        assertEquals(listOf("4", "2", "1"), merged(listOf("4", "3", "2", "1"), listOf("4", "2")))

    @Test fun keepsAMessageThatArrivedDuringTheFetch() =
        assertEquals(listOf("9", "3", "2"), merged(listOf("9", "2"), listOf("3", "2")))

    @Test fun startsOverWhenMoreThanAPageWasMissed() = assertNull(merged(listOf("2", "1"), listOf("9", "8")))
}

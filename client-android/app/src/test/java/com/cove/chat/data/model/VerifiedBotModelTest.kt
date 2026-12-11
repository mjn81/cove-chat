package com.cove.chat.data.model

import com.cove.chat.bots.Bot
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** The server decides who is verified: the clients only read the flag. Older servers omit it, so it defaults to false. */
class VerifiedBotModelTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }

    @Test
    fun userSummaryReadsTheVerifiedFlag() {
        val bot = json.decodeFromString<UserSummary>("""{"id":"b1","username":"welcome","is_bot":true,"verified":true}""")
        assertTrue(bot.isBot)
        assertTrue(bot.verified)
    }

    @Test
    fun userSummaryFromAnOlderServerIsNotVerified() {
        val bot = json.decodeFromString<UserSummary>("""{"id":"b2","username":"oldbot","is_bot":true}""")
        assertFalse(bot.verified)
    }

    @Test
    fun channelFlagsVerifiedMembers() {
        val channel = json.decodeFromString<Channel>(
            """{"id":"c1","members":["me","b1","b2"],"member_bots":{"b1":true,"b2":true},"member_verified":{"b1":true}}"""
        )
        assertEquals(true, channel.memberVerified["b1"])
        assertNull(channel.memberVerified["b2"])
    }

    @Test
    fun channelWithoutTheFieldHasNoVerifiedMembers() {
        val channel = json.decodeFromString<Channel>("""{"id":"c2","members":["a","b"]}""")
        assertTrue(channel.memberVerified.isEmpty())
    }

    @Test
    fun botReadsTheVerifiedFlagAndItsSource() {
        val bot = json.decodeFromString<Bot>("""{"id":"b1","username":"welcome","verified":true,"verified_source":"marketplace"}""")
        assertTrue(bot.verified)
        assertEquals("marketplace", bot.verifiedSource)
        assertFalse(json.decodeFromString<Bot>("""{"id":"b3","username":"plain"}""").verified)
    }
}

package com.cove.chat.data.model

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Federation payload fields (phase 3.6): the channel flags the remote side, own messages carry a delivery state. */
class FederationModelsTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }

    @Test
    fun channelParsesTheFederationFields() {
        val channel = json.decodeFromString<Channel>(
            """{"id":"ch1","members":["me","them"],"member_remote":{"them":true},""" +
                """"member_domains":{"them":"b.fed.test"},"federated_domain":"b.fed.test"}"""
        )
        assertEquals("b.fed.test", channel.federatedDomain)
        assertEquals(true, channel.isFederated)
        assertEquals("b.fed.test", channel.remoteDomainOf("them"))
        assertNull(channel.remoteDomainOf("me"))
    }

    @Test
    fun channelWithoutFederationStillParsesAndDefaultsToLocal() {
        val channel = json.decodeFromString<Channel>("""{"id":"ch2","members":["a","b"]}""")
        assertEquals("", channel.federatedDomain)
        assertEquals(false, channel.isFederated)
        assertNull(channel.remoteDomainOf("b"))
    }

    @Test
    fun messageParsesDeliveryAndError() {
        val message = json.decodeFromString<Message>(
            """{"id":"m1","channel_id":"ch1","sender_id":"me","ciphertext":"x","nonce":"n",""" +
                """"delivery":"failed","delivery_error":"queue_full"}"""
        )
        assertEquals("failed", message.delivery)
        assertEquals("queue_full", message.deliveryError)
    }

    @Test
    fun messageWithoutDeliveryDefaultsToBlank() {
        val message = json.decodeFromString<Message>("""{"id":"m2","channel_id":"ch1","sender_id":"me","ciphertext":"x","nonce":"n"}""")
        assertEquals("", message.delivery)
        assertNull(message.deliveryError)
    }

    @Test
    fun deliveryUpdateEventParses() {
        val update = json.decodeFromString<DeliveryUpdate>(
            """{"channel_id":"ch1","message_id":"m1","delivery":"delivered","error":""}"""
        )
        assertEquals("ch1", update.channelId)
        assertEquals("m1", update.messageId)
        assertEquals("delivered", update.delivery)
        assertEquals("", update.error)
    }

    @Test fun aSharedChannelNamesTheServersItCrossesTo() {
        val home = Channel(id = "c", name = "team", federatedDomains = listOf("b.fed.test", "c.fed.test"))
        assertEquals(listOf("b.fed.test", "c.fed.test"), home.otherServers)
        assertEquals(listOf("a.fed.test"), Channel(id = "m", name = "team", federatedDomain = "a.fed.test").otherServers)
        assertEquals(emptyList<String>(), Channel(id = "l", name = "team").otherServers)
    }
}

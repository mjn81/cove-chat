package com.cove.chat.data.model

import com.cove.chat.ui.components.AppLanguage
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PinLogicTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private fun channel(
        name: String = "team",
        members: List<String> = listOf("a", "b", "c"),
        kind: String = "",
        membersCanPin: Boolean = false,
        federatedDomains: List<String> = emptyList(),
        federatedDomain: String = ""
    ) = Channel(
        id = "c1", name = name, members = members, kind = kind, membersCanPin = membersCanPin,
        federatedDomains = federatedDomains, federatedDomain = federatedDomain
    )

    private fun msg(id: String, sentAt: String) =
        Message(id = id, channelId = "c1", senderId = "s", ciphertext = "", nonce = "", sentAt = sentAt)

    private fun pin(id: String, pinnedAt: String) =
        PinnedMessage(messageId = id, pinnedBy = "a", pinnedAt = pinnedAt, message = msg(id, "2026-01-01T00:00:00Z"))

    @Test fun adminsPinInChannelsAndMembersOnlyWhenAllowed() {
        assertFalse(PinLogic.canPin(channel(), myRole = 0))
        assertTrue(PinLogic.canPin(channel(), myRole = 10))
        assertTrue(PinLogic.canPin(channel(), myRole = 20))
        assertTrue(PinLogic.canPin(channel(membersCanPin = true), myRole = 0))
    }

    @Test fun bothPeoplePinInADirectMessageAndTheOwnerInSavedMessages() {
        assertTrue(PinLogic.canPin(channel(name = "", members = listOf("a", "b")), myRole = 0))
        assertTrue(PinLogic.canPin(channel(name = "", members = listOf("a"), kind = "saved"), myRole = 0))
    }

    @Test fun nobodyPinsInAChatSharedWithAnotherServer() {
        assertFalse(PinLogic.canPin(channel(federatedDomains = listOf("x.example"), membersCanPin = true), myRole = 20))
        assertFalse(PinLogic.canPin(channel(name = "", members = listOf("a", "b"), federatedDomain = "x.example"), myRole = 0))
        assertFalse(PinLogic.available(channel(federatedDomains = listOf("x.example"))))
        assertTrue(PinLogic.available(channel()))
    }

    @Test fun theBarCyclesToTheNextOlderPinAndWraps() {
        assertEquals(1, PinLogic.nextIndex(0, 3))
        assertEquals(2, PinLogic.nextIndex(1, 3))
        assertEquals(0, PinLogic.nextIndex(2, 3))
        assertEquals(0, PinLogic.nextIndex(0, 1))
        assertEquals(0, PinLogic.nextIndex(4, 0))
    }

    @Test fun theCounterIsOneBasedAndStaysInsideTheList() {
        assertEquals(1 to 5, PinLogic.position(0, 5))
        assertEquals(5 to 5, PinLogic.position(4, 5))
        assertEquals(5 to 5, PinLogic.position(9, 5))
        assertEquals(0 to 0, PinLogic.position(0, 0))
        assertEquals(2, PinLogic.clamp(7, 3))
        assertEquals(0, PinLogic.clamp(-1, 3))
    }

    @Test fun withoutDropsAPinAndKeepsTheSameListWhenNotPinned() {
        val pins = listOf(pin("b", "2026-01-02T00:00:00Z"), pin("a", "2026-01-01T12:00:00Z"))
        assertEquals(listOf("a"), PinLogic.without(pins, "b").map { it.messageId })
        assertTrue(PinLogic.without(pins, "zzz") === pins)
    }

    @Test fun eventLinesGoUnderTheNewestMessageNotNewerThanThePin() {
        val messages = listOf(msg("m3", "2026-01-01T10:30:00Z"), msg("m2", "2026-01-01T10:20:00Z"), msg("m1", "2026-01-01T10:10:00Z"))
        val events = PinLogic.eventsByMessage(
            messages,
            listOf(pin("m1", "2026-01-01T10:25:00Z"), pin("m2", "2026-01-01T10:22:00.5Z"), pin("m3", "2026-01-01T11:00:00Z"))
        )
        assertEquals(listOf("m3"), events["m3"]?.map { it.messageId })
        // Two pins between the same messages keep time order: the newer first.
        assertEquals(listOf("m1", "m2"), events["m2"]?.map { it.messageId })
        assertEquals(null, events["m1"])
    }

    @Test fun aPinOlderThanEveryLoadedMessageIsLeftOut() {
        val messages = listOf(msg("m2", "2026-01-01T10:20:00Z"), msg("m1", "2026-01-01T10:10:00Z"))
        assertTrue(PinLogic.eventsByMessage(messages, listOf(pin("old", "2026-01-01T09:00:00Z"))).isEmpty())
        assertTrue(PinLogic.eventsByMessage(emptyList(), listOf(pin("x", "2026-01-01T09:00:00Z"))).isEmpty())
        assertTrue(PinLogic.eventsByMessage(messages, emptyList()).isEmpty())
    }

    @Test fun snippetFlattensAndCuts() {
        assertEquals("one two three", PinLogic.snippet("one\n\n two   three"))
        val cut = PinLogic.snippet("x".repeat(200))
        assertEquals(90, cut.length)
        assertTrue(cut.endsWith("…"))
    }

    @Test fun decodesTheServerPayloads() {
        val json = Json { ignoreUnknownKeys = true }
        val update = json.decodeFromString<PinsUpdate>(
            """{"channel_id":"c1","message_id":"m1","pinned":true,"pinned_by":"u1","pinned_at":"2026-01-01T00:00:00Z","actor_id":"u1","extra":1}"""
        )
        assertEquals(PinsUpdate("c1", "m1", true, "u1", "2026-01-01T00:00:00Z", "u1"), update)
        val list = json.decodeFromString<PinList>(
            """{"items":[{"message_id":"m1","pinned_by":"u1","pinned_at":"2026-01-01T00:00:00Z","message":{"id":"m1","channel_id":"c1","sender_id":"s","ciphertext":"","nonce":""}}]}"""
        )
        assertEquals("m1", list.items.single().message.id)
    }

    @Test fun counterAndEventLineAreTranslated() {
        AppLanguage.code = "ru"
        assertEquals("Закреплено 2/5", AppLanguage.translate("Pinned 2/5"))
        assertEquals("Alice закрепил(а) сообщение", AppLanguage.translate("Alice pinned a message"))
        AppLanguage.code = "tr"
        assertEquals("Sabitlenen 2/5", AppLanguage.translate("Pinned 2/5"))
        AppLanguage.code = "ar"
        assertEquals("مثبّتة 2/5", AppLanguage.translate("Pinned 2/5"))
        AppLanguage.code = "fa"
        assertEquals("اعضا می‌توانند پیام سنجاق کنند", AppLanguage.translate("Members can pin messages"))
    }
}

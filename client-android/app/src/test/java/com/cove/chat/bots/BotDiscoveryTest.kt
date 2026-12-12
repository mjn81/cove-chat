package com.cove.chat.bots

import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.BotDiscoveryKeys
import com.cove.chat.ui.components.Translations
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class BotDiscoveryTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }

    private fun card(add: Boolean) = BotCard(id = "1", username = "a", canAddToChat = add, listed = true)

    @Test fun exploreSubtitleLeadsWithTheCommandCountSoALongDescriptionCannotHideIt() {
        val long = "Multilingual Professor Digital-Twin assistant with custom course prompts, hybrid lecture-note retrieval"
        assertEquals("13 commands · $long", BotDiscoveryLogic.exploreSubtitle(long, 13))
        assertEquals("1 command · rolls dice", BotDiscoveryLogic.exploreSubtitle("  rolls dice ", 1))
        assertEquals("0 commands · No description", BotDiscoveryLogic.exploreSubtitle("", 0))
    }

    @Test fun parsesABotProfile() {
        val b = json.decodeFromString<BotCard>(
            """{"id":"b1","username":"welcome","name":"Welcome","description":"Greets people","verified":true,
            "kind":"marketplace","listed":true,"online":true,"commands":[{"name":"hello","description":"Say hi"}],
            "can_add_to_chat":false,"can_message":true,"author":"Cove","added_by":"admin","future_field":1}"""
        )
        assertTrue(b.verified && b.listed && b.online && b.canMessage)
        assertFalse(b.canAddToChat)
        assertEquals("hello", b.commands.single().name)
        assertEquals("Welcome", b.title)
        assertEquals("admin", b.addedBy)
    }

    @Test fun minimalCardUsesDefaults() {
        val b = json.decodeFromString<BotCard>("""{"id":"b2","username":"plain"}""")
        assertEquals("plain", b.title)
        assertTrue(b.canMessage)
        assertFalse(b.canAddToChat)
        assertTrue(b.commands.isEmpty())
    }

    @Test fun readsTheListedEvent() {
        val e = json.decodeFromString<BotListedEvent>("""{"user_id":"b1","listed":false}""")
        assertEquals("b1", e.userId)
        assertFalse(e.listed)
    }

    @Test fun refOfReadsLocalAndFederatedNames() {
        assertEquals(ProfileRef.Local("alice"), BotDiscoveryLogic.refOf("@alice"))
        assertEquals(ProfileRef.Local("alice"), BotDiscoveryLogic.refOf(" alice "))
        assertEquals(ProfileRef.Remote("alice", "chat.example.org"), BotDiscoveryLogic.refOf("alice@Chat.Example.org"))
        assertEquals(ProfileRef.Remote("alice", "chat.example.org"), BotDiscoveryLogic.refOf("@alice~chat.example.org"))
        assertEquals("alice@chat.example.org", (BotDiscoveryLogic.refOf("alice~chat.example.org") as ProfileRef.Remote).address)
        assertNull(BotDiscoveryLogic.refOf("@"))
        assertNull(BotDiscoveryLogic.refOf("alice@nodot"))
    }

    @Test fun addToChatNeedsPermissionAndAnAdministeredGroup() {
        assertFalse(BotDiscoveryLogic.showAddToChat(card(false), 3))
        assertFalse(BotDiscoveryLogic.showAddToChat(card(true), 0))
        assertTrue(BotDiscoveryLogic.showAddToChat(card(true), 1))
    }

    @Test fun everyDiscoveryStringIsTranslated() {
        listOf("fa" to Translations.fa, "ar" to Translations.ar, "ru" to Translations.ru, "tr" to Translations.tr).forEach { (lang, table) ->
            (BotDiscoveryKeys + listOf("Message", "Commands", "Version", "Try again", "Close", "Bot added")).forEach {
                assertTrue("$lang is missing \"$it\"", table[it]?.isNotBlank() == true)
            }
        }
        AppLanguage.code = "en"
    }
}

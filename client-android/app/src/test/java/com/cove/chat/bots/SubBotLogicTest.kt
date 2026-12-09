package com.cove.chat.bots

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class SubBotLogicTest {
    private fun bot(id: String, parent: String? = null, subs: Int = 0) =
        Bot(id = id, username = id, parentBotId = parent, subBotCount = subs)

    @Test fun viaLabelIsOnlyForSubBots() {
        assertNull(SubBotLogic.viaLabel(null))
        assertNull(SubBotLogic.viaLabel(""))
        assertNull(SubBotLogic.viaLabel("   "))
        assertEquals("via @parentbot", SubBotLogic.viaLabel("parentbot"))
        assertEquals("via @parentbot", SubBotLogic.viaLabel(" parentbot "))
    }

    @Test fun groupsSubBotsUnderTheirParentKeepingOrder() {
        val groups = SubBotLogic.group(listOf(bot("a"), bot("k1", "a"), bot("b"), bot("k2", "a")))
        assertEquals(listOf("a", "b"), groups.map { it.bot.id })
        assertEquals(listOf("k1", "k2"), groups[0].subs.map { it.id })
        assertTrue(groups[1].subs.isEmpty())
    }

    @Test fun aSubBotWithoutItsParentInTheListStaysAsARow() {
        val groups = SubBotLogic.group(listOf(bot("k1", "gone")))
        assertEquals(listOf("k1"), groups.map { it.bot.id })
    }

    @Test fun subBotsDoNotCountTowardTheOwnLimit() {
        assertEquals(2, SubBotLogic.ownCount(listOf(bot("a"), bot("b"), bot("k1", "a"), bot("k2", "a"))))
    }

    @Test fun deleteMessageSaysHowManySubBotsGoToo() {
        assertEquals(
            "Delete a? It is removed from every channel and its token stops working. Its past messages stay.",
            SubBotLogic.deleteMessage(bot("a"))
        )
        assertTrue(SubBotLogic.deleteMessage(bot("a", subs = 2)).contains("Its sub-bots are deleted too (2)."))
    }
}

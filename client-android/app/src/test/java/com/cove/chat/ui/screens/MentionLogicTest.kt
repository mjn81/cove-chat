package com.cove.chat.ui.screens

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class MentionLogicTest {
    private val now = 1_800_000_000_000L
    private val members = listOf(MentionMember("u1", "Alice"), MentionMember("u2", "bob"), MentionMember("me", "Me"))

    private fun ch(muted: String? = null, members: Int = 3, role: Int = 0) =
        Channel(id = "c", mutedUntil = muted, members = List(members) { "m$it" }, userRole = role)

    private fun msg(sender: String = "u1", mentions: List<String> = emptyList(), everyone: Boolean = false, here: Boolean = false) =
        Message(id = "x", channelId = "c", senderId = sender, ciphertext = "", nonce = "", mentions = mentions, mentionEveryone = everyone, mentionHere = here)

    // ---- extractor ----

    @Test fun extractsMembersCaseInsensitivelyOnce() {
        val r = MentionExtractor.extract("hi @alice and @BOB, @Alice again", members, "me", true)
        assertEquals(listOf("u1", "u2"), r.userIds)
        assertFalse(r.everyone)
        assertFalse(r.here)
    }

    @Test fun neverMentionsSelf() {
        assertEquals(emptyList<String>(), MentionExtractor.extract("@me hello", members, "me", true).userIds)
    }

    @Test fun wholeWordOnly() {
        assertEquals(emptyList<String>(), MentionExtractor.extract("@alicex @bo", members, "me", true).userIds)
        assertEquals(listOf("u1"), MentionExtractor.extract("(@alice)", members, "me", true).userIds)
    }

    @Test fun emailIsNotAMention() {
        assertEquals(emptyList<String>(), MentionExtractor.extract("write to x@alice.com", members, "me", true).userIds)
    }

    @Test fun everyoneAndHereNeedPermission() {
        val allowed = MentionExtractor.extract("@everyone and @here", members, "me", true)
        assertTrue(allowed.everyone)
        assertTrue(allowed.here)
        val denied = MentionExtractor.extract("@everyone and @here", members, "me", false)
        assertFalse(denied.everyone)
        assertFalse(denied.here)
    }

    @Test fun noAtMeansNothing() {
        assertEquals(MentionExtractor.Result.NONE, MentionExtractor.extract("plain text", members, "me", true))
    }

    @Test fun capsAtFiftyIds() {
        val many = (1..80).map { MentionMember("id$it", "user$it") }
        val text = (1..80).joinToString(" ") { "@user$it" }
        assertEquals(50, MentionExtractor.extract(text, many, "me", true).userIds.size)
    }

    @Test fun unicodeNamesMatch() {
        val fa = listOf(MentionMember("p", "سارا"))
        assertEquals(listOf("p"), MentionExtractor.extract("سلام @سارا", fa, "me", false).userIds)
    }

    // ---- permission ----

    @Test fun mentionAllPermission() {
        assertTrue(MentionLogic.canMentionAll(10, 0))
        assertTrue(MentionLogic.canMentionAll(2, 0))
        assertFalse(MentionLogic.canMentionAll(11, 0))
        assertFalse(MentionLogic.canMentionAll(11, 5))
        assertTrue(MentionLogic.canMentionAll(11, 10))
        assertTrue(MentionLogic.canMentionAll(500, 20))
        assertFalse(MentionLogic.canMentionAll(null))
    }

    // ---- message kind ----

    @Test fun kindOfMessage() {
        assertEquals(MentionKind.DIRECT, MentionLogic.kindFor(msg(mentions = listOf("me")), "me"))
        assertEquals(MentionKind.EVERYONE, MentionLogic.kindFor(msg(everyone = true), "me"))
        assertEquals(MentionKind.EVERYONE, MentionLogic.kindFor(msg(here = true), "me"))
        assertEquals(MentionKind.DIRECT, MentionLogic.kindFor(msg(mentions = listOf("me"), everyone = true), "me"))
        assertEquals(MentionKind.NONE, MentionLogic.kindFor(msg(mentions = listOf("u2")), "me"))
    }

    @Test fun ownMessagesNeverMentionMe() {
        assertEquals(MentionKind.NONE, MentionLogic.kindFor(msg(sender = "me", mentions = listOf("me"), everyone = true), "me"))
        assertFalse(MentionLogic.mentionsMe(msg(sender = "me", everyone = true), "me"))
    }

    // ---- notification decision ----

    @Test fun directMentionNotifiesWhileMuted() {
        assertTrue(MentionLogic.mentionNotifyDecision(ch(muted = ChatListLogic.MUTED_ALWAYS), MentionKind.DIRECT, false, now))
    }

    @Test fun everyoneWhileMutedFollowsTheSetting() {
        val muted = ch(muted = ChatListLogic.MUTED_ALWAYS)
        assertFalse(MentionLogic.mentionNotifyDecision(muted, MentionKind.EVERYONE, false, now))
        assertTrue(MentionLogic.mentionNotifyDecision(muted, MentionKind.EVERYONE, true, now))
    }

    @Test fun unmutedAlwaysNotifies() {
        for (kind in MentionKind.values()) for (setting in listOf(false, true)) {
            assertTrue(MentionLogic.mentionNotifyDecision(ch(), kind, setting, now))
        }
    }

    @Test fun plainMessageWhileMutedStaysQuiet() {
        assertFalse(MentionLogic.mentionNotifyDecision(ch(muted = ChatListLogic.MUTED_ALWAYS), MentionKind.NONE, true, now))
    }

    @Test fun strongNamesContainUserEveryoneHere() {
        assertEquals(setOf("alice", "everyone", "here"), MentionLogic.strongNames("Alice"))
        assertEquals(setOf("everyone", "here"), MentionLogic.strongNames(null))
    }

    // ---- cycler ----

    @Test fun cyclerSeedsOldestFirstAndCycles() {
        val c = MentionCycler()
        c.seed(listOf("c", "b", "a")) // server answers newest first
        assertEquals(3, c.count)
        assertEquals("a", c.next())
        assertEquals("b", c.next())
        assertEquals("c", c.next())
        assertEquals("a", c.next())
    }

    @Test fun reachedRemovesAndKeepsOrder() {
        val c = MentionCycler()
        c.seed(listOf("c", "b", "a"))
        val first = c.next()!!
        c.reached(first)
        assertEquals(2, c.count)
        assertEquals("b", c.next())
        c.reached("b")
        assertEquals("c", c.next())
        c.reached("c")
        assertEquals(0, c.count)
        assertNull(c.next())
    }

    @Test fun liveMentionsAppendAndDeduplicate() {
        val c = MentionCycler()
        c.seed(listOf("b", "a"))
        c.add("z")
        c.add("z")
        c.add("a")
        assertEquals(listOf("a", "b", "z"), c.snapshot)
    }

    @Test fun reachingAMessageOutOfTurnIsFine() {
        val c = MentionCycler()
        c.seed(listOf("c", "b", "a"))
        c.next() // a
        c.reached("c")
        assertEquals(listOf("a", "b"), c.snapshot)
        assertEquals("b", c.next())
        c.reached("zzz")
        assertEquals(2, c.count)
    }

    @Test fun specialRowsFilterByPrefix() {
        assertEquals(listOf("everyone", "here"), filterSpecialMentions(""))
        assertEquals(listOf("everyone"), filterSpecialMentions("EV"))
        assertEquals(listOf("here"), filterSpecialMentions("he"))
        assertEquals(emptyList<String>(), filterSpecialMentions("al"))
    }

    @Test fun mentionStringsExistInEveryLanguage() {
        val keys = listOf(
            "Notify everyone in this chat", "Notify members who are online", "Notify for @everyone in muted chats",
            "{sender} mentioned you in {chat}", "Next mention"
        )
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            val table = com.cove.chat.ui.components.Translations.table(lang)!!
            for (k in keys) {
                val v = table[k]
                assertTrue("$lang is missing '$k'", v != null && v != k)
            }
            assertTrue(table.getValue("{sender} mentioned you in {chat}").let { "{sender}" in it && "{chat}" in it })
        }
    }

    @Test fun emptyCyclerHasNothing() {
        val c = MentionCycler()
        assertNull(c.next())
        c.seed(emptyList())
        assertEquals(0, c.count)
    }
}

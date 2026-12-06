package com.cove.chat.data.model

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ReactionLogicTest {
    private val me = "u-me"
    private fun upd(emoji: String, user: String, added: Boolean, count: Int, msg: String = "m1") =
        ReactionUpdate("c1", msg, emoji, user, added, count)

    private fun msg(id: String, reactions: List<Reaction> = emptyList()) =
        Message(id = id, channelId = "c1", senderId = "s", ciphertext = "", nonce = "", reactions = reactions)

    @Test fun addCreatesChipAndMarksMine() {
        val r = ReactionLogic.apply(emptyList(), upd("👍", me, true, 1), me)
        assertEquals(listOf(Reaction("👍", 1, true, listOf(me))), r)
    }

    @Test fun otherUserAddsKeepsMineFalse() {
        val r = ReactionLogic.apply(emptyList(), upd("👍", "u2", true, 1), me)
        assertFalse(r.single().me)
        assertEquals(listOf("u2"), r.single().userIds)
    }

    @Test fun countFromEventIsAuthoritative() {
        val start = listOf(Reaction("❤️", 12, false, (1..10).map { "x$it" }))
        val r = ReactionLogic.apply(start, upd("❤️", "u99", true, 13), me)
        assertEquals(13, r.single().count)
        assertEquals(10, r.single().userIds.size)
        assertFalse("u99" in r.single().userIds) // the list stays the first ten reactors
    }

    @Test fun removeDropsChipAtZeroAndClearsMe() {
        val start = listOf(Reaction("👍", 1, true, listOf(me)), Reaction("😂", 2, false, listOf("a", "b")))
        val r = ReactionLogic.apply(start, upd("👍", me, false, 0), me)
        assertEquals(listOf("😂"), r.map { it.emoji })
    }

    @Test fun removeKeepsChipWhenOthersRemain() {
        val start = listOf(Reaction(":party:", 2, true, listOf("a", me)))
        val r = ReactionLogic.apply(start, upd(":party:", me, false, 1), me)
        assertEquals(Reaction(":party:", 1, false, listOf("a")), r.single())
    }

    @Test fun duplicateAddDoesNotDuplicateUser() {
        val start = listOf(Reaction("👍", 1, true, listOf(me)))
        val r = ReactionLogic.apply(start, upd("👍", me, true, 1), me)
        assertEquals(listOf(me), r.single().userIds)
    }

    @Test fun toggleDecidesAddOrRemove() {
        val rs = listOf(Reaction("👍", 2, true, listOf(me, "a")), Reaction("😂", 1, false, listOf("a")))
        assertTrue(ReactionLogic.shouldRemove(rs, "👍"))
        assertFalse(ReactionLogic.shouldRemove(rs, "😂"))
        assertFalse(ReactionLogic.shouldRemove(rs, "🙏"))
    }

    @Test fun replacingMyReactionShowsAsRemoveOldThenAddNew() {
        val start = listOf(Reaction("👍", 2, true, listOf("a", me)))
        // The server announces a replacement as two events, in this order.
        val afterRemove = ReactionLogic.apply(start, upd("👍", me, false, 1), me)
        assertEquals(listOf(Reaction("👍", 1, false, listOf("a"))), afterRemove)
        val afterAdd = ReactionLogic.apply(afterRemove, upd("❤️", me, true, 1), me)
        assertEquals(listOf("👍", "❤️"), afterAdd.map { it.emoji })
        assertEquals("❤️", ReactionLogic.mine(afterAdd))
        assertEquals(listOf(false, true), afterAdd.map { it.me })
    }

    @Test fun replacementDropsMyOldEmojiWhenItHadNoOtherReactors() {
        val start = listOf(Reaction("👍", 1, true, listOf(me)))
        val r = ReactionLogic.apply(ReactionLogic.apply(start, upd("👍", me, false, 0), me), upd("😂", me, true, 1), me)
        assertEquals(listOf(Reaction("😂", 1, true, listOf(me))), r)
    }

    @Test fun tappingMyOwnEmojiRemovesAndAnyOtherEmojiReplaces() {
        val rs = listOf(Reaction("👍", 1, true, listOf(me)), Reaction("😂", 1, false, listOf("a")))
        assertTrue(ReactionLogic.shouldRemove(rs, "👍")) // toggle off
        assertFalse(ReactionLogic.shouldRemove(rs, "😂")) // reaction_add: the server replaces mine
        assertFalse(ReactionLogic.shouldRemove(rs, "🙏"))
        assertNull(ReactionLogic.blockedCode(rs, "🙏")) // no per-user limit any more
        val off = ReactionLogic.apply(rs, upd("👍", me, false, 0), me)
        assertNull(ReactionLogic.mine(off))
    }

    @Test fun mineIsNullWithoutMyReaction() {
        assertNull(ReactionLogic.mine(listOf(Reaction("👍", 1, false, listOf("a")))))
        assertNull(ReactionLogic.mine(emptyList()))
    }

    @Test fun clientPreChecksLimits() {
        val full = (1..20).map { Reaction("e$it", 1, false, listOf("x")) }
        assertEquals("reaction_limit", ReactionLogic.blockedCode(full, "new"))
        assertNull(ReactionLogic.blockedCode(full, "e1")) // joining an existing emoji does not add a new one
    }

    @Test fun editKeepsKnownReactions() {
        val old = msg("m1", listOf(Reaction("👍", 1, true, listOf(me))))
        assertEquals(old.reactions, ReactionLogic.keepReactions(old, msg("m1")).reactions)
        assertTrue(ReactionLogic.keepReactions(null, msg("m1")).reactions.isEmpty())
    }

    @Test fun historyMergeTakesServerReactionsOnly() {
        val shown = listOf(msg("m3"), msg("m2", listOf(Reaction("👍", 1, false, listOf("a")))), msg("m1", listOf(Reaction("😂", 1, true, listOf(me)))))
        val page = listOf(msg("m2", listOf(Reaction("👍", 2, true, listOf("a", me)))), msg("m3"))
        val merged = ReactionLogic.mergeHistory(shown, page)
        assertEquals(listOf("m3", "m2", "m1"), merged.map { it.id })
        assertEquals(2, merged[1].reactions.single().count)
        assertEquals("😂", merged[2].reactions.single().emoji) // not on the page: untouched
    }

    @Test fun whoReactedListsNamesAndRemainder() {
        val (names, more) = ReactionLogic.whoReacted(Reaction("👍", 12, false, listOf("a", "b")), { it.uppercase() })
        assertEquals(listOf("A", "B"), names)
        assertEquals(10, more)
    }

    @Test fun decodesHistoryJson() {
        val json = Json { ignoreUnknownKeys = true }
        val m = json.decodeFromString<Message>(
            """{"id":"1","channel_id":"c","sender_id":"s","ciphertext":"","nonce":"","reactions":[{"emoji":"👍","count":2,"me":true,"user_ids":["a","b"]}]}"""
        )
        assertEquals(Reaction("👍", 2, true, listOf("a", "b")), m.reactions.single())
        val none = json.decodeFromString<Message>("""{"id":"1","channel_id":"c","sender_id":"s","ciphertext":"","nonce":""}""")
        assertTrue(none.reactions.isEmpty())
        val u = json.decodeFromString<ReactionUpdate>("""{"channel_id":"c","message_id":"1","emoji":":x:","user_id":"u","added":true,"count":3}""")
        assertEquals(3, u.count)
    }
}

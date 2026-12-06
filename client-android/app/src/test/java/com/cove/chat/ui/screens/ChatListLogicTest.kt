package com.cove.chat.ui.screens

import com.cove.chat.data.model.Channel
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ChatListLogicTest {
    private val now = 1_800_000_000_000L // fixed clock
    private fun iso(millis: Long) = java.time.Instant.ofEpochMilli(millis).toString()

    private fun ch(
        id: String, last: String = "", pinned: Boolean = false, order: Int = 0, archived: Boolean = false,
        muted: String? = null, unread: Int = 0
    ) = Channel(id = id, lastMessageAt = last, pinned = pinned, pinOrder = order, archived = archived, mutedUntil = muted, unreadCount = unread)

    @Test
    fun pinnedChatsComeFirstByPinOrderThenOthersByLastMessage() {
        val list = listOf(
            ch("old", "2026-01-01T00:00:00Z"),
            ch("p2", "2020-01-01T00:00:00Z", pinned = true, order = 2),
            ch("new", "2026-06-01T00:00:00Z"),
            ch("p1", "2019-01-01T00:00:00Z", pinned = true, order = 1)
        )
        assertEquals(listOf("p1", "p2", "new", "old"), ChatListLogic.mainList(list).map { it.id })
    }

    @Test
    fun archivedChatsLeaveTheMainListAndAreCounted() {
        val list = listOf(ch("a"), ch("b", archived = true, last = "2026-01-01T00:00:00Z"), ch("c", archived = true, last = "2026-02-01T00:00:00Z"))
        assertEquals(listOf("a"), ChatListLogic.mainList(list).map { it.id })
        assertEquals(listOf("c", "b"), ChatListLogic.archivedList(list).map { it.id })
        assertEquals(2, ChatListLogic.archivedCount(list))
        assertEquals(0, ChatListLogic.archivedCount(listOf(ch("a"))))
    }

    @Test
    fun archivedUnreadSkipsMutedChats() {
        val list = listOf(
            ch("a", archived = true, unread = 3),
            ch("b", archived = true, unread = 5, muted = iso(now + 1000)),
            ch("c", unread = 9)
        )
        assertEquals(3, ChatListLogic.archivedUnread(list, now))
    }

    @Test
    fun muteExpiresAtTheEndInstant() {
        assertFalse(ChatListLogic.isMuted(null, now))
        assertFalse(ChatListLogic.isMuted("", now))
        assertFalse(ChatListLogic.isMuted("not a date", now))
        assertTrue(ChatListLogic.isMuted(iso(now + 1), now))
        assertFalse(ChatListLogic.isMuted(iso(now), now))
        assertFalse(ChatListLogic.isMuted(iso(now - 5000), now))
    }

    @Test
    fun alwaysMuteNeverExpires() {
        assertTrue(ChatListLogic.isMuted(ChatListLogic.MUTED_ALWAYS, now))
        assertTrue(ChatListLogic.isMutedAlways(ChatListLogic.MUTED_ALWAYS))
        assertFalse(ChatListLogic.isMutedAlways(iso(now + 3_600_000)))
        assertFalse(ChatListLogic.isMutedAlways(null))
    }

    @Test
    fun muteUntilAddsTheDuration() {
        assertEquals(now + 3_600_000, ChatListLogic.mutedUntilMillis(ChatListLogic.muteUntil(now, 3_600_000)))
    }

    @Test
    fun pinCapIsTen() {
        val nine = (1..9).map { ch("p$it", pinned = true, order = it) }
        val ten = nine + ch("p10", pinned = true, order = 10)
        assertTrue(ChatListLogic.canPin(nine + ch("x")))
        assertFalse(ChatListLogic.canPin(ten + ch("x")))
        assertEquals(10, ChatListLogic.pinnedCount(ten))
    }

    @Test
    fun movingAPinnedChatUpAndDown() {
        val ids = listOf("a", "b", "c")
        assertEquals(listOf("b", "a", "c"), ChatListLogic.movePinned(ids, "b", -1))
        assertEquals(listOf("a", "c", "b"), ChatListLogic.movePinned(ids, "b", 1))
    }

    @Test
    fun movingStopsAtTheEdgesAndForUnknownChats() {
        val ids = listOf("a", "b", "c")
        assertNull(ChatListLogic.movePinned(ids, "a", -1))
        assertNull(ChatListLogic.movePinned(ids, "c", 1))
        assertNull(ChatListLogic.movePinned(ids, "zzz", 1))
        assertFalse(ChatListLogic.canMoveUp(ids, "a"))
        assertTrue(ChatListLogic.canMoveDown(ids, "a"))
        assertFalse(ChatListLogic.canMoveDown(ids, "c"))
        assertTrue(ChatListLogic.canMoveUp(ids, "c"))
        assertNull(ChatListLogic.movePinned(listOf("only"), "only", 1))
    }

    @Test
    fun pinnedIdsFollowPinOrderAndIgnoreArchived() {
        val list = listOf(ch("b", pinned = true, order = 2), ch("a", pinned = true, order = 1), ch("z", pinned = true, order = 3, archived = true), ch("n"))
        assertEquals(listOf("a", "b"), ChatListLogic.pinnedIds(list))
    }

    @Test
    fun applyPinOrderRenumbersFromOne() {
        val list = listOf(ch("a", pinned = true, order = 1), ch("b", pinned = true, order = 2), ch("n"))
        val out = ChatListLogic.applyPinOrder(list, listOf("b", "a"))
        assertEquals(listOf("b", "a"), ChatListLogic.pinnedIds(out))
        assertEquals(1, out.first { it.id == "b" }.pinOrder)
        assertFalse(out.first { it.id == "n" }.pinned)
    }

    @Test
    fun mutedChatsDoNotNotifyButUnmutedAndExpiredDo() {
        assertTrue(ChatListLogic.shouldNotifyForChannel(ch("a"), now = now))
        assertTrue(ChatListLogic.shouldNotifyForChannel(null, now = now))
        assertFalse(ChatListLogic.shouldNotifyForChannel(ch("a", muted = iso(now + 60_000)), now = now))
        assertFalse(ChatListLogic.shouldNotifyForChannel(ch("a", muted = ChatListLogic.MUTED_ALWAYS), now = now))
        assertTrue(ChatListLogic.shouldNotifyForChannel(ch("a", muted = iso(now - 1)), now = now))
    }

    @Test
    fun aMentionBypassesTheMute() {
        val muted = ch("a", muted = ChatListLogic.MUTED_ALWAYS)
        assertTrue(ChatListLogic.shouldNotifyForChannel(muted, mentionsUser = true, now = now))
        assertFalse(ChatListLogic.shouldNotifyForChannel(muted, mentionsUser = false, now = now))
    }
}

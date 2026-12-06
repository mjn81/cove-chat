package com.cove.chat.push

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PushWakeTest {
    private fun parse(s: String) = PushWake.parse(s.toByteArray(Charsets.UTF_8))

    @Test fun parsesTheMinimalWakeUp() {
        val w = parse("""{"type":"message","channel_id":"ch_1","message_id":"m-9","unread":3}""")
        assertNotNull(w)
        assertEquals("ch_1", w!!.channelId)
        assertEquals("m-9", w.messageId)
        assertEquals(3, w.unread)
    }

    @Test fun messageIdIsOptional() {
        val w = parse("""{"type":"message","channel_id":"abc","unread":1}""")!!
        assertNull(w.messageId)
    }

    @Test fun unreadIsClamped() {
        assertEquals(1, parse("""{"type":"message","channel_id":"abc","unread":0}""")!!.unread)
        assertEquals(1, parse("""{"type":"message","channel_id":"abc","unread":-5}""")!!.unread)
        assertEquals(PushWake.MAX_UNREAD, parse("""{"type":"message","channel_id":"abc","unread":100000}""")!!.unread)
    }

    @Test fun missingUnreadDefaultsToOne() {
        assertEquals(1, parse("""{"type":"message","channel_id":"abc"}""")!!.unread)
    }

    @Test fun ignoresOtherTypes() {
        assertNull(parse("""{"type":"call","channel_id":"abc","unread":1}"""))
        assertNull(parse("""{"channel_id":"abc","unread":1}"""))
    }

    @Test fun rejectsUnsafeChannelIds() {
        assertNull(parse("""{"type":"message","channel_id":"../etc","unread":1}"""))
        assertNull(parse("""{"type":"message","channel_id":"a b","unread":1}"""))
        assertNull(parse("""{"type":"message","channel_id":"","unread":1}"""))
        assertNull(parse("""{"type":"message","channel_id":"${"a".repeat(129)}","unread":1}"""))
    }

    @Test fun badMessageIdIsDropped() {
        assertNull(parse("""{"type":"message","channel_id":"abc","message_id":"x/y","unread":1}""")!!.messageId)
    }

    @Test fun notJsonIsIgnored() {
        assertNull(parse("hello"))
        assertNull(parse(""))
        assertNull(PushWake.parse(byteArrayOf(0x00, 0x7f, 0x42)))
    }

    @Test fun unknownFieldsAreTolerated() {
        assertTrue(parse("""{"type":"message","channel_id":"abc","unread":2,"future":"x"}""") != null)
    }

    @Test fun duplicateMessagesAreNotifiedOnce() {
        val id = "dup-" + System.nanoTime()
        assertTrue(PushWakeHandler.firstTime(id))
        assertFalse(PushWakeHandler.firstTime(id))
    }
}

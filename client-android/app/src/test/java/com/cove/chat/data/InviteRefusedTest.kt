package com.cove.chat.data

import com.cove.chat.data.remote.InviteRefused
import com.cove.chat.data.remote.inviteRefusedText
import com.cove.chat.data.remote.parseInviteRefused
import com.cove.chat.data.remote.shouldNotifyInviteRefused
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class InviteRefusedTest {
    private fun parse(s: String) = parseInviteRefused(Json.parseToJsonElement(s).jsonObject)

    @Test fun readsThePayloadFrame() = assertEquals(
        InviteRefused("c1", "bob@b.example.com"),
        parse("""{"type":"invite_refused","payload":{"channel_id":"c1","address":"bob@b.example.com"}}""")
    )

    @Test fun readsAFlatFrame() = assertEquals(
        InviteRefused("c1", "bob@b.example.com"),
        parse("""{"type":"invite_refused","channel_id":"c1","address":"bob@b.example.com"}""")
    )

    @Test fun ignoresAFrameWithoutChannel() = assertNull(parse("""{"type":"invite_refused","payload":{"address":"x@y"}}"""))

    @Test fun onlyAdminsAndOwnersAreNotified() {
        assertFalse(shouldNotifyInviteRefused(null))
        assertFalse(shouldNotifyInviteRefused(0))
        assertTrue(shouldNotifyInviteRefused(10))
        assertTrue(shouldNotifyInviteRefused(20))
    }

    @Test fun textNamesTheAddress() = assertTrue(inviteRefusedText("bob@b.example.com").startsWith("bob@b.example.com could not be invited"))
}

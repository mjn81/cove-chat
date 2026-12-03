package com.cove.chat.data

import com.cove.chat.data.model.RegisterRequest
import com.cove.chat.data.model.ServerInfo
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PrivacyNoticeModelTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }

    @Test fun serverInfoCarriesTheNoticeWhenTheServerSetsOne() {
        val info = json.decodeFromString<ServerInfo>("""{"registration_mode":"open","privacy_notice":{"version":"2026-01","text":"# Notice"}}""")
        assertEquals("2026-01", info.privacyNotice?.version)
        assertEquals("# Notice", info.privacyNotice?.text)
    }

    @Test fun serverInfoWithoutNoticeHasNone() {
        assertNull(json.decodeFromString<ServerInfo>("""{"registration_mode":"open"}""").privacyNotice)
    }

    @Test fun registerRequestSendsTheAcceptedVersion() {
        val body = json.encodeToString(RegisterRequest("alice", "pw-pw-pw-pw", privacyNoticeVersion = "2026-01"))
        assertTrue(body.contains(""""privacy_notice_version":"2026-01""""))
        assertFalse(json.encodeToString(RegisterRequest("alice", "pw-pw-pw-pw")).contains("2026"))
    }
}

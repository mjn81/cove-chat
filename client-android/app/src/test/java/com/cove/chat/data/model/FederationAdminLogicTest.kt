package com.cove.chat.data.model

import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.adm
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FederationAdminLogicTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private fun peer(status: String) = FederationPeerInfo(domain = "b.example", status = status)

    @Test fun parsesTheOverview() {
        val o = Json { ignoreUnknownKeys = true }.decodeFromString<FederationOverview>(
            """{"enabled":true,"domain":"a.example","api_url":"https://a.example","mode":"allowlist","key_id":"k1",
            "peers":[{"domain":"b.example","status":"key_changed","pending_key_id":"k2","queued":2}],"allow":[],"deny":[]}"""
        )
        assertTrue(o.enabled)
        assertEquals("k2", o.peers.single().pendingKeyId)
        assertEquals(2, o.peers.single().queued)
    }

    @Test fun peerActionsFollowTheStatus() {
        assertTrue(FederationAdminLogic.canPause(peer("active")))
        assertFalse(FederationAdminLogic.canPause(peer("paused")))
        assertFalse(FederationAdminLogic.canPause(peer("removed")))
        assertTrue(FederationAdminLogic.canRemove(peer("paused")))
        assertFalse(FederationAdminLogic.canRemove(peer("removed")))
    }

    @Test fun resumeAndAcceptKeyAreTheOwners() {
        assertTrue(FederationAdminLogic.canResume(peer("paused"), isOwner = true))
        assertFalse(FederationAdminLogic.canResume(peer("paused"), isOwner = false))
        assertFalse(FederationAdminLogic.canResume(peer("active"), isOwner = true))
        assertTrue(FederationAdminLogic.canAcceptKey(peer("key_changed"), isOwner = true))
        assertFalse(FederationAdminLogic.canAcceptKey(peer("key_changed"), isOwner = false))
    }

    @Test fun domainIsTrimmedAndLowerCased() {
        assertEquals("chat.example.org", FederationAdminLogic.cleanDomain("  Chat.Example.ORG "))
    }

    @Test fun panelCopyIsTranslated() {
        assertEquals("Connect", adm("admin.federation.connect"))
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            AppLanguage.code = lang
            assertTrue("$lang tab", adm("admin.tabs.federation") != "Federation")
            assertTrue("$lang connect", adm("admin.federation.connect") != "Connect")
        }
    }
}

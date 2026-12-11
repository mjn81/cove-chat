package com.cove.chat.data

import com.cove.chat.data.remote.ApiStandard
import com.cove.chat.data.remote.ServerFeatures
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ServerFeaturesTest {
    @Test fun whisperIsOnWhenListed() {
        assertTrue(ApiStandard.supportsWhisper(listOf("invite_messages", "whisper", "bots")))
    }

    @Test fun whisperIsOffWhenAServerWithACapabilityListLeavesItOut() {
        assertFalse(ApiStandard.supportsWhisper(listOf("invite_messages", "bots", "webrtc_sfu")))
    }

    @Test fun unknownCapabilitiesKeepWhisperOn() {
        assertTrue(ApiStandard.supportsWhisper(null))
        assertTrue(ApiStandard.supportsWhisper(emptyList()))
    }

    @Test fun botUploadsFollowTheCapabilityList() {
        val f = ServerFeatures()
        assertFalse(f.botUploads.value)
        f.update(listOf("bots", "bot_uploads"))
        assertTrue(f.botUploads.value)
        f.update(listOf("bots"))
        assertFalse(f.botUploads.value)
        f.update(listOf("bot_uploads"))
        f.reset()
        assertFalse(f.botUploads.value)
    }

    @Test fun featuresFollowEachHelloAndReset() {
        val f = ServerFeatures()
        assertTrue(f.whisper.value)
        assertTrue(f.update(listOf("bots")))
        assertFalse(f.whisper.value)
        assertFalse(f.update(listOf("bots", "stickers")))
        assertTrue(f.update(listOf("bots", "whisper")))
        assertTrue(f.whisper.value)
        f.update(listOf("bots"))
        f.reset()
        assertTrue(f.whisper.value)
    }
}

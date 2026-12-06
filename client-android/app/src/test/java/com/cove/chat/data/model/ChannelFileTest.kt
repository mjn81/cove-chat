package com.cove.chat.data.model

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ChannelFileTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test fun parsesTheFilesResponseAndBuildsTheCarryingMessage() {
        val page = json.decodeFromString<PageResponse<ChannelFile>>(
            """{"items":[{"id":"f1","owner_id":"u1","channel_id":"c1","size":2048,"mime":"image/png","message_id":"m1",
            "message_type":"file","message_sent_at":"2026-01-01T00:00:00Z","message_ciphertext":"Y2lwaGVy","message_nonce":"bm9uY2U=",
            "message_compression":"none","uploaded_at":"2026-01-01T00:00:00Z"}],"next_cursor":"abc"}"""
        )
        assertTrue(page.hasMore)
        val f = page.items.single()
        assertTrue(f.isMedia)
        val m = f.toMessage()
        assertEquals("m1", m.id)
        assertEquals("c1", m.channelId)
        assertEquals("Y2lwaGVy", m.ciphertext)
        assertEquals("file", m.type)
    }

    @Test fun documentsAndAudioAreNotMedia() {
        assertFalse(ChannelFile(id = "1", channelId = "c", messageId = "m", messageCiphertext = "", messageNonce = "", mime = "application/pdf").isMedia)
        assertFalse(ChannelFile(id = "1", channelId = "c", messageId = "m", messageCiphertext = "", messageNonce = "", mime = "audio/webm").isMedia)
    }

    @Test fun filtersAskTheServerForOneKind() {
        assertEquals(listOf(null, "media", "media", "audio", "document"), ChannelFileFilter.entries.map { it.kind })
    }

    @Test fun gifsHaveTheirOwnChipAndLeaveTheOrdinaryMedia() {
        assertTrue(ChannelFileFilter.Gifs.keeps(true))
        assertFalse(ChannelFileFilter.Gifs.keeps(false))
        assertFalse(ChannelFileFilter.Media.keeps(true))
        assertTrue(ChannelFileFilter.Media.keeps(false))
        assertTrue(ChannelFileFilter.All.keeps(true) && ChannelFileFilter.All.keeps(false))
        assertTrue(ChannelFileFilter.Documents.keeps(false))
    }

    @Test fun searchIgnoresAccentsAndCase() {
        assertTrue(matchesFileSearch("Çağrı raporu.pdf", null, "cagri"))
        assertTrue(matchesFileSearch("Budget.pdf", null, "BUDGET"))
        assertTrue(matchesFileSearch("x", "Öğrenci notları", "ogrenci"))
        assertTrue(matchesFileSearch("anything", null, "  "))
        assertFalse(matchesFileSearch("Budget.pdf", null, "holiday"))
    }

    @Test fun channelParsesRetention() {
        val ch = json.decodeFromString<Channel>("""{"id":"c","retention_days":-1,"effective_retention_days":90}""")
        assertEquals(-1, ch.retentionDays)
        assertEquals(90, ch.effectiveRetentionDays)
    }
}

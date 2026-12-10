package com.cove.chat.data

import com.cove.chat.data.model.ServerInfo
import com.cove.chat.data.model.VideoLimits
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class VideoLimitsTest {
    private val json = Json { ignoreUnknownKeys = true; isLenient = true; coerceInputValues = true }

    @Test fun usesTheLimitsTheServerReports() {
        val limits = json.decodeFromString<ServerInfo>("""{"registration_mode":"open","max_video_size_mb":200,"max_video_duration_sec":300}""").videoLimits()
        assertEquals(300, limits.maxSeconds)
        assertEquals(200, limits.maxMb)
        assertEquals(200L * 1024 * 1024, limits.maxBytes)
    }

    @Test fun olderServersKeepTheOldFixedLimits() {
        val limits = json.decodeFromString<ServerInfo>("""{"registration_mode":"open"}""").videoLimits()
        assertEquals(VideoLimits(60, 50), limits)
    }

    @Test fun invalidValuesFallBack() {
        val limits = json.decodeFromString<ServerInfo>("""{"max_video_size_mb":-5,"max_video_duration_sec":0}""").videoLimits()
        assertEquals(VideoLimits(60, 50), limits)
    }
}

package com.cove.chat.emoji

import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.GifPage
import com.cove.chat.data.model.GifResult
import com.cove.chat.data.model.ServerInfo
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GifLogicTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test fun trendingForBlankQuerySearchOtherwise() {
        assertEquals("/api/gifs/trending?limit=24", GifLogic.listPath("   ", null))
        assertEquals("/api/gifs/search?q=happy+cat&limit=24", GifLogic.listPath("  happy   cat ", null))
        assertEquals("/api/gifs/trending?limit=24&pos=24", GifLogic.listPath("", "24"))
        assertEquals("/api/gifs/search?q=caf%C3%A9&limit=24&pos=48", GifLogic.listPath("café", "48"))
    }

    @Test fun queryIsCappedAndCollapsed() {
        assertEquals("a b", GifLogic.normalizeQuery(" a \n  b "))
        assertEquals(GifLogic.MAX_QUERY, GifLogic.normalizeQuery("x".repeat(80)).length)
    }

    @Test fun mediaPathEncodesTheId() {
        assertEquals("/api/gifs/abc123/media?kind=full", GifLogic.mediaPath("abc123", true))
        assertEquals("/api/gifs/abc123/media?kind=preview", GifLogic.mediaPath("abc123", false))
        assertEquals("/api/gifs/a%2Fb/media?kind=preview", GifLogic.mediaPath("a/b", false))
    }

    @Test fun columnsFollowWidth() {
        assertEquals(2, GifLogic.columns(280f))
        assertEquals(3, GifLogic.columns(360f))
        assertEquals(4, GifLogic.columns(600f))
    }

    @Test fun loadsMoreNearTheEndOnlyWhenThereIsMore() {
        assertTrue(GifLogic.shouldLoadMore(lastVisible = 20, total = 24, hasNext = true, loading = false))
        assertFalse(GifLogic.shouldLoadMore(lastVisible = 5, total = 24, hasNext = true, loading = false))
        assertFalse(GifLogic.shouldLoadMore(lastVisible = 23, total = 24, hasNext = false, loading = false))
        assertFalse(GifLogic.shouldLoadMore(lastVisible = 23, total = 24, hasNext = true, loading = true))
        assertFalse(GifLogic.shouldLoadMore(lastVisible = 0, total = 0, hasNext = true, loading = false))
    }

    @Test fun mergeDropsRepeatedGifs() {
        val a = GifResult("a"); val b = GifResult("b"); val c = GifResult("c")
        assertEquals(listOf(a, b, c), GifLogic.merge(listOf(a, b), listOf(b, c)))
    }

    @Test fun fileNameIsAnAsciiSlug() {
        assertEquals("happy-cat-dance.gif", GifLogic.fileName(GifResult("x1", "Happy Cat!! Dance")))
        assertEquals("x1.gif", GifLogic.fileName(GifResult("x1", null)))
        assertEquals("x1.gif", GifLogic.fileName(GifResult("x1", "!!!")))
    }

    @Test fun removeAnimationsMeansPausedGifs() {
        assertFalse(GifLogic.animationsAllowed(0f))
        assertTrue(GifLogic.animationsAllowed(1f))
        assertTrue(GifLogic.animationsAllowed(0.5f))
    }

    @Test fun onlyFlaggedSmallGifsOpenByThemselves() {
        assertTrue(GifLogic.isPickedGif(true, "image/gif", 400_000))
        assertFalse(GifLogic.isPickedGif(null, "image/gif", 400_000))
        assertFalse(GifLogic.isPickedGif(true, "image/png", 400_000))
        assertFalse(GifLogic.isPickedGif(true, "image/gif", 0))
        assertFalse(GifLogic.isPickedGif(true, "image/gif", GifLogic.MAX_AUTO_OPEN_BYTES + 1))
    }

    @Test fun serverInfoCarriesGifsOnlyWhenOn() {
        assertNull(json.decodeFromString<ServerInfo>("""{"registration_mode":"open"}""").gifs)
        val on = json.decodeFromString<ServerInfo>("""{"gifs":{"provider":"giphy","attribution":"Powered by GIPHY"}}""").gifs
        assertEquals("Powered by GIPHY", on?.attribution)
    }

    @Test fun listingDecodes() {
        val page = json.decodeFromString<GifPage>("""{"results":[{"id":"a","title":"cat","width":200,"height":150}],"next":"24"}""")
        assertEquals("a", page.results.single().id)
        assertEquals("24", page.next)
        assertNull(json.decodeFromString<GifPage>("""{"results":[]}""").next)
    }

    @Test fun gifFlagIsWrittenOnlyForPickedGifs() {
        val plain = json.encodeToString(FileMeta(fileId = "f", nonce = "n"))
        assertFalse(plain.contains("gif"))
        val gif = json.encodeToString(FileMeta(fileId = "f", nonce = "n", gif = true))
        assertTrue(gif.contains("\"gif\":true"))
    }
}

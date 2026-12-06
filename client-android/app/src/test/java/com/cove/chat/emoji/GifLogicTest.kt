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

    @Test fun smallAnimatedImagesOpenAsGifs() {
        assertTrue(GifLogic.opensAsGif(true, "image/gif", 400_000))
        assertTrue(GifLogic.opensAsGif(null, "image/gif", 400_000)) // an uploaded .gif counts too
        assertTrue(GifLogic.opensAsGif(null, "image/apng", 400_000))
        assertTrue(GifLogic.opensAsGif(true, "image/webp", 400_000)) // flagged by the sender after sniffing
        assertFalse(GifLogic.opensAsGif(null, "image/png", 400_000))
        assertFalse(GifLogic.opensAsGif(null, "image/webp", 400_000))
        assertFalse(GifLogic.opensAsGif(true, "application/pdf", 400_000))
        assertFalse(GifLogic.opensAsGif(null, "image/gif", 400_000, asDocument = true))
        assertFalse(GifLogic.opensAsGif(true, "image/gif", 0))
        assertFalse(GifLogic.opensAsGif(true, "image/gif", GifLogic.MAX_AUTO_OPEN_BYTES + 1))
    }

    private fun ascii(s: String) = s.map { it.code.toByte() }.toByteArray()
    private fun be32(n: Int) = byteArrayOf((n ushr 24).toByte(), (n ushr 16).toByte(), (n ushr 8).toByte(), n.toByte())
    private fun chunk(type: String, data: ByteArray) = be32(data.size) + ascii(type) + data + ByteArray(4)
    private val pngSig = byteArrayOf(0x89.toByte(), 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a)
    private val ihdr = chunk("IHDR", ByteArray(13))
    private val gif = ascii("GIF89a") + ByteArray(7)
    private val apng = pngSig + ihdr + chunk("acTL", ByteArray(8)) + chunk("IDAT", byteArrayOf(1, 2))
    private val png = pngSig + ihdr + chunk("IDAT", byteArrayOf(1, 2)) + chunk("IEND", ByteArray(0))
    private fun webp(flags: Int, fourcc: String = "VP8X") =
        ascii("RIFF") + byteArrayOf(30, 0, 0, 0) + ascii("WEBP") + ascii(fourcc) + byteArrayOf(10, 0, 0, 0, flags.toByte()) + ByteArray(9)

    @Test fun specificMimeTypesAreTrustedGenericOnesAreSniffed() {
        assertTrue(GifLogic.isAnimatedMime("image/gif"))
        assertTrue(GifLogic.isAnimatedMime("IMAGE/GIF; charset=binary"))
        assertTrue(GifLogic.isAnimatedMime("image/apng"))
        assertFalse(GifLogic.isAnimatedMime("image/png"))
        assertFalse(GifLogic.isAnimatedMime("video/mp4"))
        listOf("image/webp", "image/png", "application/octet-stream", "").forEach { assertTrue(GifLogic.isAmbiguousImageMime(it)) }
        listOf("image/jpeg", "image/gif", "video/mp4").forEach { assertFalse(GifLogic.isAmbiguousImageMime(it)) }
    }

    @Test fun magicBytesTellGifApngAndAnimatedWebpApart() {
        assertTrue(GifLogic.isGifBytes(gif))
        assertTrue(GifLogic.isGifBytes(ascii("GIF87a")))
        assertFalse(GifLogic.isGifBytes(png))
        assertFalse(GifLogic.isGifBytes(byteArrayOf(71, 73)))
        assertTrue(GifLogic.isApngBytes(apng))
        assertFalse(GifLogic.isApngBytes(png))
        assertFalse(GifLogic.isApngBytes(pngSig))
        assertTrue(GifLogic.isAnimatedWebpBytes(webp(0x12)))
        assertFalse(GifLogic.isAnimatedWebpBytes(webp(0x10))) // alpha only
        assertFalse(GifLogic.isAnimatedWebpBytes(webp(0x02, "VP8 "))) // simple lossy WebP
        assertFalse(GifLogic.isAnimatedWebpBytes(ByteArray(30)))
        assertFalse(GifLogic.sniffAnimated(png))
    }

    @Test fun animatedImageDecisionUsesBytesOnlyForGenericTypes() {
        assertTrue(GifLogic.isAnimatedImage("image/webp", webp(0x02)))
        assertFalse(GifLogic.isAnimatedImage("image/webp", webp(0)))
        assertTrue(GifLogic.isAnimatedImage("image/png", apng))
        assertTrue(GifLogic.isAnimatedImage("application/octet-stream", gif))
        assertTrue(GifLogic.isAnimatedImage("image/gif"))
        assertFalse(GifLogic.isAnimatedImage("image/webp"))
        assertFalse(GifLogic.isAnimatedImage("image/jpeg", gif)) // a specific, non-animated type is not second-guessed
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

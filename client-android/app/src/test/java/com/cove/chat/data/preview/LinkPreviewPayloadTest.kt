package com.cove.chat.data.preview

import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LinkPreviewPayloadTest {
    private val key = ByteArray(32) { it.toByte() }
    private val otherKey = ByteArray(32) { (it + 1).toByte() }
    private val nonce12 = Base64.getEncoder().encodeToString(ByteArray(12) { 7 })

    private fun seal(json: String, k: ByteArray = key): String {
        val nonce = ByteArray(12) { 3 }
        val c = Cipher.getInstance("AES/GCM/NoPadding")
        c.init(Cipher.ENCRYPT_MODE, SecretKeySpec(k, "AES"), GCMParameterSpec(128, nonce))
        return Base64.getEncoder().encodeToString(nonce + c.doFinal(json.toByteArray()))
    }

    @Test fun roundTrip() {
        val p = LinkPreview("https://example.com/a", "Example", "Tést مرحبا", "desc", PreviewImage("11111111-2222-3333-4444-555555555555", nonce12, "image/jpeg", 320, 180))
        val enc = LinkPreviewPayload.encode(key, p)
        assertEquals(p, LinkPreviewPayload.decode(key, enc))
    }

    @Test fun optionalFieldsMayBeAbsent() {
        val p = LinkPreview("https://example.com/")
        assertEquals(p, LinkPreviewPayload.decode(key, LinkPreviewPayload.encode(key, p)))
        assertFalse(LinkPreviewPayload.toJson(p).contains("title"))
    }

    @Test fun wireLayoutIsNonceThenCiphertextWithTag() {
        val raw = Base64.getDecoder().decode(LinkPreviewPayload.encode(key, LinkPreview("https://e.com/")))
        val json = LinkPreviewPayload.toJson(LinkPreview("https://e.com/")).toByteArray()
        assertEquals(12 + json.size + 16, raw.size)
        val c = Cipher.getInstance("AES/GCM/NoPadding")
        c.init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, raw.copyOfRange(0, 12)))
        assertEquals("{\"v\":1,\"url\":\"https://e.com/\"}", String(c.doFinal(raw, 12, raw.size - 12)))
    }

    @Test fun nonceIsFreshEachTime() {
        val p = LinkPreview("https://e.com/")
        assertNotEquals(LinkPreviewPayload.encode(key, p), LinkPreviewPayload.encode(key, p))
    }

    @Test fun wrongKeyGivesNull() {
        assertNull(LinkPreviewPayload.decode(otherKey, LinkPreviewPayload.encode(key, LinkPreview("https://e.com/"))))
    }

    @Test fun unknownVersionGivesNull() {
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":2,"url":"https://e.com/"}""")))
        assertNull(LinkPreviewPayload.decode(key, seal("""{"url":"https://e.com/"}""")))
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":"1","url":"https://e.com/"}""")))
    }

    @Test fun missingOrUnsafeUrlGivesNull() {
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":1,"title":"x"}""")))
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":1,"url":""}""")))
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":1,"url":"javascript:alert(1)"}""")))
        assertNull(LinkPreviewPayload.decode(key, seal("""{"v":1,"url":42}""")))
    }

    @Test fun unknownFieldsAreIgnored() {
        val p = LinkPreviewPayload.decode(key, seal("""{"v":1,"url":"https://e.com/","extra":{"a":[1,2]},"title":"T","future":true}"""))
        assertEquals(LinkPreview("https://e.com/", title = "T"), p)
    }

    @Test fun badImageDropsOnlyTheImage() {
        val p = LinkPreviewPayload.decode(key, seal("""{"v":1,"url":"https://e.com/","title":"T","img":{"file_id":"abc","nonce":"AAAA","mime":"image/jpeg","w":1,"h":1}}"""))
        assertNotNull(p); assertNull(p!!.img); assertEquals("T", p.title)
        val svg = LinkPreviewPayload.decode(key, seal("""{"v":1,"url":"https://e.com/","img":{"file_id":"abc","nonce":"$nonce12","mime":"image/svg+xml"}}"""))
        assertNull(svg!!.img)
    }

    @Test fun garbageNeverThrows() {
        for (s in listOf(null, "", "   ", "not base64!!", "AAAA", Base64.getEncoder().encodeToString(ByteArray(40)), seal("not json"), seal("[]"), seal("null"))) {
            assertNull(LinkPreviewPayload.decode(key, s))
        }
    }

    @Test fun cardShowsOnlyWhenFirstLinkMatches() {
        assertTrue(LinkPreviewPayload.matchesFirstLink("look https://example.com/a now", "https://example.com/a"))
        assertTrue(LinkPreviewPayload.matchesFirstLink("https://example.com/a/", "https://example.com/a"))
        assertTrue(LinkPreviewPayload.matchesFirstLink("https://example.com/a", "https://example.com/a/"))
        assertTrue(LinkPreviewPayload.matchesFirstLink("see www.example.com/x.", "https://www.example.com/x"))
        assertTrue(LinkPreviewPayload.matchesFirstLink("[docs](https://example.com/a) and https://other.example/b", "https://example.com/a"))
        // Only the first link ever gets a card.
        assertFalse(LinkPreviewPayload.matchesFirstLink("https://other.example/b then https://example.com/a", "https://example.com/a"))
        // The text was edited to another link, or the link was removed.
        assertFalse(LinkPreviewPayload.matchesFirstLink("https://example.com/changed", "https://example.com/a"))
        assertFalse(LinkPreviewPayload.matchesFirstLink("no link here", "https://example.com/a"))
        assertFalse(LinkPreviewPayload.matchesFirstLink("", "https://example.com/a"))
    }
}

package com.cove.chat.data.preview

import com.cove.chat.data.model.extractLinks
import java.security.SecureRandom
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put

/** Thumbnail of a preview: an encrypted JPEG uploaded like any other file (see [LinkPreview.img]). */
data class PreviewImage(val fileId: String, val nonce: String, val mime: String, val w: Int, val h: Int)

/** One link preview as it travels inside a message: the sender builds it, receivers only render it. */
data class LinkPreview(
    val url: String,
    val site: String? = null,
    val title: String? = null,
    val desc: String? = null,
    val img: PreviewImage? = null
)

/**
 * Wire format of the `preview` field of a message (shared with the web client): standard base64 of
 * `nonce(12) || AES-256-GCM(ciphertext || tag)` under the channel key, plaintext `{"v":1,"url":...}`. The server only
 * ever sees the opaque string. Anything that does not decode cleanly yields null (no card), never an exception.
 */
object LinkPreviewPayload {
    private const val NONCE_LEN = 12
    private const val TAG_BITS = 128
    private val random = SecureRandom()
    private val lenient = Json { ignoreUnknownKeys = true; isLenient = false }
    private val IMAGE_MIMES = setOf("image/jpeg", "image/png", "image/webp", "image/gif")

    fun toJson(p: LinkPreview): String = buildJsonObject {
        put("v", 1)
        put("url", p.url)
        p.site?.let { put("site", it) }
        p.title?.let { put("title", it) }
        p.desc?.let { put("desc", it) }
        p.img?.let { i ->
            put("img", buildJsonObject {
                put("file_id", i.fileId); put("nonce", i.nonce); put("mime", i.mime); put("w", i.w); put("h", i.h)
            })
        }
    }.toString()

    /** Encrypts [p] with the 32-byte channel [key]; the result is the value of the message's `preview` field. */
    fun encode(key: ByteArray, p: LinkPreview): String {
        val nonce = ByteArray(NONCE_LEN).also { random.nextBytes(it) }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(TAG_BITS, nonce))
        val ct = cipher.doFinal(toJson(p).toByteArray(Charsets.UTF_8))
        return Base64.getEncoder().encodeToString(nonce + ct)
    }

    /** Decrypts and validates a `preview` value; null for a wrong key, bad base64, unknown version or a missing/unsafe url. */
    fun decode(key: ByteArray, b64: String?): LinkPreview? {
        if (b64.isNullOrBlank()) return null
        return try {
            val raw = Base64.getDecoder().decode(b64.trim())
            if (raw.size <= NONCE_LEN + 16) return null
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(TAG_BITS, raw.copyOfRange(0, NONCE_LEN)))
            val json = String(cipher.doFinal(raw, NONCE_LEN, raw.size - NONCE_LEN), Charsets.UTF_8)
            fromJson(json)
        } catch (_: Exception) {
            null
        }
    }

    /** Parses the plaintext JSON; only `v` = 1 with an http(s) `url` is accepted. Unknown fields are ignored. */
    fun fromJson(json: String): LinkPreview? = try {
        val o = lenient.parseToJsonElement(json).jsonObject
        if (o.int("v") != 1) null else {
            val url = o.str("url")?.trim()?.takeIf { it.isNotEmpty() && (it.startsWith("http://", true) || it.startsWith("https://", true)) }
            if (url == null) null else LinkPreview(
                url = url,
                site = o.str("site")?.take(200),
                title = o.str("title")?.take(400),
                desc = o.str("desc")?.take(600),
                img = (o["img"] as? JsonObject)?.let(::image)
            )
        }
    } catch (_: Exception) {
        null
    }

    private fun image(o: JsonObject): PreviewImage? {
        val id = o.str("file_id")?.takeIf { it.isNotBlank() } ?: return null
        val nonce = o.str("nonce") ?: return null
        val mime = o.str("mime")?.lowercase() ?: return null
        if (mime !in IMAGE_MIMES) return null
        val nonceOk = try { Base64.getDecoder().decode(nonce).size == NONCE_LEN } catch (_: Exception) { false }
        if (!nonceOk) return null
        return PreviewImage(id, nonce, mime, o.int("w") ?: 0, o.int("h") ?: 0)
    }

    private fun JsonObject.str(k: String): String? = (this[k] as? JsonPrimitive)?.takeIf { it.isString }?.contentOrNull
    private fun JsonObject.int(k: String): Int? = (this[k] as? JsonPrimitive)?.takeIf { !it.isString }?.intOrNull

    private fun trimSlash(u: String) = u.trim().removeSuffix("/")

    /** A card is drawn only when the message's current first link is exactly the preview's url (trailing slash ignored). */
    fun matchesFirstLink(text: String, previewUrl: String): Boolean {
        val first = extractLinks(text).firstOrNull()?.url ?: return false
        return trimSlash(first) == trimSlash(previewUrl)
    }
}

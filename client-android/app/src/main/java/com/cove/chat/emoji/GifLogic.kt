package com.cove.chat.emoji

import com.cove.chat.data.model.GifResult

/** Pure helpers of the GIF picker and the GIF bubble, kept free of Android so they run in JVM unit tests. */
object GifLogic {
    /** Pause after the last keystroke before a search goes out. */
    const val DEBOUNCE_MS = 350L

    /** Page size the picker asks for. */
    const val PAGE_SIZE = 24

    /** Longest search text the server accepts. */
    const val MAX_QUERY = 50

    /** Previews and the GIF to send are fetched through the server's proxy; this is the API path. */
    fun mediaPath(id: String, full: Boolean): String = "/api/gifs/${java.net.URLEncoder.encode(id, "UTF-8")}/media?kind=${if (full) "full" else "preview"}"

    /** API path of a listing: trending for a blank query, search otherwise. */
    fun listPath(query: String, pos: String?, limit: Int = PAGE_SIZE): String {
        val q = normalizeQuery(query)
        val base = if (q.isEmpty()) "/api/gifs/trending" else "/api/gifs/search?q=${java.net.URLEncoder.encode(q, "UTF-8")}"
        val sep = if (base.contains('?')) '&' else '?'
        val cursor = if (pos.isNullOrEmpty()) "" else "&pos=${java.net.URLEncoder.encode(pos, "UTF-8")}"
        return "$base${sep}limit=$limit$cursor"
    }

    /** Collapses white space and caps the length; blank means "show trending". */
    fun normalizeQuery(text: String): String = text.trim().replace(Regex("\\s+"), " ").take(MAX_QUERY)

    /** Equal columns for a grid width in dp. */
    fun columns(widthDp: Float): Int = when {
        widthDp >= 460f -> 4
        widthDp >= 300f -> 3
        else -> 2
    }

    /** Whether the grid should ask for the next page: the last visible tile is within [threshold] of the end. */
    fun shouldLoadMore(lastVisible: Int, total: Int, hasNext: Boolean, loading: Boolean, threshold: Int = 6): Boolean =
        hasNext && !loading && total > 0 && lastVisible >= total - 1 - threshold

    /** Appends a page, dropping GIFs that are already listed (providers repeat items across pages). */
    fun merge(existing: List<GifResult>, page: List<GifResult>): List<GifResult> {
        val seen = existing.mapTo(HashSet()) { it.id }
        return existing + page.filter { seen.add(it.id) }
    }

    /** File name for a sent GIF: a short ASCII slug of the title, else the id. */
    fun fileName(gif: GifResult): String {
        val slug = (gif.title ?: "").lowercase().replace(Regex("[^a-z0-9]+"), "-").trim('-').take(40)
        return (slug.ifEmpty { gif.id }) + ".gif"
    }

    /**
     * Whether GIFs may move. Android's "Remove animations" / reduce-motion switch sets the animator duration scale to 0;
     * then GIFs show their first frame until tapped.
     */
    fun animationsAllowed(animatorDurationScale: Float): Boolean = animatorDurationScale != 0f

    /**
     * An animated image (a GIF from the picker or from a file, an animated WebP, an APNG), small enough to open
     * without a tap: it is shown as a looping, silent GIF with a badge instead of a still photo.
     */
    fun opensAsGif(gifFlag: Boolean?, mime: String, size: Long, asDocument: Boolean? = null): Boolean =
        asDocument != true && mime.startsWith("image/") && (gifFlag == true || isAnimatedMime(mime)) && size in 1..MAX_AUTO_OPEN_BYTES

    const val MAX_AUTO_OPEN_BYTES = 8L * 1024 * 1024

    /** How many leading bytes [sniffAnimated] needs: the APNG animation chunk comes before the pixel data. */
    const val SNIFF_BYTES = 64 * 1024

    private fun baseMime(mime: String) = mime.substringBefore(';').trim().lowercase()

    /** MIME types that are animations by definition. */
    fun isAnimatedMime(mime: String): Boolean = baseMime(mime).let { it == "image/gif" || it == "image/apng" }

    /** MIME types too generic to decide: the bytes have to be looked at. */
    fun isAmbiguousImageMime(mime: String): Boolean =
        baseMime(mime).let { it == "image/webp" || it == "image/png" || it == "image/octet-stream" || it == "application/octet-stream" || it.isEmpty() }

    private fun ByteArray.startsWithAscii(s: String, at: Int = 0): Boolean =
        size >= at + s.length && s.indices.all { this[at + it] == s[it].code.toByte() }

    fun isGifBytes(b: ByteArray): Boolean = b.startsWithAscii("GIF87a") || b.startsWithAscii("GIF89a")

    /** WebP with the animation flag (bit 1 of the VP8X flags byte). */
    fun isAnimatedWebpBytes(b: ByteArray): Boolean =
        b.startsWithAscii("RIFF") && b.startsWithAscii("WEBP", 8) && b.startsWithAscii("VP8X", 12) && b.size > 20 && (b[20].toInt() and 0x02) != 0

    /** PNG with an acTL (animation control) chunk before its first IDAT. */
    fun isApngBytes(b: ByteArray): Boolean {
        val sig = byteArrayOf(0x89.toByte(), 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a)
        if (b.size < 8 || !sig.indices.all { b[it] == sig[it] }) return false
        var at = 8
        while (at + 8 <= b.size) {
            val len = ((b[at].toLong() and 0xff) shl 24) or ((b[at + 1].toLong() and 0xff) shl 16) or ((b[at + 2].toLong() and 0xff) shl 8) or (b[at + 3].toLong() and 0xff)
            if (b.startsWithAscii("acTL", at + 4)) return true
            if (b.startsWithAscii("IDAT", at + 4) || b.startsWithAscii("IEND", at + 4)) return false
            at += (12 + len).toInt()
            if (at < 0) return false
        }
        return false
    }

    /** True when the leading bytes of a file are a GIF, an animated WebP or an APNG. */
    fun sniffAnimated(b: ByteArray): Boolean = isGifBytes(b) || isAnimatedWebpBytes(b) || isApngBytes(b)

    /** Decides from the MIME type, or from the bytes when the type is generic and bytes are at hand. */
    fun isAnimatedImage(mime: String, bytes: ByteArray? = null): Boolean =
        isAnimatedMime(mime) || (bytes != null && isAmbiguousImageMime(mime) && sniffAnimated(bytes))
}

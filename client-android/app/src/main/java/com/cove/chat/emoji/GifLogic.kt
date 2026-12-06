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

    /** A GIF from the picker: marked by the sender and a real GIF, small enough to open without a tap. */
    fun isPickedGif(gifFlag: Boolean?, mime: String, size: Long): Boolean =
        gifFlag == true && mime == "image/gif" && size in 1..MAX_AUTO_OPEN_BYTES

    const val MAX_AUTO_OPEN_BYTES = 8L * 1024 * 1024
}

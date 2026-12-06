package com.cove.chat.data.preview

import java.net.URI

/** What the <head> of a page says about itself; every field is already decoded and truncated. */
data class PageMeta(
    val title: String? = null,
    val description: String? = null,
    val siteName: String? = null,
    /** og:url as written (not yet checked against the fetched host, see [LinkPreviewParser.canonicalUrl]). */
    val ogUrl: String? = null,
    /** og:image / twitter:image resolved to an absolute http(s) URL, or null. */
    val imageUrl: String? = null
)

/**
 * Reads link-preview metadata out of the <head> of an HTML page. Hand-written scanning (no regex over the whole
 * document) so hostile or huge input stays linear. Only the head is looked at: parsing stops at `</head>` or `<body`.
 */
object LinkPreviewParser {
    const val MAX_TITLE = 200
    const val MAX_DESC = 300
    const val MAX_SITE = 100

    /** Prefers og:* over twitter:* over <title> / meta description. [baseUrl] resolves a relative image URL. */
    fun parse(html: String, baseUrl: String): PageMeta {
        val metas = HashMap<String, String>()
        var title: String? = null
        val n = html.length
        var i = 0
        while (i < n) {
            val lt = html.indexOf('<', i)
            if (lt < 0) break
            if (html.startsWith("<!--", lt)) {
                val end = html.indexOf("-->", lt + 4)
                if (end < 0) break
                i = end + 3
                continue
            }
            if (lt + 1 >= n) break
            var j = lt + 1
            val closing = html[j] == '/'
            if (closing) j++
            val nameStart = j
            while (j < n && (html[j].isLetterOrDigit() || html[j] == '-')) j++
            val name = html.substring(nameStart, j).lowercase()
            if (name.isEmpty()) { i = lt + 1; continue }
            if (closing && name == "head") break
            if (!closing && name == "body") break
            val tagEnd = findTagEnd(html, j)
            if (tagEnd < 0) break
            when {
                closing -> Unit
                name == "meta" -> addMeta(metas, html.substring(j, tagEnd))
                name == "script" || name == "style" -> {
                    val close = indexOfIgnoreCase(html, "</$name", tagEnd)
                    if (close < 0) break
                    i = close + 2
                    continue
                }
                name == "title" && title == null -> {
                    val close = indexOfIgnoreCase(html, "</title", tagEnd + 1)
                    val raw = html.substring(tagEnd + 1, if (close < 0) minOf(n, tagEnd + 1 + 2000) else close)
                    title = raw
                    if (close >= 0) { i = close; continue }
                }
            }
            i = tagEnd + 1
        }

        fun meta(vararg keys: String): String? = keys.firstNotNullOfOrNull { k -> metas[k]?.let(::clean)?.takeIf { it.isNotEmpty() } }
        val pageTitle = meta("og:title", "twitter:title") ?: title?.let(::clean)?.takeIf { it.isNotEmpty() }
        val desc = meta("og:description", "twitter:description", "description")
        val site = meta("og:site_name")
        val ogUrl = metas["og:url"]?.trim()?.takeIf { it.isNotEmpty() }
        val image = (metas["og:image"] ?: metas["og:image:url"] ?: metas["twitter:image"] ?: metas["twitter:image:src"])
            ?.let { resolveImage(it, baseUrl) }
        return PageMeta(
            title = pageTitle?.let { truncate(it, MAX_TITLE) },
            description = desc?.let { truncate(it, MAX_DESC) },
            siteName = site?.let { truncate(it, MAX_SITE) },
            ogUrl = ogUrl,
            imageUrl = image
        )
    }

    /** First meta value wins per key (og:title written twice keeps the first); keys are lower-cased. */
    private fun addMeta(into: MutableMap<String, String>, attrText: String) {
        val attrs = parseAttributes(attrText)
        val key = (attrs["property"] ?: attrs["name"])?.trim()?.lowercase() ?: return
        val content = attrs["content"] ?: return
        into.putIfAbsent(key, content)
    }

    /** Attributes of one tag: `name="v"`, `name='v'`, `name=v` and bare `name`; names lower-cased, first one wins. */
    internal fun parseAttributes(s: String): Map<String, String> {
        val out = LinkedHashMap<String, String>()
        var i = 0
        val n = s.length
        while (i < n) {
            while (i < n && (s[i].isWhitespace() || s[i] == '/')) i++
            val ns = i
            while (i < n && !s[i].isWhitespace() && s[i] != '=' && s[i] != '/' && s[i] != '>') i++
            if (i == ns) { i++; continue }
            val name = s.substring(ns, i).lowercase()
            while (i < n && s[i].isWhitespace()) i++
            var value = ""
            if (i < n && s[i] == '=') {
                i++
                while (i < n && s[i].isWhitespace()) i++
                if (i < n && (s[i] == '"' || s[i] == '\'')) {
                    val q = s[i]
                    val end = s.indexOf(q, i + 1)
                    value = if (end < 0) s.substring(i + 1) else s.substring(i + 1, end)
                    i = if (end < 0) n else end + 1
                } else {
                    val vs = i
                    while (i < n && !s[i].isWhitespace() && s[i] != '>') i++
                    value = s.substring(vs, i)
                }
            }
            out.putIfAbsent(name, value)
        }
        return out
    }

    /** Index of the `>` that ends the tag whose attributes start at [from]; quotes are honoured. -1 when unterminated. */
    private fun findTagEnd(s: String, from: Int): Int {
        var i = from
        var quote = 0.toChar()
        while (i < s.length) {
            val ch = s[i]
            if (quote != 0.toChar()) {
                if (ch == quote) quote = 0.toChar()
            } else if (ch == '"' || ch == '\'') {
                // A quote only opens a value right after `=`; otherwise it is stray text.
                var k = i - 1
                while (k >= from && s[k].isWhitespace()) k--
                if (k >= from && s[k] == '=') quote = ch
            } else if (ch == '>') return i
            i++
        }
        return -1
    }

    private fun indexOfIgnoreCase(s: String, needle: String, from: Int): Int = s.indexOf(needle, from, ignoreCase = true)

    private fun clean(raw: String): String = decodeEntities(raw).replace(Regex("""\s+"""), " ").trim()

    private val NAMED = mapOf(
        "amp" to "&", "quot" to "\"", "apos" to "'", "lt" to "<", "gt" to ">", "nbsp" to " ",
        "copy" to "©", "reg" to "®", "trade" to "™", "hellip" to "…", "mdash" to "—", "ndash" to "–",
        "lsquo" to "‘", "rsquo" to "’", "ldquo" to "“", "rdquo" to "”", "laquo" to "«", "raquo" to "»",
        "middot" to "·", "bull" to "•", "euro" to "€"
    )

    /** Decodes `&amp; &quot; &#39; &#x27; &lt; &gt; &nbsp;` and numeric references, once; unknown or invalid ones stay as written. */
    fun decodeEntities(s: String): String {
        if (s.indexOf('&') < 0) return s
        val sb = StringBuilder(s.length)
        var i = 0
        while (i < s.length) {
            val ch = s[i]
            if (ch != '&') { sb.append(ch); i++; continue }
            val semi = s.indexOf(';', i + 1)
            if (semi < 0 || semi - i > 10) { sb.append(ch); i++; continue }
            val body = s.substring(i + 1, semi)
            val decoded: String? = when {
                body.startsWith("#x") || body.startsWith("#X") -> body.substring(2).toIntOrNull(16)?.let(::codePointString)
                body.startsWith("#") -> body.substring(1).toIntOrNull()?.let(::codePointString)
                else -> NAMED[body]
            }
            if (decoded == null) { sb.append(ch); i++ } else { sb.append(decoded); i = semi + 1 }
        }
        return sb.toString()
    }

    private fun codePointString(cp: Int): String? =
        if (cp <= 0 || cp > 0x10FFFF || cp in 0xD800..0xDFFF) null else String(Character.toChars(cp))

    /** Cuts [s] to at most [max] characters (whole code points); a cut text ends in an ellipsis that counts towards the limit. */
    fun truncate(s: String, max: Int): String {
        if (s.codePointCount(0, s.length) <= max) return s
        val end = s.offsetByCodePoints(0, max - 1)
        return s.substring(0, end).trimEnd() + "…"
    }

    private fun resolveImage(raw: String, baseUrl: String): String? = try {
        val abs = URI(baseUrl).resolve(decodeEntities(raw).trim())
        if (abs.scheme?.lowercase() in setOf("http", "https") && !abs.host.isNullOrBlank()) abs.toString() else null
    } catch (_: Exception) {
        null
    }

    private fun stripWww(host: String) = host.lowercase().removePrefix("www.")

    /** og:url when it is http(s) with the same host (ignoring a leading www.) as [fetchedUrl]; otherwise [fetchedUrl]. */
    fun canonicalUrl(ogUrl: String?, fetchedUrl: String): String {
        if (ogUrl == null) return fetchedUrl
        return try {
            val og = URI(decodeEntities(ogUrl).trim())
            val fetched = URI(fetchedUrl)
            val ok = og.scheme?.lowercase() in setOf("http", "https") && og.rawUserInfo == null &&
                !og.host.isNullOrBlank() && stripWww(og.host) == stripWww(fetched.host)
            if (ok) og.toString() else fetchedUrl
        } catch (_: Exception) {
            fetchedUrl
        }
    }
}

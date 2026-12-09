package com.cove.chat.data.model

/**
 * Finds the web links in a message. Runs on the client over decrypted text only: the server never sees message
 * content, so it cannot do this. Same rules and test cases as client-web `lib/link-extract.ts`.
 *
 * Rules: only `http(s)://` and `www.` links count (other schemes such as `javascript:`, `mailto:` and `ftp:` are
 * ignored); `[text](url)` markdown links yield the url, not the text; trailing sentence punctuation and an
 * unbalanced closing parenthesis are not part of a link; duplicates collapse, keeping first-seen order.
 */
data class ExtractedLink(
    /** Absolute URL; `www.` links get `https://` in front. */
    val url: String,
    /** Host in lower case without a leading `www.`. */
    val domain: String
)

// `[text](url)`: the url may contain one level of balanced parentheses (Wikipedia style).
private val MARKDOWN_LINK = Regex("""\[[^\]]*]\(\s*((?:https?://|www\.)[^\s()]*(?:\([^\s()]*\)[^\s()]*)*)\s*\)""", RegexOption.IGNORE_CASE)
private val BARE_LINK = Regex("""(?:https?://|www\.)[^\s<>"'`]+""", RegexOption.IGNORE_CASE)
private val TRAILING_PUNCTUATION = Regex("""[.,!?;:'"\]}*_~\\]$""")
private val HOST = Regex("""^https?://(?:[^/?#@]*@)?([^/?#:]+)""", RegexOption.IGNORE_CASE)
private val WWW = Regex("""^www\.""", RegexOption.IGNORE_CASE)

/** Trims sentence punctuation and an unbalanced `)` off the end of a matched link. */
private fun trimLink(raw: String): String {
    var url = raw
    while (true) {
        url = when {
            TRAILING_PUNCTUATION.containsMatchIn(url) -> url.dropLast(1)
            url.endsWith(")") && url.count { it == ')' } > url.count { it == '(' } -> url.dropLast(1)
            else -> return url
        }
    }
}

private fun toLink(raw: String): ExtractedLink? {
    val url = trimLink(raw)
    val absolute = if (WWW.containsMatchIn(url)) "https://$url" else url
    val host = HOST.find(absolute)?.groupValues?.get(1) ?: return null
    if (host.none { it.isLetterOrDigit() }) return null
    return ExtractedLink(absolute, host.lowercase().removePrefix("www."))
}

/** The host of an absolute http(s) [url] as [ExtractedLink.domain] defines it; the url itself when it has none. */
fun domainOf(url: String): String =
    HOST.find(url)?.groupValues?.get(1)?.lowercase()?.removePrefix("www.") ?: url

/**
 * @param text decrypted message text (or a file caption).
 * @return the distinct links (markdown links first, then bare ones, each in text order); empty when there are none.
 */
fun extractLinks(text: String): List<ExtractedLink> {
    if (text.isEmpty()) return emptyList()
    val found = LinkedHashMap<String, ExtractedLink>()
    fun add(raw: String) {
        val link = toLink(raw) ?: return
        found.putIfAbsent(link.url, link)
    }
    // Markdown links first, then blank them out so their url is not found a second time as a bare link.
    val rest = MARKDOWN_LINK.replace(text) { m -> add(m.groupValues[1]); " " }
    BARE_LINK.findAll(rest).forEach { add(it.value) }
    return found.values.toList()
}

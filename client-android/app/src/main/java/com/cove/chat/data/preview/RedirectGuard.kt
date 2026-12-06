package com.cove.chat.data.preview

import java.net.URI

/** What one HTTP hop returned, reduced to what redirect handling needs. */
class Hop(
    val status: Int,
    val location: String? = null,
    val contentType: String? = null,
    val body: ByteArray = ByteArray(0)
)

/** Why a fetch was refused; the composer shows no card for any of them. */
class PreviewRefused(message: String) : Exception(message)

/**
 * URL and redirect rules of the preview fetch, as plain functions so they are unit-tested without a network: only
 * http(s), no userinfo, no blocked raw IP, at most [MAX_REDIRECTS] redirects, every hop validated before it is dialled.
 */
object RedirectGuard {
    const val MAX_REDIRECTS = 3

    /** Parses and validates [url] for fetching; throws [PreviewRefused] otherwise. Hostnames are checked again at dial time by the guarded `Dns`. */
    fun validate(url: String): URI {
        val uri = try {
            URI(url.trim())
        } catch (_: Exception) {
            throw PreviewRefused("bad url")
        }
        val scheme = uri.scheme?.lowercase()
        if (scheme != "http" && scheme != "https") throw PreviewRefused("scheme")
        if (uri.rawUserInfo != null) throw PreviewRefused("userinfo")
        val host = uri.host?.takeIf { it.isNotBlank() } ?: throw PreviewRefused("no host")
        if (IpGuard.isBlockedLiteral(host)) throw PreviewRefused("blocked ip")
        return uri
    }

    /** Resolves a redirect [location] against the [base] URL; throws [PreviewRefused] when it is malformed. */
    fun resolve(base: URI, location: String): URI = try {
        base.resolve(location.trim())
    } catch (_: Exception) {
        throw PreviewRefused("bad redirect")
    }

    fun isRedirect(status: Int) = status == 301 || status == 302 || status == 303 || status == 307 || status == 308

    /**
     * Follows redirects manually. [fetch] performs exactly one request (no automatic redirects) and is only called
     * with a URL that passed [validate]. Returns the final response with the URL it came from.
     */
    fun follow(startUrl: String, fetch: (URI) -> Hop): Pair<URI, Hop> {
        var uri = validate(startUrl)
        var redirects = 0
        while (true) {
            val hop = fetch(uri)
            if (!isRedirect(hop.status)) return uri to hop
            val loc = hop.location?.takeIf { it.isNotBlank() } ?: throw PreviewRefused("redirect without location")
            if (++redirects > MAX_REDIRECTS) throw PreviewRefused("too many redirects")
            uri = validate(resolve(uri, loc).toString())
        }
    }
}

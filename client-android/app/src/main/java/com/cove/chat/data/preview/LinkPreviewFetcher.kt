package com.cove.chat.data.preview

import java.io.ByteArrayOutputStream
import java.net.InetAddress
import java.net.URI
import java.nio.charset.Charset
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.CookieJar
import okhttp3.Dns
import okhttp3.OkHttpClient
import okhttp3.Request

/** Metadata of a fetched page plus the URL it was finally served from. */
data class FetchedPage(val finalUrl: String, val canonicalUrl: String, val meta: PageMeta)

/** A downloaded, still unscaled preview image. */
class RawImage(val bytes: ByteArray, val mime: String)

/**
 * Fetches a page's preview metadata natively on the device: the Cove server is never involved. Strict limits: http(s)
 * only, no cookies, at most 1 MB read (stops at `</head>`), 5 s in total, 3 redirects followed by hand with every hop
 * validated by [RedirectGuard], and the connection itself can only go to addresses [IpGuard] allowed (the guarded
 * [Dns] resolves once and the client dials exactly what it returns, so a DNS rebind cannot swap the address).
 */
class LinkPreviewFetcher(
    private val client: OkHttpClient = guardedClient(),
    private val totalTimeoutMs: Long = TOTAL_TIMEOUT_MS
) {
    companion object {
        const val MAX_BYTES = 1_000_000
        const val TOTAL_TIMEOUT_MS = 5_000L
        const val USER_AGENT = "Mozilla/5.0 (compatible; CoveLinkPreview/1.0)"
        private val HTML_TYPES = setOf("text/html", "application/xhtml+xml")
        private val IMAGE_TYPES = setOf("image/jpeg", "image/png", "image/webp", "image/gif")

        /** [Dns] that only returns addresses [IpGuard] allows; any blocked address makes the whole name fail. */
        val guardedDns = object : Dns {
            override fun lookup(hostname: String): List<InetAddress> = IpGuard.resolveGuarded(hostname) { Dns.SYSTEM.lookup(it) }
        }

        fun guardedClient(dns: Dns = guardedDns): OkHttpClient = OkHttpClient.Builder()
            .dns(dns)
            .followRedirects(false)
            .followSslRedirects(false)
            .cookieJar(CookieJar.NO_COOKIES)
            .retryOnConnectionFailure(false)
            .connectTimeout(TOTAL_TIMEOUT_MS, TimeUnit.MILLISECONDS)
            .build()

        fun mimeOf(contentType: String?): String? = contentType?.substringBefore(';')?.trim()?.lowercase()?.takeIf { it.isNotEmpty() }

        private fun charsetOf(contentType: String?): Charset {
            val name = contentType?.split(';')?.drop(1)?.map { it.trim() }?.firstOrNull { it.startsWith("charset=", true) }
                ?.substringAfter('=')?.trim('"', '\'', ' ')
            return try { if (name != null) Charset.forName(name) else Charsets.UTF_8 } catch (_: Exception) { Charsets.UTF_8 }
        }
    }

    /** Page metadata for [url], or null when nothing usable could be fetched (refused, slow, not HTML, no title/description). */
    suspend fun fetch(url: String): FetchedPage? = withContext(Dispatchers.IO) {
        try {
            val deadline = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(totalTimeoutMs)
            val (finalUri, hop) = RedirectGuard.follow(url) { uri -> request(uri, "text/html", deadline, stopAtHead = true) }
            if (hop.status !in 200..299) return@withContext null
            if (mimeOf(hop.contentType) !in HTML_TYPES) return@withContext null
            val html = String(hop.body, charsetOf(hop.contentType))
            val finalUrl = finalUri.toString()
            val meta = LinkPreviewParser.parse(html, finalUrl)
            if (meta.title == null && meta.description == null) return@withContext null
            FetchedPage(finalUrl, LinkPreviewParser.canonicalUrl(meta.ogUrl, finalUrl), meta)
        } catch (_: Exception) {
            null
        }
    }

    /** The image at [imageUrl] (same guarded client and SSRF rules, at most 1 MB, jpeg/png/webp/gif), or null. */
    suspend fun fetchImage(imageUrl: String): RawImage? = withContext(Dispatchers.IO) {
        try {
            val deadline = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(totalTimeoutMs)
            val (_, hop) = RedirectGuard.follow(imageUrl) { uri -> request(uri, "image/jpeg,image/png,image/webp,image/gif", deadline, stopAtHead = false, failOnOversize = true) }
            val mime = mimeOf(hop.contentType)
            if (hop.status !in 200..299 || mime !in IMAGE_TYPES || hop.body.isEmpty()) null else RawImage(hop.body, mime!!)
        } catch (_: Exception) {
            null
        }
    }

    /** One request without automatic redirects; the body is read up to [MAX_BYTES] only (and up to `</head>` when [stopAtHead]). */
    private fun request(uri: URI, accept: String, deadlineNanos: Long, stopAtHead: Boolean, failOnOversize: Boolean = false): Hop {
        val remainingMs = TimeUnit.NANOSECONDS.toMillis(deadlineNanos - System.nanoTime())
        if (remainingMs <= 0) throw PreviewRefused("timeout")
        val call = client.newBuilder().callTimeout(remainingMs, TimeUnit.MILLISECONDS).build().newCall(
            Request.Builder().url(uri.toString())
                .header("User-Agent", USER_AGENT)
                .header("Accept", accept)
                .header("Accept-Encoding", "identity")
                .build()
        )
        call.execute().use { resp ->
            val type = resp.header("Content-Type")
            if (RedirectGuard.isRedirect(resp.code)) return Hop(resp.code, resp.header("Location"), type)
            val mime = mimeOf(type)
            // Do not even read a body that is not what was asked for.
            val wanted = if (stopAtHead) mime in HTML_TYPES else mime in IMAGE_TYPES
            if (resp.code !in 200..299 || !wanted) return Hop(resp.code, null, type)
            val declared = resp.body.contentLength()
            if (failOnOversize && declared > MAX_BYTES) throw PreviewRefused("too large")
            return Hop(resp.code, null, type, readLimited(resp.body.source(), stopAtHead, failOnOversize))
        }
    }

    private fun readLimited(source: okio.BufferedSource, stopAtHead: Boolean, failOnOversize: Boolean): ByteArray {
        val out = ByteArrayOutputStream()
        val buf = ByteArray(8192)
        var tail = ""
        while (out.size() < MAX_BYTES) {
            val n = source.read(buf, 0, minOf(buf.size, MAX_BYTES - out.size()))
            if (n < 0) return out.toByteArray()
            out.write(buf, 0, n)
            if (stopAtHead) {
                // Newest chunk plus a short overlap, so a marker split across two reads is still found.
                val window = tail + String(buf, 0, n, Charsets.ISO_8859_1)
                if (window.contains("</head", ignoreCase = true)) return out.toByteArray()
                tail = window.takeLast(8)
            }
        }
        if (failOnOversize && !source.exhausted()) throw PreviewRefused("too large")
        return out.toByteArray()
    }
}

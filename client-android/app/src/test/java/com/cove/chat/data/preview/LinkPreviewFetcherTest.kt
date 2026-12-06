package com.cove.chat.data.preview

import com.sun.net.httpserver.HttpServer
import java.net.InetAddress
import java.net.InetSocketAddress
import kotlinx.coroutines.runBlocking
import okhttp3.Dns
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

/**
 * The real OkHttp fetcher against a throwaway server bound to 127.0.0.1 only. A stub `Dns` maps `pages.test` to it
 * (the production Dns would, correctly, refuse loopback), so this exercises the manual redirect loop, content-type
 * filtering and body limit; the SSRF rules themselves are in [IpGuardTest] and [RedirectGuardTest].
 */
class LinkPreviewFetcherTest {
    private lateinit var server: HttpServer
    private val port get() = server.address.port
    private val stubDns = object : Dns {
        override fun lookup(hostname: String): List<InetAddress> =
            if (hostname == "pages.test") listOf(InetAddress.getByName("127.0.0.1")) else throw java.net.UnknownHostException(hostname)
    }
    private val fetcher by lazy { LinkPreviewFetcher(LinkPreviewFetcher.guardedClient(stubDns)) }
    private var requests = 0

    @Before fun start() {
        server = HttpServer.create(InetSocketAddress(InetAddress.getByName("127.0.0.1"), 0), 0)
        server.createContext("/") { ex ->
            requests++
            val path = ex.requestURI.path
            fun send(code: Int, type: String?, body: ByteArray = ByteArray(0), location: String? = null) {
                type?.let { ex.responseHeaders.add("Content-Type", it) }
                location?.let { ex.responseHeaders.add("Location", it) }
                ex.sendResponseHeaders(code, if (body.isEmpty()) -1 else body.size.toLong())
                if (body.isNotEmpty()) ex.responseBody.use { it.write(body) }
                ex.close()
            }
            when {
                path == "/ok" -> send(200, "text/html; charset=utf-8", "<html><head><title>Hi &amp; bye</title><meta property=\"og:description\" content=\"D\"></head><body>x</body></html>".toByteArray())
                path == "/json" -> send(200, "application/json", "{\"title\":\"x\"}".toByteArray())
                path == "/loop" -> send(302, null, location = "/loop")
                path == "/r1" -> send(301, null, location = "/ok")
                path == "/to-private" -> send(302, null, location = "http://127.0.0.1:$port/ok")
                path == "/to-ftp" -> send(302, null, location = "ftp://pages.test/x")
                path == "/big" -> send(200, "text/html", ("<html><head><title>Big</title></head>" + "z".repeat(3_000_000)).toByteArray())
                path == "/nohead" -> send(200, "text/html", ("<title>T</title>" + "z".repeat(10)).toByteArray())
                path == "/cookie" -> {
                    ex.responseHeaders.add("Set-Cookie", "a=b")
                    send(200, "text/html", "<title>C</title>".toByteArray())
                }
                path == "/img" -> send(200, "image/png", ByteArray(500) { 1 })
                path == "/svg" -> send(200, "image/svg+xml", "<svg/>".toByteArray())
                else -> send(404, "text/html")
            }
        }
        server.start()
    }

    @After fun stop() = server.stop(0)

    private fun fetch(path: String) = runBlocking { fetcher.fetch("http://pages.test:$port$path") }

    @Test fun htmlIsParsed() {
        val p = fetch("/ok")
        assertNotNull(p)
        assertEquals("Hi & bye", p!!.meta.title)
        assertEquals("D", p.meta.description)
    }

    @Test fun nonHtmlIsIgnored() = assertNull(fetch("/json"))

    @Test fun notFoundIsIgnored() = assertNull(fetch("/missing"))

    @Test fun oneRedirectIsFollowed() = assertEquals("http://pages.test:$port/ok", fetch("/r1")!!.finalUrl)

    @Test fun redirectLoopsStopAfterThreeRedirects() {
        assertNull(fetch("/loop"))
        assertEquals(4, requests)
    }

    @Test fun redirectToLoopbackLiteralIsRefusedWithoutAnotherRequest() {
        assertNull(fetch("/to-private"))
        assertEquals(1, requests)
    }

    @Test fun redirectToNonHttpIsRefused() = assertNull(fetch("/to-ftp"))

    @Test fun hugeBodyIsReadOnlyUpToTheHead() {
        val p = fetch("/big")
        assertEquals("Big", p!!.meta.title)
    }

    @Test fun pageWithoutHeadTerminatorIsCappedAtOneMegabyte() {
        assertEquals("T", fetch("/nohead")!!.meta.title)
    }

    @Test fun productionDnsRefusesLoopback() {
        val strict = LinkPreviewFetcher()
        assertNull(runBlocking { strict.fetch("http://localhost:$port/ok") })
        assertNull(runBlocking { strict.fetch("http://127.0.0.1:$port/ok") })
        assertEquals(0, requests)
    }

    @Test fun imagesNeedAnImageContentType() {
        assertNotNull(runBlocking { fetcher.fetchImage("http://pages.test:$port/img") })
        assertNull(runBlocking { fetcher.fetchImage("http://pages.test:$port/svg") })
        assertNull(runBlocking { fetcher.fetchImage("http://pages.test:$port/ok") })
    }

    @Test fun noCookieJarIsInstalled() {
        assertTrue(LinkPreviewFetcher.guardedClient(stubDns).cookieJar === okhttp3.CookieJar.NO_COOKIES)
        assertNotNull(fetch("/cookie"))
    }
}

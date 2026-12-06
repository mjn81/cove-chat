package com.cove.chat.data.preview

import org.junit.Assert.assertEquals
import org.junit.Assert.fail
import org.junit.Test

class RedirectGuardTest {
    private fun redirect(to: String) = Hop(302, location = to)
    private fun ok() = Hop(200, contentType = "text/html", body = "<html></html>".toByteArray())

    private fun refused(url: String, chain: (String) -> Hop) {
        try {
            RedirectGuard.follow(url) { chain(it.toString()) }
            fail("expected refusal for $url")
        } catch (_: PreviewRefused) {
        }
    }

    @Test fun onlyHttpAndHttpsStart() {
        for (u in listOf("ftp://example.com/", "file:///etc/passwd", "javascript:alert(1)", "mailto:a@b.c", "data:text/html,hi", "example.com", "")) refused(u) { ok() }
        RedirectGuard.validate("http://example.com/a")
        RedirectGuard.validate("HTTPS://example.com/a")
    }

    @Test fun userinfoIsRefused() {
        refused("https://user:pw@example.com/") { ok() }
        refused("https://trusted.com@evil.example/") { ok() }
    }

    @Test fun blockedRawIpHostsAreRefused() {
        for (u in listOf("http://127.0.0.1/", "http://10.0.0.5:8080/x", "http://169.254.169.254/latest/meta-data", "http://[::1]/", "http://[fd00::1]/", "http://192.168.1.1/", "http://100.64.1.1/", "http://0.0.0.0/")) refused(u) { ok() }
        RedirectGuard.validate("http://8.8.8.8/")
    }

    @Test fun followsUpToThreeRedirects() {
        val hops = mapOf("https://a.example/1" to redirect("/2"), "https://a.example/2" to redirect("https://b.example/3"), "https://b.example/3" to redirect("/4"))
        val (final, hop) = RedirectGuard.follow("https://a.example/1") { hops[it.toString()] ?: ok() }
        assertEquals("https://b.example/4", final.toString())
        assertEquals(200, hop.status)
    }

    @Test fun moreThanThreeRedirectsAreRefused() {
        refused("https://a.example/0") { redirect("https://a.example/next") }
    }

    @Test fun redirectToNonHttpSchemeIsRefused() {
        refused("https://a.example/") { redirect("ftp://a.example/file") }
        refused("https://a.example/") { redirect("file:///etc/passwd") }
        refused("https://a.example/") { redirect("javascript:alert(1)") }
    }

    @Test fun redirectToPrivateIpIsRefusedAndNeverFetched() {
        val fetched = mutableListOf<String>()
        try {
            RedirectGuard.follow("https://a.example/") { u ->
                fetched += u.toString()
                if (u.host == "a.example") redirect("http://169.254.169.254/latest/meta-data/") else ok()
            }
            fail("must refuse")
        } catch (_: PreviewRefused) {
        }
        assertEquals(listOf("https://a.example/"), fetched)
    }

    @Test fun redirectWithoutLocationIsRefused() {
        refused("https://a.example/") { Hop(301) }
    }

    @Test fun redirectWithUserinfoIsRefused() {
        refused("https://a.example/") { redirect("https://x:y@b.example/") }
    }
}

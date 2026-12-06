package com.cove.chat.data.preview

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class LinkPreviewParserTest {
    private val base = "https://example.com/dir/page"
    private fun parse(html: String) = LinkPreviewParser.parse(html, base)

    @Test fun openGraphBeatsTwitterBeatsTitle() {
        val m = parse(
            """<html><head><title>Plain title</title>
            <meta name="description" content="plain desc">
            <meta name="twitter:title" content="TW title"><meta name="twitter:description" content="TW desc">
            <meta property="og:title" content="OG title"><meta property="og:description" content="OG desc">
            <meta property="og:site_name" content="Example"></head><body></body></html>"""
        )
        assertEquals("OG title", m.title)
        assertEquals("OG desc", m.description)
        assertEquals("Example", m.siteName)
    }

    @Test fun twitterIsUsedWhenThereIsNoOpenGraph() {
        val m = parse("""<head><title>T</title><meta name="twitter:title" content="TW"><meta name="twitter:description" content="TWD"><meta name="twitter:image" content="/img/a.png"></head>""")
        assertEquals("TW", m.title)
        assertEquals("TWD", m.description)
        assertEquals("https://example.com/img/a.png", m.imageUrl)
    }

    @Test fun titleAndMetaDescriptionAreTheFallback() {
        val m = parse("<head><TITLE>  Hello\n   world </TITLE><META NAME='Description' CONTENT='A page'></head>")
        assertEquals("Hello world", m.title)
        assertEquals("A page", m.description)
        assertNull(m.siteName)
    }

    @Test fun entitiesAreDecodedOnce() {
        val m = parse("""<head><meta property="og:title" content="Tom &amp; Jerry &quot;live&quot; &#39;x&#x27; &lt;b&gt;&nbsp;&amp;lt; &#8212; &#x1F600;"></head>""")
        assertEquals("Tom & Jerry \"live\" 'x' <b> &lt; — 😀", m.title)
        assertEquals("a & b", LinkPreviewParser.decodeEntities("a &amp; b"))
        assertEquals("&bogus; &#xZZ; &#0;", LinkPreviewParser.decodeEntities("&bogus; &#xZZ; &#0;"))
    }

    @Test fun lengthsAreCapped() {
        val long = "x".repeat(1000)
        val m = parse("""<head><meta property="og:title" content="$long"><meta property="og:description" content="$long"><meta property="og:site_name" content="$long"></head>""")
        assertEquals(200, m.title!!.length)
        assertEquals(300, m.description!!.length)
        assertEquals(100, m.siteName!!.length)
        assertTrue(m.description!!.endsWith("…"))
        assertEquals("short", LinkPreviewParser.truncate("short", 10))
    }

    @Test fun truncationNeverSplitsAnEmoji() {
        val s = "😀".repeat(50)
        val t = LinkPreviewParser.truncate(s, 10)
        assertEquals(10, t.codePointCount(0, t.length))
        assertEquals(9, t.codePoints().filter { it == 0x1F600 }.count().toInt())
        assertTrue(t.endsWith("…"))
    }

    @Test fun relativeImageUrlsResolveAgainstTheFinalUrl() {
        assertEquals("https://example.com/dir/pic.jpg", parse("""<head><meta property="og:image" content="pic.jpg"></head>""").imageUrl)
        assertEquals("https://example.com/pic.jpg", parse("""<head><meta property="og:image" content="/pic.jpg"></head>""").imageUrl)
        assertEquals("https://cdn.example.net/p.jpg", parse("""<head><meta property="og:image" content="//cdn.example.net/p.jpg"></head>""").imageUrl)
        assertEquals("http://x.example/p.jpg?a=1&b=2", parse("""<head><meta property="og:image" content="http://x.example/p.jpg?a=1&amp;b=2"></head>""").imageUrl)
        assertNull(parse("""<head><meta property="og:image" content="javascript:alert(1)"></head>""").imageUrl)
        assertNull(parse("""<head><meta property="og:image" content="data:image/png;base64,AAAA"></head>""").imageUrl)
    }

    @Test fun onlyTheHeadIsParsed() {
        val m = parse("""<head><title>Head</title></head><body><meta property="og:title" content="Body"><title>Body title</title></body>""")
        assertEquals("Head", m.title)
        val noHead = parse("""<html><title>T</title><body><meta property="og:description" content="late"></body>""")
        assertEquals("T", noHead.title)
        assertNull(noHead.description)
    }

    @Test fun scriptsStylesAndCommentsInTheHeadAreSkipped() {
        val m = parse(
            """<head><!-- <meta property="og:title" content="hidden"> --><script>var s = '<meta property="og:title" content="js">';</script>
            <style>/* <title>css</title> */</style><title>Real</title></head>"""
        )
        assertEquals("Real", m.title)
    }

    @Test fun attributeQuotingStylesAndGreaterThanInsideQuotes() {
        val m = parse("""<head><meta content=unquoted property=og:title><meta property='og:description' content="a > b"></head>""")
        assertEquals("unquoted", m.title)
        assertEquals("a > b", m.description)
    }

    @Test fun firstValueWinsForRepeatedTags() {
        val m = parse("""<head><meta property="og:title" content="One"><meta property="og:title" content="Two"></head>""")
        assertEquals("One", m.title)
    }

    @Test fun malformedHtmlDoesNotThrow() {
        for (h in listOf("", "<", "<<<<>>>>", "<meta", "<meta property=\"og:title\" content=\"x", "<!-- unterminated", "<title>no end", "<head><script>never closed", "\u0000\u0001<meta>")) {
            parse(h)
        }
        assertEquals("ok", parse("<head><meta><meta property=og:title content=ok></head>").title)
    }

    @Test fun hugeInputStaysFast() {
        val start = System.nanoTime()
        parse("<meta ".repeat(150_000))
        parse("<!--".repeat(250_000))
        parse("<title>".repeat(100_000))
        parse("<head>" + "<meta property=\"og:title\" content=\"" + "a".repeat(900_000))
        assertTrue("took too long", (System.nanoTime() - start) / 1_000_000 < 5_000)
    }

    @Test fun canonicalUrlNeedsHttpAndTheSameHost() {
        val fetched = "https://www.example.com/a?x=1"
        assertEquals("https://example.com/canonical", LinkPreviewParser.canonicalUrl("https://example.com/canonical", fetched))
        assertEquals("https://www.example.com/c", LinkPreviewParser.canonicalUrl("https://www.example.com/c", "https://example.com/a"))
        assertEquals(fetched, LinkPreviewParser.canonicalUrl("https://evil.example/c", fetched))
        assertEquals(fetched, LinkPreviewParser.canonicalUrl("javascript:alert(1)", fetched))
        assertEquals(fetched, LinkPreviewParser.canonicalUrl("ftp://example.com/x", fetched))
        assertEquals(fetched, LinkPreviewParser.canonicalUrl(null, fetched))
        assertEquals(fetched, LinkPreviewParser.canonicalUrl("https://user@example.com/x", fetched))
    }

    @Test fun nothingUsefulGivesEmptyMeta() {
        val m = parse("<head></head>")
        assertNull(m.title); assertNull(m.description)
    }
}

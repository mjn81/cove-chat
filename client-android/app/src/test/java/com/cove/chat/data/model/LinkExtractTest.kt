package com.cove.chat.data.model

import org.junit.Assert.assertEquals
import org.junit.Test

/** Same cases as client-web `lib/link-extract.test.ts`: both clients must agree on what a link is. */
class LinkExtractTest {
    private fun urls(text: String) = extractLinks(text).map { it.url }

    @Test fun findsHttpAndHttpsLinksWithTheirDomain() {
        assertEquals(
            listOf(ExtractedLink("https://Example.com/a?b=1#c", "example.com"), ExtractedLink("http://sub.test.org", "sub.test.org")),
            extractLinks("see https://Example.com/a?b=1#c and http://sub.test.org")
        )
    }

    @Test fun stripsTrailingSentencePunctuation() {
        assertEquals(listOf("https://a.com/x"), urls("Go to https://a.com/x."))
        assertEquals(
            listOf("https://a.com/x", "https://b.com/y", "https://c.com/z"),
            urls("Is it https://a.com/x?! Yes, https://b.com/y; or \"https://c.com/z\", maybe")
        )
        assertEquals(listOf("https://a.com/x"), urls("**https://a.com/x**"))
    }

    @Test fun parenthesesWrappingOnesAreDroppedBalancedOnesKept() {
        assertEquals(listOf("https://a.com/x"), urls("(see https://a.com/x)"))
        assertEquals(listOf("https://en.wikipedia.org/wiki/Foo_(bar)"), urls("https://en.wikipedia.org/wiki/Foo_(bar)"))
        assertEquals(listOf("https://en.wikipedia.org/wiki/Foo_(bar)"), urls("(https://en.wikipedia.org/wiki/Foo_(bar))"))
    }

    @Test fun readsTheUrlOfAMarkdownLinkNotItsText() {
        assertEquals(listOf("https://a.com/docs", "https://real.com"), urls("[docs](https://a.com/docs) and [https://fake.com](https://real.com)"))
        assertEquals(listOf("https://en.wikipedia.org/wiki/Foo_(bar)"), urls("[wiki](https://en.wikipedia.org/wiki/Foo_(bar)) done"))
    }

    @Test fun ignoresOtherSchemesAndBareWords() {
        assertEquals(emptyList<String>(), urls("javascript:alert(1) mailto:a@b.com ftp://x.org/f file:///etc/passwd data:text/html,hi"))
        assertEquals(emptyList<String>(), urls("[x](javascript:alert(1))"))
        assertEquals(emptyList<String>(), urls("no links here, just example.com"))
        assertEquals(emptyList<String>(), urls("https://"))
    }

    @Test fun wwwLinksBecomeHttps() {
        assertEquals(listOf(ExtractedLink("https://www.example.com/page", "example.com")), extractLinks("visit www.example.com/page."))
    }

    @Test fun collapsesDuplicatesAndKeepsPortsAndCredentialsOutOfTheDomain() {
        assertEquals(listOf("https://a.com"), urls("https://a.com https://a.com [again](https://a.com)"))
        assertEquals("host.example", extractLinks("http://user:pw@host.example:8080/p").single().domain)
        assertEquals("пример.рф", extractLinks("https://пример.рф/путь").single().domain)
    }

    @Test fun stopsAtAngleBracketsAndEmptyTextHasNoLinks() {
        assertEquals(listOf("https://a.com/x"), urls("<https://a.com/x>"))
        assertEquals(emptyList<ExtractedLink>(), extractLinks(""))
    }

    @Test fun doesNotIncludeATrailingBackslash() {
        assertEquals(listOf("http://localhost:5173/join/bb4f516b-5d9c819aefd9d8d"), urls("""http://localhost:5173/join/bb4f516b-5d9c819aefd9d8d\"""))
        assertEquals(
            listOf(
                com.cove.chat.ui.components.MessageToken.Link("https://a.com/x", "https://a.com/x"),
                com.cove.chat.ui.components.MessageToken.Plain("""\""")
            ),
            com.cove.chat.ui.components.tokenizeMessage("""https://a.com/x\""")
        )
    }

    @Test fun domainOfMirrorsTheExtractedDomain() {
        assertEquals("example.com", domainOf("https://WWW.Example.com/x"))
        assertEquals("not a url", domainOf("not a url"))
    }
}

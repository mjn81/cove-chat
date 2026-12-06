package com.cove.chat.data.model

import java.time.YearMonth
import java.time.ZoneId
import java.time.ZoneOffset
import java.util.Locale
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class SharedFilesLogicTest {
    private val utc: ZoneId = ZoneOffset.UTC

    @Test fun noTabAsksTheServerForAKind() {
        // Encrypted files are opaque to the server (octet-stream), so any kind filter would hide every photo.
        SharedTab.entries.forEach { assertNull(it.label, it.kind) }
    }

    @Test fun tabsKeepTheRightItems() {
        assertTrue(SharedTab.Media.keeps(isMedia = true, animated = false))
        assertFalse(SharedTab.Media.keeps(isMedia = true, animated = true))
        assertFalse(SharedTab.Media.keeps(isMedia = false, animated = false))
        assertTrue(SharedTab.Gifs.keeps(isMedia = true, animated = true))
        assertFalse(SharedTab.Gifs.keeps(isMedia = true, animated = false))
        assertTrue(SharedTab.Files.keeps(isMedia = false, animated = false))
        assertFalse(SharedTab.Files.keeps(isMedia = true, animated = false))
        assertFalse(SharedTab.Links.keeps(isMedia = false, animated = false))
        assertEquals(listOf("Media", "Files", "Links", "GIFs"), SharedTab.entries.map { it.label })
        assertFalse(SharedTab.Links.loadsFiles)
        assertTrue(SharedTab.Files.loadsFiles)
    }

    @Test fun mimeMapsToIconKind() {
        assertEquals(FileIconKind.Document, fileIconKind("application/pdf"))
        assertEquals(FileIconKind.Document, fileIconKind("text/plain; charset=utf-8"))
        assertEquals(FileIconKind.Document, fileIconKind("application/vnd.openxmlformats-officedocument.wordprocessingml.document"))
        assertEquals(FileIconKind.Document, fileIconKind("application/msword"))
        assertEquals(FileIconKind.Archive, fileIconKind("application/zip"))
        assertEquals(FileIconKind.Archive, fileIconKind("application/x-7z-compressed"))
        assertEquals(FileIconKind.Audio, fileIconKind("audio/ogg"))
        assertEquals(FileIconKind.Video, fileIconKind("video/mp4"))
        assertEquals(FileIconKind.Image, fileIconKind("IMAGE/PNG"))
        assertEquals(FileIconKind.Generic, fileIconKind("application/octet-stream"))
        assertEquals(FileIconKind.Generic, fileIconKind(""))
    }

    @Test fun nameDecidesOnlyWhenTheTypeSaysNothing() {
        assertEquals(FileIconKind.Archive, fileIconKind("application/octet-stream", "backup.TAR.gz"))
        assertEquals(FileIconKind.Document, fileIconKind("application/octet-stream", "report.pdf"))
        assertEquals(FileIconKind.Generic, fileIconKind("application/octet-stream", "data.bin"))
        assertEquals(FileIconKind.Audio, fileIconKind("audio/mpeg", "song.zip"))
    }

    @Test fun durationIsMinutesAndSeconds() {
        assertEquals("0:00", formatDuration(0))
        assertEquals("0:07", formatDuration(7))
        assertEquals("1:05", formatDuration(65))
        assertEquals("12:00", formatDuration(720))
        assertEquals("1:01:01", formatDuration(3661))
        assertEquals("0:00", formatDuration(-5))
    }

    @Test fun fileSizeAndSubtitle() {
        assertEquals("1 KB", formatFileSize(10))
        assertEquals("300 KB", formatFileSize(300 * 1024L))
        assertEquals("1.5 MB", formatFileSize((1.5 * 1024 * 1024).toLong()))
        assertEquals("300 KB · 12 Dec 2026", fileSubtitle(300 * 1024L, "12 Dec 2026"))
        assertEquals("300 KB", fileSubtitle(300 * 1024L, ""))
    }

    @Test fun monthLabelUsesMonthAndYear() {
        assertEquals("December 2026", monthLabel(YearMonth.of(2026, 12), Locale.ENGLISH))
        assertEquals("Aralık 2026", monthLabel(YearMonth.of(2026, 12), Locale.forLanguageTag("tr")))
        for (tag in listOf("fa", "ar", "ru")) {
            val label = monthLabel(YearMonth.of(2026, 12), Locale.forLanguageTag(tag))
            assertFalse("$tag: $label", label.contains("December", ignoreCase = true))
        }
    }

    @Test fun itemsAreGroupedByMonthInOrder() {
        val items = listOf(
            "2026-12-20T10:00:00Z", "2026-12-02T10:00:00Z", "2026-11-30T23:30:00Z", "garbage", "2026-12-01T00:00:00Z"
        )
        val groups = groupByMonth(items, { it }, utc)
        assertEquals(listOf<YearMonth?>(YearMonth.of(2026, 12), YearMonth.of(2026, 11), null), groups.map { it.month })
        assertEquals(listOf("2026-12-20T10:00:00Z", "2026-12-02T10:00:00Z", "2026-12-01T00:00:00Z"), groups[0].items)
        assertEquals(listOf("2026-11-30T23:30:00Z"), groups[1].items)
        assertEquals(listOf("garbage"), groups[2].items)
    }

    @Test fun groupingUsesTheLocalZone() {
        val items = listOf("2026-11-30T23:30:00Z")
        assertEquals(YearMonth.of(2026, 12), groupByMonth(items, { it }, ZoneOffset.ofHours(2)).single().month)
        assertEquals(YearMonth.of(2026, 11), groupByMonth(items, { it }, utc).single().month)
        assertTrue(groupByMonth(emptyList<String>(), { it }, utc).isEmpty())
        assertNull(monthOf("not a date", utc))
    }

    @Test fun linkTitleIsTheFirstLineOrTheDomain() {
        val url = "https://www.example.com/a?b=1"
        assertEquals("example.com", linkTitle(url, url, "example.com"))
        assertEquals("example.com", linkTitle("", url, "example.com"))
        assertEquals("example.com", linkTitle("   \n  ", url, "example.com"))
        assertEquals("Look at this", linkTitle("Look at this $url", url, "example.com"))
        assertEquals("Great article", linkTitle("\nGreat article\nsecond line", url, "example.com"))
        assertEquals("example.com", linkTitle("example.com", url, "example.com"))
        assertEquals("example.com", linkTitle("$url https://other.org/x", url, "example.com"))
        assertEquals(101, linkTitle("x".repeat(300), url, "example.com").length)
    }

    @Test fun linkDomainAndInitial() {
        assertEquals("example.com", domainOf("https://www.example.com/a?b=1"))
        assertEquals("E", linkInitial("example.com"))
        assertEquals("1", linkInitial("1password.com"))
        assertEquals("?", linkInitial(""))
        assertEquals("?", linkInitial("..."))
    }
}

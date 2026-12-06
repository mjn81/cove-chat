package com.cove.chat.data.model

import java.time.OffsetDateTime
import java.time.YearMonth
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

/**
 * Pure logic of the shared files panel (Media, Files, Links, GIFs): which items a tab shows, the month sections, the
 * icon of a file type, and the text of the rows. Kept out of the composables so it can be unit tested.
 */

/**
 * The four tabs of the panel and the `kind` the server is asked for. Always null (everything): an end-to-end encrypted
 * file is stored as opaque data, so the server's `kind` filter cannot tell a photo from a document (a "media" request
 * returns nothing) and every tab is filtered on the device after the message is decrypted.
 */
enum class SharedTab(val label: String, val kind: String? = null) {
    Media("Media"), Files("Files"), Links("Links"), Gifs("GIFs");

    /** Whether the tab lists files from the server (Links is built from the decrypted history instead). */
    val loadsFiles: Boolean get() = this != Links

    /**
     * Whether a file belongs to this tab: images and videos (not animated) in Media, animations in GIFs, and
     * everything that is neither media nor an animation (documents, voice notes, audio) in Files.
     */
    fun keeps(isMedia: Boolean, animated: Boolean): Boolean = when (this) {
        Media -> isMedia && !animated
        Gifs -> animated
        Files -> !isMedia && !animated
        Links -> false
    }
}

/** The family of a file, which picks the icon and tint of its row. */
enum class FileIconKind { Document, Archive, Audio, Video, Image, Generic }

private val ARCHIVE_MIMES = setOf(
    "application/zip", "application/x-zip-compressed", "application/x-rar-compressed", "application/vnd.rar",
    "application/x-7z-compressed", "application/x-tar", "application/gzip", "application/x-gzip", "application/x-bzip2",
    "application/x-xz"
)
private val ARCHIVE_EXT = setOf("zip", "rar", "7z", "tar", "gz", "tgz", "bz2", "xz")
private val DOCUMENT_EXT = setOf("pdf", "doc", "docx", "odt", "rtf", "txt", "md", "csv", "xls", "xlsx", "ods", "ppt", "pptx", "odp")

/** The icon family for a file of MIME type [mime]; [name] is only consulted when the type says nothing (octet-stream). */
fun fileIconKind(mime: String, name: String = ""): FileIconKind {
    val m = mime.substringBefore(';').trim().lowercase()
    val ext = name.substringAfterLast('.', "").lowercase()
    return when {
        m.startsWith("image/") -> FileIconKind.Image
        m.startsWith("video/") -> FileIconKind.Video
        m.startsWith("audio/") -> FileIconKind.Audio
        m in ARCHIVE_MIMES -> FileIconKind.Archive
        m == "application/pdf" || m.startsWith("text/") || m.contains("word") || m.contains("opendocument") ||
            m.contains("spreadsheet") || m.contains("presentation") || m.contains("excel") || m.contains("powerpoint") ||
            m == "application/rtf" -> FileIconKind.Document
        ext in ARCHIVE_EXT -> FileIconKind.Archive
        ext in DOCUMENT_EXT -> FileIconKind.Document
        else -> FileIconKind.Generic
    }
}

/** A video length as `m:ss` (`h:mm:ss` from an hour); negative values count as zero. */
fun formatDuration(totalSeconds: Int): String {
    val s = maxOf(0, totalSeconds)
    val h = s / 3600
    val m = (s % 3600) / 60
    val sec = s % 60
    return if (h > 0) "%d:%02d:%02d".format(h, m, sec) else "%d:%02d".format(m, sec)
}

/** A byte count as "12 KB" or "1.5 MB". */
fun formatFileSize(bytes: Long): String =
    if (bytes >= 1 shl 20) "%.1f MB".format(Locale.US, bytes / (1024.0 * 1024.0)) else "${maxOf(1L, bytes / 1024)} KB"

/** The calendar month of an RFC 3339 time in [zone], or null when it does not parse. */
fun monthOf(sentAt: String, zone: ZoneId = ZoneId.systemDefault()): YearMonth? =
    runCatching { YearMonth.from(OffsetDateTime.parse(sentAt).atZoneSameInstant(zone)) }.getOrNull()

/** Month and year in the user's language, such as "December 2026". */
fun monthLabel(month: YearMonth, locale: Locale = Locale.getDefault()): String {
    // Same lookup as the date picker (Month names of the ISO/Gregorian chronology, digits of the language), so Persian and
    // Arabic show their own month names and never fall back to English.
    val year = java.text.NumberFormat.getIntegerInstance(locale).apply { isGroupingUsed = false }.format(month.year)
    val name = month.month.getDisplayName(java.time.format.TextStyle.FULL_STANDALONE, locale)
    return "${name.replaceFirstChar { it.titlecase(locale) }} $year"
}

/** One month section of a list; [month] is null for items whose time cannot be read. */
data class MonthGroup<T>(val month: YearMonth?, val items: List<T>)

/**
 * Splits [items] into consecutive month sections, keeping their order (the lists are newest first, so the newest
 * month comes first). Items with an unreadable time are collected in a last section without a month.
 */
fun <T> groupByMonth(items: List<T>, sentAt: (T) -> String, zone: ZoneId = ZoneId.systemDefault()): List<MonthGroup<T>> {
    val byMonth = LinkedHashMap<YearMonth, MutableList<T>>()
    val unknown = ArrayList<T>()
    for (item in items) {
        val month = monthOf(sentAt(item), zone)
        if (month == null) unknown.add(item) else byMonth.getOrPut(month) { ArrayList() }.add(item)
    }
    val groups = byMonth.map { (month, list) -> MonthGroup<T>(month, list) }
    return if (unknown.isEmpty()) groups else groups + MonthGroup(null, unknown)
}

/** The second line of a file row: "1.5 MB · 12 Dec 2026". */
fun fileSubtitle(size: Long, date: String): String = if (date.isBlank()) formatFileSize(size) else "${formatFileSize(size)} · $date"

/**
 * The title of a link row: the first line of the message text with the link itself taken out, or the [domain] when
 * nothing else is left (a message that is just the link). Long titles are cut at 100 characters.
 */
fun linkTitle(text: String, url: String, domain: String): String {
    val firstLine = text.lineSequence().map { it.trim() }.firstOrNull { it.isNotEmpty() } ?: return domain
    val withoutUrl = firstLine.replace(url, " ").replace(Regex("\\s+"), " ").trim()
    if (withoutUrl.isEmpty() || withoutUrl == domain || withoutUrl.startsWith("http://") || withoutUrl.startsWith("https://")) return domain
    return if (withoutUrl.length > 100) withoutUrl.take(100).trimEnd() + "…" else withoutUrl
}

/** The letter shown in a link row's tile: the first letter or digit of the domain in upper case, "?" when there is none. */
fun linkInitial(domain: String): String =
    domain.firstOrNull { it.isLetterOrDigit() }?.uppercaseChar()?.toString() ?: "?"

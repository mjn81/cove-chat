package com.cove.chat.ui.screens

/**
 * The numbers behind the upload cards (image card, file pill): the progress wording, the percentage colour near the
 * end and the kinds / extension badges of the document icons. The image look itself is in [Repixel].
 */
object UploadLogic {
    /** "1.6" for 1.6 MB, one decimal like the reference ("1.6 of 8.4 MB"). */
    fun mb(bytes: Long): String = "%.1f".format(java.util.Locale.US, bytes / 1048576.0)

    fun sizeLabel(bytes: Long): String = when {
        bytes >= 1 shl 20 -> mb(bytes) + " MB"
        bytes >= 1 shl 10 -> "%.0f KB".format(java.util.Locale.US, bytes / 1024.0)
        else -> "$bytes B"
    }

    /** Transfer speed in MB/s with one decimal, "0.0" before anything was sent. */
    fun speedLabel(bytesPerSec: Double): String = "%.1f".format(java.util.Locale.US, bytesPerSec / 1048576.0)

    /** Whole seconds left, never negative; 0 when the speed is unknown. */
    fun secondsLeft(sent: Long, total: Long, bytesPerSec: Double): Int =
        if (bytesPerSec <= 0.0 || total <= sent) 0 else kotlin.math.ceil((total - sent) / bytesPerSec).toInt()

    fun fraction(sent: Long, total: Long): Float = if (total <= 0) 0f else (sent.toFloat() / total).coerceIn(0f, 1f)

    fun percent(fraction: Float): Int = (fraction.coerceIn(0f, 1f) * 100).toInt()

    /** The percentage turns amber over the last stretch. */
    fun isAmber(fraction: Float): Boolean = fraction in 0.7f..0.999f

    /** The picture is composed once per whole percent: the progress front moves in steps of 1/[FRONT_STEPS]. */
    const val FRONT_STEPS = 100
    fun frontStep(fraction: Float): Int = (fraction.coerceIn(0f, 1f) * FRONT_STEPS + 0.5f).toInt()

    /** The colour of the percentage label: muted, then warning from 70%, success at 100%. */
    enum class PercentTone { Muted, Warning, Success }
    fun percentTone(fraction: Float): PercentTone = when {
        fraction >= 1f -> PercentTone.Success
        isAmber(fraction) -> PercentTone.Warning
        else -> PercentTone.Muted
    }

    fun extension(name: String): String = name.substringAfterLast('.', "").lowercase().take(4)

    /** The badge text of a document icon: the extension in capitals, "FILE" when there is none. */
    fun badge(name: String): String = extension(name).uppercase().ifBlank { "FILE" }

    /** The family of a file by extension: the document icon's badge takes a theme colour from it (as on web). */
    enum class Kind { Pdf, Doc, Sheet, Slides, Other }

    fun kind(name: String): Kind = when (extension(name)) {
        "pdf" -> Kind.Pdf
        "doc", "docx", "odt", "rtf", "pages" -> Kind.Doc
        "xls", "xlsx", "csv", "ods", "numbers" -> Kind.Sheet
        "ppt", "pptx", "odp", "key" -> Kind.Slides
        else -> Kind.Other
    }
}

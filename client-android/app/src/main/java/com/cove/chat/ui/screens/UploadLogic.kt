package com.cove.chat.ui.screens

/**
 * The numbers behind the upload cards (image card, file pill): the progress wording, the pixel-block size an image
 * "develops" through, the amber colour near the end and the type colours / extension badges of the document icons.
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

    /** Side of one pixel block (in pixels of the 256px working copy): coarse at the start, 1 when finished. */
    fun blockSize(fraction: Float): Int {
        val steps = intArrayOf(32, 24, 16, 12, 8, 6, 4, 3, 2, 1)
        val i = (fraction.coerceIn(0f, 1f) * (steps.size - 1)).toInt()
        return steps[i.coerceIn(0, steps.size - 1)]
    }

    /** How much colour the picture has so far: grey while coarse, full colour at the end. */
    fun saturation(fraction: Float): Float = (fraction * 1.25f).coerceIn(0f, 1f)

    /** The percentage turns amber over the last stretch. */
    fun isAmber(fraction: Float): Boolean = fraction in 0.7f..0.999f

    /** Mosaic block sizes (in pixels of the working copy) the re-pixel reveal steps through, coarse to sharp. */
    val MOSAIC_STEPS = intArrayOf(48, 32, 24, 16, 12, 8, 6, 4, 3, 2, 1)

    /** The mosaic step shown above the progress front: one step per slice of progress. */
    fun mosaicStage(fraction: Float): Int =
        (fraction.coerceIn(0f, 1f) * (MOSAIC_STEPS.size - 1)).toInt().coerceIn(0, MOSAIC_STEPS.size - 1)

    /** Below this progress the whole picture is a coarse 1-bit (foreground on card) mosaic. */
    const val ONE_BIT_UNTIL = 0.12f

    /** The front only moves in whole steps of 1/[FRONT_STEPS], so the picture redraws a bounded number of times. */
    const val FRONT_STEPS = 40
    fun frontStep(fraction: Float): Int = (fraction.coerceIn(0f, 1f) * FRONT_STEPS).toInt()

    private val BAYER = intArrayOf(0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5)

    /** 4x4 ordered-dither threshold (0..1) of cell (x, y), for the band between the fine and the coarse part. */
    fun bayer(x: Int, y: Int): Float = (BAYER[(y and 3) * 4 + (x and 3)] + 0.5f) / 16f

    /** The colour of the percentage label: muted, then warning from 70%, success at 100%. */
    enum class PercentTone { Muted, Warning, Success }
    fun percentTone(fraction: Float): PercentTone = when {
        fraction >= 1f -> PercentTone.Success
        isAmber(fraction) -> PercentTone.Warning
        else -> PercentTone.Muted
    }

    /** How far the right end of the pill has swollen into a bulb (0 until 85%, 1 at 100%). */
    fun bulb(fraction: Float): Float = ((fraction - 0.85f) / 0.15f).coerceIn(0f, 1f)

    fun extension(name: String): String = name.substringAfterLast('.', "").lowercase().take(4)

    /** The badge text of a document icon: the extension in capitals, "FILE" when there is none. */
    fun badge(name: String): String = extension(name).uppercase().ifBlank { "FILE" }

    /** ARGB of the badge by file family, so a PDF is red, a sheet green, an archive amber... */
    fun typeColor(name: String): Long = when (extension(name)) {
        "pdf" -> 0xFFC62828
        "doc", "docx", "odt", "rtf", "txt", "md" -> 0xFF1E63C4
        "xls", "xlsx", "csv", "ods" -> 0xFF1E8449
        "ppt", "pptx", "odp", "key" -> 0xFFD35400
        "zip", "rar", "7z", "tar", "gz" -> 0xFFB7791F
        "apk", "exe", "dmg", "msi" -> 0xFF6A1B9A
        "json", "xml", "html", "js", "kt", "py", "css" -> 0xFF00796B
        else -> 0xFF5F6B7A
    }
}

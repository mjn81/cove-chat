package com.cove.chat.data.preview

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import java.io.ByteArrayOutputStream

/** Android-only part of the preview image: scales to a small JPEG (longest edge 320 px, at most 100 KB). */
object PreviewImageEncoder {
    const val MAX_EDGE = 320
    const val MAX_BYTES = 100 * 1024
    private val QUALITIES = intArrayOf(85, 75, 65, 55, 45, 35)

    class Encoded(val jpeg: ByteArray, val w: Int, val h: Int)

    /** Decodes [raw] with inSampleSize (never the full bitmap), re-encodes as JPEG; null when it cannot be decoded or cannot fit. */
    fun encode(raw: ByteArray): Encoded? {
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        BitmapFactory.decodeByteArray(raw, 0, raw.size, bounds)
        if (bounds.outWidth <= 0 || bounds.outHeight <= 0) return null
        var sample = 1
        while (maxOf(bounds.outWidth, bounds.outHeight) / (sample * 2) >= MAX_EDGE) sample *= 2
        val decoded = BitmapFactory.decodeByteArray(raw, 0, raw.size, BitmapFactory.Options().apply { inSampleSize = sample }) ?: return null
        var edge = MAX_EDGE
        while (edge >= 120) {
            val scale = minOf(1f, edge.toFloat() / maxOf(decoded.width, decoded.height))
            val w = maxOf(1, (decoded.width * scale).toInt())
            val h = maxOf(1, (decoded.height * scale).toInt())
            // JPEG has no alpha: flatten onto white so transparent PNGs do not turn black.
            val flat = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(flat)
            canvas.drawColor(Color.WHITE)
            canvas.drawBitmap(Bitmap.createScaledBitmap(decoded, w, h, true), 0f, 0f, null)
            for (q in QUALITIES) {
                val out = ByteArrayOutputStream()
                flat.compress(Bitmap.CompressFormat.JPEG, q, out)
                if (out.size() <= MAX_BYTES) return Encoded(out.toByteArray(), w, h)
            }
            edge = edge * 3 / 4
        }
        return null
    }
}

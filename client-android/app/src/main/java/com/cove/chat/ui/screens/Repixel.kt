package com.cove.chat.ui.screens

import kotlin.math.floor
import kotlin.math.max
import kotlin.math.min
import kotlin.math.pow
import kotlin.math.roundToInt

/** An ARGB picture (opaque), row by row. Plain arrays so the dither maths runs and is tested without Android. */
class Pixels(val width: Int, val height: Int, val data: IntArray) {
    constructor(width: Int, height: Int) : this(width, height, IntArray(width * height))
}

/**
 * The "re-pixel" looks a picture goes through while it uploads, a port of the web client's `dither.ts`:
 *
 * 0. 1-bit: 4 dp cells, ink or paper by Floyd-Steinberg error diffusion of how dark the cell is.
 * 1. Grey: 5 dp cells in five levels between paper and ink.
 * 2. Colour blocks (4 dp) with a gap shaded slightly toward paper.
 * 3. Fine colour pixels (3 dp).
 * 4. The picture itself.
 *
 * The looks are built once ([buildStages]); each frame only picks between them ([composeFrame]), the progress front
 * sweeping down the picture.
 */
object Repixel {
    const val STAGE_COUNT = 5

    /** How far the lower part of the picture lags behind the top (0 = the whole picture moves in step). */
    const val LAG = 0.6f

    /** Size in dp of one block of the four mosaic looks. */
    val BLOCKS = intArrayOf(4, 5, 4, 3)

    /** Size in dp of the cells the transition between two looks is dithered in. */
    const val TRANSITION_CELL = 4

    /** Above 1 keeps mid tones light, so flat bright areas stay mostly paper. */
    const val TONE_GAMMA = 1.4f

    private val BAYER8 = intArrayOf(
        0, 32, 8, 40, 2, 34, 10, 42,
        48, 16, 56, 24, 50, 18, 58, 26,
        12, 44, 4, 36, 14, 46, 6, 38,
        60, 28, 52, 20, 62, 30, 54, 22,
        3, 35, 11, 43, 1, 33, 9, 41,
        51, 19, 59, 27, 49, 17, 57, 25,
        15, 47, 7, 39, 13, 45, 5, 37,
        63, 31, 55, 23, 61, 29, 53, 21,
    )

    /** Ordered-dither threshold (0..1) of cell (cx, cy): the order cells switch on in. */
    fun bayer(cx: Int, cy: Int): Float = (BAYER8[(cy and 7) * 8 + (cx and 7)] + 0.5f) / 64f

    private fun clamp01(v: Float) = if (v < 0f) 0f else if (v > 1f) 1f else v
    private fun mix(a: Float, b: Float, t: Float) = a + (b - a) * t

    /**
     * Where a row is in its development: 0 (1-bit) to 4 (the photo). The top leads and the bottom lags, so one
     * horizontal front sweeps down as [progress] goes 0..1.
     *
     * @param y row position, 0 (top) to 1 (bottom).
     */
    fun stageAt(progress: Float, y: Float): Float =
        (STAGE_COUNT - 1) * clamp01(clamp01(progress) * (1 + LAG) - clamp01(y) * LAG)

    private fun red(c: Int) = (c shr 16) and 0xFF
    private fun green(c: Int) = (c shr 8) and 0xFF
    private fun blue(c: Int) = c and 0xFF
    private fun pack(r: Float, g: Float, b: Float): Int {
        fun ch(v: Float) = v.roundToInt().coerceIn(0, 255)
        return (0xFF shl 24) or (ch(r) shl 16) or (ch(g) shl 8) or ch(b)
    }

    private fun lumOf(c: Int) = 0.299f * red(c) + 0.587f * green(c) + 0.114f * blue(c)

    /**
     * How much ink a colour gets: the picture's own tonal range (5th to 95th percentile of a sample) stretched over the
     * ink scale, then [TONE_GAMMA]. Ink goes on dark areas when ink is the darker colour and on bright areas when it is
     * the lighter one (light text on a dark card), so the picture always reads the right way round.
     */
    class Tone(private val lo: Float, private val range: Float, private val lightInk: Boolean) {
        private fun raw(r: Float, g: Float, b: Float): Float {
            val lum = (0.299f * r + 0.587f * g + 0.114f * b) / 255f
            return if (lightInk) lum else 1f - lum
        }

        fun amount(r: Float, g: Float, b: Float): Float = clamp01((raw(r, g, b) - lo) / range).pow(TONE_GAMMA)
    }

    fun toneOf(src: Pixels, ink: Int, paper: Int): Tone {
        val lightInk = lumOf(ink) > lumOf(paper)
        val n = src.data.size
        val step = max(1, n / 20000)
        val samples = FloatArray((n + step - 1) / step)
        var k = 0
        var i = 0
        while (i < n) {
            val c = src.data[i]
            val lum = (0.299f * red(c) + 0.587f * green(c) + 0.114f * blue(c)) / 255f
            samples[k++] = if (lightInk) lum else 1f - lum
            i += step
        }
        samples.sort()
        val lo = if (samples.isEmpty()) 0f else samples[floor(samples.size * 0.05f).toInt()]
        val hi = if (samples.isEmpty()) 1f else samples[min(samples.size - 1, floor(samples.size * 0.95f).toInt())]
        return Tone(lo, max(0.08f, hi - lo), lightInk)
    }

    private fun interface Shade {
        fun at(r: Float, g: Float, b: Float, bx: Int, by: Int): Int
    }

    /** Fills [out] with [src] averaged over square blocks, each coloured by [shade]; [gap] pixels of each block lean to paper. */
    private fun mosaic(src: Pixels, out: Pixels, block: Int, shade: Shade, gap: Int, paper: Int, gapMix: Float) {
        val w = src.width
        val h = src.height
        val s = src.data
        val o = out.data
        var by = 0
        while (by < h) {
            var bx = 0
            while (bx < w) {
                val bw = min(block, w - bx)
                val bh = min(block, h - by)
                var sr = 0L; var sg = 0L; var sb = 0L
                for (y in 0 until bh) {
                    var i = (by + y) * w + bx
                    for (x in 0 until bw) {
                        val c = s[i++]
                        sr += red(c); sg += green(c); sb += blue(c)
                    }
                }
                val n = (bw * bh).toFloat()
                val c = shade.at(sr / n, sg / n, sb / n, bx / block, by / block)
                val shaded = if (gap > 0 && block > gap + 1 && gapMix > 0f)
                    pack(mix(red(c).toFloat(), red(paper).toFloat(), gapMix), mix(green(c).toFloat(), green(paper).toFloat(), gapMix), mix(blue(c).toFloat(), blue(paper).toFloat(), gapMix))
                else c
                for (y in 0 until bh) {
                    var i = (by + y) * w + bx
                    for (x in 0 until bw) {
                        val inGap = gap > 0 && block > gap + 1 && (x >= bw - gap || y >= bh - gap)
                        o[i++] = if (inGap) shaded else c
                    }
                }
                bx += block
            }
            by += block
        }
    }

    private fun sizeOf(dp: Int, scale: Float) = max(1, (dp * scale).roundToInt())

    /** The 1-bit look alone: cheap enough to build on the main thread so the card is never blank. */
    fun buildFirst(src: Pixels, ink: Int, paper: Int, scale: Float): Pixels {
        val tone = toneOf(src, ink, paper)
        val bitBlock = sizeOf(BLOCKS[0], scale)
        val cols = (src.width + bitBlock - 1) / bitBlock
        val rows = (src.height + bitBlock - 1) / bitBlock
        val field = FloatArray(cols * rows)
        val counts = IntArray(cols * rows)
        for (y in 0 until src.height) {
            val rowBase = (y / bitBlock) * cols
            for (x in 0 until src.width) {
                val c = src.data[y * src.width + x]
                val cell = rowBase + x / bitBlock
                field[cell] += tone.amount(red(c).toFloat(), green(c).toFloat(), blue(c).toFloat())
                counts[cell]++
            }
        }
        for (c in field.indices) field[c] /= max(1, counts[c])
        val inked = diffuse(field, cols, rows)
        val bit = Pixels(src.width, src.height)
        mosaic(src, bit, bitBlock, { _, _, _, cx, cy -> if (inked[cy * cols + cx]) ink else paper }, 0, paper, 0f)
        return bit
    }

    /** Floyd-Steinberg over the cell grid: true where a cell is inked. [field] holds 0..1 ink amounts and is consumed. */
    fun diffuse(field: FloatArray, cols: Int, rows: Int): BooleanArray {
        val inked = BooleanArray(cols * rows)
        for (y in 0 until rows) {
            for (x in 0 until cols) {
                val c = y * cols + x
                val v = field[c]
                val on = if (v >= 0.5f) 1f else 0f
                inked[c] = on == 1f
                val err = v - on
                if (x + 1 < cols) field[c + 1] += err * 7f / 16f
                if (y + 1 < rows) {
                    if (x > 0) field[c + cols - 1] += err * 3f / 16f
                    field[c + cols] += err * 5f / 16f
                    if (x + 1 < cols) field[c + cols + 1] += err / 16f
                }
            }
        }
        return inked
    }

    /**
     * All five looks, the last being [src] itself.
     *
     * @param ink colour of the darkest level (the theme's text colour).
     * @param paper colour of the lightest level (the card).
     * @param scale device pixels per dp; block sizes are multiplied by it.
     */
    fun buildStages(src: Pixels, ink: Int, paper: Int, scale: Float): List<Pixels> {
        val tone = toneOf(src, ink, paper)
        val bit = buildFirst(src, ink, paper, scale)
        val gap = max(1, scale.roundToInt())
        val grey = Pixels(src.width, src.height)
        mosaic(src, grey, sizeOf(BLOCKS[1], scale), { r, g, b, cx, cy ->
            val level = clamp01(floor(tone.amount(r, g, b) * 4f + bayer(cx, cy)) / 4f) * 0.92f
            pack(
                mix(red(paper).toFloat(), red(ink).toFloat(), level),
                mix(green(paper).toFloat(), green(ink).toFloat(), level),
                mix(blue(paper).toFloat(), blue(ink).toFloat(), level),
            )
        }, 0, paper, 0f)
        val blocks = Pixels(src.width, src.height)
        mosaic(src, blocks, sizeOf(BLOCKS[2], scale), { r, g, b, _, _ -> pack(r, g, b) }, gap, paper, 0.1f)
        val fine = Pixels(src.width, src.height)
        mosaic(src, fine, sizeOf(BLOCKS[3], scale), { r, g, b, _, _ -> pack(r, g, b) }, gap, paper, 0.05f)
        return listOf(bit, grey, blocks, fine, src)
    }

    /**
     * Composes one frame from the prepared looks: each row takes the look for its development ([stageAt]), and rows
     * between two looks mix them in small ordered-dither cells, which gives the dithered front. No seam lines between rows.
     */
    fun composeFrame(stages: List<Pixels>, out: IntArray, width: Int, height: Int, progress: Float, scale: Float) {
        val cell = sizeOf(TRANSITION_CELL, scale)
        for (y in 0 until height) {
            val s = stageAt(progress, if (height > 1) y.toFloat() / (height - 1) else 0f)
            val lower = min(STAGE_COUNT - 1, floor(s).toInt())
            val frac = s - lower
            val row = y * width
            if (frac == 0f || lower >= STAGE_COUNT - 1) {
                System.arraycopy(stages[lower].data, row, out, row, width)
                continue
            }
            val cy = y / cell
            val a = stages[lower].data
            val b = stages[lower + 1].data
            for (x in 0 until width) out[row + x] = if (bayer(x / cell, cy) < frac) b[row + x] else a[row + x]
        }
    }
}

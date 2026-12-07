package com.cove.chat.themes

import kotlin.math.abs
import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt

/**
 * The Telegram-style chat wallpaper (port of `client-web/src/domains/themes/data/chat-gradients.ts`): a calm, near-solid
 * [base] with the multi-colour gradient showing ONLY through the doodle pattern. Colours are `H S% L%` triplets.
 */
data class ChatWallpaper(
    /** The calm base surface. */
    val base: String,
    /** Colour stops of the gradient running (135deg) through the pattern. */
    val fill: List<String>,
    /** Opacity of the filled pattern over the base. */
    val opacity: Double,
)

/** Per-theme corrections for a derived wallpaper, where the automatic result looks off. */
data class WallpaperTuning(val hue: Double? = null, val opacity: Double? = null)

/** The tokens a wallpaper is derived from. `card` and `muted-foreground` let it keep the pills readable. */
data class WallpaperTokens(
    val background: String,
    val primary: String,
    val link: String,
    val card: String? = null,
    val mutedForeground: String? = null,
) {
    companion object {
        fun of(t: Map<String, String>) = WallpaperTokens(
            t.getValue("background"), t.getValue("primary"), t.getValue("link"), t["card"], t["muted-foreground"]
        )
    }
}

object ChatWallpapers {
    /** The doodle pattern Cove and Telegram (and every other theme) show by default. */
    const val DEFAULT_PATTERN = "nature"

    private val COVE_LIGHT = ChatWallpaper("36 36% 93%", listOf("12 52% 50%", "36 55% 50%", "326 40% 52%", "176 40% 42%"), 0.42)
    private val COVE_DARK = ChatWallpaper("24 16% 6%", listOf("14 54% 44%", "38 55% 42%", "326 40% 44%", "176 42% 38%"), 0.34)
    private val TELEGRAM_LIGHT = ChatWallpaper("104 30% 88%", listOf("128 40% 36%", "172 42% 36%", "96 40% 40%", "190 40% 40%"), 0.42)
    private val TELEGRAM_DARK = ChatWallpaper("240 22% 8%", listOf("240 46% 52%", "276 42% 50%", "210 52% 48%", "310 40% 48%"), 0.32)

    /** Hand-tuned wallpapers of the two themes that have one. */
    fun authored(themeId: String, mode: ThemeMode): ChatWallpaper? = when (themeId) {
        "cove" -> if (mode == ThemeMode.Dark) COVE_DARK else COVE_LIGHT
        "telegram" -> if (mode == ThemeMode.Dark) TELEGRAM_DARK else TELEGRAM_LIGHT
        else -> null
    }

    /**
     * One-time migration of the stored chat background: the old default was `none`, which cannot be told from a choice,
     * so (like the web's settings migration) a stored `none` becomes `theme` (the default doodle wallpaper) once.
     *
     * @return The id to store, or null to keep what is stored.
     */
    fun migrateBackground(stored: String?, alreadyMigrated: Boolean): String? =
        if (alreadyMigrated) null else if (stored == null || stored == "none") "theme" else null

    /** Per-theme corrections for derived wallpapers (none needed so far, like the web table). */
    val TUNING: Map<String, Map<ThemeMode, WallpaperTuning>> = emptyMap()

    /** The wallpaper of [themeId] in the mode the resolved theme is in. */
    fun forTheme(themeId: String, resolved: ResolvedTheme): ChatWallpaper =
        authored(themeId, resolved.mode) ?: deriveWallpaper(WallpaperTokens.of(resolved.tokens), resolved.mode, TUNING[themeId]?.get(resolved.mode))

    /** The stroke-vs-base contrast the derived wallpapers aim for ("calm": clearly visible, never harsh). */
    const val TARGET_CONTRAST = 1.5

    private val LIGHTNESS = mapOf(
        ThemeMode.Light to listOf(47.0, 43.0, 39.0, 35.0, 51.0, 55.0),
        ThemeMode.Dark to listOf(52.0, 56.0, 60.0, 48.0, 64.0, 44.0),
    )

    private fun clampN(n: Double, lo: Double, hi: Double) = min(hi, max(lo, n))

    /**
     * Derives a calm wallpaper from a theme's palette (port of `deriveWallpaper`): the primary hue, its two analogous
     * neighbours and, last and far away in the corner, the complementary hue; saturation 38 to 52%; and a stroke
     * lightness and opacity such that the strongest stroke reaches about 1.5:1 against the base without making the
     * translucent date and unread pills harder to read than they are on the plain base.
     */
    fun deriveWallpaper(tokens: WallpaperTokens, mode: ThemeMode, tuning: WallpaperTuning? = null): ChatWallpaper {
        val (ph, ps) = ThemeColor.tripletToHsl(tokens.primary).let { it[0] to it[1] }
        val (lh, ls) = ThemeColor.tripletToHsl(tokens.link).let { it[0] to it[1] }
        val hue = tuning?.hue ?: if (ps >= 12) ph else if (ls >= 12) lh else 30.0
        val sat = clampN(if (ps >= 12) ps * 0.8 else 40.0, 38.0, 52.0)
        val hues = listOf(hue, hue + 34, hue - 34, hue + 180).map { (it + 360) % 360 }
        val base = tokens.background
        fun pixel(c: String, alpha: Double) = ThemeColor.over(c, base, alpha)
        fun pillText(px: String): Double {
            val card = tokens.card ?: return Double.POSITIVE_INFINITY
            val muted = tokens.mutedForeground ?: return Double.POSITIVE_INFINITY
            return ThemeColor.contrast(muted, ThemeColor.over(card, px, 0.7))
        }
        val floor = min(4.5, pillText(base)) - 0.25

        var best: ChatWallpaper? = null
        var bestGap = Double.POSITIVE_INFINITY
        for (light in LIGHTNESS.getValue(mode)) {
            val fill = hues.map { ThemeColor.hslTriplet(it, sat, light) }
            fun strongest(alpha: Double) = fill.maxOf { ThemeColor.contrast(pixel(it, alpha), base) }
            val opacity: Double = tuning?.opacity ?: run {
                var lo = 0.2
                var hi = 0.6
                repeat(12) {
                    val mid = (lo + hi) / 2
                    if (strongest(mid) < TARGET_CONTRAST) lo = mid else hi = mid
                }
                (((lo + hi) / 2) * 100).roundToInt() / 100.0
            }
            val ratio = strongest(opacity)
            val readable = fill.minOf { pillText(pixel(it, opacity)) } >= floor
            val candidate = ChatWallpaper(base, fill, opacity)
            val gap = abs(ratio - TARGET_CONTRAST) + if (readable) 0 else 10
            if (gap < bestGap) { best = candidate; bestGap = gap }
            if (ratio in 1.15..1.8 && readable) return candidate
        }
        return best!!
    }
}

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

    // Tidewater: three evenly weighted stops (0 / 50 / 100), verbatim from `client-web/.../chat-gradients.ts`.
    private val COVE_LIGHT = ChatWallpaper("39 39% 93%", listOf("209 48% 42%", "254 34% 60%", "16 55% 60%"), 0.42)
    private val COVE_DARK = ChatWallpaper("214 35% 8%", listOf("211 50% 46%", "254 36% 52%", "14 52% 54%"), 0.34)
    private val TELEGRAM_LIGHT = ChatWallpaper("104 30% 88%", listOf("128 40% 36%", "184 42% 36%", "226 40% 46%"), 0.42)
    private val TELEGRAM_DARK = ChatWallpaper("240 22% 8%", listOf("216 52% 48%", "262 44% 52%", "318 40% 50%"), 0.32)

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

    /**
     * Per-theme corrections for derived wallpapers (same table as the web). Paper's automatic wallpaper is too strong:
     * a warm sand hue and the lowest opacity (0.2) make it a faint texture (about 1.4:1 against the base).
     */
    val TUNING: Map<String, Map<ThemeMode, WallpaperTuning>> = mapOf(
        "paper" to mapOf(
            ThemeMode.Light to WallpaperTuning(hue = 35.0, opacity = 0.2),
            ThemeMode.Dark to WallpaperTuning(hue = 35.0, opacity = 0.2),
        ),
    )

    /** The wallpaper of [themeId] in the mode the resolved theme is in. */
    fun forTheme(themeId: String, resolved: ResolvedTheme): ChatWallpaper =
        authored(themeId, resolved.mode) ?: deriveWallpaper(WallpaperTokens.of(resolved.tokens), resolved.mode, TUNING[themeId]?.get(resolved.mode))

    /** The stroke-vs-base contrast the derived wallpapers aim for: light bases a little higher (as visible as Cove light). */
    const val TARGET_CONTRAST_LIGHT = 1.75
    const val TARGET_CONTRAST_DARK = 1.5

    /** Opacities tried, in order, for the derived pattern. */
    private val OPACITIES = listOf(0.4, 0.34, 0.28, 0.46, 0.52)

    private fun clampN(n: Double, lo: Double, hi: Double) = min(hi, max(lo, n))

    /**
     * Derives a calm wallpaper from a theme's palette (port of `deriveWallpaper`): the primary hue, a neighbour 62
     * degrees along and, last and far away in the corner, the complementary hue (three evenly weighted stops); saturation
     * 38 to 52%; each stop gets the lightness at which it reaches the target contrast against the base, at the first
     * opacity that leaves the translucent date and unread pills as readable as on the plain base.
     */
    fun deriveWallpaper(tokens: WallpaperTokens, mode: ThemeMode, tuning: WallpaperTuning? = null): ChatWallpaper {
        val (ph, ps) = ThemeColor.tripletToHsl(tokens.primary).let { it[0] to it[1] }
        val (lh, ls) = ThemeColor.tripletToHsl(tokens.link).let { it[0] to it[1] }
        val hue = tuning?.hue ?: if (ps >= 12) ph else if (ls >= 12) lh else 30.0
        val sat = clampN(if (ps >= 12) ps * 0.8 else 40.0, 38.0, 52.0)
        val hues = listOf(hue, hue + 62, hue + 180).map { (it + 360) % 360 }
        val base = tokens.background
        fun pixel(c: String, alpha: Double) = ThemeColor.over(c, base, alpha)
        fun pillText(px: String): Double {
            val card = tokens.card ?: return Double.POSITIVE_INFINITY
            val muted = tokens.mutedForeground ?: return Double.POSITIVE_INFINITY
            return ThemeColor.contrast(muted, ThemeColor.over(card, px, 0.85))
        }
        val floor = min(4.5, pillText(base)) - 0.25
        // The base decides, not the mode: a theme can sit on a dark base in light mode (and the other way round).
        val lightBase = ThemeColor.contrast(base, "0 0% 0%") > ThemeColor.contrast(base, "0 0% 100%")
        val target = if (lightBase) TARGET_CONTRAST_LIGHT else TARGET_CONTRAST_DARK

        /** The lightness at which a stop of this hue reaches the target contrast against the base at this opacity. */
        fun solve(h: Double, alpha: Double): String {
            var lo = if (lightBase) 20.0 else 30.0
            var hi = if (lightBase) 75.0 else 90.0
            repeat(14) {
                val mid = (lo + hi) / 2
                val ratio = ThemeColor.contrast(pixel(ThemeColor.hslTriplet(h, sat, mid), alpha), base)
                if ((ratio > target) == lightBase) lo = mid else hi = mid
            }
            return ThemeColor.hslTriplet(h, sat, (lo + hi) / 2)
        }

        var best: ChatWallpaper? = null
        for (alpha in tuning?.opacity?.let { listOf(it) } ?: OPACITIES) {
            val fill = hues.map { solve(it, alpha) }
            val candidate = ChatWallpaper(base, fill, alpha)
            if (best == null) best = candidate
            if (fill.minOf { pillText(pixel(it, alpha)) } >= floor) return candidate
        }
        return best!!
    }
}

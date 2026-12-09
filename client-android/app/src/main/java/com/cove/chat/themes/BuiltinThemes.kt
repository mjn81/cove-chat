package com.cove.chat.themes

import com.cove.chat.themes.ThemeColor.hexToTriplet as h

/**
 * The twelve built-in themes, in the same tokens as `client-web/src/domains/themes/data/builtin-themes.ts`. The
 * palettes below are copied from that file, so a theme looks the same on every platform; a test checks the contrast
 * of every pair like the web test does.
 */
object BuiltinThemes {
    const val DEFAULT_ID = "cove"

    /** The few colours a variant needs; everything else is derived. */
    private class Palette(
        val background: String, val card: String, val popover: String, val foreground: String, val mutedForeground: String,
        val primary: String, val accent: String, val border: String, val destructive: String, val success: String, val warning: String,
        val secondary: String? = null, val primaryForeground: String? = null, val link: String? = null,
        val messageOwn: String? = null, val messageOwnForeground: String? = null, val tick: String? = null, val input: String? = null,
    )

    private fun tokensFrom(p: Palette): Map<String, String> {
        val fg = h(p.foreground)
        val warn = h(p.warning)
        // Link text: the brand colour nudged, only if needed, to 4.5:1 on both the bars and the chat area (as on the web).
        val link = ThemeColor.suggestForeground(ThemeColor.suggestForeground(h(p.link ?: p.primary), h(p.card)), h(p.background))
        return linkedMapOf(
            "background" to h(p.background), "foreground" to fg,
            "card" to h(p.card), "card-foreground" to fg,
            "popover" to h(p.popover), "popover-foreground" to fg,
            "primary" to h(p.primary), "primary-foreground" to (p.primaryForeground?.let { h(it) } ?: ThemeColor.pickForeground(h(p.primary))),
            "secondary" to h(p.secondary ?: p.card), "secondary-foreground" to fg,
            "muted" to h(p.secondary ?: p.card), "muted-foreground" to h(p.mutedForeground),
            "accent" to h(p.accent), "accent-foreground" to fg,
            "destructive" to h(p.destructive), "destructive-foreground" to ThemeColor.pickForeground(h(p.destructive)),
            "border" to h(p.border),
            // Field boundary: the border token walked to 3:1 against every surface a field sits on (web FIELD_BORDER_CONTRAST).
            "input" to (p.input ?: ThemeColor.visibleBorder(h(p.border), listOf(h(p.card), h(p.popover), h(p.secondary ?: p.card), h(p.secondary ?: p.card), h(p.background)), ThemeTokens.FIELD_BORDER_CONTRAST)),
            "ring" to h(p.primary),
            "mention-background" to h(ThemeColor.mixHex(p.background, p.warning, 0.22)),
            "mention-foreground" to warn, "mention-border" to warn,
            "success" to h(p.success), "success-foreground" to ThemeColor.pickForeground(h(p.success)),
            "warning" to warn, "warning-foreground" to ThemeColor.pickForeground(warn),
            "overlay" to "0 0% 0%", "overlay-foreground" to "0 0% 100%",
            "link" to link,
            "message-own" to h(p.messageOwn ?: ThemeColor.mixHex(p.background, p.primary, 0.2)),
            "message-own-foreground" to (p.messageOwnForeground?.let { h(it) } ?: fg),
            "message-incoming" to h(p.card), "message-incoming-foreground" to fg,
            "tick" to (p.tick?.let { h(it) } ?: link),
        )
    }

    private fun pal(
        bg: String, card: String, pop: String, fg: String, muted: String, primary: String, accent: String, border: String,
        destructive: String, success: String, warning: String,
    ) = tokensFrom(Palette(bg, card, pop, fg, muted, primary, accent, border, destructive, success, warning))

    /** Cove dark ("Tidewater", Harbour Blue): deep navy surfaces with a calm ocean-blue accent, verbatim from `client-web/src/index.css`. */
    val COVE_DARK: Map<String, String> = linkedMapOf(
        "background" to "214 35% 8%", "foreground" to "210 22% 93%", "card" to "215 34% 13%", "card-foreground" to "210 22% 93%",
        "popover" to "215 34% 13%", "popover-foreground" to "210 22% 93%", "primary" to "211 48% 44%", "primary-foreground" to "210 20% 96%",
        "secondary" to "214 31% 16%", "secondary-foreground" to "210 22% 93%", "muted" to "214 31% 16%", "muted-foreground" to "214 16% 66%",
        "accent" to "214 29% 20%", "accent-foreground" to "210 22% 93%", "destructive" to "2 72% 66%", "destructive-foreground" to "214 35% 8%",
        "border" to "214 28% 21%", "input" to "212 17% 49%", "ring" to "211 48% 70%", "mention-background" to "300 5% 15%",
        "mention-foreground" to "12 76% 80%", "mention-border" to "12 76% 80%", "success" to "150 38% 58%", "success-foreground" to "214 35% 8%",
        "warning" to "41 86% 70%", "warning-foreground" to "214 35% 8%", "overlay" to "0 0% 0%", "overlay-foreground" to "0 0% 100%",
        "link" to "211 48% 70%", "message-own" to "211 43% 28%", "message-own-foreground" to "210 20% 96%", "message-incoming" to "215 34% 13%",
        "message-incoming-foreground" to "210 22% 93%", "tick" to "211 48% 70%",
    )

    /** Cove light ("Tidewater", Harbour Blue): warm sand paper with ocean blue, verbatim from `client-web/src/index.css`. */
    val COVE_LIGHT: Map<String, String> = linkedMapOf(
        "background" to "39 39% 93%", "foreground" to "214 46% 16%", "card" to "38 44% 96%", "card-foreground" to "214 46% 16%",
        "popover" to "38 44% 96%", "popover-foreground" to "214 46% 16%", "primary" to "209 51% 36%", "primary-foreground" to "34 47% 97%",
        "secondary" to "38 32% 88%", "secondary-foreground" to "214 46% 16%", "muted" to "38 32% 88%", "muted-foreground" to "215 14% 36%",
        "accent" to "39 29% 85%", "accent-foreground" to "214 46% 16%", "destructive" to "2 58% 38%", "destructive-foreground" to "34 47% 97%",
        "border" to "38 23% 79%", "input" to "37 11% 45%", "ring" to "209 51% 36%", "mention-background" to "25 51% 89%",
        "mention-foreground" to "12 67% 24%", "mention-border" to "12 67% 24%", "success" to "151 32% 30%", "success-foreground" to "34 47% 97%",
        "warning" to "36 100% 27%", "warning-foreground" to "34 47% 97%", "overlay" to "0 0% 0%", "overlay-foreground" to "0 0% 100%",
        "link" to "209 51% 36%", "message-own" to "211 37% 78%", "message-own-foreground" to "214 46% 16%", "message-incoming" to "38 44% 96%",
        "message-incoming-foreground" to "214 46% 16%", "tick" to "209 51% 36%",
    )

    /** Cove's complete palettes by mode: the fallback for any token a theme omits. */
    fun cove(mode: ThemeMode): Map<String, String> = if (mode == ThemeMode.Dark) COVE_DARK else COVE_LIGHT

    private fun theme(
        id: String, en: String, fa: String, ar: String, ru: String, tr: String, base: ThemeMode, tokens: Map<String, String>, light: Map<String, String>? = null,
    ) = ThemeDefinition(id, LocalizedName(en, fa, ar, ru, tr), base, tokens, light, author = "Cove", license = "MIT")

    /** All built-in themes, default first. */
    val ALL: List<ThemeDefinition> = listOf(
        theme("cove", "Cove", "کاو", "كوف", "Cove", "Cove", ThemeMode.Dark, COVE_DARK, COVE_LIGHT),
        theme("telegram", "Telegram", "تلگرام", "تيليجرام", "Telegram", "Telegram", ThemeMode.Dark,
            tokensFrom(Palette("#0F0F0F", "#212121", "#212121", "#FFFFFF", "#AAAAAA", "#7765C8", "#303030", "#303030", "#EC3942", "#4FAE4E", "#F5C265",
                secondary = "#2B2B2B", primaryForeground = "#FFFFFF", link = "#8774E1", messageOwn = "#7569C6", messageOwnForeground = "#FFFFFF", tick = "#FFFFFF", input = "0 0% 45.8%")),
            tokensFrom(Palette("#F4F4F5", "#FFFFFF", "#FFFFFF", "#000000", "#696E72", "#2975C2", "#E4E6E8", "#DADCE0", "#C62828", "#1F7A3F", "#8A5A00",
                secondary = "#F0F1F2", primaryForeground = "#FFFFFF", link = "#256EB6", messageOwn = "#CFEDB1", messageOwnForeground = "#000000", tick = "#3D9A3E", input = "220 8.8% 51.7%"))),
        theme("violet-night", "Violet Night", "شب بنفش", "ليل بنفسجي", "Фиолетовая ночь", "Menekşe Gece", ThemeMode.Dark,
            pal("#313338", "#2b2d31", "#1e1f22", "#dbdee1", "#9da1a8", "#5865f2", "#3f4147", "#3f4147", "#f23f43", "#3ba55d", "#f0b232"),
            pal("#ffffff", "#f2f3f5", "#ffffff", "#313338", "#5c5f66", "#4752c4", "#e3e5e8", "#d7d9dc", "#c9302c", "#1f7a3f", "#8a5a00")),
        theme("skyline", "Skyline", "افق آبی", "أفق أزرق", "Горизонт", "Ufuk Çizgisi", ThemeMode.Dark,
            pal("#17212b", "#1e2c3a", "#0e1621", "#f5f5f5", "#8a9aa8", "#5eb5f7", "#2b3f52", "#2b3a49", "#ec7676", "#6cc07a", "#f0b25c"),
            pal("#ffffff", "#f1f3f4", "#ffffff", "#1b1f23", "#5a6670", "#1d72b8", "#e4e8ec", "#d8dde2", "#c0392b", "#1e7a3c", "#8a5a00")),
        theme("crimson", "Crimson", "ارغوانی سرخ", "قرمزي", "Багрянец", "Kızıl", ThemeMode.Dark,
            pal("#0f0f0f", "#181818", "#212121", "#f1f1f1", "#aaaaaa", "#ff4e45", "#272727", "#303030", "#ff6b6b", "#4cc38a", "#f5c04a"),
            pal("#ffffff", "#f2f2f2", "#ffffff", "#0f0f0f", "#5f5f5f", "#cc0000", "#e8e8e8", "#dcdcdc", "#a61b1b", "#1e7a3c", "#8a5a00")),
        theme("nord", "Nord", "نُرد", "نورد", "Nord", "Nord", ThemeMode.Dark,
            pal("#2e3440", "#3b4252", "#272c36", "#eceff4", "#a9b3c4", "#88c0d0", "#434c5e", "#4c566a", "#e07b85", "#a3be8c", "#ebcb8b"),
            pal("#eceff4", "#e5e9f0", "#ffffff", "#2e3440", "#4c566a", "#3f6a93", "#d8dee9", "#cdd4e0", "#b0303d", "#4f7a3a", "#8a5f00")),
        theme("catppuccin", "Catppuccin", "کاپوچینو", "كابتشينو", "Catppuccin", "Catppuccin", ThemeMode.Dark,
            pal("#1e1e2e", "#313244", "#181825", "#cdd6f4", "#a6adc8", "#cba6f7", "#45475a", "#45475a", "#f38ba8", "#a6e3a1", "#f9e2af"),
            pal("#eff1f5", "#e6e9ef", "#ffffff", "#4c4f69", "#5c5f77", "#8839ef", "#ccd0da", "#bcc0cc", "#d20f39", "#2f7d1f", "#8a5a00")),
        theme("dracula", "Dracula", "دراکولا", "دراكولا", "Dracula", "Dracula", ThemeMode.Dark,
            pal("#282a36", "#21222c", "#191a21", "#f8f8f2", "#9aa5ce", "#bd93f9", "#44475a", "#44475a", "#ff6e6e", "#50fa7b", "#f1fa8c")),
        theme("solarized", "Solarized", "سولاریزد", "سولارايزد", "Solarized", "Solarized", ThemeMode.Dark,
            pal("#002b36", "#073642", "#00212b", "#a3b0b0", "#93a1a1", "#2aa5f0", "#0d4351", "#134a58", "#e8605d", "#85b900", "#d9a521"),
            pal("#fdf6e3", "#eee8d5", "#fffbee", "#3f565e", "#4d646b", "#1b6aa5", "#e4ddc6", "#d9d2bb", "#b52a27", "#5f7a00", "#8a5f00")),
        theme("gruvbox", "Gruvbox", "گراوباکس", "غروفبوكس", "Gruvbox", "Gruvbox", ThemeMode.Dark,
            pal("#282828", "#3c3836", "#1d2021", "#ebdbb2", "#b5a58e", "#fabd2f", "#504945", "#504945", "#fb6a55", "#b8bb26", "#fe8019"),
            pal("#fbf1c7", "#ebdbb2", "#f9f5d7", "#3c3836", "#665c54", "#af3a03", "#d5c4a1", "#d5c4a1", "#9d0006", "#5f6800", "#8a4a00")),
        theme("amoled-black", "AMOLED Black", "مشکی آمولد", "أسود أمولد", "Черный AMOLED", "AMOLED Siyah", ThemeMode.Dark,
            pal("#000000", "#0b0b0b", "#000000", "#f2f2f2", "#9a9a9a", "#d9826a", "#1a1a1a", "#262626", "#f0616d", "#58c48a", "#f5c265")),
        theme("paper", "Paper", "کاغذ", "ورق", "Бумага", "Kağıt", ThemeMode.Light,
            pal("#faf6ee", "#f1ebdd", "#fffdf8", "#2b2620", "#665d51", "#8a5a2b", "#e8dfcb", "#ddd2bb", "#b3261e", "#2f7d4a", "#8a5a00")),
    )

    private val BY_ID = ALL.associateBy { it.id }

    fun byId(id: String): ThemeDefinition? = BY_ID[id]

    /** Built-in ids are reserved: an installed theme may not reuse them. */
    fun isBuiltinId(id: String): Boolean = id in BY_ID

    /**
     * Picks the variant for the user's [mode] and completes it. A theme without a variant for the requested mode keeps
     * its own base look, and the returned mode says so (a dark-only theme asked for light stays dark).
     */
    fun resolve(theme: ThemeDefinition, mode: ThemeMode): ResolvedTheme {
        if (mode == theme.base) return ResolvedTheme(mode, ThemeTokens.complete(theme.tokens, cove(mode)))
        if (mode == ThemeMode.Light && theme.light != null) {
            return ResolvedTheme(ThemeMode.Light, ThemeTokens.complete(theme.light, COVE_LIGHT))
        }
        return ResolvedTheme(theme.base, ThemeTokens.complete(theme.tokens, cove(theme.base)))
    }

    /** True when the user's light/dark switch changes anything for this theme. */
    fun supportsBothModes(theme: ThemeDefinition) = theme.base == ThemeMode.Dark && theme.light != null
}

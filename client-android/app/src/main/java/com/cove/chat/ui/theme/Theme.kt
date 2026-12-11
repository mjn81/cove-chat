@file:OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class)

package com.cove.chat.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.material3.Typography
import androidx.compose.ui.unit.em
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import android.app.Activity
import com.cove.chat.R
import androidx.compose.ui.graphics.Color
import com.cove.chat.themes.ResolvedTheme
import com.cove.chat.themes.ThemeColor
import com.cove.chat.themes.ThemeMode
import com.cove.chat.themes.ThemeState

@Immutable
data class CoveExtendedColors(
    val chatCanvas: Color,
    val card: Color,
    val popover: Color,
    val accent: Color,
    val textPrimary: Color,
    val textMuted: Color,
    val border: Color,
    val statusOnline: Color,
    val statusIdle: Color,
    val statusDnd: Color,
    val statusOffline: Color,
    val mentionBg: Color,
    val mentionBorder: Color,
    val success: Color,
    val warning: Color,
    val overlay: Color,
    val onOverlay: Color,
    val mediaBackground: Color,
    /** Links and link-like icons (never the primary), and the read-tick colour. */
    val link: Color = Color.Unspecified,
    val tick: Color = Color.Unspecified,
    /** Chat bubbles: own and incoming fills and their text (the web `message-*` tokens). */
    val messageOwn: Color = Color(0xFFA66654),
    val messageOwnForeground: Color = Color.White,
    val messageIncoming: Color = Color(0xFF211E1B),
    val messageIncomingForeground: Color = Color(0xFFF4F0EC),
    /** Field boundary (`input` token, 3:1 on its surfaces), the focus ring and whether this is a dark palette. */
    val input: Color = Color(0xFF7A7068),
    val ring: Color = Color(0xFFD9826A),
    val dark: Boolean = true,
    /** Primary-foreground, for text on solid primary pills. */
    val primaryForeground: Color = Color.White,
    /** Text and icons on a solid success fill. */
    val successForeground: Color = Color.White,
    /** Tidewater coral (web `--accent-brand`): unread badges, highlights and the accent of the doodle illustrations. */
    val accentBrand: Color = CoveAccentBrandDark,
    val accentBrandForeground: Color = CoveAccentBrandForegroundDark,
    /** The verified-bot badge's seal: fixed per mode, never the theme accent. */
    val verified: Color = CoveVerifiedDark,
)

private val DarkExtendedColors = CoveExtendedColors(
    chatCanvas = CoveBackgroundDark,
    card = CoveCardDark,
    popover = CovePopoverDark,
    accent = CoveAccentDark,
    textPrimary = CoveTextPrimaryDark,
    textMuted = CoveTextMutedDark,
    border = CoveBorderDark,
    statusOnline = CoveStatusOnline,
    statusIdle = CoveStatusIdle,
    statusDnd = CoveStatusDnd,
    statusOffline = CoveStatusOffline,
    mentionBg = CoveMentionBg,
    mentionBorder = CoveMentionBorder,
    success = CoveSuccessDark,
    warning = CoveWarningDark,
    overlay = CoveOverlay,
    onOverlay = CoveOnOverlay,
    mediaBackground = CoveMediaBackground,
    link = Color(0xFF8EB1D7),
    tick = Color(0xFF8EB1D7),
    messageOwn = Color(0xFF294768), messageOwnForeground = Color(0xFFF3F5F7),
    messageIncoming = Color(0xFF151E2B), messageIncomingForeground = Color(0xFFE9EDF1),
    input = Color(0xFF677B92), ring = Color(0xFF8EB1D7)
)

private val LightExtendedColors = CoveExtendedColors(
    chatCanvas = CoveBackgroundLight,
    card = CoveCardLight,
    popover = CovePopoverLight,
    accent = CoveAccentLight,
    textPrimary = CoveTextPrimaryLight,
    textMuted = CoveTextMutedLight,
    border = CoveBorderLight,
    statusOnline = CoveStatusOnline,
    statusIdle = CoveStatusIdle,
    statusDnd = CoveStatusDnd,
    statusOffline = CoveStatusOffline,
    mentionBg = CoveMentionBg,
    mentionBorder = CoveMentionBorder,
    success = CoveSuccessLight,
    warning = CoveWarningLight,
    overlay = CoveOverlay,
    onOverlay = CoveOnOverlay,
    mediaBackground = CoveMediaBackground,
    link = Color(0xFF2E5E8C),
    tick = Color(0xFF2E5E8C),
    messageOwn = Color(0xFFB1C5DB), messageOwnForeground = Color(0xFF16263B),
    messageIncoming = Color(0xFFFAF7F2), messageIncomingForeground = Color(0xFF16263B),
    input = Color(0xFF807666), ring = Color(0xFF2E5E8C), dark = false,
    accentBrand = CoveAccentBrandLight, accentBrandForeground = CoveAccentBrandForegroundLight,
    verified = CoveVerifiedLight
)

val LocalCoveExtendedColors = staticCompositionLocalOf { DarkExtendedColors }

/** Whisper's pitch-black palette (web `.whisper-mode`): the same roles, so the normal chat components just recolour. */
private val WhisperExtendedColors = DarkExtendedColors.copy(
    chatCanvas = CoveWhisperBg,
    card = CoveWhisperCard,
    popover = CoveWhisperPopover,
    accent = CoveWhisperAccent,
    textPrimary = Color(0xFFEDEDED),
    textMuted = CoveWhisperTextMuted,
    border = Color(0xFF333333),
    link = Color(0xFFF2F2F2),
    tick = Color(0xFFF2F2F2)
)

private val WhisperColorScheme = darkColorScheme(
    primary = CoveWhisperPrimary,
    onPrimary = Color(0xFF141414),
    background = CoveWhisperBg,
    onBackground = Color(0xFFEDEDED),
    surface = CoveWhisperCard,
    onSurface = Color(0xFFEDEDED),
    surfaceVariant = CoveWhisperPopover,
    onSurfaceVariant = CoveWhisperTextMuted,
    outline = Color(0xFF333333),
    error = CoveDestructive
)

private val DarkColorScheme = darkColorScheme(
    primary = CovePrimary,
    onPrimary = CovePrimaryForeground,
    background = CoveBackgroundDark,
    onBackground = CoveTextPrimaryDark,
    surface = CoveCardDark,
    onSurface = CoveTextPrimaryDark,
    surfaceVariant = CovePopoverDark,
    onSurfaceVariant = CoveTextMutedDark,
    outline = CoveBorderDark,
    error = CoveDestructive
)

private val LightColorScheme = lightColorScheme(
    primary = CovePrimaryLight,
    onPrimary = CovePrimaryForegroundLight,
    background = CoveBackgroundLight,
    onBackground = CoveTextPrimaryLight,
    surface = CoveCardLight,
    onSurface = CoveTextPrimaryLight,
    surfaceVariant = CovePopoverLight,
    onSurfaceVariant = CoveTextMutedLight,
    outline = CoveBorderLight,
    error = CoveDestructiveLight
)

/**
 * Recolours everything inside it with the Whisper palette, like the web client's `.whisper-mode` class. The Whisper
 * screen is the normal chat UI (header, message rows, composer, day separators) under this theme, not a separate design.
 * Always dark, whatever the app theme is, so it also forces light status-bar icons while it is on screen.
 */
@Composable
fun WhisperTheme(content: @Composable () -> Unit) {
    val view = LocalView.current
    if (!view.isInEditMode) {
        androidx.compose.runtime.DisposableEffect(Unit) {
            val window = (view.context as Activity).window
            val controller = WindowCompat.getInsetsController(window, view)
            controller.isAppearanceLightStatusBars = false
            controller.isAppearanceLightNavigationBars = false
            onDispose {
                controller.isAppearanceLightStatusBars = !ThemeSettings.dark
                controller.isAppearanceLightNavigationBars = !ThemeSettings.dark
            }
        }
    }
    CompositionLocalProvider(
        LocalCoveExtendedColors provides WhisperExtendedColors,
        androidx.compose.material3.LocalRippleConfiguration provides rippleFor(WhisperExtendedColors)
    ) {
        MaterialTheme(colorScheme = WhisperColorScheme, typography = coveTypography(), shapes = coveShapes, content = content)
    }
}

object CoveTheme {
    val extendedColors: CoveExtendedColors
        @Composable
        get() = LocalCoveExtendedColors.current
}

/**
 * The mode actually on screen. A dark-only theme stays dark when the user prefers light, so this is derived from the
 * resolved theme (see [ThemeState]); the user's own preference is [ThemeState.mode].
 */
object ThemeSettings {
    val dark: Boolean get() = ThemeState.resolved.mode == ThemeMode.Dark
}

/** Vazirmatn variable font, the same face the web client ships (client-web/public). */
@OptIn(androidx.compose.ui.text.ExperimentalTextApi::class)
val CoveFontFamily = FontFamily(
    listOf(400, 500, 600, 700).map { w ->
        Font(
            R.font.vazirmatn,
            weight = FontWeight(w),
            variationSettings = FontVariation.Settings(FontVariation.weight(w))
        )
    }
)

/**
 * When the layout direction differs from the language's text direction, every UI string takes its paragraph direction
 * from its own content, so an English sentence keeps its punctuation in a right-to-left layout and the reverse. Alignment
 * still follows the layout start. When they agree this is empty, so nothing changes.
 */
/** The UI-string base style of the current layout direction; [com.cove.chat.ui.components.Text] merges it under its own style. */
val LocalUiTextBase = staticCompositionLocalOf { TextStyle() }

internal fun uiTextBase(): TextStyle {
    val lang = com.cove.chat.ui.components.AppLanguage
    val mismatch = lang.isRtl != lang.languageTextIsRtl(lang.code)
    return if (!mismatch) TextStyle()
    else TextStyle(
        textDirection = androidx.compose.ui.text.style.TextDirection.Content,
        textAlign = if (lang.isRtl) androidx.compose.ui.text.style.TextAlign.Right else androidx.compose.ui.text.style.TextAlign.Left
    )
}

private fun coveTypography(): Typography {
    val base = Typography()
    val dir = uiTextBase()
    fun TextStyle.f() = merge(dir).copy(
        fontFamily = CoveFontFamily,
        lineHeight = 1.35.em,
        // Vazirmatn has tall, asymmetric ascent/descent; centre glyphs in the line box so text sits centred in inputs and bars.
        lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.None)
    )
    return Typography(
        displayLarge = base.displayLarge.f(), displayMedium = base.displayMedium.f(), displaySmall = base.displaySmall.f(),
        headlineLarge = base.headlineLarge.f(), headlineMedium = base.headlineMedium.f(), headlineSmall = base.headlineSmall.f(),
        titleLarge = base.titleLarge.f(), titleMedium = base.titleMedium.f(), titleSmall = base.titleSmall.f(),
        bodyLarge = base.bodyLarge.f(), bodyMedium = base.bodyMedium.f(), bodySmall = base.bodySmall.f(),
        labelLarge = base.labelLarge.f(), labelMedium = base.labelMedium.f(), labelSmall = base.labelSmall.f()
    )
}

private fun tokenColor(tokens: Map<String, String>, name: String): Color = Color(ThemeColor.tripletToArgb(tokens.getValue(name)))

/** Maps a resolved token set to the app's colour roles (the same roles the web client derives from its CSS variables). */
private fun extendedColorsFor(r: ResolvedTheme): CoveExtendedColors {
    val t = r.tokens
    fun c(name: String) = tokenColor(t, name)
    return CoveExtendedColors(
        chatCanvas = c("background"), card = c("card"), popover = c("popover"), accent = c("accent"),
        textPrimary = c("foreground"), textMuted = c("muted-foreground"), border = c("border"),
        statusOnline = CoveStatusOnline, statusIdle = CoveStatusIdle, statusDnd = CoveStatusDnd, statusOffline = CoveStatusOffline,
        mentionBg = c("mention-background"), mentionBorder = c("mention-border"),
        success = c("success"), warning = c("warning"),
        overlay = c("overlay").copy(alpha = 0.6f), onOverlay = c("overlay-foreground"), mediaBackground = CoveMediaBackground,
        link = c("link"), tick = c("tick"),
        messageOwn = c("message-own"), messageOwnForeground = c("message-own-foreground"),
        messageIncoming = c("message-incoming"), messageIncomingForeground = c("message-incoming-foreground"),
        input = c("input"), ring = c("ring"), dark = r.mode == ThemeMode.Dark, primaryForeground = c("primary-foreground"), successForeground = c("success-foreground"),
        accentBrand = if (r.mode == ThemeMode.Dark) CoveAccentBrandDark else CoveAccentBrandLight,
        accentBrandForeground = if (r.mode == ThemeMode.Dark) CoveAccentBrandForegroundDark else CoveAccentBrandForegroundLight,
        verified = if (r.mode == ThemeMode.Dark) CoveVerifiedDark else CoveVerifiedLight,
    )
}

private fun colorSchemeFor(r: ResolvedTheme): androidx.compose.material3.ColorScheme {
    val t = r.tokens
    fun c(name: String) = tokenColor(t, name)
    val base = if (r.mode == ThemeMode.Dark) darkColorScheme() else lightColorScheme()
    return base.copy(
        primary = c("primary"), onPrimary = c("primary-foreground"),
        secondary = c("secondary"), onSecondary = c("secondary-foreground"),
        background = c("background"), onBackground = c("foreground"),
        surface = c("card"), onSurface = c("card-foreground"),
        surfaceVariant = c("popover"), onSurfaceVariant = c("muted-foreground"),
        outline = c("border"), outlineVariant = c("border"),
        error = c("destructive"), onError = c("destructive-foreground"),
    )
}

/**
 * Applies the active (or previewed) theme. Colours come from [ThemeState]; [darkTheme] is only used by previews that
 * want to force a mode.
 */
@Composable
fun CoveTheme(
    darkTheme: Boolean = ThemeSettings.dark,
    content: @Composable () -> Unit
) {
    val resolved = ThemeState.resolved
    val colorScheme = remember(resolved) { colorSchemeFor(resolved) }
    val extendedColors = remember(resolved) { extendedColorsFor(resolved) }

    val view = LocalView.current
    if (!view.isInEditMode) {
        SideEffect {
            // Bars are transparent (edge-to-edge); pick icon contrast from the theme.
            val window = (view.context as Activity).window
            val controller = WindowCompat.getInsetsController(window, view)
            controller.isAppearanceLightStatusBars = !darkTheme
            controller.isAppearanceLightNavigationBars = !darkTheme
        }
    }

    val direction = if (com.cove.chat.ui.components.AppLanguage.isRtl) androidx.compose.ui.unit.LayoutDirection.Rtl else androidx.compose.ui.unit.LayoutDirection.Ltr
    val uiBase = uiTextBase()
    CompositionLocalProvider(
        LocalCoveExtendedColors provides extendedColors,
        LocalUiTextBase provides uiBase,
        androidx.compose.ui.platform.LocalLayoutDirection provides direction,
        androidx.compose.material3.LocalRippleConfiguration provides rippleFor(extendedColors)
    ) {
        MaterialTheme(
            colorScheme = colorScheme,
            typography = coveTypography(),
            shapes = coveShapes
        ) {
            CompositionLocalProvider(androidx.compose.material3.LocalTextStyle provides androidx.compose.material3.LocalTextStyle.current.merge(uiTextBase())) {
                content()
            }
        }
    }
}

/**
 * Menus, dropdowns and sheets take their corner from here, so a menu has the same radius as the inset rows, chips and
 * tabs it holds (Radius.md); the default Material menu is a sharper 4dp.
 */
private val coveShapes = androidx.compose.material3.Shapes(
    extraSmall = CoveShapes.md, small = CoveShapes.md, medium = CoveShapes.lg, large = CoveShapes.lg, extraLarge = CoveShapes.lg
)

/**
 * Press / hover / focus feedback of every clickable. The Material default (about 10% of the content colour) all but
 * vanishes on the dark card tones, so the wash is stronger and drawn in the text colour: dark on light, light on dark.
 */
@OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class)
private fun rippleFor(c: CoveExtendedColors) = androidx.compose.material3.RippleConfiguration(
    color = c.textPrimary,
    rippleAlpha = androidx.compose.material.ripple.RippleAlpha(draggedAlpha = 0.18f, focusedAlpha = 0.16f, hoveredAlpha = 0.12f, pressedAlpha = 0.20f)
)

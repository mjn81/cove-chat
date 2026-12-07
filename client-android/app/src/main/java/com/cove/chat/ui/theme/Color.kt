package com.cove.chat.ui.theme

import androidx.compose.ui.graphics.Color

// ── Cove Dark Mode Tokens (mirrors client-web/src/index.css) ─────────────
val CoveBackgroundDark = Color(0xFF1F1F20)         // --background (Main chat canvas)
val CoveCardDark = Color(0xFF2B2B2C)               // --card / --secondary (Channels, sidebar)
val CovePopoverDark = Color(0xFF161617)            // --popover (Server rail, inputs, dialogs)
val CovePrimary = Color(0xFFF2744F)                // --primary (Terracotta (dark mode), 6.7:1 with CovePrimaryForeground)
val CovePrimaryForeground = Color(0xFF210D08)      // --primary-foreground
val CoveAccentDark = Color(0xFF38383A)             // --accent (Hover / active item)
val CoveTextPrimaryDark = Color(0xFFF4F2F0)        // --foreground
val CoveTextMutedDark = Color(0xFFA8A8AC)          // --muted-foreground (Placeholders, subtle)
val CoveDestructive = Color(0xFFE5707A)            // --destructive (Red / end call / danger)
val CoveBorderDark = Color(0xFF404041)             // --border

// ── Status Indicators ─────────────────────────────────────────────────────────
val CoveStatusOnline = Color(0xFF23A55A)           // Online green
val CoveStatusIdle = Color(0xFFF0B232)             // Away / Idle yellow
val CoveStatusDnd = Color(0xFFF23F43)              // Do Not Disturb red
val CoveStatusOffline = Color(0xFF80848E)          // Offline gray

// ── Mention Colors ────────────────────────────────────────────────────────────
val CoveMentionBg = Color(0xFF3B2E17)
val CoveMentionBorder = Color(0xFFF5C265)

// ── Cove Light Mode Tokens ────────────────────────────────────────────────
val CoveBackgroundLight = Color(0xFFFFFFFF)        // --background
val CoveCardLight = Color(0xFFF4F4F6)              // --card / --secondary
val CovePopoverLight = Color(0xFFFFFFFF)           // --popover
val CoveTextPrimaryLight = Color(0xFF1B1614)       // --foreground
val CoveTextMutedLight = Color(0xFF5D5D63)         // --muted-foreground
val CoveAccentLight = Color(0xFFE2E2E6)            // --accent
val CoveBorderLight = Color(0xFFD9D9DE)            // --border

// ── Whisper Mode (Zero-Persistence E2EE Pitch Black) ─────────────────────────
val CoveWhisperBg = Color(0xFF121212)
val CoveWhisperCard = Color(0xFF1C1C1C)
val CoveWhisperPopover = Color(0xFF141414)
val CoveWhisperAccent = Color(0xFF292929)
val CoveWhisperPrimary = Color(0xFFF2F2F2)
val CoveWhisperTextMuted = Color(0xFF8C8C8C)

// ── Light-mode brand colours (white text on the deeper terracotta stays legible) ─
val CovePrimaryLight = Color(0xFFC63E1B)           // --primary (light): #C63E1B, 5.1:1 with white
val CovePrimaryForegroundLight = Color(0xFFFFFFFF)
val CoveDestructiveLight = Color(0xFFCE2727)

// ── Semantic status colours (mirror --success / --warning / overlay in client-web/src/index.css) ─
val CoveSuccessDark = Color(0xFF58C48A)
val CoveSuccessLight = Color(0xFF2E9A55)
val CoveWarningDark = Color(0xFFF5C265)
val CoveWarningLight = Color(0xFF8A5A00)
/** Scrim over video / images; the same in both themes so white controls on top stay legible. */
val CoveOverlay = Color(0x99000000)
/** Icons / text drawn on top of [CoveOverlay] or live video. */
val CoveOnOverlay = Color(0xFFFFFFFF)
/** Letterbox behind video and full-screen photos. */
val CoveMediaBackground = Color(0xFF000000)

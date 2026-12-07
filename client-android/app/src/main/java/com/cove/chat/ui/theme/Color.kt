package com.cove.chat.ui.theme

import androidx.compose.ui.graphics.Color

// ── Cove Dark Mode Tokens (mirrors client-web/src/index.css) ─────────────
val CoveBackgroundDark = Color(0xFF120F0D)         // --background (Main chat canvas)
val CoveCardDark = Color(0xFF221F1C)               // --card / --secondary (Channels, sidebar)
val CovePopoverDark = Color(0xFF221F1C)            // --popover (Server rail, inputs, dialogs)
val CovePrimary = Color(0xFFA36652)                // --primary (Terracotta (dark mode), 6.7:1 with CovePrimaryForeground)
val CovePrimaryForeground = Color(0xFFFFFFFF)      // --primary-foreground
val CoveAccentDark = Color(0xFF35312C)             // --accent (Hover / active item)
val CoveTextPrimaryDark = Color(0xFFF4F0EC)        // --foreground
val CoveTextMutedDark = Color(0xFFAFA79D)          // --muted-foreground (Placeholders, subtle)
val CoveDestructive = Color(0xFFF0616D)            // --destructive (Red / end call / danger)
val CoveBorderDark = Color(0xFF35302C)             // --border

// ── Status Indicators ─────────────────────────────────────────────────────────
val CoveStatusOnline = Color(0xFF23A55A)           // Online green
val CoveStatusIdle = Color(0xFFF0B232)             // Away / Idle yellow
val CoveStatusDnd = Color(0xFFF23F43)              // Do Not Disturb red
val CoveStatusOffline = Color(0xFF80848E)          // Offline gray

// ── Mention Colors ────────────────────────────────────────────────────────────
val CoveMentionBg = Color(0xFF3B2E17)
val CoveMentionBorder = Color(0xFFF5C265)

// ── Cove Light Mode Tokens ────────────────────────────────────────────────
val CoveBackgroundLight = Color(0xFFF5F4F1)        // --background
val CoveCardLight = Color(0xFFFFFFFF)              // --card / --secondary
val CovePopoverLight = Color(0xFFFFFFFF)           // --popover
val CoveTextPrimaryLight = Color(0xFF211C17)       // --foreground
val CoveTextMutedLight = Color(0xFF665E54)         // --muted-foreground
val CoveAccentLight = Color(0xFFE6E2DB)            // --accent
val CoveBorderLight = Color(0xFFD3CEC5)            // --border

// ── Whisper Mode (Zero-Persistence E2EE Pitch Black) ─────────────────────────
val CoveWhisperBg = Color(0xFF121212)
val CoveWhisperCard = Color(0xFF1C1C1C)
val CoveWhisperPopover = Color(0xFF141414)
val CoveWhisperAccent = Color(0xFF292929)
val CoveWhisperPrimary = Color(0xFFF2F2F2)
val CoveWhisperTextMuted = Color(0xFF8C8C8C)

// ── Light-mode brand colours (white text on the deeper terracotta stays legible) ─
val CovePrimaryLight = Color(0xFFB45C46)           // --primary (light): #B45C46, 4.6:1 with white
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

package com.cove.chat.ui.theme

import androidx.compose.ui.graphics.Color

// ── Cove Dark Mode Tokens (mirrors client-web/src/index.css) ─────────────
val CoveBackgroundDark = Color(0xFF0D131B)         // --background (Main chat canvas)
val CoveCardDark = Color(0xFF151E2B)               // --card / --secondary (Channels, sidebar)
val CovePopoverDark = Color(0xFF151E2B)            // --popover (Server rail, inputs, dialogs)
val CovePrimary = Color(0xFF3A6EA5)                // --primary (Harbour blue)
val CovePrimaryForeground = Color(0xFFF3F5F7)      // --primary-foreground
val CoveAccentDark = Color(0xFF243142)             // --accent (Hover / active item)
val CoveTextPrimaryDark = Color(0xFFE9EDF1)        // --foreground
val CoveTextMutedDark = Color(0xFF9AA6B6)          // --muted-foreground (Placeholders, subtle)
val CoveDestructive = Color(0xFFE76E6A)            // --destructive (Red / end call / danger)
val CoveBorderDark = Color(0xFF273445)             // --border

// ── Status Indicators ─────────────────────────────────────────────────────────
val CoveStatusOnline = Color(0xFF23A55A)           // Online green
val CoveStatusIdle = Color(0xFFF0B232)             // Away / Idle yellow
val CoveStatusDnd = Color(0xFFF23F43)              // Do Not Disturb red
val CoveStatusOffline = Color(0xFF80848E)          // Offline gray

// ── Mention Colors ────────────────────────────────────────────────────────────
val CoveMentionBg = Color(0xFF272327)
val CoveMentionBorder = Color(0xFFF3B5A5)

// ── Cove Light Mode Tokens ────────────────────────────────────────────────
val CoveBackgroundLight = Color(0xFFF4EFE6)        // --background
val CoveCardLight = Color(0xFFFAF7F2)              // --card / --secondary
val CovePopoverLight = Color(0xFFFAF7F2)           // --popover
val CoveTextPrimaryLight = Color(0xFF16263B)       // --foreground
val CoveTextMutedLight = Color(0xFF4F5A69)         // --muted-foreground
val CoveAccentLight = Color(0xFFE3DBCC)            // --accent
val CoveBorderLight = Color(0xFFD6CDBD)            // --border

// ── Whisper Mode (Zero-Persistence E2EE Pitch Black) ─────────────────────────
val CoveWhisperBg = Color(0xFF121212)
val CoveWhisperCard = Color(0xFF1C1C1C)
val CoveWhisperPopover = Color(0xFF141414)
val CoveWhisperAccent = Color(0xFF292929)
val CoveWhisperPrimary = Color(0xFFF2F2F2)
val CoveWhisperTextMuted = Color(0xFF8C8C8C)

// ── Light-mode brand colours (Tidewater harbour blue) ─
val CovePrimaryLight = Color(0xFF2E5E8C)           // --primary (light): #2E5E8C
val CovePrimaryForegroundLight = Color(0xFFFBF8F4)
val CoveDestructiveLight = Color(0xFF992C29)

// ── Semantic status colours (mirror --success / --warning / overlay in client-web/src/index.css) ─
val CoveSuccessDark = Color(0xFF6BBD94)
val CoveSuccessLight = Color(0xFF34654D)
val CoveWarningDark = Color(0xFFF4CA71)
val CoveWarningLight = Color(0xFF8A5300)
/** Scrim over video / images; the same in both themes so white controls on top stay legible. */
val CoveOverlay = Color(0x99000000)
/** Icons / text drawn on top of [CoveOverlay] or live video. */
val CoveOnOverlay = Color(0xFFFFFFFF)
/** Letterbox behind video and full-screen photos. */
val CoveMediaBackground = Color(0xFF000000)

// Tidewater accent (web --accent-brand): coral for unread badges and highlights, and the doodle accent
/** The verified-bot badge: one fixed blue in every theme (web `--verified`), a lighter shade on dark themes. */
val CoveVerifiedDark = Color(0xFF4C8DD6)
val CoveVerifiedLight = Color(0xFF2F6FB5)
val CoveAccentBrandDark = Color(0xFFE6957F)
val CoveAccentBrandLight = Color(0xFFE28168)
val CoveAccentBrandForegroundDark = Color(0xFF0D131B)
val CoveAccentBrandForegroundLight = Color(0xFF16263B)

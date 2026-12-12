package com.cove.chat.data.local

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey

class PreferencesManager(context: Context) {
    private val masterKey = MasterKey.Builder(context)
        .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
        .build()

    private val prefs = CachedPrefs(EncryptedSharedPreferences.create(
        context,
        "cove_secure_prefs",
        masterKey,
        EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
        EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM
    ))

    var serverUrl: String
        get() = prefs.getString("server_url", "") ?: ""
        set(value) = prefs.edit().putString("server_url", value.trimEnd('/')).apply()

    /** True once the user has chosen a server in the first-run "Select a Server" step. */
    val hasServer: Boolean get() = serverUrl.isNotBlank()

    /** Dark/light choice from Settings > Appearance. */
    var darkTheme: Boolean
        get() = prefs.getBoolean("dark_theme", true)
        set(value) = prefs.edit().putBoolean("dark_theme", value).apply()

    /** Selected theme id: a built-in id or an installed `.covetheme` id (Settings > Appearance). */
    var themeId: String
        get() = prefs.getString("theme_id", "cove") ?: "cove"
        set(value) = prefs.edit().putString("theme_id", value).apply()

    /** Emoji style id (`native`, `noto`, ...); blank = the server's default. */
    var emojiStyle: String
        get() = prefs.getString("emoji_style", "") ?: ""
        set(value) = prefs.edit().putString("emoji_style", value).apply()

    /** "Animated emoji" switch (big single emoji play their animation); on by default. */
    var animatedEmoji: Boolean
        get() = prefs.getBoolean("animated_emoji", true)
        set(value) = prefs.edit().putBoolean("animated_emoji", value).apply()

    /** Skin tone 1 (default) to 6 for the emoji picker. */
    var emojiSkinTone: Int
        get() = prefs.getInt("emoji_skin_tone", 1)
        set(value) = prefs.edit().putInt("emoji_skin_tone", value.coerceIn(1, 6)).apply()

    /** Recently used stickers as `packId|stickerId|fileId|animated|url|emoji` lines (newest first). */
    var recentStickers: String
        get() = prefs.getString("recent_stickers", "") ?: ""
        set(value) = prefs.edit().putString("recent_stickers", value).apply()

    /** Last open tab of the emoji panel (`emoji` or `stickers`) and of the sticker panel (`recent` or a pack id). */
    var panelTab: String
        get() = prefs.getString("panel_tab", "emoji") ?: "emoji"
        set(value) = prefs.edit().putString("panel_tab", value).apply()

    var stickerTab: String
        get() = prefs.getString("sticker_tab", "") ?: ""
        set(value) = prefs.edit().putString("sticker_tab", value).apply()

    /** Chat background pattern id (`none`, `animals`, `space`, `games`, `sweets`, `travel`, `nature`, `food`, `music`, `tech`, `weather`), same ids as the web setting. */
    var chatBackground: String
        get() {
            if (!prefs.getBoolean("chat_bg_v2", false)) {
                val next = com.cove.chat.themes.ChatWallpapers.migrateBackground(prefs.getString("chat_background", null), false)
                prefs.edit().apply { if (next != null) putString("chat_background", next); putBoolean("chat_bg_v2", true) }.apply()
            }
            return prefs.getString("chat_background", "theme") ?: "theme"
        }
        set(value) = prefs.edit().putString("chat_background", value).putBoolean("chat_bg_v2", true).apply()

    /** Message layout: `bubbles` (default) or `rows` (the flat list), same ids as the web setting. */
    var messageLayout: String
        get() = if (prefs.getString("message_layout", "bubbles") == "rows") "rows" else "bubbles"
        set(value) = prefs.edit().putString("message_layout", if (value == "rows") "rows" else "bubbles").apply()

    /** Icon style: `standard` (default, for everyone) or `doodle` (hand-drawn), same ids as the web setting. */
    var iconStyle: String
        get() = if (prefs.getString("icon_style", "standard") == "doodle") "doodle" else "standard"
        set(value) = prefs.edit().putString("icon_style", if (value == "doodle") "doodle" else "standard").apply()

    /** Own avatar file id (from /api/me), cached so the footer can draw it before any network call. */
    var avatarId: String?
        get() = prefs.getString("avatar_id", null)
        set(value) = prefs.edit().putString("avatar_id", value).apply()

    /** Local notification preferences (Settings > Notifications). */
    var notificationsEnabled: Boolean
        get() = prefs.getBoolean("notifications_enabled", true)
        set(value) = prefs.edit().putBoolean("notifications_enabled", value).apply()

    /** Keep the socket alive in the background (foreground service) so notifications work with the app closed. */
    var keepConnected: Boolean
        get() = prefs.getBoolean("keep_connected", true)
        set(value) = prefs.edit().putBoolean("keep_connected", value).apply()

    /** "Background connection" (Settings > Notifications): `auto`, `unifiedpush` or `persistent` (see `push.BackgroundChoice`). */
    var backgroundChoice: String
        get() = com.cove.chat.push.BackgroundChoice.normalize(prefs.getString("background_choice", null))
        set(value) = prefs.edit().putString("background_choice", value).apply()

    /** The server's VAPID public key from /api/server-info, or blank when the server has push off (cached; refreshed in the background). */
    var pushVapidKey: String
        get() = prefs.getString("push_vapid_key", "") ?: ""
        set(value) = prefs.edit().putString("push_vapid_key", value).apply()

    /** When /api/server-info was last asked about push (epoch ms). */
    var pushInfoCheckedMs: Long
        get() = prefs.getLong("push_info_checked", 0L)
        set(value) = prefs.edit().putLong("push_info_checked", value).apply()

    /** The server holds this device's UnifiedPush endpoint, so the persistent connection can be stopped. */
    var pushRegistered: Boolean
        get() = prefs.getBoolean("push_registered", false)
        set(value) = prefs.edit().putBoolean("push_registered", value).apply()

    /** The server refused this device's push endpoint (not an allowed address), so UnifiedPush cannot be used for now. */
    var pushEndpointRejected: Boolean
        get() = prefs.getBoolean("push_endpoint_rejected", false)
        set(value) = prefs.edit().putBoolean("push_endpoint_rejected", value).apply()

    /** Self-update (sideloaded builds): download new versions automatically on unmetered Wi-Fi. Off by default; installing always needs a tap. */
    var updateAutoDownload: Boolean
        get() = prefs.getBoolean("update_auto_download", false)
        set(value) = prefs.edit().putBoolean("update_auto_download", value).apply()

    /** Also offer pre-releases (every 0.x build is one, so the check treats 0.x as opted in). */
    var updateIncludePrerelease: Boolean
        get() = prefs.getBoolean("update_include_prerelease", false)
        set(value) = prefs.edit().putBoolean("update_include_prerelease", value).apply()

    /** Update source override (mirrors); blank means Cove's own domain with GitHub as the fallback. */
    var updateManifestUrl: String
        get() = prefs.getString("update_manifest_url", "") ?: ""
        set(value) = prefs.edit().putString("update_manifest_url", value.trim()).apply()

    var updateLastCheckMs: Long
        get() = prefs.getLong("update_last_check", 0L)
        set(value) = prefs.edit().putLong("update_last_check", value).apply()

    /** Version whose chat-list card the user dismissed. */
    var updateDismissedVersion: String
        get() = prefs.getString("update_dismissed_version", "") ?: ""
        set(value) = prefs.edit().putString("update_dismissed_version", value).apply()

    var notificationSound: Boolean
        get() = prefs.getBoolean("notification_sound", true)
        set(value) = prefs.edit().putBoolean("notification_sound", value).apply()

    /** Let @everyone / @here mentions notify even in a muted chat (a direct @mention always does). Off by default. */
    var notifyEveryoneInMuted: Boolean
        get() = prefs.getBoolean("notify_everyone_in_muted", false)
        set(value) = prefs.edit().putBoolean("notify_everyone_in_muted", value).apply()

    /** Audio processing used when joining calls (Settings > Voice & Video). */
    var noiseSuppression: Boolean
        get() = prefs.getBoolean("noise_suppression", true)
        set(value) = prefs.edit().putBoolean("noise_suppression", value).apply()

    var echoCancellation: Boolean
        get() = prefs.getBoolean("echo_cancellation", true)
        set(value) = prefs.edit().putBoolean("echo_cancellation", value).apply()

    var joinCallsMuted: Boolean
        get() = prefs.getBoolean("join_calls_muted", false)
        set(value) = prefs.edit().putBoolean("join_calls_muted", value).apply()

    /** UI language: "en", "fa", "ar", "ru" or "tr". */
    var language: String
        get() = prefs.getString("language", "en") ?: "en"
        set(value) = prefs.edit().putString("language", value).apply()

    /** Layout direction: "ltr" (default) or "rtl". A stored "auto" (the removed "Match language") reads as "ltr". */
    var direction: String
        get() = com.cove.chat.ui.components.AppLanguage.normalizeDirection(prefs.getString("direction", "ltr"))
        set(value) = prefs.edit().putString("direction", value).apply()

    var authToken: String?
        get() = prefs.getString("auth_token", null)
        set(value) = prefs.edit().putString("auth_token", value).apply()

    var userId: String?
        get() = prefs.getString("user_id", null)
        set(value) = prefs.edit().putString("user_id", value).apply()

    var username: String?
        get() = prefs.getString("username", null)
        set(value) = prefs.edit().putString("username", value).apply()

    /** Cached `send_typing_indicators` privacy setting (default on); the server also enforces it. */
    var sendTypingIndicators: Boolean
        get() = prefs.getBoolean("send_typing_indicators", true)
        set(value) = prefs.edit().putBoolean("send_typing_indicators", value).apply()

    /** "Generate link previews" (default on): build a preview card for the first link of a message you send, on this device. */
    var generateLinkPreviews: Boolean
        get() = prefs.getBoolean("generate_link_previews", true)
        set(value) = prefs.edit().putBoolean("generate_link_previews", value).apply()

    /** Cached `send_read_receipts` privacy setting (default on). Off hides everyone's "Seen" from this device too. */
    var sendReadReceipts: Boolean
        get() = prefs.getBoolean("send_read_receipts", true)
        set(value) = prefs.edit().putBoolean("send_read_receipts", value).apply()

    /** Cached `server_role` ("owner", "admin", "moderator" or empty) that decides whether Settings shows the admin entry. */
    var serverRole: String
        get() = prefs.getString("server_role", "") ?: ""
        set(value) = prefs.edit().putString("server_role", value).apply()

    /** Salted PBKDF2 hash of the local passcode (Base64), or null when no passcode is set. */
    var lockHash: String?
        get() = prefs.getString("lock_hash", null)
        set(value) = prefs.edit().putString("lock_hash", value).apply()

    var lockSalt: String?
        get() = prefs.getString("lock_salt", null)
        set(value) = prefs.edit().putString("lock_salt", value).apply()

    /** Seconds in the background before the passcode is required again; 0 = immediately, -1 = only on restart. */
    var lockTimeoutSeconds: Int
        get() = prefs.getInt("lock_timeout_seconds", 60)
        set(value) = prefs.edit().putInt("lock_timeout_seconds", value).apply()

    /** Recently used emoji (space separated, newest first) shown first in the emoji panel. */
    var recentEmojis: String
        get() = prefs.getString("recent_emojis", "") ?: ""
        set(value) = prefs.edit().putString("recent_emojis", value).apply()

    fun clearAuth() {
        prefs.edit()
            .remove("server_role")
            .remove("auth_token")
            .remove("user_id")
            .remove("username")
            .remove("avatar_id")
            .remove("push_registered")
            .remove("push_endpoint_rejected")
            // The passcode protects this account on this phone; it goes with the account.
            .remove("lock_hash")
            .remove("lock_salt")
            .apply()
    }
}

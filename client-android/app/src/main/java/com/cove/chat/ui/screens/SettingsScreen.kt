package com.cove.chat.ui.screens

import androidx.compose.foundation.horizontalScroll
import dev.cove.kit.icons.CoveStyledIcons
import com.cove.chat.ui.components.ChatBackgroundIds
import com.cove.chat.ui.components.ChatBackgroundSettings
import com.cove.chat.ui.components.MessageLayoutSettings
import com.cove.chat.ui.components.CoveSegmented
import com.cove.chat.ui.components.Segment
import com.cove.chat.ui.components.chatBackgroundPattern
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveType
import androidx.compose.material3.MaterialTheme
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.theme.Spacing
import androidx.compose.foundation.layout.PaddingValues
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.mirrorInRtl
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.CoveApp
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.adm
import androidx.compose.runtime.LaunchedEffect
import com.cove.chat.ui.components.SectionDivider
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveBackgroundDark
import com.cove.chat.ui.theme.CoveBackgroundLight
import com.cove.chat.ui.theme.CoveAccentDark
import com.cove.chat.ui.theme.CoveAccentLight
import com.cove.chat.ui.theme.CoveCardDark
import com.cove.chat.ui.theme.CoveCardLight
import com.cove.chat.ui.theme.CoveTextPrimaryDark
import com.cove.chat.ui.theme.CoveTextPrimaryLight
import com.cove.chat.ui.theme.ThemeSettings
import kotlinx.coroutines.launch

private enum class SettingsPage(val title: String) {
    Account("My Account"),
    Friends("Friends"),
    Privacy("Privacy & Safety"),
    Devices("Devices"),
    Appearance("Appearance"),
    Notifications("Notifications"),
    Voice("Voice & Video"),
    Bots("Bots"),
    Storage("Data & Storage"),
    Admin("Server admin"),
    Updates("App updates");

    val icon: ImageVector @Composable get() = when (this) {
        Account -> CoveStyledIcons.User
        Friends -> CoveStyledIcons.Users
        Privacy -> CoveStyledIcons.Shield
        Devices -> CoveStyledIcons.Devices
        Appearance -> CoveStyledIcons.Palette
        Notifications -> CoveStyledIcons.Bell
        Voice -> CoveStyledIcons.SoundWave
        Bots -> CoveStyledIcons.Bot
        Storage -> CoveStyledIcons.HardDrive
        Admin -> CoveStyledIcons.Admin
        Updates -> CoveStyledIcons.SystemUpdate
    }
}

/**
 * Full-screen settings (reference: design-reference/15..17): menu of pages with a Log Out entry.
 * Appearance (theme) and My Account are functional; the other pages are not on mobile yet.
 */
@Composable
fun SettingsScreen(onClose: () -> Unit, onLogout: () -> Unit, onOpenChat: (String, String) -> Unit = { _, _ -> }, onStartWhisper: (String, String) -> Unit = { _, _ -> }) {
    val c = CoveTheme.extendedColors
    val app = CoveApp.instance
    val scope = rememberCoroutineScope()
    var page by remember { mutableStateOf<SettingsPage?>(null) }
    // Cosmetic gate only: the server re-checks the role on every admin request.
    var serverRole by remember { mutableStateOf(app.preferencesManager.serverRole) }
    // The Bots page exists only on servers with the Bot API (capability `bots`).
    var botsSupported by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { app.apiClient.getVersion().onSuccess { botsSupported = com.cove.chat.data.remote.ApiStandard.supportsBots(it.capabilities) } }
    LaunchedEffect(Unit) { app.apiClient.getMe().onSuccess { serverRole = app.preferencesManager.serverRole } }

    BackHandler(enabled = page != null) { page = null }

    fun logout() {
        scope.launch {
            app.apiClient.logout()
            app.webSocketManager.disconnect()
            app.whisperManager.reset()
            app.draftSync.reset()
            app.preferencesManager.clearAuth()
            com.cove.chat.data.local.LocalData.wipe(app)
            com.cove.chat.service.BackgroundConnection.sync(app)
            onLogout()
        }
    }

    Column(
        Modifier
            .fillMaxSize()
            .background(if (page == null) c.card else c.chatCanvas)
            .navigationBarsPadding()
            // Shrink to the space above the keyboard so a focused field (passcode, name) scrolls into view.
            .imePadding()
    ) {
        val current = page
        if (current == null) {
            Box(Modifier.fillMaxWidth().statusBarsPadding().padding(16.dp)) {
                Text("USER SETTINGS", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold, modifier = Modifier.align(Alignment.CenterStart).padding(start = 8.dp))
                Box(
                    Modifier.align(Alignment.CenterEnd).size(36.dp).clip(CircleShape).background(c.chatCanvas.copy(alpha = 0.5f)).clickable(onClick = onClose),
                    contentAlignment = Alignment.Center
                ) { Icon(CoveStyledIcons.Close, "Close", tint = c.textPrimary, modifier = Modifier.size(20.dp)) }
            }
            Column(Modifier.padding(horizontal = 12.dp)) {
                // Quiet entry, only while a newer version exists (never a dialog).
                UpdateSettingsEntry { page = SettingsPage.Updates }
                listOf(SettingsPage.Account, SettingsPage.Friends, SettingsPage.Privacy, SettingsPage.Devices).forEach { item ->
                    CoveListRow(
                        title = item.title,
                        selected = item == SettingsPage.Account,
                        onClick = { page = item },
                        titleColor = if (item == SettingsPage.Account) c.textPrimary else c.textMuted,
                        contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.md),
                        leading = { Icon(item.icon, null, tint = if (item == SettingsPage.Account) c.textPrimary else c.textMuted, modifier = Modifier.size(22.dp)) }
                    )
                }
                Text("APP SETTINGS", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold, modifier = Modifier.padding(start = 12.dp, top = 24.dp, bottom = 8.dp))
                listOf(SettingsPage.Appearance, SettingsPage.Notifications, SettingsPage.Voice, SettingsPage.Storage).plus(if (botsSupported) listOf(SettingsPage.Bots) else emptyList()).plus(if (app.updateManager.enabled) listOf(SettingsPage.Updates) else emptyList()).forEach { item ->
                    CoveListRow(
                        title = item.title,
                        selected = item == SettingsPage.Account,
                        onClick = { page = item },
                        titleColor = if (item == SettingsPage.Account) c.textPrimary else c.textMuted,
                        contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.md),
                        leading = { Icon(item.icon, null, tint = if (item == SettingsPage.Account) c.textPrimary else c.textMuted, modifier = Modifier.size(22.dp)) }
                    )
                }
                if (com.cove.chat.data.model.ServerRoles.isStaff(serverRole)) {
                    Text(AppLanguage.uppercase(adm("admin.section")), color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold, modifier = Modifier.padding(start = 12.dp, top = 24.dp, bottom = 8.dp))
                    CoveListRow(
                        title = SettingsPage.Admin.title,
                        onClick = { page = SettingsPage.Admin },
                        titleColor = c.textMuted,
                        contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.md),
                        leading = { Icon(SettingsPage.Admin.icon, null, tint = c.textMuted, modifier = Modifier.size(22.dp)) }
                    )
                }
                Spacer(Modifier.height(24.dp))
                SectionDivider(Modifier.padding(horizontal = 4.dp))
                Row(
                    Modifier.fillMaxWidth().clickable { logout() }.padding(horizontal = 12.dp, vertical = 16.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(CoveStyledIcons.Logout, null, tint = MaterialTheme.colorScheme.error, modifier = Modifier.size(22.dp))
                    Spacer(Modifier.width(16.dp))
                    Text("Log Out", color = MaterialTheme.colorScheme.error, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium)
                }
            }
        } else {
            Column(Modifier.fillMaxWidth().background(c.card).statusBarsPadding()) {
            Row(Modifier.fillMaxWidth().height(48.dp), verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(48.dp).clickable { page = null }, contentAlignment = Alignment.Center) {
                    Icon(CoveStyledIcons.ChevronLeft, "Back", tint = c.textPrimary, modifier = Modifier.size(26.dp))
                }
                Text(AppLanguage.uppercase(AppLanguage.translate(current.title)), color = c.textMuted, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold)
            }
            SectionDivider()
            }
            val compact = current == SettingsPage.Account
            Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(if (compact) 16.dp else 24.dp)) {
                // The top bar already names the page; the account page drops the second title to save space.
                if (!compact) {
                    Text(current.title, color = c.textPrimary, fontSize = 24.sp, fontWeight = FontWeight.Bold)
                    Spacer(Modifier.height(24.dp))
                }
                when (current) {
                    SettingsPage.Appearance -> AppearancePage()
                    SettingsPage.Friends -> FriendsPage(onOpenChat, onStartWhisper)
                    SettingsPage.Account -> AccountSettings(onLogout = { logout() })
                    SettingsPage.Privacy -> PrivacySettings()
                    SettingsPage.Devices -> DevicesPage()
                    SettingsPage.Notifications -> NotificationSettings()
                    SettingsPage.Voice -> VoiceSettings()
                    SettingsPage.Storage -> StorageSettings()
                    SettingsPage.Bots -> BotsSettings()
                    SettingsPage.Admin -> AdminPage(onLogout = { logout() })
                    SettingsPage.Updates -> UpdatePage()
                    else -> Text("This section isn't available on mobile yet.", color = c.textMuted, fontSize = CoveType.body.fontSize)
                }
            }
        }
    }
}

@Composable
private fun AppearancePage() {
    val c = CoveTheme.extendedColors
    val prefs = CoveApp.instance.preferencesManager

    ThemesSection()
    Spacer(Modifier.height(32.dp))
    Text("MESSAGE LAYOUT", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
    Spacer(Modifier.height(12.dp))
    CoveSegmented(
        listOf(Segment("Bubbles"), Segment("Rows")), if (MessageLayoutSettings.bubbles) 0 else 1,
        { MessageLayoutSettings.bubbles = it == 0; prefs.messageLayout = if (it == 0) "bubbles" else "rows" }
    )
    Spacer(Modifier.height(8.dp))
    Text("Bubbles put your messages on one side and others on the other. Rows keep every message full width.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
    Spacer(Modifier.height(32.dp))
    Text("ICON STYLE", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
    Spacer(Modifier.height(12.dp))
    CoveSegmented(
        listOf(Segment("Standard"), Segment("Hand-drawn")), if (com.cove.chat.ui.components.IconStyleSettings.handDrawn) 1 else 0,
        { com.cove.chat.ui.components.IconStyleSettings.handDrawn = it == 1; prefs.iconStyle = if (it == 1) "doodle" else "standard" }
    )
    Spacer(Modifier.height(12.dp))
    // A row of eight icons drawn in the active style.
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        listOf(
            CoveStyledIcons.Send, CoveStyledIcons.Search, CoveStyledIcons.Bell, CoveStyledIcons.Chat,
            CoveStyledIcons.Mic, CoveStyledIcons.Lock, CoveStyledIcons.CheckCheck, CoveStyledIcons.Settings
        ).forEach { Icon(it, null, tint = c.textPrimary, modifier = Modifier.size(22.dp)) }
    }
    Spacer(Modifier.height(8.dp))
    Text("Standard is the clean line set. Hand-drawn gives icons a sketched look.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
    Spacer(Modifier.height(32.dp))
    EmojiSettingsSection()
    Spacer(Modifier.height(32.dp))
    Text("LANGUAGE", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
    Spacer(Modifier.height(12.dp))
    Column(Modifier.fillMaxWidth().clip(CoveShapes.md).border(1.dp, c.border, CoveShapes.md).padding(4.dp)) {
        listOf(Triple("en", "English", "English"), Triple("fa", "Persian", "فارسی"), Triple("ar", "Arabic", "العربية"), Triple("ru", "Russian", "Русский"), Triple("tr", "Turkish", "Türkçe")).forEach { (code, name, native) ->
            val on = AppLanguage.code == code
            CoveListRow(
                title = name, subtitle = native, selected = on,
                onClick = { AppLanguage.code = code; prefs.language = code },
                contentPadding = PaddingValues(Spacing.md),
                trailing = if (on) ({ Icon(CoveStyledIcons.Check, null, tint = MaterialTheme.colorScheme.primary) }) else null
            )
        }
    }
    Spacer(Modifier.height(32.dp))
    Text("LAYOUT DIRECTION", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
    Spacer(Modifier.height(4.dp))
    Text("Changes the layout only. Messages always follow their own language.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
    Spacer(Modifier.height(12.dp))
    Column(Modifier.fillMaxWidth().clip(CoveShapes.md).border(1.dp, c.border, CoveShapes.md).padding(4.dp)) {
        listOf(Triple("ltr", "Left to right", ""), Triple("rtl", "Right to left", "")).forEach { (value, name, hint) ->
            val on = AppLanguage.direction == value
            CoveListRow(
                title = name, subtitle = hint.ifEmpty { null }, selected = on,
                onClick = { AppLanguage.direction = value; prefs.direction = value },
                contentPadding = PaddingValues(Spacing.md),
                trailing = if (on) ({ Icon(CoveStyledIcons.Check, null, tint = MaterialTheme.colorScheme.primary) }) else null
            )
        }
    }
}

@Composable
private fun AccountPage(onLogout: () -> Unit) {
    val c = CoveTheme.extendedColors
    val prefs = CoveApp.instance.preferencesManager
    Row(verticalAlignment = Alignment.CenterVertically) {
        UserAvatar(prefs.userId ?: "?", size = 64.dp)
        Spacer(Modifier.width(16.dp))
        Column {
            Text(prefs.username ?: "", color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold)
            Text(prefs.serverUrl, color = c.textMuted, fontSize = CoveType.label.fontSize)
        }
    }
    Spacer(Modifier.height(32.dp))
    Text(
        "Log Out", color = MaterialTheme.colorScheme.error, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium,
        modifier = Modifier.clickable(onClick = onLogout).padding(vertical = 8.dp)
    )
}

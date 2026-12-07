package com.cove.chat.ui.screens

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Add
import com.cove.chat.ui.theme.CoveShapes
import androidx.compose.material3.MaterialTheme
import com.cove.chat.ui.components.CoveChoiceList
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.CoveSwitchRow
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import androidx.compose.foundation.layout.PaddingValues
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.I18nToast
import android.Manifest
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.os.Build
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import com.cove.chat.ui.components.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import com.cove.chat.CoveApp
import com.cove.chat.data.model.AuthUser
import com.cove.chat.data.model.UpdateProfileRequest
import com.cove.chat.data.remote.AvatarCache
import com.cove.chat.ui.components.ErrorBanner
import com.cove.chat.ui.components.FieldLabel
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import java.io.File

private val BannerPresets = listOf(
    "#5865F2", "#57F287", "#FEE75C", "#ED4245", "#EB459E", "#00A8FC", "#E67E22", "#9B59B6", "#1ABC9C"
)

private val StatusChoices = listOf(
    "auto" to "Auto", "online" to "Online", "away" to "Idle", "dnd" to "Do Not Disturb", "offline" to "Invisible"
)

private fun parseColor(hex: String?, fallback: Color): Color =
    runCatching { Color(android.graphics.Color.parseColor(hex)) }.getOrDefault(fallback)

/** Center-crops to a square, caps at 512px and re-encodes as WebP (what the web avatar cropper produces). */
internal fun squareAvatarBytes(source: ByteArray): ByteArray? {
    val bmp = BitmapFactory.decodeByteArray(source, 0, source.size) ?: return null
    val side = minOf(bmp.width, bmp.height)
    val square = Bitmap.createBitmap(bmp, (bmp.width - side) / 2, (bmp.height - side) / 2, side, side)
    val scaled = if (side > 512) Bitmap.createScaledBitmap(square, 512, 512, true) else square
    val out = ByteArrayOutputStream()
    val format = if (Build.VERSION.SDK_INT >= 30) Bitmap.CompressFormat.WEBP_LOSSY else @Suppress("DEPRECATION") Bitmap.CompressFormat.WEBP
    scaled.compress(format, 85, out)
    return out.toByteArray()
}

/**
 * Settings > My Account: avatar, username, status message, banner colour, presence preference and password
 * (all sent through `PATCH /api/users/me`, same fields as client-web AccountTab).
 */
@Composable
fun AccountSettings(onLogout: () -> Unit) {
    val c = CoveTheme.extendedColors
    val app = CoveApp.instance
    val prefs = app.preferencesManager
    val api = app.apiClient
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var me by remember { mutableStateOf<AuthUser?>(null) }
    var username by remember { mutableStateOf(prefs.username.orEmpty()) }
    var customMsg by remember { mutableStateOf("") }
    var banner by remember { mutableStateOf("#5865F2") }
    var status by remember { mutableStateOf("auto") }
    var oldPassword by remember { mutableStateOf("") }
    var newPassword by remember { mutableStateOf("") }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var avatarBusy by remember { mutableStateOf(false) }
    // The developing-image card of the photo being uploaded.
    var photoUpload by remember { mutableStateOf<UploadUi?>(null) }
    var avatarId by remember { mutableStateOf(prefs.avatarId) }
    // Profile photos, main one first (up to 5, same as the web client).
    var gallery by remember { mutableStateOf<List<String>>(emptyList()) }
    var cropUri by remember { mutableStateOf<android.net.Uri?>(null) }
    var viewerIndex by remember { mutableStateOf<Int?>(null) }
    var photoMenu by remember { mutableStateOf<String?>(null) }
    var showDeleteAccount by remember { mutableStateOf(false) }

    fun apply(u: AuthUser) {
        me = u
        username = u.username
        customMsg = u.customMsg.orEmpty()
        banner = u.bannerColor?.takeIf { it.isNotBlank() } ?: "#5865F2"
        status = u.statusPreference.ifBlank { "auto" }
        avatarId = u.avatarId?.takeIf { it.isNotBlank() }
        gallery = galleryOf(u.avatarId, u.avatarIds)
        prefs.avatarId = avatarId
        prefs.username = u.username
    }
    LaunchedEffect(Unit) { api.getMe().onSuccess { apply(it) } }

    fun toast(msg: String) = I18nToast.make(context, msg, Toast.LENGTH_SHORT).show()

    // Picking a photo opens the cropper; the cropped square is what gets uploaded.
    val pickAvatar = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri -> if (uri != null) cropUri = uri }

    /** Saves a new photo order (or a shorter list after a delete); the backend treats the first entry as the main photo. */
    fun updateGallery(list: List<String>) {
        avatarBusy = true
        scope.launch {
            api.updateProfile(UpdateProfileRequest(avatarIds = list)).fold(
                onSuccess = { apply(it) },
                onFailure = { toast(it.message ?: "Couldn't update your photos.") }
            )
            avatarBusy = false
        }
    }

    fun uploadCropped(bytes: ByteArray) {
        avatarBusy = true
        val ui = avatarUploadUi("avatar.webp", bytes)
        photoUpload = ui
        scope.launch {
            val result = withContext(Dispatchers.IO) {
                runCatching {
                    val uploaded = api.uploadAvatar(bytes, "image/webp", onProgress = { s, t -> ui.report(s, t) }).getOrThrow()
                    ui.done = true
                    api.updateProfile(UpdateProfileRequest(avatarIds = galleryAfterUpload(gallery, uploaded.id))).getOrThrow()
                }
            }
            result.onSuccess { apply(it) }.onFailure { photoUpload = null; toast(it.message ?: "Couldn't update your photo.") }
            avatarBusy = false
            if (photoUpload === ui && ui.done) { kotlinx.coroutines.delay(2500); if (photoUpload === ui) photoUpload = null }
        }
    }

    cropUri?.let { uri -> AvatarCropDialog(uri, onCancel = { cropUri = null }, onDone = { bytes -> cropUri = null; uploadCropped(bytes) }) }
    viewerIndex?.let { i -> AvatarGalleryViewer(gallery, i) { viewerIndex = null } }
    photoMenu?.let { id ->
        val isMain = gallery.firstOrNull() == id
        com.cove.chat.ui.components.CoveDialog(onDismiss = { photoMenu = null }, size = com.cove.chat.ui.components.DialogSize.Sm, title = "Profile photo") {
            Column(Modifier.padding(vertical = 8.dp)) {
                PhotoMenuRow("View photo", c.textPrimary) { viewerIndex = gallery.indexOf(id); photoMenu = null }
                if (!isMain) PhotoMenuRow("Make main photo", c.textPrimary) { updateGallery(promoteInGallery(gallery, id)); photoMenu = null }
                PhotoMenuRow("Delete photo", MaterialTheme.colorScheme.error) { updateGallery(galleryAfterRemove(gallery, id)); photoMenu = null }
            }
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(Modifier.clip(CircleShape).clickable(enabled = gallery.isNotEmpty()) { viewerIndex = 0 }, contentAlignment = Alignment.Center) {
                UserAvatar(prefs.userId ?: "?", size = 72.dp, avatarId = avatarId)
            }
            Spacer(Modifier.width(16.dp))
            Column {
                Text(prefs.username ?: "", color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold)
                Text(prefs.serverUrl, color = c.textMuted, fontSize = CoveType.label.fontSize)
            }
        }
        FieldLabel("Profile photos")
        Text("Tap a photo to view it, make it your main photo, or delete it. The first one is shown to everyone.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            gallery.forEachIndexed { i, photoId ->
                Box(
                    Modifier.size(72.dp).clip(CircleShape)
                        .border(2.dp, if (i == 0) MaterialTheme.colorScheme.primary else Color.Transparent, CircleShape)
                        .clickable(enabled = !avatarBusy) { photoMenu = photoId },
                    contentAlignment = Alignment.Center
                ) { UserAvatar(prefs.userId ?: "?", size = 68.dp, avatarId = photoId) }
            }
            if (gallery.size < MAX_AVATARS) {
                Box(
                    Modifier.size(72.dp).clip(CircleShape).border(1.dp, c.border, CircleShape)
                        .clickable(enabled = !avatarBusy) { pickAvatar.launch("image/*") },
                    contentAlignment = Alignment.Center
                ) {
                    if (avatarBusy) androidx.compose.material3.CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(24.dp))
                    else androidx.compose.material3.Icon(androidx.compose.material.icons.Icons.Outlined.Add, com.cove.chat.ui.components.t("Add photo"), tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(28.dp))
                }
            }
        }
        photoUpload?.let { ImageUploadCard(it, onClose = { photoUpload = null }) }
        if (gallery.isEmpty() && photoUpload == null) ImagePickerCard(onClick = { pickAvatar.launch("image/*") })
        // Banner colour preview, as on the web profile card
        Box(Modifier.fillMaxWidth().height(36.dp).clip(CoveShapes.md).background(parseColor(banner, MaterialTheme.colorScheme.primary)))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            BannerPresets.forEach { hex ->
                Box(
                    Modifier.size(26.dp).clip(CircleShape).background(parseColor(hex, MaterialTheme.colorScheme.primary))
                        .border(2.dp, if (hex.equals(banner, true)) c.textPrimary else Color.Transparent, CircleShape)
                        .clickable { banner = hex }
                )
            }
        }

        error?.let { ErrorBanner(it) }
        FieldLabel("Username")
        CoveTextField(username, { username = it })
        FieldLabel("Custom status")
        CoveTextField(customMsg, { customMsg = it }, placeholder = "What's on your mind?")

        FieldLabel("Online status")
        CoveChoiceList(StatusChoices, status) { choice ->
            val previous = status
            status = choice
            scope.launch { api.updateProfile(UpdateProfileRequest(statusPreference = choice)).onFailure { status = previous; toast(it.message ?: "Couldn't change status.") } }
        }

        CoveButton("Save profile", modifier = Modifier.fillMaxWidth(), size = ButtonSize.Lg, loading = saving, onClick = {
            saving = true
            error = null
            scope.launch {
                val req = UpdateProfileRequest(
                    username = username.trim().takeIf { it != me?.username },
                    customMsg = customMsg.trim().takeIf { it != (me?.customMsg ?: "") },
                    bannerColor = banner.takeIf { !it.equals(me?.bannerColor ?: "#5865F2", true) }
                )
                api.updateProfile(req).fold(onSuccess = { apply(it); toast("Profile saved") }, onFailure = { error = it.message })
                saving = false
            }
        })

        FieldLabel("Change password")
        CoveTextField(oldPassword, { oldPassword = it }, placeholder = "Current password", password = true)
        CoveTextField(newPassword, { newPassword = it }, placeholder = "New password (min 8 characters)", password = true)
        CoveButton("Update password", modifier = Modifier.fillMaxWidth(), size = ButtonSize.Lg, enabled = oldPassword.isNotBlank() && newPassword.length >= 8, onClick = {
            scope.launch {
                api.updateProfile(UpdateProfileRequest(password = newPassword, oldPassword = oldPassword)).fold(
                    onSuccess = { oldPassword = ""; newPassword = ""; error = null; toast("Password updated") },
                    onFailure = { error = it.message }
                )
            }
        })

        FieldLabel("Delete account")
        Text(
            "Deleting your account is permanent and cannot be undone. All your data, including messages and contacts, will be anonymized or removed.",
            color = c.textMuted, style = CoveType.label
        )
        CoveButton("Delete account", modifier = Modifier.fillMaxWidth(), size = ButtonSize.Lg, variant = ButtonVariant.Destructive, onClick = { showDeleteAccount = true })
        if (showDeleteAccount) {
            // The server re-checks the password, so a stolen session alone cannot erase the account. A wrong
            // password (403) keeps the dialog open with the server's message.
            StepUpDialog(
                title = "Delete account",
                description = "Are you absolutely sure you want to delete your account? This will permanently remove your profile, the channels you own, and all your messages. This cannot be undone.",
                confirmLabel = "Delete account",
                destructive = true,
                onDismiss = { showDeleteAccount = false },
                onSubmit = { password, _ -> api.deleteAccount(password).onSuccess { onLogout() } }
            )
        }

        Text(
            "Log Out", color = MaterialTheme.colorScheme.error, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium,
            modifier = Modifier.clickable(onClick = onLogout).padding(vertical = 8.dp)
        )
    }
}

private val PermissionAll3 = listOf(
    "everyone" to "Everyone", "friends" to "Friends only", "nobody" to "Nobody"
)
private val PermissionAll2 = listOf("everyone" to "Everyone", "nobody" to "Nobody")

/** Settings > Privacy & Safety: who can add you to channels, DM you, or send friend requests. */
@Composable
fun PrivacySettings() {
    val c = CoveTheme.extendedColors
    val api = CoveApp.instance.apiClient
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var channelAdds by remember { mutableStateOf("everyone") }
    var dm by remember { mutableStateOf("everyone") }
    var friendReq by remember { mutableStateOf("everyone") }
    var sendTyping by remember { mutableStateOf(CoveApp.instance.preferencesManager.sendTypingIndicators) }
    var sendReceipts by remember { mutableStateOf(CoveApp.instance.preferencesManager.sendReadReceipts) }
    var loaded by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        api.getMe().onSuccess {
            sendTyping = it.sendTypingIndicators ?: true
            sendReceipts = it.sendReadReceipts ?: true
            channelAdds = it.allowChannelAdds?.ifBlank { null } ?: "everyone"
            dm = it.dmPermission?.ifBlank { null } ?: "everyone"
            friendReq = it.friendRequestPermission?.ifBlank { null } ?: "everyone"
        }
        loaded = true
    }

    fun save(req: UpdateProfileRequest, rollback: () -> Unit) {
        scope.launch {
            api.updateProfile(req).onFailure { rollback(); I18nToast.make(context, it.message ?: "Couldn't save.", Toast.LENGTH_SHORT).show() }
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("Choose who can reach you. Changes save immediately.", color = c.textMuted, fontSize = CoveType.label.fontSize)
        Spacer(Modifier.height(6.dp))
        FieldLabel("Who can add me to channels")
        CoveChoiceList(PermissionAll3, channelAdds, enabled = loaded) { v -> val old = channelAdds; channelAdds = v; save(UpdateProfileRequest(allowChannelAdds = v)) { channelAdds = old } }
        Spacer(Modifier.height(10.dp))
        FieldLabel("Who can message me")
        CoveChoiceList(PermissionAll3, dm, enabled = loaded) { v -> val old = dm; dm = v; save(UpdateProfileRequest(dmPermission = v)) { dm = old } }
        Spacer(Modifier.height(10.dp))
        FieldLabel("Who can send me friend requests")
        CoveChoiceList(PermissionAll2, friendReq, enabled = loaded) { v -> val old = friendReq; friendReq = v; save(UpdateProfileRequest(friendRequestPermission = v)) { friendReq = old } }
        Spacer(Modifier.height(10.dp))
        CoveSwitchRow("Send typing indicators", sendTyping, caption = "Let others in your chats see when you are typing.", enabled = loaded) { v ->
            val old = sendTyping
            sendTyping = v
            CoveApp.instance.preferencesManager.sendTypingIndicators = v
            save(UpdateProfileRequest(sendTypingIndicators = v)) { sendTyping = old; CoveApp.instance.preferencesManager.sendTypingIndicators = old }
        }
        // On-device only: the preview is fetched here and travels encrypted inside the message, so there is nothing to save on the server.
        var linkPreviews by remember { mutableStateOf(CoveApp.instance.preferencesManager.generateLinkPreviews) }
        CoveSwitchRow(
            "Generate link previews", linkPreviews,
            caption = "Fetches the first link's title and image on this device and sends it encrypted with your message. Cove's server never sees the link."
        ) { v ->
            linkPreviews = v
            CoveApp.instance.preferencesManager.generateLinkPreviews = v
        }
        CoveSwitchRow(
            "Send read receipts", sendReceipts, enabled = loaded,
            caption = "Let people in direct messages and small groups see when you have read their messages. If you turn this off, you will not see when others have read yours either."
        ) { v ->
            val old = sendReceipts
            sendReceipts = v
            CoveApp.instance.preferencesManager.sendReadReceipts = v
            if (!v) CoveApp.instance.webSocketManager.clearReads()
            save(UpdateProfileRequest(sendReadReceipts = v)) { sendReceipts = old; CoveApp.instance.preferencesManager.sendReadReceipts = old }
        }
        PasscodeSettings()
    }
}

/** Settings > Notifications: local notification switches plus the Android runtime permission. */
@Composable
fun NotificationSettings() {
    val c = CoveTheme.extendedColors
    val prefs = CoveApp.instance.preferencesManager
    val context = LocalContext.current
    var enabled by remember { mutableStateOf(prefs.notificationsEnabled) }
    var sound by remember { mutableStateOf(prefs.notificationSound) }
    var keepConnected by remember { mutableStateOf(prefs.keepConnected) }
    var notifyEveryone by remember { mutableStateOf(prefs.notifyEveryoneInMuted) }
    fun granted() = Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
        ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED
    var systemAllowed by remember { mutableStateOf(granted()) }
    val ask = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { systemAllowed = it }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        CoveSwitchRow("Message notifications", enabled, caption = "Show a notification for new messages while the app is in the background.") {
            enabled = it; prefs.notificationsEnabled = it
        }
        CoveSwitchRow("Sound", sound, caption = "Play a sound with each notification.") { sound = it; prefs.notificationSound = it }
        CoveSwitchRow("Notify for @everyone in muted chats", notifyEveryone, caption = "Let @everyone and @here mentions notify you even when a chat is muted. A direct @mention of you always notifies.") {
            notifyEveryone = it; prefs.notifyEveryoneInMuted = it
        }
        CoveSwitchRow("Notify me when Cove is closed", keepConnected, caption = "Lets messages reach you even when Cove is closed. How is chosen below.") {
            keepConnected = it; prefs.keepConnected = it
            com.cove.chat.service.BackgroundConnection.sync(context)
        }
        if (keepConnected) BackgroundConnectionSection()
        if (!systemAllowed) {
            Text("Android notification permission is off.", color = MaterialTheme.colorScheme.error, fontSize = CoveType.label.fontSize)
            Text(
                "Allow notifications", color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.Bold, fontSize = CoveType.body.fontSize,
                modifier = Modifier.clickable { if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) ask.launch(Manifest.permission.POST_NOTIFICATIONS) }.padding(vertical = 8.dp)
            )
        } else {
            Text("Wake-ups never contain message text, names or chat titles; your phone fetches and decrypts the message itself.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
        }
    }
}

/** Settings > Notifications > Background connection: UnifiedPush (no persistent connection) or a persistent connection. */
@Composable
private fun BackgroundConnectionSection() {
    val c = CoveTheme.extendedColors
    val prefs = CoveApp.instance.preferencesManager
    val context = LocalContext.current
    var choice by remember { mutableStateOf(prefs.backgroundChoice) }
    var tick by remember { mutableStateOf(0) }
    val serverPush = prefs.pushVapidKey.isNotBlank()
    val distributors = remember(tick) { com.cove.chat.push.PushRegistration.distributors(context) }
    val selected = remember(tick) { com.cove.chat.push.PushRegistration.selectedDistributor(context) }
    val plan = remember(tick, choice) { com.cove.chat.push.BackgroundMode.plan(CoveApp.instance) }
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("Background connection", color = c.textPrimary, fontWeight = FontWeight.Bold, fontSize = CoveType.body.fontSize)
        CoveChoiceList(
            listOf(
                com.cove.chat.push.BackgroundChoice.AUTO to "Automatic",
                com.cove.chat.push.BackgroundChoice.UNIFIED_PUSH to "UnifiedPush",
                com.cove.chat.push.BackgroundChoice.PERSISTENT to "Persistent connection",
            ),
            choice
        ) { v ->
            choice = v; prefs.backgroundChoice = v
            com.cove.chat.service.BackgroundConnection.sync(context)
            tick++
        }
        if (choice != com.cove.chat.push.BackgroundChoice.PERSISTENT) {
            when {
                !serverPush -> Text("This server has push notifications turned off, so Cove keeps its own connection open.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                distributors.isEmpty() -> Text("Install a UnifiedPush distributor app (such as ntfy) to use push; until then Cove keeps its own connection open.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                prefs.pushEndpointRejected -> Text("The server cannot reach your push service (its address is not allowed), so Cove keeps its own connection open.", color = MaterialTheme.colorScheme.error, fontSize = CoveType.caption.fontSize)
                plan.usePush -> Text("Using UnifiedPush: no background connection is kept open.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
            }
            if (serverPush && distributors.size > 1) {
                Text("Push distributor", color = c.textPrimary, fontWeight = FontWeight.Bold, fontSize = CoveType.body.fontSize)
                CoveChoiceList(distributors.map { it to it }, selected ?: "") { pkg ->
                    com.cove.chat.push.PushRegistration.chooseDistributor(context, pkg)
                    com.cove.chat.service.BackgroundConnection.sync(context)
                    tick++
                }
            }
        } else {
            Text("Uses more battery, and a quiet notification stays visible.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
        }
        Text("Incoming calls only ring while the persistent connection is on.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
    }
}

/** Settings > Voice & Video: call audio processing and permission status. */
@Composable
fun VoiceSettings() {
    val c = CoveTheme.extendedColors
    val prefs = CoveApp.instance.preferencesManager
    val context = LocalContext.current
    var noise by remember { mutableStateOf(prefs.noiseSuppression) }
    var echo by remember { mutableStateOf(prefs.echoCancellation) }
    var muted by remember { mutableStateOf(prefs.joinCallsMuted) }
    var micOk by remember { mutableStateOf(ContextCompat.checkSelfPermission(context, Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) }
    var camOk by remember { mutableStateOf(ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) }
    val askMic = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { micOk = it }
    val askCam = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { camOk = it }

    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        CoveSwitchRow("Noise suppression", noise, caption = "Filter background noise from your microphone.") { noise = it; prefs.noiseSuppression = it }
        CoveSwitchRow("Echo cancellation", echo, caption = "Prevent your speakers from feeding back into the call.") { echo = it; prefs.echoCancellation = it }
        CoveSwitchRow("Join calls muted", muted, caption = "Start every call with your microphone off.") { muted = it; prefs.joinCallsMuted = it }
        Spacer(Modifier.height(8.dp))
        FieldLabel("Permissions")
        CoveListRow("Microphone", contentPadding = PaddingValues(vertical = Spacing.xs), trailing = {
            if (micOk) Text("Allowed", color = CoveTheme.extendedColors.statusOnline, style = CoveType.label)
            else CoveButton("Allow", { askMic.launch(Manifest.permission.RECORD_AUDIO) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
        })
        CoveListRow("Camera", contentPadding = PaddingValues(vertical = Spacing.xs), trailing = {
            if (camOk) Text("Allowed", color = CoveTheme.extendedColors.statusOnline, style = CoveType.label)
            else CoveButton("Allow", { askCam.launch(Manifest.permission.CAMERA) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
        })
        Text("Audio devices follow the system output; use Android's media controls to switch to Bluetooth or speaker.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
    }
}

private fun dirSize(f: File): Long = if (f.isFile) f.length() else f.listFiles()?.sumOf { dirSize(it) } ?: 0L

internal fun formatBytes(b: Long): String = when {
    b >= 1 shl 20 -> "%.1f MB".format(b / 1048576.0)
    b >= 1 shl 10 -> "%.0f KB".format(b / 1024.0)
    else -> "$b B"
}

/** Settings > Data & Storage: size of the on-device cache and a clear action. */
@Composable
fun StorageSettings() {
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var size by remember { mutableStateOf(0L) }
    var tick by remember { mutableStateOf(0) }
    LaunchedEffect(tick) { size = withContext(Dispatchers.IO) { dirSize(context.cacheDir) } }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("Opened attachments are decrypted into a private cache on this device. Messages and keys are never stored here.", color = c.textMuted, fontSize = CoveType.label.fontSize)
        Row(Modifier.fillMaxWidth().clip(CoveShapes.md).border(1.dp, c.border, CoveShapes.md).padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text("Cached data", color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium)
                Text(formatBytes(size), color = c.textMuted, fontSize = CoveType.label.fontSize)
            }
            Text(
                "Clear", color = MaterialTheme.colorScheme.error, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold,
                modifier = Modifier.clickable {
                    scope.launch {
                        withContext(Dispatchers.IO) { context.cacheDir.listFiles()?.forEach { it.deleteRecursively() } }
                        clearImageCache()
                        tick++
                    }
                }.padding(8.dp)
            )
        }
    }
}

/** One row of the profile photo menu. */
@Composable
private fun PhotoMenuRow(text: String, color: Color, onClick: () -> Unit) {
    Text(text, color = color, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium, modifier = Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 20.dp, vertical = 14.dp))
}

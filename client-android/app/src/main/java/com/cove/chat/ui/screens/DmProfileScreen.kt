package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Block
import androidx.compose.material.icons.outlined.ChatBubbleOutline
import androidx.compose.material.icons.outlined.ChevronLeft
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.FileDownload
import androidx.compose.material.icons.outlined.Flag
import androidx.compose.material.icons.outlined.HowToReg
import androidx.compose.material.icons.outlined.MoreHoriz
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.NotificationsOff
import androidx.compose.material.icons.outlined.PersonAdd
import androidx.compose.material.icons.outlined.PersonRemove
import androidx.compose.material.icons.outlined.Phone
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material.icons.outlined.TheaterComedy
import androidx.compose.material.icons.outlined.Videocam
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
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
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import com.cove.chat.ui.components.ltr
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.ReportLogic
import com.cove.chat.data.model.Relationship
import com.cove.chat.data.model.SharedTab
import com.cove.chat.data.model.UserSummary
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.ErrorBanner
import com.cove.chat.ui.components.RemoteBadge
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.components.mirrorInRtl
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.launch

/** One row of the actions group. */
private class ProfileAction(val icon: ImageVector, val label: String, val tint: Color, val onClick: () -> Unit)

/**
 * Full-screen profile of the person in a direct message, laid out like Telegram's: avatar, name, @username, status and
 * bio; a row of quick actions (Message, Call, Mute, Search, More); the info rows; the actions (friend, export, clear,
 * remove, block, report); and the shared Media / Files / Links / GIFs tabs of the chat.
 *
 * Lists use one level of rounded containers with the section labels outside and hairline separators.
 *
 * @param muted whether the chat is muted; the Mute tile opens the [MuteSheet] and calls [onMute] with the picked length
 *   (null = always), the Unmute tile calls [onUnmute].
 * @param onSearch closes the profile and opens the chat's message search.
 * @param onClearHistory / [onRemoveChat] only for bot chats, where the app has these actions; null hides the row.
 * @param onJump scrolls the chat to the message of a shared link.
 */
@Composable
fun DmProfileScreen(
    channel: Channel,
    peerId: String,
    username: String,
    avatarId: String?,
    muted: Boolean,
    remoteDomain: String?,
    canContact: Boolean,
    isSystem: Boolean,
    onDismiss: () -> Unit,
    onCall: (withVideo: Boolean) -> Unit,
    onWhisper: () -> Unit,
    onSearch: () -> Unit,
    onMute: (durationMillis: Long?) -> Unit,
    onUnmute: () -> Unit,
    onExport: () -> Unit,
    onClearHistory: (() -> Unit)?,
    onRemoveChat: (() -> Unit)?,
    onJump: (String) -> Unit
) {
    val c = CoveTheme.extendedColors
    val app = CoveApp.instance
    val me = app.preferencesManager.userId.orEmpty()
    val scope = rememberCoroutineScope()
    var profile by remember { mutableStateOf<UserSummary?>(null) }
    var outgoing by remember { mutableStateOf<List<Relationship>>(emptyList()) }
    var incoming by remember { mutableStateOf<List<Relationship>>(emptyList()) }
    var tick by remember { mutableStateOf(0) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var confirmBlock by remember { mutableStateOf(false) }
    var showReport by remember { mutableStateOf(false) }
    var showGallery by remember { mutableStateOf(false) }
    var moreOpen by remember { mutableStateOf(false) }
    var muteSheet by remember { mutableStateOf(false) }

    // There is no per-user endpoint: the user search returns the same summary the web profile shows.
    LaunchedEffect(peerId) { app.apiClient.searchUsers(username).onSuccess { list -> profile = list.firstOrNull { it.id == peerId } } }
    LaunchedEffect(peerId, tick) {
        app.apiClient.getRelationships().onSuccess { outgoing = it }
        app.apiClient.getIncomingRequests().onSuccess { incoming = it }
    }
    val relation = relationStateOf(peerId, outgoing, incoming)

    fun act(action: String) {
        if (busy) return
        busy = true
        error = null
        scope.launch {
            app.apiClient.relationshipAction(peerId, action).fold(onSuccess = { tick++ }, onFailure = { error = it.message })
            busy = false
        }
    }

    val primary = MaterialTheme.colorScheme.primary
    val danger = MaterialTheme.colorScheme.error
    val ring = parseBanner(profile?.bannerColor) ?: primary
    val photos = galleryOf(profile?.avatarId ?: avatarId, profile?.avatarIds)
    val sf = rememberSharedFiles(channel, onJump)
    val reachable = canContact && relation != RelationState.Blocked
    val moreHasItems = remoteDomain == null && reachable

    val actions = buildList {
        if (remoteDomain == null) when (relation) {
            RelationState.None -> add(ProfileAction(Icons.Outlined.PersonAdd, "Add friend", primary) { act("request") })
            RelationState.Requested -> add(ProfileAction(Icons.Outlined.Close, "Cancel friend request", c.textMuted) { act("cancel") })
            RelationState.Incoming -> {
                add(ProfileAction(Icons.Outlined.HowToReg, "Accept friend request", primary) { act("accept") })
                add(ProfileAction(Icons.Outlined.Close, "Decline request", c.textMuted) { act("decline") })
            }
            RelationState.Friend -> add(ProfileAction(Icons.Outlined.PersonRemove, "Remove friend", c.textPrimary) { act("remove") })
            RelationState.Blocked -> Unit
        }
        add(ProfileAction(Icons.Outlined.FileDownload, "Export chat", c.textPrimary, onExport))
        if (onClearHistory != null) add(ProfileAction(Icons.Outlined.Delete, "Clear history", danger, onClearHistory))
        if (onRemoveChat != null) add(ProfileAction(Icons.Outlined.Delete, "Remove conversation", danger, onRemoveChat))
        if (relation == RelationState.Blocked) add(ProfileAction(Icons.Outlined.Block, "Unblock", primary) { act("unblock") })
        else add(ProfileAction(Icons.Outlined.Block, "Block user", danger) { confirmBlock = true })
        if (ReportLogic.canReportUser(peerId, me, isSystem)) add(ProfileAction(Icons.Outlined.Flag, "Report user", danger) { showReport = true })
    }

    Dialog(onDismissRequest = onDismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Box(Modifier.fillMaxSize().background(c.chatCanvas)) {
            LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 56.dp, bottom = 32.dp)) {
                item(key = "header") {
                    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                        Box(
                            Modifier.size(100.dp).clip(CircleShape).border(3.dp, ring, CircleShape).padding(5.dp)
                                .clickable(enabled = photos.isNotEmpty()) { showGallery = true },
                            contentAlignment = Alignment.Center
                        ) { UserAvatar(peerId, size = 88.dp, avatarId = profile?.avatarId ?: avatarId) }
                        Spacer(Modifier.height(12.dp))
                        // Everything in the header is centred and one line (a long name gets an ellipsis, with room on both
                        // sides so it never runs under the back button); only the bio may use several lines.
                        Row(Modifier.fillMaxWidth().padding(horizontal = 24.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.Center) {
                            Text(
                                username, color = c.textPrimary, fontSize = 22.sp, fontWeight = FontWeight.Bold, textAlign = TextAlign.Center,
                                maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false)
                            )
                            if (remoteDomain != null) {
                                Spacer(Modifier.width(8.dp))
                                RemoteBadge(remoteDomain)
                            }
                        }
                        Text(ltr("@$username"), color = c.textMuted, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth().padding(horizontal = 24.dp))
                        profile?.let { p ->
                            val online = p.status == "online"
                            Text(p.status.replaceFirstChar { it.uppercase() }, color = if (online) c.statusOnline else c.textMuted, fontSize = 13.sp, maxLines = 1)
                        }
                        profile?.customMsg?.takeIf { it.isNotBlank() }?.let {
                            Spacer(Modifier.height(8.dp))
                            Text(it, color = c.textPrimary, fontSize = 14.sp, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp))
                        }
                    }
                }
                item(key = "quick") {
                    Column(Modifier.fillMaxWidth().padding(top = 16.dp)) {
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                            ActionTile(Icons.Outlined.ChatBubbleOutline, "Message", true, Modifier.weight(1f), onDismiss)
                            if (remoteDomain == null) ActionTile(Icons.Outlined.Phone, "Call", reachable, Modifier.weight(1f)) { onCall(false) }
                            ActionTile(if (muted) Icons.Outlined.Notifications else Icons.Outlined.NotificationsOff, if (muted) "Unmute" else "Mute", true, Modifier.weight(1f)) {
                                if (muted) onUnmute() else muteSheet = true
                            }
                            ActionTile(Icons.Outlined.Search, "Search", true, Modifier.weight(1f), onSearch)
                            if (moreHasItems) Box(Modifier.weight(1f)) {
                                ActionTile(Icons.Outlined.MoreHoriz, "More", true, Modifier.fillMaxWidth()) { moreOpen = true }
                                DropdownMenu(expanded = moreOpen, onDismissRequest = { moreOpen = false }) {
                                    DropdownMenuItem(
                                        text = { Text("Video") }, leadingIcon = { Icon(Icons.Outlined.Videocam, null, modifier = Modifier.size(18.dp)) },
                                        onClick = { moreOpen = false; onCall(true) }
                                    )
                                    DropdownMenuItem(
                                        text = { Text("Whisper") }, leadingIcon = { Icon(Icons.Outlined.TheaterComedy, null, modifier = Modifier.size(18.dp)) },
                                        onClick = { moreOpen = false; onWhisper() }
                                    )
                                }
                            }
                        }
                        error?.let { Box(Modifier.padding(vertical = 8.dp)) { ErrorBanner(it) } }
                        if (busy) Box(Modifier.fillMaxWidth().padding(top = 8.dp), contentAlignment = Alignment.Center) {
                            CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(18.dp))
                        }
                    }
                }
                item(key = "info") {
                    Column(Modifier.fillMaxWidth()) {
                        SectionLabel("Info", upper = true)
                        InsetGroup {
                            InfoRow("Username", ltr("@$username"), alignStart = true)
                            profile?.customMsg?.takeIf { it.isNotBlank() }?.let {
                                InsetDivider()
                                InfoRow("About", it)
                            }
                        }
                    }
                }
                item(key = "actions") {
                    Column(Modifier.fillMaxWidth()) {
                        SectionLabel("Actions", upper = true)
                        InsetGroup {
                            actions.forEachIndexed { i, a ->
                                if (i > 0) InsetDivider(startIndent = 54.dp)
                                Row(
                                    Modifier.fillMaxWidth().clickable(enabled = !busy, onClick = a.onClick).padding(horizontal = 16.dp, vertical = 14.dp),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Icon(a.icon, null, tint = a.tint, modifier = Modifier.size(22.dp))
                                    Spacer(Modifier.width(16.dp))
                                    Text(a.label, color = a.tint, fontSize = 15.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                                }
                            }
                        }
                    }
                }
                item(key = "tabs") { SharedTabsBar(sf.tab, { sf.tab = it }, Modifier.padding(top = 24.dp)) }
                sharedFilesItems(sf)
            }
            Box(Modifier.padding(4.dp).size(48.dp).clip(CircleShape).clickable(onClick = onDismiss), contentAlignment = Alignment.Center) {
                Icon(Icons.Outlined.ChevronLeft, "Back", tint = c.textPrimary, modifier = Modifier.size(26.dp).mirrorInRtl())
            }
        }
    }

    SharedFileOpened(sf)
    if (muteSheet) MuteSheet(onDismiss = { muteSheet = false }, onPick = onMute)
    if (showGallery) AvatarGalleryViewer(photos) { showGallery = false }
    if (showReport) ReportDialog(onDismiss = { showReport = false }, channel = channel, userId = peerId)
    if (confirmBlock) {
        CoveConfirmDialog(
            title = "Block $username?",
            message = "They won't be able to message or call you, and any friendship with them ends.",
            confirmLabel = "Block",
            destructive = true,
            onConfirm = { confirmBlock = false; act("block") },
            onDismiss = { confirmBlock = false }
        )
    }
}

/** A row of the Info group: a small muted label over the value. */
@Composable
private fun InfoRow(label: String, value: String, alignStart: Boolean = false) {
    val c = CoveTheme.extendedColors
    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp)) {
        // An isolated LTR value (a @username) sits at the start edge: the isolate would otherwise leave it at the left in RTL.
        Text(value, color = c.textPrimary, fontSize = 15.sp, maxLines = 4, overflow = TextOverflow.Ellipsis, textAlign = if (alignStart) TextAlign.Start else null)
        Text(label, color = c.textMuted, fontSize = 12.sp, maxLines = 1)
    }
}

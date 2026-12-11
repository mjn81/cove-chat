package com.cove.chat.ui.screens

import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.components.adm
import com.cove.chat.ui.icons.CoveStyledIcons
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.FormField
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.CoveSwitchRow
import com.cove.chat.ui.components.SectionHeader
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.Spacing
import com.cove.chat.ui.components.I18nToast
import android.content.ClipData
import kotlinx.coroutines.withContext
import kotlinx.coroutines.Dispatchers
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.ChannelAvatar
import com.cove.chat.data.remote.AvatarCache
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.compose.rememberLauncherForActivityResult
import android.content.Intent
import android.content.ClipboardManager
import com.cove.chat.data.model.encodeInvite
import android.content.Context
import android.widget.Toast
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import com.cove.chat.ui.components.mirrorInRtl
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.foundation.layout.PaddingValues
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
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.UpdateChannelRequest
import com.cove.chat.data.model.UserSummary
import com.cove.chat.data.remote.ApiErrors
import com.cove.chat.data.remote.ApiException
import com.cove.chat.data.remote.ApiStandard
import com.cove.chat.ui.components.FederatedAddress
import com.cove.chat.ui.components.RemoteBadge
import com.cove.chat.ui.components.SharedBadge
import com.cove.chat.ui.components.formatFederatedAddress
import com.cove.chat.ui.components.parseFederatedAddress
import com.cove.chat.ui.components.ErrorBanner
import com.cove.chat.ui.components.FieldLabel
import com.cove.chat.ui.components.InitialsAvatar
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.SectionDivider
import com.cove.chat.ui.components.StatusDot
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private const val ROLE_ADMIN = 10
private const val ROLE_OWNER = 20

/**
 * Members panel grouped by role like the web right sidebar (reference: design-reference/10-members.png).
 * Admins/owners can tap a member for role / removal actions (same rules the backend enforces:
 * only owners change roles, nobody removes an equal-or-higher role).
 */
@Composable
fun MembersDialog(channel: Channel, me: String, onDismiss: () -> Unit, onChanged: () -> Unit = {}, onViewProfile: (String) -> Unit = {}) {
    val c = CoveTheme.extendedColors
    val api = CoveApp.instance.apiClient
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val myRole = channel.memberRoles[me] ?: channel.userRole
    var menuFor by remember { mutableStateOf<String?>(null) }

    val groups = listOf(20 to "OWNER", 10 to "ADMIN", 0 to "MEMBER").map { (role, label) ->
        Triple(role, label, channel.members.filter { (channel.memberRoles[it] ?: 0) == role })
    }.filter { it.third.isNotEmpty() }

    fun report(r: Result<Unit>) {
        r.onFailure { I18nToast.make(context, it.message ?: "Action failed.", Toast.LENGTH_SHORT).show() }
        r.onSuccess { onChanged() }
    }

    CoveDialog(onDismiss, title = "Members") {
        LazyColumn(Modifier.heightIn(max = 480.dp).padding(vertical = 8.dp)) {
            groups.forEach { (_, label, ids) ->
                item {
                    SectionHeader("$label — ${ids.size}")
                }
                ids.forEach { id ->
                    item(key = id) {
                        val role = channel.memberRoles[id] ?: 0
                        val remote = channel.remoteDomainOf(id)
                        // Remote members cannot be given roles; removing them from the channel stays possible.
                        val manageable = id != me && myRole >= ROLE_ADMIN && role < myRole
                        val canSetRole = manageable && remote == null
                        Box {
                            CoveListRow(
                                title = (channel.memberNames[id] ?: "Unknown") + if (id == me) " (you)" else "",
                                titleBadge = when {
                                    remote != null -> ({ com.cove.chat.ui.components.RemoteBadge(remote) })
                                    channel.memberBots[id] == true -> ({ com.cove.chat.ui.components.BotBadge(parent = channel.memberBotParents[id], verified = channel.memberVerified[id] == true) })
                                    else -> null
                                },
                                onClick = if (id != me) ({ menuFor = id }) else null,
                                contentPadding = PaddingValues(horizontal = Spacing.lg, vertical = 6.dp),
                                leading = {
                                    Box {
                                        UserAvatar(id, size = 32.dp, avatarId = channel.memberAvatars[id])
                                        Box(Modifier.align(Alignment.BottomEnd)) {
                                            StatusDot(online = channel.memberStatuses[id] == "online", size = 8.dp, ring = c.chatCanvas)
                                        }
                                    }
                                }
                            )
                            DropdownMenu(expanded = menuFor == id, onDismissRequest = { menuFor = null }) {
                                DropdownMenuItem(text = { Text("View profile") }, onClick = { menuFor = null; onViewProfile(id) })
                                if (canSetRole && myRole >= ROLE_OWNER) {
                                    DropdownMenuItem(
                                        text = { Text(if (role >= ROLE_ADMIN) "Remove admin" else "Make admin") },
                                        onClick = {
                                            menuFor = null
                                            scope.launch { report(api.setMemberRole(channel.id, id, if (role >= ROLE_ADMIN) 0 else ROLE_ADMIN)) }
                                        }
                                    )
                                }
                                if (manageable) DropdownMenuItem(
                                    text = { Text("Remove from channel", color = MaterialTheme.colorScheme.error) },
                                    onClick = {
                                        menuFor = null
                                        scope.launch { report(api.leaveChannel(channel.id, id)) }
                                    }
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}

/**
 * Channel settings and info, like the web group settings: photo, name, description, privacy, invite link (copy and
 * share), multi-select member adding with the reasons for anyone who could not be added, creation date and your
 * role, delete (owner) or leave. Members see the same dialog read-only. Role gates mirror the backend
 * (`Channel Admin` / `Channel Owner`); the server remains the authority.
 */
@Composable
fun ChannelSettingsDialog(
    channel: Channel,
    me: String,
    onDismiss: () -> Unit,
    onLeave: () -> Unit,
    onChanged: () -> Unit = {},
    onDeleted: () -> Unit = {},
    /** Scrolls the chat to a message (from the Links list); the settings close first. */
    onJumpToMessage: ((String) -> Unit)? = null
) {
    val c = CoveTheme.extendedColors
    val app = CoveApp.instance
    val api = app.apiClient
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val myRole = channel.memberRoles[me] ?: channel.userRole
    val isAdmin = myRole >= ROLE_ADMIN

    var name by remember { mutableStateOf(channel.name) }
    var description by remember { mutableStateOf(channel.description) }
    var isPrivate by remember { mutableStateOf(channel.isPrivate) }
    var retention by remember { mutableStateOf(channel.retentionDays) }
    var membersCanPin by remember { mutableStateOf(channel.membersCanPin) }
    var slowMode by remember { mutableStateOf(channel.slowModeSeconds) }
    // Slow mode: group channels only, not Saved Messages and not a channel shared with another server.
    val canSlowMode = com.cove.chat.data.model.SlowModeLogic.canConfigure(channel, myRole)
    var showFiles by remember { mutableStateOf(false) }
    var showReports by remember { mutableStateOf(false) }
    var query by remember { mutableStateOf("") }
    var results by remember { mutableStateOf<List<UserSummary>>(emptyList()) }
    val selected = remember { mutableStateMapOf<String, UserSummary>() }
    var error by remember { mutableStateOf<String?>(null) }
    var notice by remember { mutableStateOf<String?>(null) }
    var confirmDelete by remember { mutableStateOf(false) }
    var saving by remember { mutableStateOf(false) }
    var adding by remember { mutableStateOf(false) }
    var avatarBusy by remember { mutableStateOf(false) }
    // The developing-image card of the group photo being uploaded.
    var iconUpload by remember { mutableStateOf<UploadUi?>(null) }
    var showFriendPicker by remember { mutableStateOf(false) }
    var confirmRegenerate by remember { mutableStateOf(false) }
    var federation by remember { mutableStateOf(false) }
    var lookingUp by remember { mutableStateOf(false) }
    val sharedWith = channel.otherServers
    // A typed `name@server` is offered as someone on another server to add; nothing is looked up until picked.
    val address = if (federation) parseFederatedAddress(query) else null

    LaunchedEffect(Unit) { federation = ApiStandard.supportsFederation(api.getVersion().getOrNull()?.capabilities) }

    fun toast(msg: String) = I18nToast.make(context, msg, Toast.LENGTH_SHORT).show()

    LaunchedEffect(query) {
        if (query.isBlank()) { results = emptyList(); return@LaunchedEffect }
        delay(300)
        api.searchUsers(query.trim()).onSuccess { r -> results = r.filter { it.id !in channel.members } }
    }

    fun setAvatar(fileId: String) {
        avatarBusy = true
        scope.launch {
            api.updateChannel(channel.id, UpdateChannelRequest(avatarId = fileId)).fold(
                onSuccess = { channel.avatarId?.takeIf { it.isNotBlank() }?.let(AvatarCache::invalidate); error = null; onChanged() },
                onFailure = { error = it.message }
            )
            avatarBusy = false
        }
    }
    var cropUri by remember { mutableStateOf<android.net.Uri?>(null) }
    val pickAvatar = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri -> if (uri != null) cropUri = uri }
    cropUri?.let { uri ->
        AvatarCropDialog(uri, onCancel = { cropUri = null }) { bytes ->
            cropUri = null
            avatarBusy = true
            val ui = avatarUploadUi("icon.webp", bytes)
            iconUpload = ui
            scope.launch {
                val uploaded = withContext(Dispatchers.IO) { runCatching { api.uploadAvatar(bytes, "image/webp", onProgress = { s, t -> ui.report(s, t) }).getOrThrow() } }
                uploaded.onSuccess { ui.done = true; setAvatar(it.id) }.onFailure { iconUpload = null; error = it.message; avatarBusy = false }
                if (ui.done) { delay(2500); if (iconUpload === ui) iconUpload = null }
            }
        }
    }

    val inviteUrl = channel.inviteLink?.takeIf { it.isNotBlank() }?.let { "${app.preferencesManager.serverUrl}/join/$it" }
    val created = remember(channel.createdAt) {
        runCatching {
            java.time.format.DateTimeFormatter.ofLocalizedDate(java.time.format.FormatStyle.MEDIUM)
                .withZone(java.time.ZoneId.systemDefault()).format(java.time.Instant.parse(channel.createdAt))
        }.getOrNull()
    }
    val roleLabel = when { myRole >= ROLE_OWNER -> "Owner"; myRole >= ROLE_ADMIN -> "Admin"; else -> "Member" }

    /** Looks the typed address up on its server and picks that person; they are invited with the others. */
    fun pickAddress(target: FederatedAddress) {
        if (lookingUp) return
        lookingUp = true
        scope.launch {
            api.federationLookup(formatFederatedAddress(target.name, target.domain)).fold(
                onSuccess = { user ->
                    error = null
                    query = ""
                    if (user.id !in channel.members) selected[user.id] = user
                },
                onFailure = { e -> error = (e as? ApiException)?.message ?: "The other server could not be reached." }
            )
            lookingUp = false
        }
    }

    CoveDialog(onDismiss, title = if (isAdmin) "Channel Settings" else "Channel info") {
        Column(
            Modifier.heightIn(max = 600.dp).verticalScroll(rememberScrollState()).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(contentAlignment = Alignment.Center) {
                    ChannelAvatar(channel.id, channel.name, channel.avatarId, size = 64.dp)
                    if (avatarBusy) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(28.dp))
                }
                Spacer(Modifier.width(14.dp))
                Column(Modifier.weight(1f)) {
                    Text(channel.name, color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold, maxLines = 1)
                    Text(
                        (if (channel.isPrivate) "Private" else "Public") + " · " + com.cove.chat.ui.components.countOf(channel.members.size, "member"),
                        color = c.textMuted, fontSize = CoveType.label.fontSize
                    )
                    if (channel.federatedDomain.isNotBlank()) RemoteBadge(channel.federatedDomain)
                    else if (sharedWith.isNotEmpty()) SharedBadge(sharedWith)
                    Text(
                        listOfNotNull(created?.let { "Created $it" }, "You are $roleLabel").joinToString(" · "),
                        color = c.textMuted.copy(alpha = 0.8f), fontSize = CoveType.caption.fontSize
                    )
                    if (channel.effectiveRetentionDays > 0) {
                        Text("Messages are deleted after ${channel.effectiveRetentionDays} days", color = c.textMuted.copy(alpha = 0.8f), fontSize = CoveType.caption.fontSize)
                    }
                }
            }
            // Same entry as the direct-message profile has: the shared Media / Files / Links / GIFs lists of this chat.
            CoveListRow(
                title = "Shared media and files",
                onClick = { showFiles = true },
                contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = Spacing.md, vertical = Spacing.md),
                leading = { Icon(CoveStyledIcons.Folder, null, tint = c.textMuted, modifier = Modifier.size(22.dp)) },
                trailing = { Icon(CoveStyledIcons.ChevronRight, null, tint = c.textMuted, modifier = Modifier.size(20.dp)) }
            )
            if (showFiles) ChannelFilesDialog(channel, onDismiss = { showFiles = false }, onJump = onJumpToMessage?.let { jump -> { id -> showFiles = false; jump(id) } })
            // The reports filed in this chat, for its owner and admins (web: Channel info > Reports).
            if (isAdmin) {
                CoveListRow(
                    title = adm("reports.queue.title"),
                    onClick = { showReports = true },
                    contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = Spacing.md, vertical = Spacing.md),
                    leading = { Icon(CoveStyledIcons.Flag, null, tint = c.textMuted, modifier = Modifier.size(22.dp)) },
                    trailing = { Icon(CoveStyledIcons.ChevronRight, null, tint = c.textMuted, modifier = Modifier.size(20.dp)) }
                )
            }
            if (showReports) CoveDialog({ showReports = false }, title = adm("reports.queue.title")) {
                Column(Modifier.heightIn(max = 600.dp).verticalScroll(rememberScrollState()).padding(16.dp)) { ReportsQueue(channel.id) }
            }
            if (isAdmin) {
                Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                    CoveButton("Change photo", { pickAvatar.launch("image/*") }, variant = ButtonVariant.Secondary, size = ButtonSize.Sm, enabled = !avatarBusy)
                    if (!channel.avatarId.isNullOrBlank()) CoveButton("Remove photo", { setAvatar("") }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !avatarBusy)
                }
            }
            iconUpload?.let { ImageUploadCard(it, onClose = { iconUpload = null }) }
            if (isAdmin && channel.avatarId.isNullOrBlank() && iconUpload == null) ImagePickerCard(onClick = { pickAvatar.launch("image/*") })
            error?.let { ErrorBanner(it) }
            notice?.let { Text(it, color = c.textMuted, fontSize = CoveType.label.fontSize) }

            if (isAdmin) {
                FormField("Channel name") { CoveTextField(name, { name = it }) }
                FormField("Description") { CoveTextField(description, { description = it }, placeholder = "What is this channel about?") }
                CoveSwitchRow("Private channel", isPrivate, caption = "Hidden from Explore.") { isPrivate = it }
                // Pins are local to a server, so a channel shared with another one has none.
                if (sharedWith.isEmpty()) CoveSwitchRow(
                    "Members can pin messages", membersCanPin,
                    caption = "Let every member pin and unpin messages. Admins can always pin."
                ) { membersCanPin = it }
                if (canSlowMode) {
                    FieldLabel("Slow mode")
                    Column(verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
                        com.cove.chat.data.model.SlowModeLogic.INTERVALS
                            .map { it to com.cove.chat.data.model.SlowModeLogic.optionLabel(it) }
                            .chunked(3).forEach { opts -> RetentionChips(opts, slowMode) { slowMode = it } }
                        Text("Members can send one message per interval. Owners and admins are not limited.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                    }
                }
                FieldLabel("Message retention")
                Column(verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
                    listOf(0 to "Server default", -1 to "Keep forever").chunked(2).forEach { opts -> RetentionChips(opts, retention) { retention = it } }
                    RetentionChips(listOf(30 to "30 days", 90 to "90 days"), retention) { retention = it }
                    RetentionChips(listOf(180 to "180 days", 365 to "365 days"), retention) { retention = it }
                    Text("Messages and their files are deleted after this time. If the server also sets a limit, the shorter of the two applies, so a channel can never keep messages longer than the server allows.", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                }
                CoveButton("Save changes", modifier = Modifier.fillMaxWidth(), size = ButtonSize.Lg, loading = saving, enabled = name.isNotBlank(), onClick = {
                    saving = true
                    scope.launch {
                        api.updateChannel(channel.id, UpdateChannelRequest(name.trim(), description.trim(), isPrivate, retentionDays = retention, membersCanPin = membersCanPin, slowModeSeconds = slowMode.takeIf { canSlowMode && it != channel.slowModeSeconds })).fold(
                            onSuccess = { error = null; onChanged() },
                            onFailure = { error = it.message }
                        )
                        saving = false
                    }
                })
            } else if (channel.description.isNotBlank()) {
                Text(channel.description, color = c.textMuted, fontSize = CoveType.label.fontSize)
            }

            if (inviteUrl != null) {
                // The link itself is never shown: friends get an invite card, and the link is only for sharing outside Cove.
                FieldLabel("Invite people")
                Column(Modifier.fillMaxWidth().clip(CoveShapes.md).background(c.popover).padding(Spacing.md), verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
                    Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                        CoveButton("Send to friends", size = ButtonSize.Sm, onClick = { showFriendPicker = true })
                        CoveButton("Copy invite", variant = ButtonVariant.Secondary, size = ButtonSize.Sm, onClick = {
                            val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                            cm.setPrimaryClip(ClipData.newPlainText("Invite", inviteUrl))
                            toast("Invite copied")
                        })
                        CoveButton("Share", variant = ButtonVariant.Secondary, size = ButtonSize.Sm, onClick = {
                            val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, InviteLinks.shareText(channel.name, inviteUrl))
                            context.startActivity(Intent.createChooser(send, null))
                        })
                    }
                    if (isAdmin) CoveButton("New link", variant = ButtonVariant.Ghost, size = ButtonSize.Sm, onClick = { confirmRegenerate = true })
                }
            }

            // Installed bots with their permissions; admins add and remove them. Shared channels have none.
            if (sharedWith.isEmpty()) ChannelBotsSection(channel, isAdmin)
            else if (isAdmin) Text("This channel is shared with other servers. Bots cannot be added to it.", color = c.textMuted, fontSize = CoveType.label.fontSize)

            if (isAdmin) {
                FieldLabel("Add members")
                CoveTextField(query, { query = it }, placeholder = "Search by username")
                address?.let { target ->
                    CoveListRow(
                        title = formatFederatedAddress(target.name, target.domain),
                        subtitle = "Look this person up on ${target.domain}",
                        contentPadding = PaddingValues(vertical = Spacing.xs),
                        onClick = { pickAddress(target) },
                        leading = {
                            if (lookingUp) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(20.dp))
                            else Icon(CoveStyledIcons.Globe, null, tint = c.textMuted, modifier = Modifier.size(20.dp))
                        }
                    )
                }
                selected.values.forEach { u ->
                    CoveListRow(
                        title = u.username,
                        titleBadge = if (u.isRemote) ({ RemoteBadge(u.domain) }) else null,
                        contentPadding = PaddingValues(vertical = Spacing.xs),
                        leading = { UserAvatar(u.id, size = 28.dp, avatarId = u.avatarId) },
                        trailing = { CoveIconButton(CoveStyledIcons.Close, "Remove", { selected.remove(u.id) }, size = 32.dp, iconSize = 16.dp) }
                    )
                }
                results.filter { it.id !in selected }.forEach { u ->
                    CoveListRow(
                        title = u.username,
                        contentPadding = PaddingValues(vertical = Spacing.xs),
                        onClick = { selected[u.id] = u },
                        leading = { UserAvatar(u.id, size = 32.dp, avatarId = u.avatarId) },
                        trailing = { Icon(CoveStyledIcons.Plus, "Select", tint = c.textMuted, modifier = Modifier.size(20.dp)) }
                    )
                }
                if (selected.isNotEmpty()) {
                    CoveButton("Add ${selected.size} ${if (selected.size == 1) "member" else "members"}", modifier = Modifier.fillMaxWidth(), loading = adding, onClick = {
                        adding = true
                        val chosen = selected.values.toList()
                        scope.launch {
                            api.addMembers(channel.id, chosen.map { it.id }).fold(
                                onSuccess = { r ->
                                    error = null
                                    selected.clear(); query = ""
                                    notice = r.skipped.takeIf { it.isNotEmpty() }?.joinToString("\n") { s ->
                                        "Couldn't add ${chosen.firstOrNull { it.id == s.userId }?.username ?: "a user"}: ${ApiErrors.localize(s.reason) { com.cove.chat.ui.components.t(it) }}"
                                    }
                                    onChanged()
                                },
                                onFailure = { error = it.message }
                            )
                            adding = false
                        }
                    })
                }
            }

            SectionDivider()
            if (myRole >= ROLE_OWNER) {
                CoveListRow("Delete Channel", titleColor = MaterialTheme.colorScheme.error, contentPadding = PaddingValues(vertical = Spacing.sm), onClick = { confirmDelete = true })
            } else {
                CoveListRow("Leave Channel", titleColor = MaterialTheme.colorScheme.error, contentPadding = PaddingValues(vertical = Spacing.sm), onClick = onLeave)
            }
        }
    }

    if (showFriendPicker && inviteUrl != null) FriendPickerDialog(encodeInvite(channel.inviteLink.orEmpty(), channel.name, channel.avatarId)) { showFriendPicker = false }
    if (confirmRegenerate) {
        CoveConfirmDialog(
            title = "Create a new invite link",
            message = "The current link stops working immediately. People who already joined stay in the channel.",
            confirmLabel = "Create new link",
            onDismiss = { confirmRegenerate = false },
            onConfirm = {
                confirmRegenerate = false
                scope.launch {
                    api.regenerateInvite(channel.id).fold(onSuccess = { error = null; toast("New invite link created"); onChanged() }, onFailure = { error = it.message })
                }
            }
        )
    }

    if (confirmDelete) {
        CoveConfirmDialog(
            title = "Delete Channel",
            message = "Delete this channel for everyone? This can't be undone.",
            confirmLabel = "Yes, delete",
            destructive = true,
            onDismiss = { confirmDelete = false },
            onConfirm = {
                scope.launch {
                    api.deleteChannel(channel.id).fold(onSuccess = { onDeleted() }, onFailure = { error = it.message; confirmDelete = false })
                }
            }
        )
    }
}

/** Largest group photo accepted before cropping (same cap as the web settings). */
private const val MAX_GROUP_PHOTO_BYTES = 2 * 1024 * 1024

/** One row of retention options; the selected value is filled. */
@Composable
private fun RetentionChips(options: List<Pair<Int, String>>, selected: Int, onPick: (Int) -> Unit) {
    Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
        options.forEach { (days, label) ->
            CoveButton(label, { onPick(days) }, variant = if (selected == days) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm)
        }
    }
}

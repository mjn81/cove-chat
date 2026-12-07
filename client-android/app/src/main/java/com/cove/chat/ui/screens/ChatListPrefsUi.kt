package com.cove.chat.ui.screens

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.outlined.Archive
import androidx.compose.material.icons.outlined.ArrowDownward
import androidx.compose.material.icons.outlined.ArrowUpward
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.NotificationsOff
import androidx.compose.material.icons.outlined.PushPin
import androidx.compose.material.icons.outlined.Unarchive
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.collectAsState
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.ChannelPrefs
import com.cove.chat.data.model.prefsPatchBody
import com.cove.chat.data.model.withPrefs
import com.cove.chat.data.remote.ApiClient
import com.cove.chat.data.remote.ApiException
import com.cove.chat.ui.components.CoveBadge
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

/**
 * Runs the mute / pin / archive actions of the chat list: updates the local list at once where it is safe, calls the
 * server, and reports failures through [toast] (the server's error texts are already localized).
 */
class ChatPrefsController(
    private val scope: CoroutineScope,
    private val api: ApiClient,
    private val channels: () -> List<Channel>,
    private val update: ((List<Channel>) -> List<Channel>) -> Unit,
    private val refresh: () -> Unit,
    private val toast: (String) -> Unit
) {
    /** Applies a prefs answer or `channel_prefs` event to the local list. */
    fun apply(p: ChannelPrefs) = update { list -> list.map { if (it.id == p.channelId) it.withPrefs(p) else it } }

    private fun send(ch: Channel, body: kotlinx.serialization.json.JsonObject, reload: Boolean = false) {
        scope.launch {
            api.updateChannelPrefs(ch.id, body)
                .onSuccess { apply(it); if (reload) refresh() }
                .onFailure { fail(it) }
        }
    }

    private fun fail(e: Throwable) {
        toast(if (e is ApiException && e.status == 409) PIN_LIMIT_TEXT else e.message ?: "Couldn't save.")
        refresh()
    }

    /** Mutes for [durationMillis] from [now], or without end when null. */
    fun mute(ch: Channel, now: Long, durationMillis: Long?) {
        val until = if (durationMillis == null) ChatListLogic.MUTED_ALWAYS else ChatListLogic.muteUntil(now, durationMillis)
        send(ch, prefsPatchBody(mutedUntil = until))
    }

    fun unmute(ch: Channel) = send(ch, prefsPatchBody(clearMute = true))

    fun togglePin(ch: Channel) {
        if (ch.pinned) { send(ch, prefsPatchBody(pinned = false), reload = true); return }
        if (!ChatListLogic.canPin(channels())) { toast(PIN_LIMIT_TEXT); return }
        send(ch, prefsPatchBody(pinned = true), reload = true)
    }

    fun setArchived(ch: Channel, archived: Boolean) = send(ch, prefsPatchBody(archived = archived), reload = true)

    fun move(ch: Channel, delta: Int) {
        val order = ChatListLogic.movePinned(ChatListLogic.pinnedIds(channels()), ch.id, delta) ?: return
        update { ChatListLogic.applyPinOrder(it, order) }
        scope.launch {
            api.reorderPins(order)
                .onSuccess { items -> items.forEach(::apply) }
                .onFailure { fail(it) }
        }
    }

    companion object {
        const val PIN_LIMIT_TEXT = "You can pin up to 10 chats"
    }
}

/** The long-press menu of one chat. */
@Composable
fun ChatItemMenu(expanded: Boolean, onDismiss: () -> Unit, ch: Channel, now: Long, pinnedIds: List<String>, ctl: ChatPrefsController, onMute: () -> Unit) {
    val muted = ChatListLogic.isMuted(ch, now)
    DropdownMenu(expanded = expanded, onDismissRequest = onDismiss) {
        @Composable
        fun item(label: String, icon: androidx.compose.ui.graphics.vector.ImageVector, action: () -> Unit) =
            DropdownMenuItem(
                text = { Text(label) },
                leadingIcon = { Icon(icon, null, modifier = Modifier.size(18.dp)) },
                onClick = { onDismiss(); action() }
            )
        if (muted) item("Unmute", Icons.Outlined.Notifications) { ctl.unmute(ch) }
        // The lengths open as a bottom sheet (MuteSheet) instead of four more rows in this small menu.
        if (!muted) item("Mute…", Icons.Outlined.NotificationsOff) { onMute() }
        if (!ch.archived) {
            item(if (ch.pinned) "Unpin" else "Pin", Icons.Outlined.PushPin) { ctl.togglePin(ch) }
            if (ch.pinned && ChatListLogic.canMoveUp(pinnedIds, ch.id)) item("Move up", Icons.Outlined.ArrowUpward) { ctl.move(ch, -1) }
            if (ch.pinned && ChatListLogic.canMoveDown(pinnedIds, ch.id)) item("Move down", Icons.Outlined.ArrowDownward) { ctl.move(ch, 1) }
        }
        if (ch.archived) item("Unarchive", Icons.Outlined.Unarchive) { ctl.setArchived(ch, false) }
        else item("Archive", Icons.Outlined.Archive) { ctl.setArchived(ch, true) }
    }
}

/** One chat of the main or the archived list, with its long-press menu, pin and mute marks and the unread badge. */
@Composable
fun ChatListItem(
    ch: Channel,
    me: String?,
    preview: String,
    now: Long,
    pinnedIds: List<String>,
    ctl: ChatPrefsController,
    onOpen: (String, String) -> Unit,
    /** Someone is typing in the chat: the row shows that instead of a draft. */
    typing: Boolean = false
) {
    val name = ch.displayName(me)
    val muted = ChatListLogic.isMuted(ch, now)
    var menu by remember { mutableStateOf(false) }
    var muteSheet by remember { mutableStateOf(false) }
    // An unsent draft replaces the last message ("Draft: ..."), in the theme's danger colour like the web client.
    val drafts by com.cove.chat.CoveApp.instance.draftSync.drafts.collectAsState()
    val draft = com.cove.chat.data.model.DraftLogic.rowPreview(drafts[ch.id]?.text, typing)
    Box {
        CoveListRow(
            title = name,
            fullBleed = true,
            subtitle = draft ?: preview,
            subtitlePrefix = if (draft != null) com.cove.chat.ui.components.t("Draft:") else null,
            subtitlePrefixColor = MaterialTheme.colorScheme.error,
            titleColor = if (ch.unreadCount > 0) CoveTheme.extendedColors.textPrimary else CoveTheme.extendedColors.textMuted,
            onClick = { onOpen(ch.id, name) },
            onLongClick = { menu = true },
            titleBadge = when {
                ch.isFederated -> ({ com.cove.chat.ui.components.RemoteBadge(ch.federatedDomain) })
                ch.isDirectMessage && ch.members.any { it != me && ch.memberBots[it] == true } -> ({ com.cove.chat.ui.components.BotBadge() })
                else -> null
            },
            titleIcon = if (muted) Icons.Outlined.NotificationsOff else null,
            titleIconTint = CoveTheme.extendedColors.textMuted,
            leading = {
                if (ch.isDirectMessage) {
                    val other = ch.members.firstOrNull { it != me } ?: ch.id
                    UserAvatar(other, size = 40.dp, avatarId = ch.memberAvatars[other])
                } else {
                    com.cove.chat.ui.components.ChannelAvatar(ch.id, name, ch.avatarId, size = 40.dp, saved = ch.isSaved)
                }
            },
            trailing = if (ch.unreadCount > 0 || ch.unreadMentions > 0 || ch.pinned) ({
                if (ch.pinned) {
                    Icon(Icons.Outlined.PushPin, "Pinned", tint = CoveTheme.extendedColors.textMuted, modifier = Modifier.size(14.dp))
                    if (ch.unreadCount > 0 || ch.unreadMentions > 0) Spacer(Modifier.width(6.dp))
                }
                if (ch.unreadMentions > 0) {
                    com.cove.chat.ui.components.CoveMentionBadge()
                    if (ch.unreadCount > 0) Spacer(Modifier.width(4.dp))
                }
                if (ch.unreadCount > 0) CoveBadge(ch.unreadCount, muted = muted)
            }) else null
        )
        ChatItemMenu(menu, { menu = false }, ch, now, pinnedIds, ctl, onMute = { muteSheet = true })
        if (muteSheet) MuteSheet(onDismiss = { muteSheet = false }, onPick = { d -> ctl.mute(ch, now, d) })
    }
}

/** "Archived (N)" row at the top of the chat list; the badge sums the unread of archived chats that are not muted. */
@Composable
fun ArchivedRow(count: Int, unread: Int, onClick: () -> Unit) {
    CoveListRow(
        title = "Archived ($count)",
        fullBleed = true,
        onClick = onClick,
        leading = {
            Box(
                Modifier.size(40.dp).clip(CircleShape).background(CoveTheme.extendedColors.accent),
                contentAlignment = Alignment.Center
            ) { Icon(Icons.Outlined.Archive, null, tint = CoveTheme.extendedColors.textMuted, modifier = Modifier.size(20.dp)) }
        },
        trailing = if (unread > 0) ({ CoveBadge(unread) }) else null
    )
}

/** The archived chats, shown in place of the main list; back (arrow or system back) returns to it. */
@Composable
fun ArchivedListView(
    archived: List<Channel>,
    me: String?,
    now: Long,
    previewOf: (Channel) -> String,
    ctl: ChatPrefsController,
    onOpen: (String, String) -> Unit,
    onBack: () -> Unit
) {
    androidx.activity.compose.BackHandler(onBack = onBack)
    val c = CoveTheme.extendedColors
    androidx.compose.foundation.layout.Column(Modifier.fillMaxWidth()) {
        Row(Modifier.fillMaxWidth().height(44.dp).clickable(onClick = onBack).padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.AutoMirrored.Outlined.ArrowBack, "Back", tint = c.textMuted, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(12.dp))
            Text("Archived", color = c.textPrimary, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Bold)
        }
        if (archived.isEmpty()) {
            Text("No archived chats", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.padding(16.dp))
        }
        LazyColumn(Modifier.fillMaxWidth()) {
            items(archived, key = { it.id }) { ch ->
                ChatListItem(ch, me, previewOf(ch), now, emptyList(), ctl, onOpen)
            }
        }
    }
}

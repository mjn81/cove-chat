package com.cove.chat.ui.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.InitialsAvatar
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing

/** Picks the conversation a message is forwarded to; [onPick] gets the target channel id. */
@Composable
fun ForwardDialog(currentChannelId: String, onDismiss: () -> Unit, onPick: (channelId: String) -> Unit) {
    val app = CoveApp.instance
    val me = app.preferencesManager.userId
    var channels by remember { mutableStateOf<List<Channel>>(emptyList()) }
    var query by remember { mutableStateOf("") }
    LaunchedEffect(Unit) { app.apiClient.getChannels().onSuccess { channels = it } }
    val shown = channels.filter { it.displayName(me).contains(query, ignoreCase = true) }

    // Every element lines up 24dp from the dialog edge (title, search field, row content); the row's pressed wash starts
    // 12dp in, so the avatars and names sit 12dp inside it. Rows are 56dp (40dp avatar, 12dp gap), 4dp apart, and the list
    // keeps 4dp above the first and below the last row, the same as the gap between rows.
    CoveDialog(onDismiss, title = "Forward to…", titleStart = Spacing.xl) {
        Column {
            Box(Modifier.fillMaxWidth().padding(horizontal = Spacing.xl, vertical = Spacing.md)) {
                CoveTextField(query, { query = it }, placeholder = "Search...", height = 40.dp)
            }
            LazyColumn(
                Modifier.heightIn(max = 420.dp),
                contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.xs),
                verticalArrangement = Arrangement.spacedBy(Spacing.xs)
            ) {
                items(shown, key = { it.id }) { ch ->
                    val peer = if (ch.isDirectMessage) ch.members.firstOrNull { it != me } else null
                    CoveListRow(
                        title = ch.displayName(me) + if (ch.id == currentChannelId) "  ·  here" else "",
                        onClick = { onPick(ch.id) },
                        modifier = Modifier.heightIn(min = 56.dp),
                        contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                        leading = {
                            if (peer != null) UserAvatar(peer, size = 40.dp, avatarId = ch.memberAvatars[peer])
                            else com.cove.chat.ui.components.ChannelAvatar(ch.id, ch.name, ch.avatarId, size = 40.dp, saved = ch.isSaved)
                        }
                    )
                }
            }
        }
    }
}

/** Read-only group profile (what the web header opens): avatar, name, description, privacy and members. */
@Composable
fun ChannelProfileDialog(channel: Channel, me: String, onDismiss: () -> Unit, onMembers: () -> Unit, onSettings: () -> Unit, onCall: (() -> Unit)? = null) {
    val c = CoveTheme.extendedColors
    CoveDialog(onDismiss, title = "Group profile") {
        Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                com.cove.chat.ui.components.ChannelAvatar(channel.id, channel.name, channel.avatarId, size = 64.dp)
                Spacer(Modifier.width(Spacing.md))
                Column {
                    Text(channel.name.ifBlank { channel.displayName(me) }, color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold)
                    Text(
                        (if (channel.isPrivate) "Private" else "Public") + " · " + com.cove.chat.ui.components.countOf(channel.members.size, "member"),
                        color = c.textMuted, fontSize = CoveType.label.fontSize
                    )
                }
            }
            if (channel.description.isNotBlank()) {
                Text("ABOUT", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
                Text(channel.description, color = c.textPrimary, fontSize = CoveType.body.fontSize)
            }
            Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), modifier = Modifier.fillMaxWidth()) {
                CoveButton("Members", onMembers, Modifier.weight(1f), variant = ButtonVariant.Secondary, size = ButtonSize.Md)
                CoveButton("Settings", onSettings, Modifier.weight(1f), variant = ButtonVariant.Outline, size = ButtonSize.Md)
            }
            if (onCall != null) CoveButton("Voice call", onCall, Modifier.fillMaxWidth(), size = ButtonSize.Md)
        }
    }
}

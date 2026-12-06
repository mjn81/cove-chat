package com.cove.chat.ui.screens

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.data.model.Reaction
import com.cove.chat.data.model.ReactionLogic
import com.cove.chat.emoji.CustomEmojiView
import com.cove.chat.emoji.EmojiView
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType

/** One emoji of a reaction: a `:name:` custom emoji or a unicode one, drawn like emoji in message text. */
@Composable
internal fun ReactionEmoji(emoji: String, size: androidx.compose.ui.unit.Dp) {
    val custom = if (emoji.length > 2 && emoji.startsWith(":") && emoji.endsWith(":")) emoji.substring(1, emoji.length - 1) else null
    // Custom emoji are drawn as their still first frame, so there is no animation to pause while the app is hidden.
    if (custom != null) CustomEmojiView(custom, size) else EmojiView(emoji, size)
}

/** The chips under a bubble: emoji and count, highlighted when I reacted; tap toggles, long-press lists who reacted. */
@OptIn(ExperimentalLayoutApi::class, ExperimentalFoundationApi::class)
@Composable
internal fun ReactionChips(
    reactions: List<Reaction>,
    onToggle: (String) -> Unit,
    onWho: (Reaction) -> Unit,
    modifier: Modifier = Modifier
) {
    if (reactions.isEmpty()) return
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    FlowRow(modifier.padding(top = 4.dp), horizontalArrangement = Arrangement.spacedBy(4.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        reactions.forEach { r ->
            val shape = RoundedCornerShape(14.dp)
            Row(
                Modifier
                    .clip(shape)
                    .background(if (r.me) primary.copy(alpha = 0.18f) else c.card)
                    .border(1.dp, if (r.me) primary else c.border, shape)
                    .combinedClickable(onClick = { onToggle(r.emoji) }, onLongClick = { onWho(r) })
                    .padding(horizontal = 8.dp, vertical = 3.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                ReactionEmoji(r.emoji, 16.dp)
                Spacer(Modifier.width(4.dp))
                Text(r.count.toString(), color = if (r.me) primary else c.textPrimary, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
            }
        }
    }
}

/**
 * Opened by a long press on a message: the quick bar of six emoji, a button for the full picker (custom emoji
 * included) and "Select" to start selecting messages like before.
 */
@Composable
internal fun ReactionSheet(
    current: List<Reaction>,
    onReact: (String) -> Unit,
    onSelect: () -> Unit,
    onDismiss: () -> Unit,
    /** Pin / Unpin the message; null where the chat does not let this user pin (or has no pins). */
    onPin: (() -> Unit)? = null,
    pinned: Boolean = false,
    /** Opens the report dialog for the message; null on your own messages and on the Cove system account's. */
    onReport: (() -> Unit)? = null
) {
    val c = CoveTheme.extendedColors
    var picker by remember { mutableStateOf(false) }
    if (picker) {
        CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "React") {
            com.cove.chat.ui.screens.EmojiStickerPanel(height = 320.dp, onEmoji = { onReact(it) }, onSticker = null, onDismiss = onDismiss)
        }
        return
    }
    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "React") {
        Row(Modifier.padding(horizontal = 12.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(2.dp)) {
            ReactionLogic.QUICK_EMOJI.forEach { e ->
                val mine = current.any { it.emoji == e && it.me }
                Box(
                    Modifier.size(44.dp).clip(CircleShape).background(if (mine) MaterialTheme.colorScheme.primary.copy(alpha = 0.2f) else androidx.compose.ui.graphics.Color.Transparent)
                        .clickable { onReact(e) },
                    contentAlignment = Alignment.Center
                ) { EmojiView(e, 28.dp) }
            }
            Box(Modifier.size(44.dp).clip(CircleShape).background(c.card).clickable { picker = true }, contentAlignment = Alignment.Center) {
                Icon(Icons.Outlined.Add, "More emoji", tint = c.textPrimary, modifier = Modifier.size(22.dp))
            }
        }
        if (onPin != null) com.cove.chat.ui.components.Text(
            if (pinned) "Unpin" else "Pin", color = c.textPrimary, fontSize = CoveType.body.fontSize,
            modifier = Modifier.fillMaxWidth().clickable(onClick = onPin).padding(horizontal = 16.dp, vertical = 14.dp)
        )
        Text(
            "Select", color = c.textPrimary, fontSize = CoveType.body.fontSize,
            modifier = Modifier.fillMaxWidth().clickable(onClick = onSelect).padding(horizontal = 16.dp, vertical = 14.dp)
        )
        if (onReport != null) Text(
            "Report", color = MaterialTheme.colorScheme.error, fontSize = CoveType.body.fontSize,
            modifier = Modifier.fillMaxWidth().clickable(onClick = onReport).padding(horizontal = 16.dp, vertical = 14.dp)
        )
        Spacer(Modifier.height(4.dp))
    }
}

/** Who reacted with one emoji: display names, then "and N more" when the server listed fewer people than reacted. */
@Composable
internal fun ReactionWhoDialog(reaction: Reaction, nameOf: (String) -> String, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    val (names, more) = ReactionLogic.whoReacted(reaction, nameOf)
    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "Reactions") {
        Row(Modifier.padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            ReactionEmoji(reaction.emoji, 28.dp)
            Spacer(Modifier.width(8.dp))
            Text(reaction.count.toString(), color = c.textPrimary, fontWeight = FontWeight.Bold, fontSize = 16.sp)
        }
        Column(Modifier.padding(horizontal = 16.dp, vertical = 4.dp)) {
            names.forEach { Text(it, color = c.textPrimary, fontSize = CoveType.body.fontSize, modifier = Modifier.padding(vertical = 4.dp)) }
            if (more > 0) Text("and $more more", color = c.textMuted, fontSize = CoveType.body.fontSize, modifier = Modifier.padding(vertical = 4.dp))
        }
        Spacer(Modifier.height(8.dp))
    }
}

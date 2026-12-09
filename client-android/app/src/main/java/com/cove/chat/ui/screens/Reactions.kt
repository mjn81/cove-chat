package com.cove.chat.ui.screens

import androidx.compose.animation.AnimatedContent
import com.cove.chat.ui.icons.CoveStyledIcons
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.MutableTransitionState
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandHorizontally
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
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
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.data.model.Reaction
import com.cove.chat.data.model.ReactionLogic
import com.cove.chat.emoji.CustomEmojiView
import com.cove.chat.emoji.EmojiView
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType

/** One emoji of a reaction: a `:name:` custom emoji or a unicode one, drawn like emoji in message text. */
@Composable
internal fun ReactionEmoji(emoji: String, size: androidx.compose.ui.unit.Dp) {
    val custom = if (emoji.length > 2 && emoji.startsWith(":") && emoji.endsWith(":")) emoji.substring(1, emoji.length - 1) else null
    // Custom emoji are drawn as their still first frame, so there is no animation to pause while the app is hidden.
    if (custom != null) CustomEmojiView(custom, size) else EmojiView(emoji, size)
}

/**
 * The pills under a bubble (Telegram style): emoji and count in a 28dp full-round pill, 6dp apart. My reaction is
 * tinted with the primary colour and outlined; the others are neutral. Tap sets / removes mine (one per message),
 * long-press lists who reacted. A new pill grows in, the count slides, and the row animates its size.
 */
@OptIn(ExperimentalLayoutApi::class, ExperimentalFoundationApi::class)
@Composable
internal fun ReactionChips(
    reactions: List<Reaction>,
    onToggle: (String) -> Unit,
    onWho: (Reaction) -> Unit,
    modifier: Modifier = Modifier,
    /** Inside a bubble: `true` in the user's own bubble, `false` in an incoming one, null in the Rows layout. */
    ownBubble: Boolean? = null
) {
    if (reactions.isEmpty()) return
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    val chipStyle = ReactionChipStyle.of(c, ownBubble, MaterialTheme.colorScheme.secondary, primary)
    FlowRow(
        modifier.padding(top = 6.dp).animateContentSize(),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        reactions.forEach { r ->
            androidx.compose.runtime.key(r.emoji) {
                // Starts hidden and turns visible on the first composition, so only new pills animate in.
                val enter = remember { MutableTransitionState(false).apply { targetState = true } }
                AnimatedVisibility(
                    visibleState = enter,
                    enter = fadeIn(tween(160)) + scaleIn(initialScale = 0.7f, animationSpec = tween(180)) + expandHorizontally(tween(180)),
                    exit = fadeOut(tween(120))
                ) {
                    val bg by animateColorAsState(if (r.me) chipStyle.mineFill else chipStyle.fill, tween(180), label = "pillBg")
                    val line by animateColorAsState(if (r.me) chipStyle.mineEdge else chipStyle.edge, tween(180), label = "pillLine")
                    val label = "${r.emoji} ${r.count}"
                    Row(
                        Modifier
                            .height(28.dp)
                            .clip(CircleShape)
                            .background(bg)
                            .border(1.dp, line, CircleShape)
                            .semantics(mergeDescendants = true) { contentDescription = label; selected = r.me }
                            .combinedClickable(role = Role.Button, onClick = { onToggle(r.emoji) }, onLongClick = { onWho(r) })
                            .padding(horizontal = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        ReactionEmoji(r.emoji, 16.dp)
                        Spacer(Modifier.width(4.dp))
                        AnimatedContent(
                            targetState = r.count,
                            transitionSpec = {
                                val up = targetState > initialState
                                (slideInVertically(tween(160)) { if (up) it else -it } + fadeIn(tween(160))) togetherWith
                                    (slideOutVertically(tween(160)) { if (up) -it else it } + fadeOut(tween(100)))
                            },
                            label = "pillCount"
                        ) { n ->
                            androidx.compose.material3.Text(
                                n.toString(), color = if (r.me) chipStyle.mineText else chipStyle.text, fontSize = CoveType.caption.fontSize,
                                fontWeight = if (r.me) FontWeight.Bold else FontWeight.SemiBold,
                                style = com.cove.chat.ui.components.badgeTextStyle(CoveType.caption.fontSize, if (r.me) FontWeight.Bold else FontWeight.SemiBold)
                            )
                        }
                    }
                }
            }
        }
    }
}

/** One row of the message action sheet. [destructive] draws it in the error colour. */
internal class MessageSheetAction(val icon: ImageVector, val label: String, val destructive: Boolean = false, val run: () -> Unit)

/**
 * Opened by a long press on a message (Telegram style): a strip of six quick reactions and a "+" for the full picker
 * (custom emoji included), my current reaction highlighted, then every action of the message as an icon row.
 * [actions] run after the sheet has closed.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun MessageActionSheet(
    current: List<Reaction>,
    actions: List<MessageSheetAction>,
    seenRow: SeenSheetRow? = null,
    onReact: (String) -> Unit,
    onDismiss: () -> Unit
) {
    val c = CoveTheme.extendedColors
    val haptic = LocalHapticFeedback.current
    var picker by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { haptic.performHapticFeedback(HapticFeedbackType.LongPress) }
    if (picker) {
        CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "React") {
            EmojiStickerPanel(height = 320.dp, onEmoji = { onReact(it) }, onSticker = null, onDismiss = onDismiss)
        }
        return
    }
    val mine = ReactionLogic.mine(current)
    val sheetTitle = t("Message actions")
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = MaterialTheme.colorScheme.surface,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        modifier = Modifier.semantics { contentDescription = sheetTitle }
    ) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(bottom = 12.dp)) {
            val quick = t("Quick reactions")
            Row(
                Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp).semantics { contentDescription = quick },
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween
            ) {
                ReactionLogic.QUICK_EMOJI.forEach { e ->
                    val isMine = e == mine
                    Box(
                        Modifier.size(44.dp).clip(CircleShape)
                            .background(if (isMine) MaterialTheme.colorScheme.primary.copy(alpha = 0.2f) else Color.Transparent)
                            .semantics { contentDescription = e; selected = isMine }
                            .clickable(role = Role.Button) { onReact(e) },
                        contentAlignment = Alignment.Center
                    ) { EmojiView(e, 28.dp) }
                }
                val more = t("More emoji")
                Box(
                    Modifier.size(44.dp).clip(CircleShape).background(c.card).clickable(role = Role.Button) { picker = true },
                    contentAlignment = Alignment.Center
                ) { Icon(CoveStyledIcons.Plus, more, tint = c.textPrimary, modifier = Modifier.size(22.dp)) }
            }
            Box(Modifier.padding(horizontal = 16.dp, vertical = 6.dp).fillMaxWidth().height(1.dp).background(c.border.copy(alpha = 0.6f)))
            if (seenRow != null) {
                SeenMenuRow(seenRow, onDismiss)
                Box(Modifier.padding(horizontal = 16.dp, vertical = 6.dp).fillMaxWidth().height(1.dp).background(c.border.copy(alpha = 0.6f)))
            }
            actions.forEach { a ->
                val tint = if (a.destructive) MaterialTheme.colorScheme.error else c.textPrimary
                val label = t(a.label)
                Row(
                    Modifier.fillMaxWidth().heightIn(min = 48.dp)
                        .clickable(role = Role.Button) { onDismiss(); a.run() }
                        .padding(horizontal = 20.dp, vertical = 10.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(a.icon, null, tint = tint, modifier = Modifier.size(22.dp))
                    Spacer(Modifier.width(18.dp))
                    Text(a.label, color = tint, fontSize = CoveType.body.fontSize, modifier = Modifier.semantics { contentDescription = label })
                }
            }
        }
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


/**
 * Colours of the reaction pills. In the Rows layout and in incoming bubbles they are the app's usual pill colours; in
 * the user's own bubble they come from the bubble's own text colour so they do not blend into the bubble (web
 * `reaction-chips.tsx` OWN_CHIP, tested in `ReactionContrastTest`): a translucent fill at 20% (black at 20% on dark
 * themes), an edge at 60% (85% on dark), and the pill I picked inverted: solid text colour with the bubble colour as text.
 */
internal class ReactionChipStyle(
    val fill: Color, val edge: Color, val text: Color,
    val mineFill: Color, val mineEdge: Color, val mineText: Color,
) {
    companion object {
        fun of(c: com.cove.chat.ui.theme.CoveExtendedColors, ownBubble: Boolean?, secondary: Color, primary: Color): ReactionChipStyle = when (ownBubble) {
            null -> ReactionChipStyle(c.card, c.border.copy(alpha = 0.6f), c.textPrimary, primary.copy(alpha = 0.16f), primary.copy(alpha = 0.5f), primary)
            true -> {
                val fg = c.messageOwnForeground
                ReactionChipStyle(
                    fill = if (c.dark) Color.Black.copy(alpha = 0.2f) else fg.copy(alpha = 0.2f),
                    edge = fg.copy(alpha = if (c.dark) 0.85f else 0.6f), text = fg,
                    mineFill = fg, mineEdge = fg, mineText = c.messageOwn
                )
            }
            false -> ReactionChipStyle(secondary, Color.Transparent, c.messageIncomingForeground.copy(alpha = 0.8f), primary.copy(alpha = 0.2f), primary.copy(alpha = 0.4f), c.link)
        }
    }
}

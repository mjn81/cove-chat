package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.ArrowDownward
import androidx.compose.material.icons.outlined.ArrowUpward
import androidx.compose.material.icons.outlined.Done
import androidx.compose.material.icons.outlined.DoneAll
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.data.SeenLogic
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.components.badgeTextStyle
import com.cove.chat.ui.components.BadgeLogic
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import java.text.DateFormat
import java.util.Date

/** Wraps a name in first-strong isolates, so a name in another script cannot reorder the sentence around it (RTL-safe). */
internal fun isolate(name: String): String = "⁨$name⁩"

private fun whenLabel(at: Long): String = DateFormat.getDateTimeInstance(DateFormat.MEDIUM, DateFormat.SHORT).format(Date(at))

/** One tick = sent, two ticks = seen. Tapping them lists who has seen the message and when. */
@Composable
fun SeenTicks(info: SeenLogic.Info, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val seen = info.seenBy.isNotEmpty()
    val label = t(if (seen) "Seen" else "Sent")
    Icon(
        if (seen) Icons.Outlined.DoneAll else Icons.Outlined.Done,
        contentDescription = label,
        tint = if (seen) c.tick else (com.cove.chat.ui.components.LocalBubbleMeta.current ?: c.textMuted.copy(alpha = 0.7f)),
        modifier = modifier.size(12.dp).clickable(onClick = onClick)
    )
}

/**
 * Under a message, on the newest seen message: a tiny muted double check, up to three overlapping 14dp avatars of who
 * saw it and "+N" for the rest. No sentence; the names are in the accessibility description ("Seen by Alice, Bob").
 * Tapping it (or the ticks) lists who saw the message and when ([expanded]).
 */
@Composable
fun SeenFooter(
    info: SeenLogic.Info, nameOf: (String) -> String, expanded: Boolean, onToggle: () -> Unit, modifier: Modifier = Modifier,
    avatarOf: (String) -> String? = { null }
) {
    if (info.seenBy.isEmpty() || !(info.summary || expanded)) return
    val c = CoveTheme.extendedColors
    val muted = c.textMuted.copy(alpha = 0.75f)
    Column(modifier.padding(top = 2.dp)) {
        if (info.summary) {
            val shown = info.seenBy.take(SEEN_AVATARS)
            val extra = info.seenBy.size - shown.size
            val description = t(SeenLogic.summaryLabel(info.seenBy.map { isolate(nameOf(it.userId)) }))
            Row(
                Modifier
                    .clip(CircleShape)
                    .semantics(mergeDescendants = true) { contentDescription = description; role = Role.Button }
                    .clickable(onClick = onToggle)
                    .padding(vertical = 2.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Outlined.DoneAll, null, tint = muted, modifier = Modifier.size(12.dp))
                Spacer(Modifier.width(4.dp))
                Box(Modifier.width(14.dp + SEEN_AVATAR_STEP * (shown.size - 1))) {
                    shown.forEachIndexed { i, r ->
                        UserAvatar(
                            r.userId, size = 14.dp, avatarId = avatarOf(r.userId),
                            modifier = Modifier.padding(start = SEEN_AVATAR_STEP * i).border(1.dp, c.chatCanvas, CircleShape)
                        )
                    }
                }
                if (extra > 0) {
                    Spacer(Modifier.width(3.dp))
                    androidx.compose.material3.Text("+$extra", color = muted, style = badgeTextStyle(10.sp, FontWeight.Medium))
                }
            }
        }
        if (expanded) {
            info.seenBy.forEach { r ->
                Text("${isolate(nameOf(r.userId))} · ${whenLabel(r.at)}", color = muted, fontSize = 10.sp)
            }
        }
    }
}

private const val SEEN_AVATARS = 3
private val SEEN_AVATAR_STEP = 9.dp

/** The "N new messages" divider above the first unread message. */
@Composable
fun UnreadDivider(count: Int) {
    val primary = MaterialTheme.colorScheme.primary
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(Modifier.weight(1f).height(1.dp).background(primary.copy(alpha = 0.4f)))
        val pill = com.cove.chat.ui.components.MessageLayoutSettings.bubbles
        val c = CoveTheme.extendedColors
        Text(
            if (count == 1) "1 new message" else "$count new messages",
            color = primary, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.SemiBold,
            modifier = if (pill) Modifier.clip(CircleShape).background(c.card.copy(alpha = 0.7f)).border(1.dp, c.border.copy(alpha = 0.4f), CircleShape).padding(horizontal = 12.dp, vertical = 2.dp) else Modifier
        )
        Box(Modifier.weight(1f).height(1.dp).background(primary.copy(alpha = 0.4f)))
    }
}

/** The floating "jump to first unread" control, shown while the divider is outside the view. */
@Composable
fun UnreadPill(count: Int, above: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    val primary = MaterialTheme.colorScheme.primary
    val description = t("Jump to first unread message")
    Row(
        modifier
            .clip(CircleShape)
            .background(primary)
            .semantics { contentDescription = description; role = Role.Button }
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 7.dp),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(if (above) Icons.Outlined.ArrowUpward else Icons.Outlined.ArrowDownward, null, tint = MaterialTheme.colorScheme.onPrimary, modifier = Modifier.size(14.dp))
        androidx.compose.material3.Text(t("${BadgeLogic.text(count)} new"), color = MaterialTheme.colorScheme.onPrimary, style = badgeTextStyle(CoveType.caption.fontSize, FontWeight.SemiBold))
    }
}

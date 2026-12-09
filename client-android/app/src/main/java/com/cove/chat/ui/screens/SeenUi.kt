package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import com.cove.chat.ui.icons.CoveStyledIcons
import com.cove.chat.ui.components.chatCard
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
import androidx.compose.foundation.layout.heightIn
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.DialogSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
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
@android.annotation.SuppressLint("BidiSpoofing") // the isolates are the point of this function
internal fun isolate(name: String): String = "\u2068$name\u2069"

private fun whenLabel(at: Long): String = DateFormat.getDateTimeInstance(DateFormat.MEDIUM, DateFormat.SHORT).format(Date(at))

/**
 * The status mark in the time row of one of the user's own messages: one check = sent, two = seen (direct messages and small
 * groups with read receipts; [info] is null elsewhere, which always shows one check), a clock while it is being sent and an
 * error mark when sending failed ([pending] = "sending" / "failed"). Coloured like the time. Tapping the checks lists who has
 * seen the message and when (only when there is a seen list).
 */
@Composable
fun OwnStatus(info: SeenLogic.Info?, onClick: () -> Unit, modifier: Modifier = Modifier, pending: String? = null) {
    val c = CoveTheme.extendedColors
    val tone = com.cove.chat.ui.components.LocalBubbleMeta.current ?: c.textMuted.copy(alpha = 0.7f)
    if (pending != null) {
        val failed = pending == "failed"
        Icon(
            if (failed) CoveStyledIcons.AlertCircle else CoveStyledIcons.Clock,
            contentDescription = t(if (failed) "Couldn't send" else "Sending"),
            tint = if (failed) MaterialTheme.colorScheme.error else tone,
            modifier = modifier.size(12.dp)
        )
        return
    }
    val seen = info != null && info.seenBy.isNotEmpty()
    Icon(
        if (seen) CoveStyledIcons.CheckCheck else CoveStyledIcons.Check,
        contentDescription = t(if (seen) "Seen" else "Sent"),
        tint = tone,
        modifier = modifier.size(16.dp).then(if (info != null) Modifier.clickable(onClick = onClick) else Modifier)
    )
}

/**
 * What the seen row of the message menu shows: [label] is English source text (translated on display; names already
 * isolated), [readers] the first readers for the avatar stack (group, seen by at least one), [seen] picks the double check, and
 * [onOpen] is set when the row opens the full reader list (null = a plain, muted, non-clickable row).
 */
internal class SeenSheetRow(
    val label: String, val seen: Boolean, val readers: List<String> = emptyList(),
    val avatarOf: (String) -> String? = { null }, val onOpen: (() -> Unit)? = null
)

/** The row for one of the user's own messages in the long-press menu; null where the chat has no receipts. */
internal fun seenSheetRow(
    info: SeenLogic.Info?, isDm: Boolean, nameOf: (String) -> String, avatarOf: (String) -> String?, onOpen: () -> Unit,
    time: (java.time.ZonedDateTime) -> String, date: (java.time.LocalDate) -> String,
    now: Long = System.currentTimeMillis(), zone: java.time.ZoneId = java.time.ZoneId.systemDefault()
): SeenSheetRow? {
    if (info == null) return null
    val seen = info.seenBy.isNotEmpty()
    if (isDm) return SeenSheetRow(SeenLogic.directLabel(info, now, zone, time, date), seen)
    if (!seen) return SeenSheetRow(SeenLogic.NOT_SEEN, false)
    return SeenSheetRow(
        SeenLogic.seenByLabel(info.seenBy.map { isolate(nameOf(it.userId)) }), true,
        readers = info.seenBy.take(SEEN_AVATARS).map { it.userId }, avatarOf = avatarOf, onOpen = onOpen
    )
}

/**
 * The seen row at the top of the action list of one of the user's own messages: a double check, the label and (when it
 * opens the reader list) up to three overlapping 16dp avatars at the end. Same height, padding and type as the actions.
 */
@Composable
internal fun SeenMenuRow(row: SeenSheetRow, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    val tint = if (row.onOpen != null) MaterialTheme.colorScheme.primary else c.textMuted
    val label = t(row.label)
    val open = row.onOpen
    Row(
        Modifier.fillMaxWidth().heightIn(min = 48.dp)
            .semantics(mergeDescendants = true) { contentDescription = label }
            .then(if (open != null) Modifier.clickable(role = Role.Button) { onDismiss(); open() } else Modifier)
            .padding(horizontal = 20.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(if (row.seen) CoveStyledIcons.CheckCheck else CoveStyledIcons.Check, null, tint = tint, modifier = Modifier.size(22.dp))
        Spacer(Modifier.width(18.dp))
        Text(row.label, color = if (open != null) c.textPrimary else c.textMuted, fontSize = CoveType.body.fontSize, modifier = Modifier.weight(1f))
        if (row.readers.isNotEmpty()) {
            Spacer(Modifier.width(12.dp))
            Box(Modifier.width(SEEN_MENU_AVATAR + SEEN_MENU_STEP * (row.readers.size - 1))) {
                row.readers.forEachIndexed { i, id ->
                    UserAvatar(
                        id, size = SEEN_MENU_AVATAR, avatarId = row.avatarOf(id),
                        modifier = Modifier.padding(start = SEEN_MENU_STEP * i).border(2.dp, MaterialTheme.colorScheme.surface, CircleShape)
                    )
                }
            }
        }
    }
}

/** Everyone who has seen one message and when, opened from the menu row (and by tapping the ticks). */
@Composable
internal fun SeenReadersDialog(info: SeenLogic.Info, nameOf: (String) -> String, avatarOf: (String) -> String?, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "Seen by") {
        Column(Modifier.padding(horizontal = 16.dp, vertical = 4.dp)) {
            info.seenBy.forEach { r ->
                Row(Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                    UserAvatar(r.userId, size = 28.dp, avatarId = avatarOf(r.userId))
                    Spacer(Modifier.width(12.dp))
                    Text(isolate(nameOf(r.userId)), color = c.textPrimary, fontSize = CoveType.body.fontSize, modifier = Modifier.weight(1f))
                    Spacer(Modifier.width(12.dp))
                    Text(com.cove.chat.ui.components.ltr(whenLabel(r.at)), color = c.textMuted, fontSize = CoveType.caption.fontSize)
                }
            }
        }
        Spacer(Modifier.height(8.dp))
    }
}

private const val SEEN_AVATARS = 3
private val SEEN_MENU_AVATAR = 22.dp
private val SEEN_MENU_STEP = 15.4.dp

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
            modifier = if (pill) Modifier.chatCard(CircleShape).padding(horizontal = 12.dp, vertical = 2.dp) else Modifier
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
        Icon(if (above) CoveStyledIcons.ArrowUp else CoveStyledIcons.ArrowDown, null, tint = MaterialTheme.colorScheme.onPrimary, modifier = Modifier.size(14.dp))
        androidx.compose.material3.Text(t("${BadgeLogic.text(count)} new"), color = MaterialTheme.colorScheme.onPrimary, style = badgeTextStyle(CoveType.caption.fontSize, FontWeight.SemiBold))
    }
}

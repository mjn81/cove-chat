package com.cove.chat.ui.screens

import android.widget.Toast
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Delete
import androidx.compose.material.icons.outlined.Edit
import androidx.compose.material.icons.outlined.Schedule
import androidx.compose.material.icons.automirrored.outlined.Send
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.QuickKind
import com.cove.chat.data.model.ScheduledItem
import com.cove.chat.data.model.ScheduledLogic
import com.cove.chat.data.model.ScheduledPatch
import com.cove.chat.data.remote.ApiException
import com.cove.chat.polls.PollLogic
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.CoveDatePickerDialog
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.CoveTimePickerDialog
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.EmptyState
import com.cove.chat.ui.components.I18nToast
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch
import java.time.LocalDate
import java.time.ZoneId

/** The date and time of [epochMillis] in the device's locale and zone, e.g. "Dec 7, 2026, 2:30 PM". */
internal fun formatScheduleTime(epochMillis: Long): String = PollLogic.formatCloseTime(epochMillis, AppLanguage.code, ZoneId.systemDefault())

/** Label of a quick choice. */
private fun quickLabel(kind: QuickKind): String = when (kind) {
    QuickKind.InOneHour -> "In 1 hour"
    QuickKind.Tonight -> "Tonight 20:00"
    QuickKind.Tomorrow -> "Tomorrow 09:00"
}

private fun timeErrorText(e: ScheduledLogic.TimeError): String = when (e) {
    ScheduledLogic.TimeError.TooSoon -> "Pick a time at least 2 minutes from now."
    ScheduledLogic.TimeError.TooFar -> "Pick a time within the next year."
}

/** The date picker, then the time picker, of the app's own calendar; [onPicked] gets the moment as epoch millis. */
@Composable
internal fun DateTimePickFlow(initialMillis: Long, onPicked: (Long) -> Unit, onDismiss: () -> Unit) {
    val zone = remember { ZoneId.systemDefault() }
    val initial = remember(initialMillis) { java.time.Instant.ofEpochMilli(initialMillis).atZone(zone) }
    var day by remember { mutableStateOf<LocalDate?>(null) }
    val chosen = day
    if (chosen == null) {
        val today = LocalDate.now(zone)
        CoveDatePickerDialog(
            title = t("Pick a date"), value = initial.toLocalDate(), onDismiss = onDismiss,
            onPick = { day = it }, min = today, max = today.plusDays(ScheduledLogic.MAX_DAYS)
        )
    } else {
        CoveTimePickerDialog(
            title = t("Pick a time"), hour = initial.hour, minute = initial.minute, onDismiss = onDismiss,
            onConfirm = { h, m -> onPicked(PollLogic.combineDateTime(chosen, h, m, zone)) }
        )
    }
}

/**
 * "Schedule message": quick choices as chips (in an hour, tonight 20:00 while it is still ahead, tomorrow 09:00) and
 * "Pick date & time". Shows the chosen time in the device locale and checks the window before [onConfirm] is called
 * with the moment as epoch millis. The caller closes the dialog (it stays open while [busy] so a second tap does nothing).
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun ScheduleMessageDialog(
    onDismiss: () -> Unit,
    onConfirm: (Long) -> Unit,
    busy: Boolean = false,
    title: String = "Schedule message",
    confirmLabel: String = "Schedule",
    initialMillis: Long? = null
) {
    val c = CoveTheme.extendedColors
    val zone = remember { ZoneId.systemDefault() }
    val choices = remember { ScheduledLogic.quickChoices(System.currentTimeMillis(), zone) }
    var chosen by remember { mutableStateOf(initialMillis) }
    var picked by remember { mutableStateOf(initialMillis != null && choices.none { it.epochMillis == initialMillis }) }
    var pickOpen by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<ScheduledLogic.TimeError?>(null) }

    CoveDialog(
        onDismiss = onDismiss, title = title, size = DialogSize.Sm,
        footer = {
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            CoveButton(confirmLabel, {
                val at = chosen ?: return@CoveButton
                val e = ScheduledLogic.validate(at, System.currentTimeMillis())
                if (e != null) error = e else onConfirm(at)
            }, size = ButtonSize.Sm, enabled = chosen != null && !busy, loading = busy)
        }
    ) {
        Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                for (q in choices) CoveChip(t(quickLabel(q.kind)), selected = !picked && chosen == q.epochMillis, onClick = { chosen = q.epochMillis; picked = false; error = null })
                CoveChip(t("Pick date & time"), selected = picked, onClick = { pickOpen = true }, icon = Icons.Outlined.Schedule)
            }
            val at = chosen
            if (at != null) {
                Text(
                    t("Send at") + " " + formatScheduleTime(at),
                    color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium
                )
            } else {
                Text("Choose when to send this message.", color = c.textMuted, style = CoveType.label)
            }
            error?.let { Text(timeErrorText(it), color = MaterialTheme.colorScheme.error, style = CoveType.caption) }
        }
    }

    if (pickOpen) {
        DateTimePickFlow(
            initialMillis = chosen ?: (System.currentTimeMillis() + 3_600_000L),
            onPicked = { chosen = it; picked = true; error = ScheduledLogic.validate(it, System.currentTimeMillis()); pickOpen = false },
            onDismiss = { pickOpen = false }
        )
    }
}

/**
 * The pending scheduled messages of one chat, soonest first: the decrypted text, when it goes out, and Edit / Send now /
 * Delete. Reads the list the socket keeps in step, so another device's change shows at once.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ScheduledMessagesSheet(channel: Channel, mentionMembers: List<MentionMember>, onDismiss: () -> Unit) {
    val app = CoveApp.instance
    val api = app.apiClient
    val ws = app.webSocketManager
    val me = app.preferencesManager.userId.orEmpty()
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val all by ws.scheduled.collectAsState()
    val items = remember(all, channel.id) { ScheduledLogic.forChannel(all, channel.id) }
    val keyVersion by CryptoManager.keyVersion.collectAsState()
    var editing by remember { mutableStateOf<ScheduledItem?>(null) }
    var sendNow by remember { mutableStateOf<ScheduledItem?>(null) }
    var deleting by remember { mutableStateOf<ScheduledItem?>(null) }
    var busyId by remember { mutableStateOf<String?>(null) }

    fun toast(msg: String) = I18nToast.make(context, msg, Toast.LENGTH_SHORT).show()
    // A refusal that says the message is gone (404) or dropped (409) also removes it from the list.
    fun failed(id: String, e: Throwable) {
        if (e is ApiException && (e.status == 404 || e.code == "scheduled_dropped")) ws.forgetScheduled(id)
        toast(e.message ?: "Couldn't change the scheduled message.")
    }

    // Sending or deleting the last message leaves nothing to manage: close the sheet instead of leaving it open and empty.
    var hadItems by remember { mutableStateOf(false) }
    LaunchedEffect(items.isEmpty()) {
        if (!items.isEmpty()) hadItems = true
        else if (ScheduledLogic.shouldCloseSheet(hadItems, 0)) onDismiss()
    }

    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = c.popover, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(bottom = Spacing.lg)) {
            Text("Scheduled messages", style = CoveType.title, color = c.textPrimary, modifier = Modifier.padding(horizontal = Spacing.lg, vertical = Spacing.sm))
            if (items.isEmpty()) {
                EmptyState("No scheduled messages", message = "Messages you schedule in this chat show up here until they are sent.", icon = Icons.Outlined.Schedule)
            } else {
                LazyColumn(Modifier.heightIn(max = 520.dp), verticalArrangement = Arrangement.spacedBy(Spacing.sm), contentPadding = androidx.compose.foundation.layout.PaddingValues(horizontal = Spacing.lg, vertical = Spacing.xs)) {
                    items(items, key = { it.id }) { item ->
                        val body = remember(item.id, item.nonce, item.ciphertext, keyVersion) { scheduledBody(channel.id, item) }
                        val at = ScheduledLogic.sendAtMillis(item)
                        Column(Modifier.fillMaxWidth().clip(CoveShapes.md).background(c.card).border(1.dp, c.border, CoveShapes.md).padding(Spacing.md)) {
                            Text(body, color = c.textPrimary, style = CoveType.body.copy(textDirection = TextDirection.Content), maxLines = 4, overflow = TextOverflow.Ellipsis)
                            Spacer(Modifier.size(Spacing.xs))
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Outlined.Schedule, null, tint = c.textMuted, modifier = Modifier.size(14.dp))
                                Spacer(Modifier.width(6.dp))
                                Text(at?.let { formatScheduleTime(it) } ?: "", color = c.textMuted, style = CoveType.caption, modifier = Modifier.weight(1f))
                                val enabled = busyId != item.id
                                CoveIconButton(Icons.Outlined.Edit, "Edit", { editing = item }, enabled = enabled, size = 36.dp, iconSize = 18.dp)
                                CoveIconButton(Icons.AutoMirrored.Outlined.Send, "Send now", { sendNow = item }, enabled = enabled, size = 36.dp, iconSize = 18.dp, mirrorInRtl = true)
                                CoveIconButton(Icons.Outlined.Delete, "Delete", { deleting = item }, enabled = enabled, size = 36.dp, iconSize = 18.dp, tint = MaterialTheme.colorScheme.error)
                            }
                        }
                    }
                }
            }
        }
    }

    sendNow?.let { item ->
        CoveConfirmDialog(
            title = "Send now", message = "Send this message now instead of at its scheduled time?", confirmLabel = "Send now",
            onDismiss = { sendNow = null },
            onConfirm = {
                sendNow = null
                busyId = item.id
                scope.launch {
                    api.sendScheduledNow(item.id).onSuccess { ws.forgetScheduled(item.id) }.onFailure { failed(item.id, it) }
                    busyId = null
                }
            }
        )
    }
    deleting?.let { item ->
        CoveConfirmDialog(
            title = "Delete scheduled message", message = "Delete this scheduled message? It will not be sent.", confirmLabel = "Delete", destructive = true,
            onDismiss = { deleting = null },
            onConfirm = {
                deleting = null
                busyId = item.id
                scope.launch {
                    api.deleteScheduled(item.id).onSuccess { ws.forgetScheduled(item.id) }.onFailure { failed(item.id, it) }
                    busyId = null
                }
            }
        )
    }
    editing?.let { item ->
        EditScheduledDialog(
            item = item, channel = channel, mentionMembers = mentionMembers, me = me, onDismiss = { editing = null },
            onFailed = { failed(item.id, it) },
            onSaved = { editing = null }
        )
    }
}

/** The text of a pending item decrypted with the channel key; a placeholder when the key or the data does not fit. */
private fun scheduledBody(channelId: String, item: ScheduledItem): String {
    val text = CryptoManager.decryptMessage(channelId, item.ciphertext, item.nonce)
    return if (text == "[encrypted]" || text == "[decryption failed]") t("This message can't be shown.") else text
}

/** Edits the text and/or the time of one pending message: only what changed is sent (a changed text is re-encrypted). */
@Composable
private fun EditScheduledDialog(
    item: ScheduledItem, channel: Channel, mentionMembers: List<MentionMember>, me: String,
    onDismiss: () -> Unit, onFailed: (Throwable) -> Unit, onSaved: () -> Unit
) {
    val app = CoveApp.instance
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    val original = remember(item.id) {
        CryptoManager.decryptMessage(channel.id, item.ciphertext, item.nonce).takeUnless { it == "[encrypted]" || it == "[decryption failed]" }.orEmpty()
    }
    val originalAt = remember(item.id) { ScheduledLogic.sendAtMillis(item) }
    var text by remember { mutableStateOf(original) }
    var at by remember { mutableStateOf(originalAt) }
    var pickOpen by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<ScheduledLogic.TimeError?>(null) }
    val textChanged = text.trim() != original.trim()
    val timeChanged = at != originalAt
    val canSave = !busy && text.isNotBlank() && (textChanged || timeChanged)

    CoveDialog(
        onDismiss = onDismiss, title = "Edit scheduled message", size = DialogSize.Sm,
        footer = {
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            CoveButton("Save", {
                val newAt = at
                if (timeChanged && newAt != null) {
                    val e = ScheduledLogic.validate(newAt, System.currentTimeMillis())
                    if (e != null) { error = e; return@CoveButton }
                }
                val body = text.trim()
                val enc = if (textChanged) CryptoManager.encryptMessage(channel.id, body) else null
                if (textChanged && enc == null) { onFailed(IllegalStateException(t("Couldn't send. Check your connection and try again."))); return@CoveButton }
                val mentions = if (textChanged) MentionExtractor.extract(body, mentionMembers, me, MentionLogic.canMentionAll(channel)) else null
                val patch = ScheduledPatch(
                    ciphertext = enc?.first, nonce = enc?.second,
                    mentions = mentions?.userIds, mentionEveryone = mentions?.everyone, mentionHere = mentions?.here,
                    sendAt = if (timeChanged && newAt != null) ScheduledLogic.toRfc3339(newAt) else null
                )
                busy = true
                scope.launch {
                    app.apiClient.updateScheduled(item.id, patch)
                        .onSuccess { app.webSocketManager.noteScheduled(it); onSaved() }
                        .onFailure { onFailed(it) }
                    busy = false
                }
            }, size = ButtonSize.Sm, enabled = canSave, loading = busy)
        }
    ) {
        Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            CoveTextField(text, { text = it }, singleLine = false, height = 96.dp, placeholder = "Message")
            Row(
                Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).clickable { pickOpen = true }.padding(vertical = Spacing.xs),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Outlined.Schedule, null, tint = c.textMuted, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(Spacing.sm))
                Column(Modifier.weight(1f)) {
                    Text("Send at", color = c.textMuted, style = CoveType.caption)
                    Text(at?.let { formatScheduleTime(it) } ?: "", color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
                }
                CoveButton("Change", { pickOpen = true }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            }
            error?.let { Text(timeErrorText(it), color = MaterialTheme.colorScheme.error, style = CoveType.caption) }
        }
    }
    if (pickOpen) {
        DateTimePickFlow(
            initialMillis = at ?: (System.currentTimeMillis() + 3_600_000L),
            onPicked = { at = it; error = ScheduledLogic.validate(it, System.currentTimeMillis()); pickOpen = false },
            onDismiss = { pickOpen = false }
        )
    }
}

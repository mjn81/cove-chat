package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.data.model.ReportItem
import com.cove.chat.data.model.ReportQueueLogic
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.ErrorBanner
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.adm
import com.cove.chat.ui.components.adminError
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

private enum class Pending { Delete, Warn }

private val reportDateFormat: DateTimeFormatter = DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)

private fun reportDate(iso: String): String =
    runCatching { OffsetDateTime.parse(iso).atZoneSameInstant(ZoneId.systemDefault()).format(reportDateFormat) }.getOrDefault(iso)

/**
 * The moderation queue (mirrors client-web `ReportsQueue`): open and closed reports with who reported what, the text
 * the reporter shared, and the actions (dismiss, mark resolved, delete the message, warn the person). [channelId] is
 * one channel's queue (its owner and admins); null is the whole server's (server admins). The server decides who may
 * see and do what. Remove-from-channel and jump-to-message live in the member list and the chat on Android.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun ReportsQueue(channelId: String? = null) {
    val api = CoveApp.instance.apiClient
    val context = LocalContext.current
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    var status by remember { mutableStateOf("open") }
    val items = remember { mutableStateListOf<ReportItem>() }
    var cursor by remember { mutableStateOf<String?>(null) }
    var openCount by remember { mutableStateOf(0) }
    var loading by remember { mutableStateOf(true) }
    var loadingMore by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var busyId by remember { mutableStateOf<String?>(null) }
    var pending by remember { mutableStateOf<Pair<Pending, ReportItem>?>(null) }
    var warnNote by remember { mutableStateOf("") }

    fun load() {
        loading = true
        scope.launch {
            api.getReports(channelId, status).fold({
                items.clear(); items.addAll(it.items); cursor = it.nextCursor?.ifEmpty { null }; openCount = it.openCount; error = null
            }, { error = adminError(it.message) })
            loading = false
        }
    }
    LaunchedEffect(status, channelId) { load() }

    fun close(r: ReportItem, action: String, note: String? = null) {
        busyId = r.id
        scope.launch {
            api.closeReport(r.id, action, note).fold({
                toast(context, adm("reports.queue.done"))
            }, {
                toast(context, adminError(it.message))
            })
            busyId = null
            load() // the queue changed (or somebody else closed it first)
        }
    }

    Text(adm(if (channelId == null) "reports.queue.hint_server" else "reports.queue.hint_channel"), color = c.textMuted, style = CoveType.caption)
    Spacer(Modifier.height(Spacing.md))
    Row(horizontalArrangement = Arrangement.spacedBy(Spacing.xs)) {
        CoveChip(adm("reports.queue.open") + if (openCount > 0) " ($openCount)" else "", selected = status == "open", onClick = { status = "open" })
        CoveChip(adm("reports.queue.closed"), selected = status == "closed", onClick = { status = "closed" })
    }
    Spacer(Modifier.height(Spacing.md))
    error?.let { ErrorBanner(it); Spacer(Modifier.height(Spacing.md)) }

    if (loading && items.isEmpty()) {
        com.cove.chat.ui.screens.Loading()
    } else if (items.isEmpty()) {
        Text(
            adm(if (status == "open") "reports.queue.empty_open" else "reports.queue.empty_closed"),
            color = c.textMuted, style = CoveType.body, modifier = Modifier.fillMaxWidth().padding(vertical = Spacing.xl)
        )
    }

    Column(verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
        items.forEach { r ->
            AdminCard {
                FlowRow(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
                    Text(adm("reports.reasons.${r.reason}"), color = c.textPrimary, style = CoveType.caption, fontWeight = FontWeight.SemiBold)
                    Text(
                        adm(if (r.kind == "message") "reports.queue.about_message" else "reports.queue.about_user", "name" to r.target.username),
                        color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium
                    )
                    r.channelName?.takeIf { it.isNotBlank() }?.let { Text(adm("reports.queue.in_channel", "name" to it), color = c.textMuted, style = CoveType.caption) }
                }
                Text(reportDate(r.createdAt), color = c.textMuted, style = CoveType.caption)
                Text(adm("reports.queue.reported_by", "name" to r.reporter.username), color = c.textMuted, style = CoveType.caption)
                r.note?.takeIf { it.isNotBlank() }?.let {
                    Spacer(Modifier.height(Spacing.sm))
                    SelectionContainer {
                        Text(it, color = c.textPrimary, style = CoveType.body, modifier = Modifier.fillMaxWidth().clip(CoveShapes.sm).background(c.accent).padding(Spacing.sm))
                    }
                }
                if (r.kind == "message" && r.status == "open") {
                    Spacer(Modifier.height(Spacing.sm))
                    val ev = r.evidence
                    if (ev?.message != null) {
                        Text(adm("reports.queue.shared_text"), color = c.textPrimary, style = CoveType.caption, fontWeight = FontWeight.Medium)
                        SelectionContainer {
                            Column(Modifier.fillMaxWidth().clip(CoveShapes.sm).border(1.dp, c.border, CoveShapes.sm).padding(Spacing.sm), verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
                                ev.context?.forEach { Text(it.text, color = c.textMuted, style = CoveType.body) }
                                Text(ev.message.text, color = c.textPrimary, style = CoveType.body)
                            }
                        }
                        Text(adm("reports.queue.shared_text_hint"), color = c.textMuted, style = CoveType.caption)
                    } else {
                        Text(adm("reports.queue.no_text"), color = c.textMuted, style = CoveType.caption)
                    }
                }
                Spacer(Modifier.height(Spacing.md))
                if (r.status == "open") {
                    val busy = busyId == r.id
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                        if (ReportQueueLogic.canDeleteMessage(r)) {
                            CoveButton(adm("reports.queue.delete_message"), { pending = Pending.Delete to r }, variant = ButtonVariant.Outline, size = ButtonSize.Sm, enabled = !busy)
                        }
                        CoveButton(adm("reports.queue.warn"), { warnNote = ""; pending = Pending.Warn to r }, variant = ButtonVariant.Outline, size = ButtonSize.Sm, enabled = !busy)
                        CoveButton(adm("reports.queue.dismiss"), { close(r, "dismiss") }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !busy)
                        CoveButton(adm("reports.queue.resolve"), { close(r, "resolve") }, size = ButtonSize.Sm, enabled = !busy, loading = busy)
                    }
                } else {
                    Text(
                        adm(
                            "reports.queue.handled",
                            "action" to adm(ReportQueueLogic.actionLabelPath(r.action)),
                            "name" to (r.resolvedBy?.username ?: ""),
                            "time" to (r.resolvedAt?.let { reportDate(it) } ?: "")
                        ),
                        color = c.textMuted, style = CoveType.caption
                    )
                }
            }
        }
    }

    if (cursor != null) {
        Spacer(Modifier.height(Spacing.md))
        CoveButton(
            adm("reports.queue.more"),
            {
                loadingMore = true
                scope.launch {
                    api.getReports(channelId, status, cursor).fold({
                        items.addAll(it.items); cursor = it.nextCursor?.ifEmpty { null }
                    }, { error = adminError(it.message) })
                    loadingMore = false
                }
            },
            variant = ButtonVariant.Ghost, size = ButtonSize.Sm, loading = loadingMore
        )
    }

    pending?.let { (kind, r) ->
        when (kind) {
            Pending.Delete -> CoveConfirmDialog(
                title = adm("reports.queue.delete_confirm_title"), message = adm("reports.queue.delete_confirm_body"),
                confirmLabel = adm("reports.queue.delete_message"), destructive = true,
                onDismiss = { pending = null }, onConfirm = { pending = null; close(r, "delete_message") }
            )
            Pending.Warn -> CoveDialog(
                onDismiss = { pending = null }, title = adm("reports.queue.warn_title", "name" to r.target.username),
                footer = {
                    CoveButton(com.cove.chat.ui.components.t("Cancel"), { pending = null }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                    CoveButton(adm("reports.queue.warn_send"), { pending = null; close(r, "warn", ReportQueueLogic.warnNote(warnNote)) }, size = ButtonSize.Sm)
                }
            ) {
                Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                    Text(adm("reports.queue.warn_body"), color = c.textMuted, style = CoveType.body)
                    CoveTextField(
                        warnNote, { if (it.length <= ReportQueueLogic.WARN_NOTE_MAX) warnNote = it },
                        Modifier.fillMaxWidth(), placeholder = adm("reports.queue.warn_placeholder"), singleLine = false, height = 100.dp
                    )
                }
            }
        }
    }
}

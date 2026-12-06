package com.cove.chat.ui.screens

import android.net.Uri
import android.provider.DocumentsContract
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.MAX_PAGE_LIMIT
import com.cove.chat.export.ChatExportLogic
import com.cove.chat.export.ExportDeps
import com.cove.chat.export.ExportFormat
import com.cove.chat.export.ExportLabels
import com.cove.chat.export.ExportOptions
import com.cove.chat.export.ExportPin
import com.cove.chat.export.ExportProgress
import com.cove.chat.export.ExportStats
import com.cove.chat.export.runChatExport
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.CoveDatePickerDialog
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveSwitchRow
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import java.io.BufferedOutputStream
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

private val fileMetaJson = Json { ignoreUnknownKeys = true }

private sealed interface ExportState {
    data object Idle : ExportState
    data class Running(val progress: ExportProgress) : ExportState
    data class Done(val stats: ExportStats) : ExportState
    data object Cancelled : ExportState
    data class Failed(val noKey: Boolean) : ExportState
}

/** The labels the exported HTML prints, in the app language. */
private fun exportLabels() = ExportLabels(
    exportedAt = t("Exported"), range = t("Range"), messages = t("Messages"), edited = t("edited"), replyTo = t("Reply to"),
    pinned = t("Pinned"), poll = t("Poll"), pollClosed = t("closed"), pollVotes = t("Voters"), system = t("system"),
    sticker = t("Sticker"), invite = t("Channel invite"), attachmentOmitted = t("not included"),
    undecryptable = t("This message could not be decrypted on this device."), reactions = t("Reactions"),
    noMessages = t("No messages in this range."), fromStart = t("beginning"), untilNow = t("now")
)

/**
 * "Export chat": format (HTML or JSON), date range and attachments. The device pages through the history, decrypts
 * locally and writes the file through the system file picker (`CreateDocument`); the server never sees plaintext.
 * Cancelling stops the work and deletes the partly written file.
 */
@Composable
fun ExportChatDialog(channel: Channel, me: String, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var format by remember { mutableStateOf(ExportFormat.HTML) }
    var from by remember { mutableStateOf<LocalDate?>(null) }
    var to by remember { mutableStateOf<LocalDate?>(null) }
    var attachments by remember { mutableStateOf(false) }
    var picking by remember { mutableStateOf<String?>(null) }
    var state by remember { mutableStateOf<ExportState>(ExportState.Idle) }
    var job by remember { mutableStateOf<Job?>(null) }
    var pending by remember { mutableStateOf<ExportOptions?>(null) }
    val dateFormat = remember { DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM) }
    val running = state is ExportState.Running
    val title = channel.displayName(me)

    fun write(uri: Uri?) {
        val options = pending
        pending = null
        if (uri == null || options == null) return
        job = scope.launch {
            val progress0 = ExportProgress()
            state = ExportState.Running(progress0)
            try {
                val app = CoveApp.instance
                val zone = ZoneId.systemDefault()
                val deps = ExportDeps(
                    channel = channel,
                    chatName = title,
                    exportedBy = channel.memberNames[me] ?: me,
                    labels = exportLabels(),
                    rtl = AppLanguage.code == "ar" || AppLanguage.code == "fa",
                    lang = AppLanguage.code,
                    zone = zone,
                    locale = Locale.forLanguageTag(AppLanguage.code),
                    now = Instant.now(),
                    fetchPage = { cursor -> app.apiClient.getMessages(channel.id, MAX_PAGE_LIMIT, cursor).getOrThrow() },
                    decrypt = { CryptoManager.decryptMessage(it.channelId, it.ciphertext, it.nonce) },
                    fetchPins = {
                        app.apiClient.getPins(channel.id).getOrDefault(emptyList())
                            .map { it.messageId to ExportPin(channel.memberNames[it.pinnedBy], it.pinnedAt) }
                    },
                    fetchAttachment = { meta -> loadAttachment(channel.id, meta) },
                    parseFileMeta = { runCatching { fileMetaJson.decodeFromString<FileMeta>(it) }.getOrNull() }
                )
                val stats = withContext(Dispatchers.IO) {
                    val stream = context.contentResolver.openOutputStream(uri) ?: error("no stream")
                    BufferedOutputStream(stream).use { out ->
                        runChatExport(options, deps, out) { p -> state = ExportState.Running(p) }
                    }
                }
                state = ExportState.Done(stats)
            } catch (e: CancellationException) {
                withContext(NonCancellable + Dispatchers.IO) { runCatching { DocumentsContract.deleteDocument(context.contentResolver, uri) } }
                state = ExportState.Cancelled
            } catch (e: Exception) {
                android.util.Log.e("Export", "export failed", e)
                withContext(NonCancellable + Dispatchers.IO) { runCatching { DocumentsContract.deleteDocument(context.contentResolver, uri) } }
                state = ExportState.Failed(noKey = false)
            }
        }
    }

    val saveHtml = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("text/html")) { write(it) }
    val saveJson = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("application/json")) { write(it) }
    val saveZip = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("application/zip")) { write(it) }

    fun start() {
        if (CryptoManager.getChannelKey(channel.id) == null) {
            state = ExportState.Failed(noKey = true)
            return
        }
        val options = ExportOptions(format, from, to, attachments)
        pending = options
        val name = ChatExportLogic.fileName(title, options, LocalDate.now())
        when {
            options.includeAttachments -> saveZip.launch(name)
            format == ExportFormat.JSON -> saveJson.launch(name)
            else -> saveHtml.launch(name)
        }
    }

    CoveDialog(
        onDismiss = { job?.cancel(); onDismiss() },
        title = "Export chat",
        size = DialogSize.Md,
        footer = {
            if (running) {
                CoveButton("Cancel export", { job?.cancel() }, variant = ButtonVariant.Secondary, size = ButtonSize.Sm)
            } else {
                CoveButton("Close", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                CoveButton(
                    if (state is ExportState.Idle) "Export" else "Export again", { start() },
                    size = ButtonSize.Sm, enabled = from == null || to == null || !from!!.isAfter(to!!)
                )
            }
        }
    ) {
        Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            Text("Save a copy of this chat as a file. Messages are decrypted on this device; nothing readable ever goes through the server.", color = c.textMuted, style = CoveType.caption)

            Text("Format", color = c.textPrimary, style = CoveType.label, fontWeight = FontWeight.Medium)
            Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                CoveChip("HTML (readable page)", format == ExportFormat.HTML, { if (!running) format = ExportFormat.HTML })
                CoveChip("JSON (for programs)", format == ExportFormat.JSON, { if (!running) format = ExportFormat.JSON })
            }

            Text("Date range", color = c.textPrimary, style = CoveType.label, fontWeight = FontWeight.Medium)
            Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                CoveButton(
                    from?.format(dateFormat) ?: t("From"), { if (!running) picking = "from" },
                    variant = if (from != null) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
                )
                CoveButton(
                    to?.format(dateFormat) ?: t("To"), { if (!running) picking = "to" },
                    variant = if (to != null) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
                )
            }
            Text("Leave both empty to export the whole chat.", color = c.textMuted, style = CoveType.caption)

            CoveSwitchRow(
                "Include attachments", attachments, caption = "Adds photos, files, voice and video messages in a ZIP archive next to the chat.",
                enabled = !running, onChange = { attachments = it }
            )
            if (attachments) {
                Text(
                    "Attachments are limited to 500 MB per export. Larger totals are cut off: the remaining files are listed in the chat but not included.",
                    color = c.textPrimary, style = CoveType.caption
                )
            }

            when (val s = state) {
                is ExportState.Running -> {
                    LinearProgressIndicator(progress = { s.progress.fraction }, modifier = Modifier.fillMaxWidth())
                    val line = when (s.progress.phase) {
                        ExportProgress.Phase.Writing -> t("Writing the file...")
                        ExportProgress.Phase.Attachments -> t("Saving attachments: ${s.progress.stats.attachments} (${formatBytes(s.progress.stats.attachmentBytes)})")
                        else -> t("Reading messages: ${s.progress.stats.messages}")
                    }
                    Text(line, color = c.textMuted, style = CoveType.caption)
                }
                is ExportState.Done -> {
                    Text("Export finished", color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
                    Text(t("Messages: ${s.stats.messages}, attachments: ${s.stats.attachments}"), color = c.textMuted, style = CoveType.caption)
                    if (s.stats.omittedAttachments > 0) {
                        Text(t("Attachments left out (size limit or failed download): ${s.stats.omittedAttachments}"), color = c.textMuted, style = CoveType.caption)
                    }
                }
                ExportState.Cancelled -> Text("Export cancelled. Nothing was saved.", color = c.textMuted, style = CoveType.caption)
                is ExportState.Failed -> Text(
                    if (s.noKey) "This device does not have the key for this chat yet, so it cannot be exported."
                    else "The export failed. Check your connection and try again.",
                    color = MaterialTheme.colorScheme.error, style = CoveType.caption
                )
                ExportState.Idle -> Unit
            }
        }
    }

    picking?.let { which ->
        val current = if (which == "from") from else to
        CoveDatePickerDialog(
            title = if (which == "from") t("From") else t("To"),
            value = current,
            onDismiss = { picking = null },
            onPick = { day -> picking = null; if (which == "from") from = day else to = day },
            onClear = { picking = null; if (which == "from") from = null else to = null },
            min = if (which == "to") from else null,
            max = (if (which == "from") to else null) ?: LocalDate.now()
        )
    }
}

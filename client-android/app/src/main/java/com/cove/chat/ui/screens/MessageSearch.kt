package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.HasKind
import com.cove.chat.data.model.HistoryIndexState
import com.cove.chat.data.model.HistorySource
import com.cove.chat.data.model.IndexedMessage
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.PageResponse
import com.cove.chat.data.model.SCAN_PAGE_SIZE
import com.cove.chat.data.model.SearchFilters
import com.cove.chat.data.model.filterIndexed
import com.cove.chat.data.model.scanHistory
import com.cove.chat.data.local.ClientCache
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import java.time.Instant
import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.withContext

/** What the UI sees of a chat's on-device history index (see data/model/HistoryIndex.kt). */
class HistoryIndexView(
    /** Newest first; fills in while the scan runs. */
    val entries: List<IndexedMessage>,
    val scanning: Boolean,
    /** The start of the chat has been scanned. */
    val complete: Boolean,
    val failed: Boolean
)

/** The real source of a scan: the message history API and channel-key decryption (all on this device). */
private fun historySource(channelId: String): HistorySource = object : HistorySource {
    private val api = CoveApp.instance.apiClient
    override suspend fun fetchPage(cursor: String?): PageResponse<Message> =
        api.getMessages(channelId, SCAN_PAGE_SIZE, cursor).getOrThrow()
    override fun decrypt(message: Message): String = CryptoManager.decryptMessage(message.channelId, message.ciphertext, message.nonce)
}

/**
 * Scans the chat's history while [enabled] (cached entries show at once, only new messages are fetched) and returns
 * the index as it fills in. Bump [run] to scan again, which continues further back when the last run stopped at the
 * page cap.
 */
@Composable
fun rememberHistoryIndex(channelId: String, run: Int, enabled: Boolean = true): HistoryIndexView {
    var state by remember(channelId) { mutableStateOf(HistoryIndexState()) }
    var scanning by remember(channelId) { mutableStateOf(enabled) }
    var failed by remember(channelId) { mutableStateOf(false) }
    LaunchedEffect(channelId, run, enabled) {
        if (!enabled) return@LaunchedEffect
        scanning = true
        failed = false
        val job = currentCoroutineContext()[Job]
        try {
            withContext(Dispatchers.IO) {
                state = scanHistory(
                    historySource(channelId), ClientCache.historyStore(channelId),
                    isCancelled = { job?.isActive == false },
                    onProgress = { state = it }
                )
            }
        } catch (e: kotlinx.coroutines.CancellationException) {
            throw e
        } catch (e: Exception) {
            failed = true
        } finally {
            scanning = false
        }
    }
    return HistoryIndexView(state.entries, scanning, state.complete, failed)
}

private val dateFormat: DateTimeFormatter = DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)
private val dateTimeFormat: DateTimeFormatter = DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)

/** A message time in the user's zone for a list row, or the raw text when it does not parse. */
internal fun formatSentAt(sentAt: String, withTime: Boolean): String = runCatching {
    val z = OffsetDateTime.parse(sentAt).atZoneSameInstant(ZoneId.systemDefault())
    (if (withTime) dateTimeFormat else dateFormat).format(z)
}.getOrDefault(sentAt)

/** A shortened one-line snippet of a message. */
internal fun snippet(text: String, max: Int = 160): String {
    val flat = text.replace(Regex("\\s+"), " ").trim()
    return if (flat.length > max) flat.take(max) + "…" else flat
}

/**
 * The search filter fields: sender, date range and "has link / file / media / voice". The text query lives in the
 * search box above; this only edits the other parts of [filters].
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MessageSearchFilters(channel: Channel?, me: String, nameOf: (String) -> String, filters: SearchFilters, onChange: (SearchFilters) -> Unit) {
    val c = CoveTheme.extendedColors
    var senderMenu by remember { mutableStateOf(false) }
    var picking by remember { mutableStateOf<String?>(null) } // "from" or "to"
    val senders = remember(channel?.members, channel?.memberNames) {
        (channel?.members.orEmpty() + channel?.memberNames?.keys.orEmpty()).distinct().sortedBy { nameOf(it).lowercase() }
    }

    Column(Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 4.dp), verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
        Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), modifier = Modifier.horizontalScroll(rememberScrollState())) {
            Box {
                CoveButton(
                    filters.senderId?.let { nameOf(it) } ?: t("Sender"), { senderMenu = true },
                    variant = if (filters.senderId != null) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
                )
                DropdownMenu(expanded = senderMenu, onDismissRequest = { senderMenu = false }) {
                    DropdownMenuItem(text = { Text("Anyone") }, onClick = { senderMenu = false; onChange(filters.copy(senderId = null)) })
                    senders.forEach { id ->
                        DropdownMenuItem(text = { androidx.compose.material3.Text(nameOf(id)) }, onClick = { senderMenu = false; onChange(filters.copy(senderId = id)) })
                    }
                }
            }
            CoveButton(
                filters.from?.format(dateFormat) ?: t("From"), { picking = "from" },
                variant = if (filters.from != null) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
            )
            CoveButton(
                filters.to?.format(dateFormat) ?: t("To"), { picking = "to" },
                variant = if (filters.to != null) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
            )
        }
        Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), modifier = Modifier.horizontalScroll(rememberScrollState())) {
            HasKind.entries.forEach { k ->
                val label = when (k) { HasKind.Link -> "Link"; HasKind.File -> "File"; HasKind.Media -> "Media"; HasKind.Voice -> "Voice" }
                CoveButton(
                    label, { onChange(filters.copy(has = if (filters.has == k) null else k)) },
                    variant = if (filters.has == k) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm
                )
            }
            if (filters.count > 0) CoveButton("Clear filters", { onChange(SearchFilters(query = filters.query)) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
        }
    }

    picking?.let { which ->
        val current = if (which == "from") filters.from else filters.to
        val state = rememberDatePickerState(initialSelectedDateMillis = current?.atStartOfDay(ZoneOffset.UTC)?.toInstant()?.toEpochMilli())
        DatePickerDialog(
            onDismissRequest = { picking = null },
            confirmButton = {
                CoveButton("OK", {
                    val day = state.selectedDateMillis?.let { Instant.ofEpochMilli(it).atZone(ZoneOffset.UTC).toLocalDate() }
                    picking = null
                    onChange(if (which == "from") filters.copy(from = day) else filters.copy(to = day))
                }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            },
            dismissButton = {
                Row {
                    if (current != null) CoveButton("Clear", {
                        picking = null
                        onChange(if (which == "from") filters.copy(from = null) else filters.copy(to = null))
                    }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                    CoveButton("Cancel", { picking = null }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                }
            }
        ) { DatePicker(state = state) }
    }
}

/**
 * Results of the in-chat search over the on-device history index: the text query combined with the filters, newest
 * first. Tapping a result calls [onJump] with the message id (the chat loads older pages until it is there).
 */
@Composable
fun MessageSearchResults(
    channelId: String,
    filters: SearchFilters,
    nameOf: (String) -> String,
    onJump: (String) -> Unit,
    modifier: Modifier = Modifier
) {
    val c = CoveTheme.extendedColors
    var run by remember { mutableStateOf(0) }
    val index = rememberHistoryIndex(channelId, run)
    val results = remember(index.entries, filters) { if (filters.isActive) filterIndexed(index.entries, filters) else emptyList() }
    var limit by remember(filters) { mutableStateOf(100) }

    LazyColumn(modifier.background(c.card), verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
        if (!filters.isActive) {
            item { Text("Type a word or pick a filter to search this chat.", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.padding(12.dp)) }
        } else {
            item {
                Row(Modifier.padding(horizontal = 12.dp, vertical = 6.dp)) {
                    Text(t("Results") + " " + results.size, color = c.textMuted, fontSize = CoveType.caption.fontSize)
                    if (index.scanning) Text("  " + t("Searching…"), color = c.textMuted, fontSize = CoveType.caption.fontSize)
                }
            }
            if (!index.scanning && results.isEmpty()) item { Text("No messages match.", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.padding(horizontal = 12.dp)) }
            items(results.take(limit), key = { it.id }) { m ->
                Column(
                    Modifier.fillMaxWidth().padding(horizontal = 8.dp).clip(CoveShapes.md).background(c.popover).clickable { onJump(m.id) }.padding(Spacing.md)
                ) {
                    Row {
                        androidx.compose.material3.Text(nameOf(m.senderId), color = c.textPrimary, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, fontSize = CoveType.label.fontSize, modifier = Modifier.weight(1f, fill = false))
                        androidx.compose.material3.Text("  ·  " + formatSentAt(m.sentAt, true), color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1)
                    }
                    val body = snippet(m.text)
                    androidx.compose.material3.Text(
                        body.ifEmpty { t(HasKind.entries.firstOrNull { m.has(it) }?.let { kindLabel(it) } ?: "File") },
                        color = c.textPrimary, fontSize = CoveType.label.fontSize, maxLines = 2, overflow = TextOverflow.Ellipsis
                    )
                }
            }
            if (results.size > limit) item { CoveButton("Load more", { limit += 100 }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm) }
            if (!index.scanning && !index.complete && !index.failed) item {
                CoveButton("Search older messages", { run++ }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            }
        }
    }
}

private fun kindLabel(k: HasKind) = when (k) { HasKind.Link -> "Link"; HasKind.File -> "File"; HasKind.Media -> "Media"; HasKind.Voice -> "Voice" }

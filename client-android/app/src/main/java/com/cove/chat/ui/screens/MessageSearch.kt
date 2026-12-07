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
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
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
import com.cove.chat.ui.components.CoveDatePickerDialog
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


internal fun kindLabel(k: HasKind) = when (k) { HasKind.Link -> "Link"; HasKind.File -> "File"; HasKind.Media -> "Media"; HasKind.Voice -> "Voice" }

package com.cove.chat.ui.screens

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.MaterialTheme
import androidx.compose.ui.platform.LocalUriHandler
import com.cove.chat.data.model.filterLinkRows
import com.cove.chat.data.model.linkRows
import androidx.compose.foundation.layout.padding

import androidx.compose.foundation.layout.RowScope
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.Alignment
import androidx.compose.ui.unit.sp
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp

import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.ChannelFile
import com.cove.chat.data.model.ChannelFileFilter
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.fileMeta
import com.cove.chat.data.model.matchesFileSearch
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** A file of the channel with the name read from its (client-side decrypted) message. */
private class FileRow(val file: ChannelFile, val meta: FileMeta?) {
    val name: String get() = meta?.name?.takeIf { it.isNotBlank() } ?: ""
    val mime: String get() = meta?.mime ?: file.mime
    val isMedia: Boolean get() = mime.startsWith("image/") || mime.startsWith("video/")
    /** A GIF or other animated image, told by its type or the sender's flag. */
    val animated: Boolean get() = meta?.asDocument != true && (meta?.gif == true || com.cove.chat.emoji.GifLogic.isAnimatedMime(mime))
}

/**
 * The channel's Files tab: filter chips (All, Media, Audio, Documents), a media grid, a document list, a search box
 * that filters the loaded items by name, and "Load more". Names and thumbnails are decrypted here from the message
 * each file belongs to; tapping an item opens it with the same bubble the chat uses.
 *
 * The Links chip lists every web link shared in the chat, found by scanning the decrypted history on this device
 * (see HistoryIndex.kt; the server cannot read messages). [onJump] scrolls the chat to a link's message.
 */
@Composable
fun ChannelFilesDialog(channel: Channel, onDismiss: () -> Unit, onJump: ((String) -> Unit)? = null) {
    val c = CoveTheme.extendedColors
    val api = CoveApp.instance.apiClient
    val scope = rememberCoroutineScope()
    val rows = remember { mutableStateListOf<FileRow>() }
    var filter by remember { mutableStateOf(ChannelFileFilter.All) }
    var query by remember { mutableStateOf("") }
    var cursor by remember { mutableStateOf<String?>(null) }
    var loading by remember { mutableStateOf(true) }
    var failed by remember { mutableStateOf(false) }
    var opened by remember { mutableStateOf<FileRow?>(null) }
    var links by remember { mutableStateOf(false) }
    var linkRun by remember { mutableStateOf(0) }
    val index = rememberHistoryIndex(channel.id, linkRun, enabled = links)
    val linkList = remember(index.entries, query) { filterLinkRows(linkRows(index.entries), query) }
    val uriHandler = LocalUriHandler.current

    fun load(reset: Boolean) {
        scope.launch {
            loading = true
            failed = false
            val from = if (reset) null else cursor
            api.getChannelFiles(channel.id, filter.kind, from).fold(
                onSuccess = { page ->
                    val decoded = withContext(Dispatchers.Default) { page.items.map { FileRow(it, runCatching { it.toMessage().fileMeta() }.getOrNull()) } }
                    if (reset) rows.clear()
                    rows.addAll(decoded)
                    cursor = page.nextCursor?.takeIf { it.isNotEmpty() }
                },
                onFailure = { failed = true }
            )
            loading = false
        }
    }
    LaunchedEffect(filter) { load(reset = true) }

    val shown = rows.filter { matchesFileSearch(it.name, null, query) && filter.keeps(it.animated) }
    val media = shown.filter { it.isMedia }
    val documents = shown.filter { !it.isMedia }

    CoveDialog(onDismiss, title = "Files") {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), modifier = Modifier.horizontalScroll(rememberScrollState())) {
                ChannelFileFilter.entries.forEach { f ->
                    CoveButton(f.label, { links = false; filter = f }, variant = if (!links && filter == f) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm)
                }
                CoveButton("Links", { links = true }, variant = if (links) ButtonVariant.Default else ButtonVariant.Secondary, size = ButtonSize.Sm)
            }
            CoveTextField(query, { query = it }, placeholder = if (links) "Search links" else "Search by name")
            LazyColumn(Modifier.heightIn(max = 420.dp), verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                if (links) {
                    items(linkList, key = { it.message.id + it.url }) { r ->
                        Column(
                            Modifier.fillMaxWidth().clip(CoveShapes.md).background(c.popover).padding(Spacing.md),
                            verticalArrangement = Arrangement.spacedBy(2.dp)
                        ) {
                            Column(Modifier.fillMaxWidth().clickable { runCatching { uriHandler.openUri(r.url) } }) {
                                androidx.compose.material3.Text(r.domain, color = c.textPrimary, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                androidx.compose.material3.Text(r.url, color = MaterialTheme.colorScheme.primary, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            }
                            androidx.compose.material3.Text(
                                (channel.memberNames[r.message.senderId] ?: r.message.senderId) + "  ·  " + formatSentAt(r.message.sentAt, false),
                                color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis
                            )
                            snippet(r.message.text).takeIf { it.isNotEmpty() }?.let {
                                androidx.compose.material3.Text(it, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 2, overflow = TextOverflow.Ellipsis)
                            }
                            if (onJump != null) CoveButton("Jump to message", { onJump(r.message.id) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                        }
                    }
                    if (index.scanning) item { Text("Scanning messages…", color = c.textMuted, fontSize = CoveType.label.fontSize) }
                    if (index.failed) item { Text("Couldn't load the files.", color = c.textMuted, fontSize = CoveType.label.fontSize) }
                    if (!index.scanning && !index.failed && linkList.isEmpty()) item { Text("No links shared in this chat yet.", color = c.textMuted, fontSize = CoveType.label.fontSize) }
                    if (!index.scanning && !index.complete && !index.failed) item {
                        CoveButton("Scan older messages", { linkRun++ }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                    }
                } else {
                items(media.chunked(3)) { chunk ->
                    Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                        chunk.forEach { r -> Box(Modifier.weight(1f)) { MediaTile(channel.id, r) { opened = r } } }
                        repeat(3 - chunk.size) { Box(Modifier.weight(1f)) {} }
                    }
                }
                items(documents) { r ->
                    Column(
                        Modifier.fillMaxWidth().clip(CoveShapes.md).background(c.popover).clickable { opened = r }.padding(Spacing.md)
                    ) {
                        Text(r.name.ifBlank { "Unnamed file" }, color = c.textPrimary, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text(formatFileSize(r.file.size), color = c.textMuted, fontSize = CoveType.caption.fontSize)
                    }
                }
                if (!loading && shown.isEmpty() && !failed) item { Text("No files here yet.", color = c.textMuted, fontSize = CoveType.label.fontSize) }
                if (failed) item { Text("Couldn't load the files.", color = c.textMuted, fontSize = CoveType.label.fontSize) }
                if (cursor != null) item {
                    CoveButton("Load more", { load(reset = false) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, loading = loading)
                }
                }
            }
        }
    }

    opened?.let { r ->
        CoveDialog({ opened = null }, title = r.name.ifBlank { "Unnamed file" }) {
            Column(Modifier.padding(16.dp)) {
                val meta = r.meta
                if (meta != null) {
                    when {
                        r.file.messageType == "voice" -> VoiceBubble(channel.id, meta, 0, r.name)
                        r.file.messageType == "video" || meta.mime.startsWith("video/") -> VideoBubble(channel.id, meta, 0)
                        isInlineAudio(meta.mime) && meta.asDocument != true -> VoiceBubble(channel.id, meta, 0, meta.name)
                        else -> FileBubble(channel.id, meta, 0)
                    }
                } else {
                    Text("Couldn't load the files.", color = c.textMuted)
                }
            }
        }
    }
}

@Composable
private fun MediaTile(channelId: String, row: FileRow, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    val thumb by produceState<androidx.compose.ui.graphics.ImageBitmap?>(null, row.file.id) {
        value = withContext(Dispatchers.Default) {
            row.meta?.let { m -> decryptPreview(channelId, m) }?.let { BitmapFactory.decodeByteArray(it, 0, it.size)?.asImageBitmap() }
        }
    }
    Box(Modifier.fillMaxWidth().aspectRatio(1f).clip(CoveShapes.md).background(c.popover).clickable(onClick = onClick), contentAlignment = Alignment.Center) {
        thumb?.let { Image(it, row.name, Modifier.fillMaxWidth().aspectRatio(1f), contentScale = ContentScale.Crop) }
            ?: Text(row.name.ifBlank { "…" }, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(4.dp))
        if (row.animated) Text("GIF", color = androidx.compose.ui.graphics.Color.White, fontSize = 10.sp, fontWeight = FontWeight.Bold,
            modifier = Modifier.align(Alignment.TopStart).padding(4.dp).clip(RoundedCornerShape(4.dp))
                .background(androidx.compose.ui.graphics.Color.Black.copy(alpha = 0.55f)).padding(horizontal = 5.dp, vertical = 2.dp))
    }
}

private fun formatFileSize(bytes: Long): String =
    if (bytes >= 1 shl 20) "%.1f MB".format(bytes / (1024.0 * 1024.0)) else "${maxOf(1L, bytes / 1024)} KB"

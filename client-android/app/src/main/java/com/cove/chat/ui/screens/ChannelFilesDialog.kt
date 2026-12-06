package com.cove.chat.ui.screens

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.outlined.ChatBubbleOutline
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material.icons.outlined.FolderZip
import androidx.compose.material.icons.outlined.Image
import androidx.compose.material.icons.outlined.InsertDriveFile
import androidx.compose.material.icons.outlined.MusicNote
import androidx.compose.material.icons.outlined.Videocam
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.referentialEqualityPolicy
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.UriHandler
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.ChannelFile
import com.cove.chat.data.model.FileIconKind
import com.cove.chat.data.model.FileMeta
import com.cove.chat.data.model.IndexedMessage
import com.cove.chat.data.model.LinkRow
import com.cove.chat.data.model.SharedTab
import com.cove.chat.data.model.fileIconKind
import com.cove.chat.data.model.fileMeta
import com.cove.chat.data.model.fileSubtitle
import com.cove.chat.data.model.filterLinkRows
import com.cove.chat.data.model.formatDuration
import com.cove.chat.data.model.groupByMonth
import com.cove.chat.data.model.linkInitial
import com.cove.chat.data.model.linkRows
import com.cove.chat.data.model.linkTitle
import com.cove.chat.data.model.matchesFileSearch
import com.cove.chat.data.model.monthLabel
import com.cove.chat.data.remote.ApiClient
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.time.YearMonth
import java.util.Locale

/** A file of the channel with the name read from its (client-side decrypted) message. */
internal class SharedFileRow(val file: ChannelFile, val meta: FileMeta?) {
    val name: String get() = meta?.name?.takeIf { it.isNotBlank() } ?: ""
    val mime: String get() = meta?.mime ?: file.mime
    val isMedia: Boolean get() = mime.startsWith("image/") || mime.startsWith("video/")
    val isVideo: Boolean get() = mime.startsWith("video/")
    val sentAt: String get() = file.messageSentAt
    val duration: Int? get() = meta?.duration
    /** A GIF or other animated image, told by its type or the sender's flag. */
    val animated: Boolean get() = meta?.asDocument != true && (meta?.gif == true || com.cove.chat.emoji.GifLogic.isAnimatedMime(mime))
}

/** Below this many items on the open tab the next page is fetched by itself (a tab can be empty while the page holds only other kinds). */
private const val AUTO_LOAD_BELOW = 18

/**
 * State of the shared files panel of one chat: the open tab, the search text, the loaded files (decrypted here from the
 * message each belongs to) and the links found in the on-device history index (the server cannot read messages).
 */
@Stable
internal class SharedFilesState(val channel: Channel, private val scope: CoroutineScope, private val api: ApiClient) {
    val rows = mutableStateListOf<SharedFileRow>()
    var tab by mutableStateOf(SharedTab.Media)
    var query by mutableStateOf("")
    var cursor by mutableStateOf<String?>(null)
    var loading by mutableStateOf(true)
    var failed by mutableStateOf(false)
    var opened by mutableStateOf<SharedFileRow?>(null)
    /** Bumped by "Scan older messages". */
    var linkRun by mutableStateOf(0)
    var onJump: ((String) -> Unit)? = null

    var linkEntries by mutableStateOf<List<IndexedMessage>>(emptyList(), referentialEqualityPolicy())
    var linkScanning by mutableStateOf(false)
    var linkComplete by mutableStateOf(false)
    var linkFailed by mutableStateOf(false)

    private var generation = 0

    val shown: List<SharedFileRow> by derivedStateOf {
        rows.filter { matchesFileSearch(it.name, null, query) && tab.keeps(it.isMedia, it.animated) }
    }
    val groups by derivedStateOf { groupByMonth(shown, { it.sentAt }) }
    val links: List<LinkRow> by derivedStateOf { filterLinkRows(linkRows(linkEntries), query) }
    val linkGroups by derivedStateOf { groupByMonth(links, { it.message.sentAt }) }

    fun load(reset: Boolean) {
        if (!tab.loadsFiles) return
        val gen = if (reset) ++generation else generation
        val kind = tab.kind
        val from = if (reset) null else cursor
        if (reset) { rows.clear(); cursor = null }
        loading = true
        failed = false
        scope.launch {
            api.getChannelFiles(channel.id, kind, from).fold(
                onSuccess = { page ->
                    val decoded = withContext(Dispatchers.Default) { page.items.map { SharedFileRow(it, runCatching { it.toMessage().fileMeta() }.getOrNull()) } }
                    if (gen == generation) {
                        rows.addAll(decoded)
                        cursor = page.nextCursor?.takeIf { it.isNotEmpty() }
                    }
                },
                onFailure = { if (gen == generation) failed = true }
            )
            if (gen == generation) loading = false
        }
    }
}

/** Creates the state of the panel for [channel] and runs its loading; [onJump] scrolls the chat to a link's message. */
@Composable
internal fun rememberSharedFiles(channel: Channel, onJump: ((String) -> Unit)?): SharedFilesState {
    val scope = rememberCoroutineScope()
    val api = CoveApp.instance.apiClient
    val sf = remember(channel.id) { SharedFilesState(channel, scope, api) }
    sf.onJump = onJump
    LaunchedEffect(sf.tab) { sf.load(reset = true) }
    LaunchedEffect(sf.tab, sf.shown.size, sf.cursor, sf.loading, sf.failed) {
        if (sf.tab.loadsFiles && !sf.loading && !sf.failed && sf.cursor != null && sf.shown.size < AUTO_LOAD_BELOW) sf.load(reset = false)
    }
    val index = rememberHistoryIndex(channel.id, sf.linkRun, enabled = sf.tab == SharedTab.Links)
    SideEffect {
        sf.linkEntries = index.entries
        sf.linkScanning = index.scanning
        sf.linkComplete = index.complete
        sf.linkFailed = index.failed
    }
    return sf
}

/** The segmented control: Media, Files, Links, GIFs. */
@Composable
internal fun SharedTabsBar(selected: SharedTab, onSelect: (SharedTab) -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    Row(
        modifier.fillMaxWidth().clip(CoveShapes.md).background(c.card).padding(3.dp),
        horizontalArrangement = Arrangement.spacedBy(2.dp)
    ) {
        SharedTab.entries.forEach { t ->
            val on = t == selected
            Box(
                Modifier.weight(1f).clip(RoundedCornerShape(8.dp)).background(if (on) primary else Color.Transparent)
                    .clickable { onSelect(t) }.padding(vertical = 8.dp),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    t.label, color = if (on) MaterialTheme.colorScheme.onPrimary else c.textMuted, fontSize = 13.sp,
                    fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis
                )
            }
        }
    }
}

@Composable
private fun MonthHeader(month: YearMonth?, upper: Boolean) {
    if (month == null) return
    SectionLabel(monthLabel(month, Locale.forLanguageTag(AppLanguage.code)), upper = upper)
}

/** The search box and the tab's content as lazy items; the host puts [SharedTabsBar] above (or in an item before) this. */
internal fun LazyListScope.sharedFilesItems(sf: SharedFilesState) {
    item(key = "shared-search") {
        CoveTextField(
            sf.query, { sf.query = it }, Modifier.padding(top = 12.dp),
            placeholder = if (sf.tab == SharedTab.Links) "Search links" else "Search by name"
        )
    }
    when (sf.tab) {
        SharedTab.Links -> linkItems(sf)
        SharedTab.Files -> fileItems(sf)
        else -> mediaItems(sf)
    }
}

private fun LazyListScope.mediaItems(sf: SharedFilesState) {
    sf.groups.forEach { g ->
        item(key = "mh-${g.month}") { MonthHeader(g.month, upper = false) }
        items(g.items.chunked(3), key = { chunk -> "m-" + chunk.first().file.id }) { chunk ->
            Row(Modifier.fillMaxWidth().padding(bottom = 2.dp), horizontalArrangement = Arrangement.spacedBy(2.dp)) {
                chunk.forEach { r -> Box(Modifier.weight(1f)) { MediaTile(sf.channel.id, r) { sf.opened = r } } }
                repeat(3 - chunk.size) { Box(Modifier.weight(1f)) {} }
            }
        }
    }
    filesFooter(sf)
}

private fun LazyListScope.fileItems(sf: SharedFilesState) {
    sf.groups.forEach { g ->
        item(key = "fg-${g.month}") {
            Column(Modifier.fillMaxWidth()) {
                MonthHeader(g.month, upper = true)
                InsetGroup {
                    g.items.forEachIndexed { i, r ->
                        if (i > 0) InsetDivider(startIndent = 68.dp)
                        FileListRow(r) { sf.opened = r }
                    }
                }
            }
        }
    }
    filesFooter(sf)
}

private fun LazyListScope.filesFooter(sf: SharedFilesState) {
    item(key = "shared-footer") {
        val c = CoveTheme.extendedColors
        Column(Modifier.fillMaxWidth().padding(top = 12.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            if (!sf.loading && sf.shown.isEmpty() && !sf.failed) Text("No files here yet.", color = c.textMuted, fontSize = CoveType.label.fontSize)
            if (sf.failed) Text("Couldn't load the files.", color = c.textMuted, fontSize = CoveType.label.fontSize)
            if (sf.cursor != null) CoveButton("Load more", { sf.load(reset = false) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, loading = sf.loading)
        }
    }
}

private fun LazyListScope.linkItems(sf: SharedFilesState) {
    sf.linkGroups.forEach { g ->
        item(key = "lg-${g.month}") {
            val uriHandler = LocalUriHandler.current
            Column(Modifier.fillMaxWidth()) {
                MonthHeader(g.month, upper = true)
                InsetGroup {
                    g.items.forEachIndexed { i, r ->
                        if (i > 0) InsetDivider(startIndent = 68.dp)
                        LinkListRow(r, uriHandler, sf.onJump)
                    }
                }
            }
        }
    }
    item(key = "link-footer") {
        val c = CoveTheme.extendedColors
        Column(Modifier.fillMaxWidth().padding(top = 12.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            if (sf.linkScanning) Text("Scanning messages…", color = c.textMuted, fontSize = CoveType.label.fontSize)
            if (sf.linkFailed) Text("Couldn't load the files.", color = c.textMuted, fontSize = CoveType.label.fontSize)
            if (!sf.linkScanning && !sf.linkFailed && sf.links.isEmpty()) Text("No links shared in this chat yet.", color = c.textMuted, fontSize = CoveType.label.fontSize)
            if (!sf.linkScanning && !sf.linkComplete && !sf.linkFailed) {
                CoveButton("Scan older messages", { sf.linkRun++ }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            }
        }
    }
}

/** A rounded square tile with an icon or letter, tinted with [tint] at low alpha. */
@Composable
private fun RowTile(tint: Color, content: @Composable () -> Unit) {
    Box(Modifier.size(40.dp).clip(RoundedCornerShape(10.dp)).background(tint.copy(alpha = 0.14f)), contentAlignment = Alignment.Center) { content() }
}

@Composable
private fun FileListRow(r: SharedFileRow, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    val kind = fileIconKind(r.mime, r.name)
    val (icon, tint) = iconAndTint(kind)
    Row(
        Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        RowTile(tint) { Icon(icon, null, tint = tint, modifier = Modifier.size(22.dp)) }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(r.name.ifBlank { "Unnamed file" }, color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(fileSubtitle(r.file.size, formatSentAt(r.sentAt, false)), color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

@Composable
private fun iconAndTint(kind: FileIconKind): Pair<ImageVector, Color> {
    val c = CoveTheme.extendedColors
    return when (kind) {
        FileIconKind.Document -> Icons.Outlined.Description to MaterialTheme.colorScheme.primary
        FileIconKind.Archive -> Icons.Outlined.FolderZip to c.warning
        FileIconKind.Audio -> Icons.Outlined.MusicNote to c.success
        FileIconKind.Video -> Icons.Outlined.Videocam to c.statusDnd
        FileIconKind.Image -> Icons.Outlined.Image to c.statusIdle
        FileIconKind.Generic -> Icons.Outlined.InsertDriveFile to c.textMuted
    }
}

@Composable
private fun LinkListRow(r: LinkRow, uriHandler: UriHandler, onJump: ((String) -> Unit)?) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    Row(
        Modifier.fillMaxWidth().clickable { runCatching { uriHandler.openUri(r.url) } }.padding(start = 16.dp, end = if (onJump != null) 4.dp else 16.dp, top = 10.dp, bottom = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        // A letter tile, not the site's real icon: fetching favicons would show the user's IP address to the site.
        RowTile(primary) { Text(linkInitial(r.domain), color = primary, fontSize = 18.sp, fontWeight = FontWeight.Bold) }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(linkTitle(r.message.text, r.url, r.domain), color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(r.domain, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        if (onJump != null) CoveIconButton(Icons.Outlined.ChatBubbleOutline, "Jump to message", { onJump(r.message.id) }, size = 40.dp, iconSize = 18.dp)
    }
}

@Composable
private fun MediaTile(channelId: String, row: SharedFileRow, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    val thumb by produceState<ImageBitmap?>(null, row.file.id) {
        value = withContext(Dispatchers.Default) {
            row.meta?.let { m -> decryptPreview(channelId, m) }?.let { BitmapFactory.decodeByteArray(it, 0, it.size)?.asImageBitmap() }
        }
    }
    Box(Modifier.fillMaxWidth().aspectRatio(1f).background(c.popover).clickable(onClick = onClick), contentAlignment = Alignment.Center) {
        thumb?.let { Image(it, row.name, Modifier.fillMaxWidth().aspectRatio(1f), contentScale = ContentScale.Crop) }
            ?: Text(row.name.ifBlank { "…" }, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(4.dp))
        if (row.animated) Text("GIF", color = Color.White, fontSize = 10.sp, fontWeight = FontWeight.Bold,
            modifier = Modifier.align(Alignment.TopStart).padding(4.dp).clip(RoundedCornerShape(4.dp))
                .background(Color.Black.copy(alpha = 0.55f)).padding(horizontal = 5.dp, vertical = 2.dp))
        if (row.isVideo) {
            Box(Modifier.size(28.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.55f)), contentAlignment = Alignment.Center) {
                Icon(Icons.Filled.PlayArrow, null, tint = Color.White, modifier = Modifier.size(18.dp))
            }
            row.duration?.let { d ->
                Text(formatDuration(d), color = Color.White, fontSize = 10.sp, fontWeight = FontWeight.Medium,
                    modifier = Modifier.align(Alignment.BottomStart).padding(4.dp).clip(RoundedCornerShape(4.dp))
                        .background(Color.Black.copy(alpha = 0.55f)).padding(horizontal = 5.dp, vertical = 2.dp))
            }
        }
    }
}

/** The dialog that opens a tapped file with the same bubble the chat uses. */
@Composable
internal fun SharedFileOpened(sf: SharedFilesState) {
    val c = CoveTheme.extendedColors
    sf.opened?.let { r ->
        CoveDialog({ sf.opened = null }, title = r.name.ifBlank { "Unnamed file" }) {
            Column(Modifier.padding(16.dp)) {
                val meta = r.meta
                if (meta != null) {
                    when {
                        r.file.messageType == "voice" -> VoiceBubble(sf.channel.id, meta, 0, r.name)
                        r.file.messageType == "video" || meta.mime.startsWith("video/") -> VideoBubble(sf.channel.id, meta, 0)
                        isInlineAudio(meta.mime) && meta.asDocument != true -> VoiceBubble(sf.channel.id, meta, 0, meta.name)
                        else -> FileBubble(sf.channel.id, meta, 0)
                    }
                } else {
                    Text("Couldn't load the files.", color = c.textMuted)
                }
            }
        }
    }
}

/**
 * The channel's shared files panel in a dialog: a segmented control (Media, Files, Links, GIFs), a search box and the
 * tab's content (see [sharedFilesItems]). [onJump] scrolls the chat to a link's message.
 */
@Composable
fun ChannelFilesDialog(channel: Channel, onDismiss: () -> Unit, onJump: ((String) -> Unit)? = null) {
    val sf = rememberSharedFiles(channel, onJump)
    CoveDialog(onDismiss, title = "Files") {
        Column(Modifier.padding(16.dp)) {
            SharedTabsBar(sf.tab, { sf.tab = it })
            LazyColumn(Modifier.heightIn(max = 460.dp)) { sharedFilesItems(sf) }
        }
    }
    SharedFileOpened(sf)
}

package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.automirrored.outlined.List
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.ChatBubbleOutline
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material.icons.outlined.FilterList
import androidx.compose.material.icons.outlined.KeyboardArrowDown
import androidx.compose.material.icons.outlined.KeyboardArrowUp
import androidx.compose.material.icons.outlined.Search
import androidx.compose.material3.CircularProgressIndicator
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
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.HasKind
import com.cove.chat.data.model.IndexedMessage
import com.cove.chat.data.model.SearchFilters
import com.cove.chat.data.model.SearchNavLogic
import com.cove.chat.ui.components.BadgeBox
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.CoveDatePickerDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.components.ltr
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import com.cove.chat.ui.theme.ThemeSettings

/*
 * In-chat search in the style of Telegram: the top bar turns into a slim search field with one filter icon, a thin
 * navigator under it jumps between the hits ("3 of 12") and highlights the one in the chat, and the hits can also be
 * shown as a compact list. Sender, dates and the media type live behind the filter icon in a sheet.
 */

private val dateFormat: java.time.format.DateTimeFormatter = java.time.format.DateTimeFormatter.ofLocalizedDate(java.time.format.FormatStyle.MEDIUM)

private val searchTextStyle = TextStyle(
    fontSize = 15.sp, lineHeight = 20.sp,
    lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.None)
)

/** The chat's top bar while searching: close, a slim field with a clear button, and the filter icon (with a count). */
@Composable
fun ChatSearchTopBar(filters: SearchFilters, onQuery: (String) -> Unit, onFilters: () -> Unit, onClose: () -> Unit) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    val focus = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    LaunchedEffect(Unit) { focus.requestFocus() }
    Row(Modifier.fillMaxWidth().height(56.dp).padding(end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        CoveIconButton(Icons.AutoMirrored.Outlined.ArrowBack, "Close search", onClose, size = 48.dp, iconSize = 24.dp)
        Row(
            Modifier.weight(1f).height(40.dp).clip(CircleShape).background(if (ThemeSettings.dark) c.popover else c.card).border(1.dp, com.cove.chat.ui.components.FieldStyle.rest(c), CircleShape).padding(start = 12.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Outlined.Search, null, tint = c.textMuted, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(8.dp))
            Box(Modifier.weight(1f), contentAlignment = Alignment.CenterStart) {
                if (filters.query.isEmpty()) {
                    Text("Search...", color = c.textMuted, style = searchTextStyle, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                BasicTextField(
                    value = filters.query, onValueChange = onQuery, singleLine = true,
                    textStyle = searchTextStyle.copy(color = c.textPrimary),
                    cursorBrush = SolidColor(primary),
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                    keyboardActions = KeyboardActions(onSearch = { focusManager.clearFocus() }),
                    modifier = Modifier.fillMaxWidth().focusRequester(focus)
                )
            }
            if (filters.query.isNotEmpty()) {
                Box(
                    Modifier.size(32.dp).clip(CircleShape).clickable { onQuery("") },
                    contentAlignment = Alignment.Center
                ) {
                    Box(Modifier.size(20.dp).clip(CircleShape).background(c.textMuted.copy(alpha = 0.35f)), contentAlignment = Alignment.Center) {
                        Icon(Icons.Outlined.Close, t("Clear"), tint = c.card, modifier = Modifier.size(14.dp))
                    }
                }
            }
        }
        Box(contentAlignment = Alignment.Center) {
            CoveIconButton(
                Icons.Outlined.FilterList, "Filters", onFilters, size = 48.dp, iconSize = 24.dp,
                tint = if (filters.count > 0) primary else androidx.compose.ui.graphics.Color.Unspecified
            )
            if (filters.count > 0) BadgeBox(
                filters.count.toString(), primary, MaterialTheme.colorScheme.onPrimary,
                Modifier.align(Alignment.TopEnd).padding(top = 6.dp, end = 4.dp)
            )
        }
    }
}

/**
 * The slim bar under the search field: the position ("3 of 12", the newest hit is 1), a spinner while the history is
 * still scanned, and the list toggle with the up (older) and down (newer) arrows. Before anything is typed it shows a
 * one-line hint; with no hit, "No results".
 */
@Composable
fun ChatSearchNavigator(
    filters: SearchFilters, total: Int, position: Int, scanning: Boolean, listOpen: Boolean,
    onOlder: () -> Unit, onNewer: () -> Unit, onToggleList: () -> Unit
) {
    val c = CoveTheme.extendedColors
    val status = SearchNavLogic.status(filters.isActive, total, scanning)
    Column(Modifier.fillMaxWidth().background(c.chatCanvas)) {
        Row(Modifier.fillMaxWidth().height(48.dp).padding(start = 16.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically) {
                when (status) {
                    SearchNavLogic.Status.Idle -> Text(
                        "Type a word or pick a filter to search this chat.", color = c.textMuted, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis
                    )
                    SearchNavLogic.Status.Searching -> {
                        CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(10.dp))
                        Text("Searching…", color = c.textMuted, fontSize = 14.sp, maxLines = 1)
                    }
                    SearchNavLogic.Status.Empty -> Text("No results", color = c.textMuted, fontSize = 14.sp, maxLines = 1)
                    SearchNavLogic.Status.Results -> {
                        Text(t(SearchNavLogic.label(position, total)), color = c.textPrimary, fontSize = 14.sp, fontWeight = FontWeight.Medium, maxLines = 1)
                        if (scanning) {
                            Spacer(Modifier.width(10.dp))
                            CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(14.dp))
                        }
                    }
                }
            }
            if (status == SearchNavLogic.Status.Results || status == SearchNavLogic.Status.Searching || status == SearchNavLogic.Status.Empty) {
                CoveIconButton(
                    if (listOpen) Icons.Outlined.ChatBubbleOutline else Icons.AutoMirrored.Outlined.List,
                    if (listOpen) "Show in chat" else "Show results as a list", onToggleList,
                    size = 48.dp, iconSize = 22.dp, enabled = total > 0 || listOpen
                )
                CoveIconButton(Icons.Outlined.KeyboardArrowUp, "Previous result", onOlder, size = 48.dp, iconSize = 26.dp, enabled = !listOpen && SearchNavLogic.canGoOlder(position, total))
                CoveIconButton(Icons.Outlined.KeyboardArrowDown, "Next result", onNewer, size = 48.dp, iconSize = 26.dp, enabled = !listOpen && SearchNavLogic.canGoNewer(position, total))
            }
        }
        com.cove.chat.ui.components.SectionDivider()
    }
}

/**
 * The hits as compact rows (avatar, name and date on one line, one line of text): the row of the current hit is washed
 * edge to edge, a tap picks it ([onPick] gets its index). Clean loading and empty states when there is nothing to list.
 */
@Composable
fun ChatSearchResultList(
    results: List<IndexedMessage>, current: Int, filters: SearchFilters, scanning: Boolean, complete: Boolean, failed: Boolean,
    nameOf: (String) -> String, avatarOf: (String) -> String?, onPick: (Int) -> Unit, onScanOlder: () -> Unit, modifier: Modifier = Modifier
) {
    val c = CoveTheme.extendedColors
    var limit by remember(filters) { mutableStateOf(100) }
    Box(modifier.background(c.chatCanvas)) {
        when {
            !filters.isActive -> CenteredNote(Icons.Outlined.Search, "Type a word or pick a filter to search this chat.")
            results.isEmpty() && scanning -> Column(Modifier.align(Alignment.Center), horizontalAlignment = Alignment.CenterHorizontally) {
                CircularProgressIndicator(strokeWidth = 2.5.dp, modifier = Modifier.size(28.dp))
                Spacer(Modifier.height(12.dp))
                Text("Searching…", color = c.textMuted, fontSize = 14.sp)
            }
            results.isEmpty() -> CenteredNote(Icons.Outlined.Search, "No messages match.")
            else -> LazyColumn(Modifier.fillMaxSize()) {
                items(results.take(limit).size, key = { results[it].id }) { i ->
                    val m = results[i]
                    Row(
                        Modifier.fillMaxWidth().heightIn(min = 56.dp)
                            .background(if (i == current) c.accent else androidx.compose.ui.graphics.Color.Transparent)
                            .clickable { onPick(i) }.padding(horizontal = 16.dp, vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        UserAvatar(m.senderId, size = 36.dp, avatarId = avatarOf(m.senderId))
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                androidx.compose.material3.Text(
                                    nameOf(m.senderId), color = c.textPrimary, fontWeight = FontWeight.SemiBold, fontSize = 14.sp,
                                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f)
                                )
                                Spacer(Modifier.width(8.dp))
                                androidx.compose.material3.Text(ltr(formatSentAt(m.sentAt, true)), color = c.textMuted, fontSize = 11.sp, maxLines = 1)
                            }
                            androidx.compose.material3.Text(
                                snippet(m.text, 120).ifEmpty { t(HasKind.entries.firstOrNull { m.has(it) }?.let { kindLabel(it) } ?: "File") },
                                color = c.textMuted, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis
                            )
                        }
                    }
                    Box(Modifier.fillMaxWidth().padding(start = 64.dp).height(androidx.compose.ui.unit.Dp.Hairline).background(c.border))
                }
                if (results.size > limit) item(key = "more") {
                    Box(Modifier.fillMaxWidth().padding(8.dp), contentAlignment = Alignment.Center) {
                        CoveButton("Load more", { limit += 100 }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                    }
                }
                if (!scanning && !complete && !failed) item(key = "older") {
                    Box(Modifier.fillMaxWidth().padding(8.dp), contentAlignment = Alignment.Center) {
                        CoveButton("Search older messages", onScanOlder, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                    }
                }
            }
        }
    }
}

@Composable
private fun androidx.compose.foundation.layout.BoxScope.CenteredNote(icon: androidx.compose.ui.graphics.vector.ImageVector, text: String) {
    val c = CoveTheme.extendedColors
    Column(Modifier.align(Alignment.Center).padding(32.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Icon(icon, null, tint = c.textMuted.copy(alpha = 0.6f), modifier = Modifier.size(40.dp))
        Spacer(Modifier.height(12.dp))
        Text(text, color = c.textMuted, fontSize = 14.sp, textAlign = TextAlign.Center)
    }
}

/**
 * Sender, date range and media type, in a bottom sheet behind the one filter icon. The date fields open
 * [CoveDatePickerDialog]; the text query lives in the top bar and is left alone.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ChatSearchFilterSheet(
    channel: Channel?, nameOf: (String) -> String, avatarOf: (String) -> String?, filters: SearchFilters,
    onChange: (SearchFilters) -> Unit, onDismiss: () -> Unit
) {
    val c = CoveTheme.extendedColors
    var senderOpen by remember { mutableStateOf(false) }
    var picking by remember { mutableStateOf<String?>(null) } // "from" or "to"
    val senders = remember(channel?.members, channel?.memberNames) {
        (channel?.members.orEmpty() + channel?.memberNames?.keys.orEmpty()).distinct().sortedBy { nameOf(it).lowercase() }
    }
    ModalBottomSheet(
        onDismissRequest = onDismiss, containerColor = c.card,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    ) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(bottom = Spacing.md)) {
            Row(Modifier.fillMaxWidth().padding(horizontal = Spacing.xl, vertical = Spacing.xs), verticalAlignment = Alignment.CenterVertically) {
                Text("Search filters", color = c.textPrimary, style = CoveType.title, modifier = Modifier.weight(1f))
                if (filters.count > 0) CoveButton("Clear filters", { onChange(SearchFilters(query = filters.query)) }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            }
            SheetLabel("Sender")
            FilterRow(filters.senderId?.let { nameOf(it) } ?: "Anyone", expanded = senderOpen, set = filters.senderId != null) { senderOpen = !senderOpen }
            if (senderOpen) Column(Modifier.heightIn(max = 232.dp).verticalScroll(rememberScrollState())) {
                (listOf<String?>(null) + senders).forEach { id ->
                    val on = filters.senderId == id
                    Row(
                        Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable { senderOpen = false; onChange(filters.copy(senderId = id)) }.padding(horizontal = Spacing.xl),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        if (id != null) { UserAvatar(id, size = 28.dp, avatarId = avatarOf(id)); Spacer(Modifier.width(12.dp)) }
                        androidx.compose.material3.Text(
                            if (id == null) t("Anyone") else nameOf(id), color = c.textPrimary, fontSize = 15.sp, maxLines = 1,
                            overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f)
                        )
                        if (on) Icon(Icons.Outlined.Check, null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                    }
                }
            }
            SheetLabel("Date")
            Row(Modifier.fillMaxWidth().padding(horizontal = Spacing.xl), horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                DateField("From", filters.from?.format(dateFormat), Modifier.weight(1f)) { picking = "from" }
                DateField("To", filters.to?.format(dateFormat), Modifier.weight(1f)) { picking = "to" }
            }
            SheetLabel("Media type")
            Row(
                Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(horizontal = Spacing.xl),
                horizontalArrangement = Arrangement.spacedBy(Spacing.sm)
            ) {
                HasKind.entries.forEach { k ->
                    CoveChip(kindLabel(k), filters.has == k, { onChange(filters.copy(has = if (filters.has == k) null else k)) })
                }
            }
            Spacer(Modifier.height(Spacing.lg))
            CoveButton("Done", onDismiss, modifier = Modifier.fillMaxWidth().padding(horizontal = Spacing.xl), size = ButtonSize.Lg)
        }
    }

    picking?.let { which ->
        val current = if (which == "from") filters.from else filters.to
        CoveDatePickerDialog(
            title = if (which == "from") t("From") else t("To"),
            value = current,
            onDismiss = { picking = null },
            onPick = { day ->
                picking = null
                onChange(if (which == "from") filters.copy(from = day) else filters.copy(to = day))
            },
            onClear = {
                picking = null
                onChange(if (which == "from") filters.copy(from = null) else filters.copy(to = null))
            },
            min = if (which == "to") filters.from else null,
            max = if (which == "from") filters.to else null
        )
    }
}

@Composable
private fun SheetLabel(text: String) {
    Text(
        com.cove.chat.ui.components.AppLanguage.uppercase(t(text)), color = CoveTheme.extendedColors.textMuted, fontSize = 12.sp,
        fontWeight = FontWeight.SemiBold, letterSpacing = 0.4.sp,
        modifier = Modifier.fillMaxWidth().padding(start = Spacing.xl, end = Spacing.xl, top = Spacing.lg, bottom = Spacing.xs)
    )
}

@Composable
private fun FilterRow(value: String, expanded: Boolean, set: Boolean, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    Row(
        Modifier.fillMaxWidth().heightIn(min = 48.dp).clickable(onClick = onClick).padding(horizontal = Spacing.xl),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(value, color = if (set) MaterialTheme.colorScheme.primary else c.textPrimary, fontSize = 15.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
        Icon(Icons.Outlined.ExpandMore, null, tint = c.textMuted, modifier = Modifier.size(22.dp).alpha(if (expanded) 0.5f else 1f))
    }
}

@Composable
private fun DateField(label: String, value: String?, modifier: Modifier, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    Column(
        modifier.clip(CoveShapes.inset).background(c.chatCanvas).clickable(onClick = onClick).heightIn(min = 56.dp).padding(horizontal = 12.dp, vertical = 8.dp),
        verticalArrangement = Arrangement.Center
    ) {
        Text(label, color = c.textMuted, fontSize = 11.sp, maxLines = 1)
        androidx.compose.material3.Text(
            value?.let { ltr(it) } ?: "—", color = if (value != null) MaterialTheme.colorScheme.primary else c.textMuted,
            fontSize = 14.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis
        )
    }
}

package com.cove.chat.ui.screens

import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.icons.CoveStyledIcons
import com.cove.chat.ui.theme.CoveType
import androidx.compose.material3.MaterialTheme
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.CoveBadge
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import kotlinx.coroutines.launch
import androidx.compose.material3.Icon
import com.cove.chat.ui.components.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.TypingLogic
import com.cove.chat.data.model.Channel
import com.cove.chat.ui.components.InitialsAvatar
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.SectionDivider
import com.cove.chat.ui.components.StatusDot
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.ThemeSettings

private enum class ListTab {
    All, Direct, Channels;

    val icon: ImageVector @Composable get() = when (this) {
        All -> CoveStyledIcons.List
        Direct -> CoveStyledIcons.Chat
        Channels -> CoveStyledIcons.Hash
    }
}

/** Last-message preview text, decrypted client-side (same wording rules as the web sidebar). */
internal fun previewFor(ch: Channel, me: String?): String {
    val cipher = ch.lastMessageCiphertext ?: return ""
    val nonce = ch.lastMessageNonce ?: return ""
    val type = ch.lastMessageType ?: "text"
    val body = when (type) { "text" -> CryptoManager.decryptMessage(ch.id, cipher, nonce); "bot" -> com.cove.chat.bots.BotLogic.preview(CryptoManager.decryptMessage(ch.id, cipher, nonce)).ifBlank { "Sent a bot message" }; "invite" -> "Sent an invitation"; "file" -> com.cove.chat.data.model.filePreviewText(runCatching { com.cove.chat.data.model.parseFileMeta(CryptoManager.decryptMessage(ch.id, cipher, nonce)) }.getOrNull()); "voice" -> "Sent a voice message"; "video" -> "Sent a video message"; "sticker" -> "Sent a sticker"; "poll" -> com.cove.chat.polls.PollLogic.previewText(CryptoManager.decryptMessage(ch.id, cipher, nonce)); else -> "Sent a $type" }
    val sender = ch.lastMessageSenderId
    val prefix = when {
        sender == null -> ""
        sender == me -> "You: "
        !ch.isDirectMessage -> (ch.memberNames[sender]?.let { "$it: " } ?: "")
        else -> ""
    }
    // The sender prefix and the body are separate bidi runs, so an English body keeps its punctuation in an Arabic row.
    return if (prefix.isNotEmpty() && prefix != "You: ") prefix + com.cove.chat.ui.components.isolate(body) else prefix + body
}

/**
 * Conversation list. Layout follows design-reference/11-conversation-list.png: header, three filter tabs
 * (all / direct messages / channels), search + new conversation, list, and the signed-in user footer.
 */
@Composable
fun ChannelListScreen(
    onChannelSelected: (channelId: String, channelName: String) -> Unit,
    onOpenSettings: () -> Unit
) {
    val app = CoveApp.instance
    val api = app.apiClient
    val ws = app.webSocketManager
    val prefs = app.preferencesManager
    val c = CoveTheme.extendedColors
    val me = prefs.userId

    // Cold start: draw the last saved list at once and refresh in the background (no empty or "loading" frame).
    val cachedChannels = remember { com.cove.chat.data.local.ClientCache.readChannels() }
    var channels by remember { mutableStateOf(cachedChannels ?: emptyList<Channel>()) }
    var loaded by remember { mutableStateOf(cachedChannels != null) }
    var tab by remember { mutableStateOf(ListTab.All) }
    var showSearch by remember { mutableStateOf(false) }
    var showNew by remember { mutableStateOf(false) }
    var plusMenu by remember { mutableStateOf(false) }
    var showJoinLink by remember { mutableStateOf(false) }
    var showMyProfile by remember { mutableStateOf(false) }
    var version by remember { mutableStateOf("") }
    val connected by ws.connectionState.collectAsState(initial = false)
    val typingState by ws.typingState.collectAsState()
    val typingNow = rememberTypingNow(ws, typingState)
    val keyVersion by CryptoManager.keyVersion.collectAsState()
    var refreshTick by remember { mutableStateOf(0) }

    LaunchedEffect(refreshTick) {
        api.getChannels().onSuccess { channels = it; com.cove.chat.data.local.ClientCache.writeChannels(it) }
        loaded = true
    }
    LaunchedEffect(Unit) { api.getVersion().onSuccess { version = it.version } }
    // Emoji style list, animated table and custom emoji (cheap conditional requests; cached copies keep working offline).
    LaunchedEffect(Unit) { com.cove.chat.emoji.EmojiEngine.refresh() }
    // New messages and membership changes alter ordering/previews, so just reload the (small) list.
    LaunchedEffect(Unit) { ws.messageFlow.collect { refreshTick++ } }
    LaunchedEffect(Unit) { ws.channelsChangedFlow.collect { refreshTick++ } }

    // Mute expiry is time based, so the clock ticks to refresh grey badges / mute marks while the list stays open.
    var now by remember { mutableStateOf(System.currentTimeMillis()) }
    LaunchedEffect(Unit) { while (true) { kotlinx.coroutines.delay(30_000); now = System.currentTimeMillis() } }

    val scope = androidx.compose.runtime.rememberCoroutineScope()
    val appContext = androidx.compose.ui.platform.LocalContext.current.applicationContext
    var showArchived by remember { mutableStateOf(false) }
    val latestChannels by androidx.compose.runtime.rememberUpdatedState(channels)
    val ctl = remember {
        ChatPrefsController(
            scope = scope, api = api, channels = { latestChannels },
            update = { f -> channels = f(channels); com.cove.chat.data.local.ClientCache.writeChannels(channels) },
            refresh = { refreshTick++ },
            toast = { msg -> com.cove.chat.ui.components.I18nToast.make(appContext, msg, android.widget.Toast.LENGTH_SHORT).show() }
        )
    }
    // Prefs changed here or on another device (also a server-side un-archive after a new message).
    LaunchedEffect(Unit) { ws.channelPrefsFlow.collect { ctl.apply(it) } }

    /** Gets or creates your Saved Messages chat, makes sure the list has it (no duplicate when the WS event follows) and opens it. */
    fun openSavedMessages() {
        scope.launch {
            api.getOrCreateSavedChannel().fold(
                onSuccess = { ch ->
                    if (channels.none { it.id == ch.id }) channels = channels + ch
                    com.cove.chat.data.local.ClientCache.writeChannels(channels)
                    refreshTick++
                    onChannelSelected(ch.id, ch.displayName(me))
                },
                onFailure = { com.cove.chat.ui.components.I18nToast.make(appContext, it.message ?: "Couldn't save the message.", android.widget.Toast.LENGTH_SHORT).show() }
            )
        }
    }

    val archivedChats = remember(channels) { ChatListLogic.archivedList(channels) }
    val archivedCount = archivedChats.size
    LaunchedEffect(archivedCount) { if (archivedCount == 0) showArchived = false }
    val pinnedIds = remember(channels) { ChatListLogic.pinnedIds(channels) }

    val visible = remember(channels, tab) {
        ChatListLogic.mainList(channels).filter {
            when (tab) {
                ListTab.All -> true
                ListTab.Direct -> it.isDirectMessage
                ListTab.Channels -> !it.isDirectMessage
            }
        }
    }

    Column(
        Modifier
            .fillMaxSize()
            .background(c.popover)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        // Header
        Row(
            Modifier
                .fillMaxWidth()
                .height(48.dp)
                .padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text("Cove Client", color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold, modifier = Modifier.weight(1f))
            Text(version, color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Medium)
            Spacer(Modifier.width(8.dp))
            Box(
                Modifier
                    .size(8.dp)
                    .clip(CircleShape)
                    .background(if (connected) c.statusOnline else c.statusOffline)
            )
        }
        SectionDivider()

        // Filter tabs
        Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp)) {
            ListTab.entries.forEach { t ->
                val active = t == tab
                Box(
                    Modifier
                        .weight(1f)
                        .height(36.dp)
                        .clip(CoveShapes.inset)
                        .background(if (active) MaterialTheme.colorScheme.primary.copy(alpha = 0.2f) else androidx.compose.ui.graphics.Color.Transparent)
                        .clickable { tab = t },
                    contentAlignment = Alignment.Center
                ) {
                    Icon(t.icon, contentDescription = t.name, tint = if (active) MaterialTheme.colorScheme.primary else c.textMuted, modifier = Modifier.size(20.dp))
                }
            }
        }
        SectionDivider()

        // Search + new conversation
        Row(
            Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            // Opens the full search / explore dialog (same as the web sidebar search box).
            Row(
                Modifier.weight(1f).height(36.dp).clip(CoveShapes.inset).background(if (ThemeSettings.dark) c.popover else c.card)
                    .border(1.dp, com.cove.chat.ui.components.FieldStyle.rest(c), CoveShapes.inset)
                    .clickable { showSearch = true }.padding(horizontal = 12.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(CoveStyledIcons.Search, null, tint = c.textMuted, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(8.dp))
                Text("Search...", color = c.textMuted, fontSize = CoveType.body.fontSize, maxLines = 1, modifier = Modifier.weight(1f))
            }
            Spacer(Modifier.width(4.dp))
            Box(
                Modifier.size(48.dp).clip(CoveShapes.inset).clickable { plusMenu = true },
                contentAlignment = Alignment.Center
            ) {
                Icon(CoveStyledIcons.Plus, contentDescription = com.cove.chat.ui.components.t("New conversation"), tint = c.textMuted)
                androidx.compose.material3.DropdownMenu(expanded = plusMenu, onDismissRequest = { plusMenu = false }) {
                    androidx.compose.material3.DropdownMenuItem(text = { Text("New conversation") }, onClick = { plusMenu = false; showNew = true })
                    androidx.compose.material3.DropdownMenuItem(text = { Text("Join with invite link") }, onClick = { plusMenu = false; showJoinLink = true })
                }
            }
        }

        // One-time, dismissible note when a newer version exists; never blocks the list.
        UpdateChatCard(onOpen = onOpenSettings)

        // List
        Box(Modifier.weight(1f).fillMaxWidth()) {
            if (showArchived) {
                // keyVersion read here so previews re-compute once a channel key arrives
                ArchivedListView(
                    archived = archivedChats, me = me, now = now,
                    previewOf = { ch -> keyVersion.let { previewFor(ch, me) } },
                    ctl = ctl, onOpen = onChannelSelected, onBack = { showArchived = false }
                )
            } else {
                if (visible.isEmpty() && archivedCount == 0 && loaded) {
                    com.cove.chat.ui.components.EmptyState(
                        title = "No conversations yet", message = "Start one and it'll show up here.",
                        doodle = com.cove.chat.ui.doodles.Doodle.EmptyConversations, paper = c.popover,
                        modifier = Modifier.align(Alignment.TopCenter)
                    )
                }
                LazyColumn(Modifier.fillMaxSize()) {
                    if (archivedCount > 0) {
                        item(key = "archived-row") {
                            ArchivedRow(archivedCount, ChatListLogic.archivedUnread(channels, now)) { showArchived = true }
                        }
                    }
                    items(visible, key = { it.id }) { ch ->
                        // keyVersion in the key re-computes previews once a channel key arrives
                        val chatPreview = remember(ch, keyVersion) { previewFor(ch, me) }
                        val someoneTyping = TypingLogic.active(typingState, ch.id, typingNow).any { it != me }
                        val preview = if (someoneTyping) "typing…" else chatPreview
                        ChatListItem(ch, me, preview, now, pinnedIds, ctl, onChannelSelected, typing = someoneTyping)
                    }
                }
            }
        }

        // Signed-in user footer
        SectionDivider()
        Row(
            Modifier.fillMaxWidth().height(56.dp).padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            // Avatar and name open your own profile, like tapping anyone else's.
            Row(Modifier.weight(1f).fillMaxHeight().clickable(enabled = me != null) { showMyProfile = true }, verticalAlignment = Alignment.CenterVertically) {
                Box {
                    UserAvatar(me ?: "?", size = 32.dp, avatarId = prefs.avatarId)
                    Box(Modifier.align(Alignment.BottomEnd)) { StatusDot(online = connected, size = 8.dp, ring = c.card) }
                }
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(prefs.username ?: "", color = c.textPrimary, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Bold, maxLines = 1)
                    Text(if (connected) "Online" else "Offline", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                }
            }
            Box(Modifier.size(48.dp).clip(CoveShapes.inset).clickable(onClick = ::openSavedMessages), contentAlignment = Alignment.Center) {
                Icon(CoveStyledIcons.Bookmark, contentDescription = com.cove.chat.ui.components.t("Saved Messages"), tint = c.textMuted)
            }
            Box(Modifier.size(48.dp).clip(CoveShapes.inset).clickable(onClick = onOpenSettings), contentAlignment = Alignment.Center) {
                Icon(CoveStyledIcons.Settings, contentDescription = "Settings", tint = c.textMuted)
            }
        }
    }

    if (showMyProfile && me != null) {
        MemberProfileDialog(
            userId = me, username = prefs.username.orEmpty(), avatarId = prefs.avatarId,
            onDismiss = { showMyProfile = false },
            onOpenChat = { _, _ -> },
            onEditProfile = { showMyProfile = false; onOpenSettings() }
        )
    }

    if (showSearch) {
        ConversationSearchDialog(
            channels = channels,
            me = me,
            onDismiss = { showSearch = false },
            onOpenChannel = { ch -> showSearch = false; onChannelSelected(ch.id, ch.displayName(me)) },
            onJoined = { id -> showSearch = false; refreshTick++; onChannelSelected(id, channels.firstOrNull { it.id == id }?.displayName(me) ?: "") },
            onCreateNew = { showSearch = false; showNew = true }
        )
    }

    if (showJoinLink) {
        JoinWithLinkDialog(
            onDismiss = { showJoinLink = false },
            onOpenChannel = { id, name -> showJoinLink = false; refreshTick++; onChannelSelected(id, name) }
        )
    }

    if (showNew) {
        NewConversationDialog(
            onDismiss = { showNew = false },
            onCreated = { ch ->
                showNew = false
                refreshTick++
                onChannelSelected(ch.id, ch.displayName(me))
            }
        )
    }
}

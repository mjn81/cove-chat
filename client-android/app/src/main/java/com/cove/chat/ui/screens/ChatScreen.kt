package com.cove.chat.ui.screens

import com.cove.chat.ui.components.ButtonSize
import dev.cove.kit.icons.CoveStyledIcons
import com.cove.chat.ui.components.chatCard
import com.cove.chat.ui.components.wallpaperClearing
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveType
import androidx.compose.material3.MaterialTheme
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.I18nToast
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import com.cove.chat.ui.components.bubbleSurface
import androidx.compose.foundation.lazy.LazyColumn
import com.cove.chat.ui.components.chatBackgroundPattern
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.material3.Icon
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.MessageText
import com.cove.chat.ui.components.mirrorInRtl
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.SavedMessages
import com.cove.chat.data.SeenLogic
import com.cove.chat.data.TypingLogic
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.VideoLimits
import com.cove.chat.data.model.fileMeta
import com.cove.chat.data.model.parseInviteCode
import com.cove.chat.data.model.previewText
import com.cove.chat.data.model.withPrefs
import com.cove.chat.notify.ActiveChat
import com.cove.chat.ui.components.InitialsAvatar
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.SectionDivider
import com.cove.chat.ui.components.UserAvatar
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale

private val TimeFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("hh:mm a", Locale.ENGLISH)
private val DateFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("EEE, MMM d, yyyy", Locale.ENGLISH)
private val DateFormatThisYear: DateTimeFormatter = DateTimeFormatter.ofPattern("EEE, MMM d", Locale.ENGLISH)
// Russian and Turkish use their own day/month names, day-before-month order and a 24-hour clock.
private val Russian: Locale = Locale.forLanguageTag("ru")
private val RuTimeFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("HH:mm", Russian)
private val RuDateFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("EEE, d MMMM yyyy 'г.'", Russian)
private val RuDateFormatThisYear: DateTimeFormatter = DateTimeFormatter.ofPattern("EEE, d MMMM", Russian)
private val Turkish: Locale = Locale.forLanguageTag("tr")
private val TrTimeFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("HH:mm", Turkish)
private val TrDateFormat: DateTimeFormatter = DateTimeFormatter.ofPattern("d MMMM yyyy, EEE", Turkish)
private val TrDateFormatThisYear: DateTimeFormatter = DateTimeFormatter.ofPattern("d MMMM, EEE", Turkish)

private fun seenTime(z: java.time.ZonedDateTime): String = z.format(
    when (AppLanguage.code) {
        "ru" -> RuTimeFormat
        "tr" -> TrTimeFormat
        else -> TimeFormat
    }
)

private fun parseInstant(s: String): Instant? = runCatching { Instant.parse(s) }.getOrNull()

private fun Message.localDate(): LocalDate? = parseInstant(sentAt)?.atZone(ZoneId.systemDefault())?.toLocalDate()

private fun Message.timeLabel(): String =
    parseInstant(sentAt)?.atZone(ZoneId.systemDefault())?.format(
        when (AppLanguage.code) {
            "ru" -> RuTimeFormat
            "tr" -> TrTimeFormat
            else -> TimeFormat
        }
    ) ?: ""

/**
 * Day separator text for [d]: "Today" / "Yesterday" (source strings, translated on display) or a date formatted for the
 * UI language [lang].
 */
internal fun dayLabel(d: LocalDate, lang: String = AppLanguage.code, today: LocalDate = LocalDate.now()): String = when (d) {
    today -> "Today"
    today.minusDays(1) -> "Yesterday"
    else -> d.format(
        when (lang) {
            "ru" -> if (d.year == today.year) RuDateFormatThisYear else RuDateFormat
            "tr" -> if (d.year == today.year) TrDateFormatThisYear else TrDateFormat
            else -> if (d.year == today.year) DateFormatThisYear else DateFormat
        }
    )
}

/** Plain text of a message, decrypted client-side; non-text kinds show a placeholder. */
private fun bodyOf(m: Message): String =
    if (m.type == "voice" || m.type == "video") "Sent a ${m.type} message (play it on the web or desktop client)" else m.previewText()

/**
 * Chat view. Layout follows design-reference/09-chat-messages.png: 48dp top bar, welcome header,
 * day separators, grouped message rows and the rounded input bar. Messages are fetched newest-first
 * and rendered in a reversed list so the newest message is anchored at the bottom.
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun ChatScreen(
    channelId: String,
    channelName: String,
    onBack: () -> Unit,
    onStartCall: (withVideo: Boolean) -> Unit,
    onStartWhisper: (peerId: String, peerName: String) -> Unit = { _, _ -> },
    onOpenChat: (channelId: String, name: String) -> Unit = { _, _ -> },
    /** Starts a call in another DM (from a profile card), unlike [onStartCall] which is for this chat. */
    onCallIn: (channelId: String, name: String, withVideo: Boolean) -> Unit = { _, _, _ -> }
) {
    val app = CoveApp.instance
    val api = app.apiClient
    val ws = app.webSocketManager
    val me = app.preferencesManager.userId.orEmpty()
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val listState = rememberLazyListState()
    val keyVersion by CryptoManager.keyVersion.collectAsState()

    var channel by remember { mutableStateOf<Channel?>(null) }
    // Newest-first, exactly the order the API returns.
    // Last page from the previous visit first, so the chat is readable before the network answers.
    var messages by remember(channelId) { mutableStateOf<List<Message>>(com.cove.chat.data.local.ClientCache.readMessages(channelId) ?: emptyList()) }
    var hasMore by remember { mutableStateOf(true) }
    // Opaque cursor to the next older page, from the previous answer.
    var olderCursor by remember { mutableStateOf<String?>(null) }
    var loadingMore by remember { mutableStateOf(false) }
    // The unsent text comes back when the chat is reopened, and follows the user across their devices (see DraftSync).
    val drafts = app.draftSync
    var input by remember(channelId) { mutableStateOf(drafts.text(channelId)) }
    var replyTo by remember { mutableStateOf<Message?>(null) }
    var editing by remember { mutableStateOf<Message?>(null) }
    var composerFocused by remember { mutableStateOf(false) }
    // The text is kept locally at once and sent to the server a moment after typing stops. An edit of a sent message
    // is not a draft.
    LaunchedEffect(input, editing) { if (editing == null) drafts.typed(channelId, input, replyTo?.id) }
    // While the composer is focused or a message is being edited a draft from another device must not replace the text.
    LaunchedEffect(composerFocused, editing != null) {
        drafts.setBusy(channelId, composerFocused || editing != null)
        if (!composerFocused) drafts.flush(channelId)
    }
    val editingNow = rememberUpdatedState(editing)
    LaunchedEffect(channelId) {
        drafts.applied.collect { (id, text) -> if (id == channelId && editingNow.value == null) input = text }
    }
    DisposableEffect(channelId) {
        onDispose { drafts.setBusy(channelId, false); drafts.flush(channelId) }
    }
    // Link preview of the first link in the input (built on this device, sent encrypted); off for edits and when the setting is off.
    val composerPreview = rememberComposerPreview(input, active = app.preferencesManager.generateLinkPreviews && editing == null && channel?.isSystemChat != true)
    // Messages ticked in selection mode (long-press one to start); the top bar then offers the bulk actions.
    var selectedIds by remember { mutableStateOf<Set<String>>(emptySet()) }
    // Reactions: the message whose React sheet is open, and the chip whose reactors are listed.
    var reactTarget by remember { mutableStateOf<Message?>(null) }
    var whoTarget by remember { mutableStateOf<Pair<String, com.cove.chat.data.model.Reaction>?>(null) }
    // Pinned messages (newest pinned first), the pin the bar shows, and whether the full list is open.
    var pins by remember(channelId) { mutableStateOf<List<com.cove.chat.data.model.PinnedMessage>>(emptyList()) }
    var pinIndex by remember(channelId) { mutableStateOf(0) }
    var pinsListOpen by remember { mutableStateOf(false) }
    // Report dialogs: the message being reported (long-press menu), and the chat's slow-mode deadline (elapsedRealtime, 0 = none).
    var reportTarget by remember { mutableStateOf<Message?>(null) }
    var slowDeadline by remember(channelId) { mutableStateOf(0L) }
    val selecting = selectedIds.isNotEmpty()
    var confirmDelete by remember { mutableStateOf(false) }
    // Delete started from the long-press sheet selects just that message for the confirm; cancelling drops it again.
    var deleteFromSheet by remember { mutableStateOf(false) }
    // Message briefly highlighted after a jump from a quote or the reply strip.
    var highlightId by remember { mutableStateOf<String?>(null) }
    // Invite code whose join card is open as a dialog (tapped from a link in a message).
    var inviteDialog by remember { mutableStateOf<String?>(null) }
    // Messages that arrived while the list was scrolled away from the bottom; shown on the jump-to-latest button.
    var newCount by remember { mutableStateOf(0) }
    // "New messages" divider: the read marker the chat had when it was opened (frozen while it stays open), whether
    // that has been looked up yet, whether the newest page came from the server (not only the on-device cache), and
    // whether the list has been placed on the divider.
    var unreadAnchor by remember(channelId) { mutableStateOf<SeenLogic.Anchor?>(null) }
    var anchorResolved by remember(channelId) { mutableStateOf(false) }
    var historyFresh by remember(channelId) { mutableStateOf(false) }
    var placed by remember(channelId) { mutableStateOf(false) }
    // The message whose "seen by" list is open.
    var seenOpenId by remember(channelId) { mutableStateOf<String?>(null) }
    var searching by remember { mutableStateOf(false) }
    // In-chat search: the text, the filters (sender, dates, has link/file/media/voice) and whether their fields are shown.
    var filters by remember { mutableStateOf(com.cove.chat.data.model.SearchFilters()) }
    var filtersOpen by remember { mutableStateOf(false) }
    // Which hit the navigator is on (0 = the newest) and whether the hits are listed instead of shown in the chat.
    var resultPos by remember { mutableStateOf(0) }
    var showSearchList by remember { mutableStateOf(false) }
    var searchRun by remember { mutableStateOf(0) }
    // A message to scroll to once the search results (or settings dialog) it was picked from are gone.
    var pendingJump by remember { mutableStateOf<String?>(null) }
    var showMembers by remember { mutableStateOf(false) }
    var showProfile by remember { mutableStateOf(false) }
    var showExport by remember { mutableStateOf(false) }
    var showFilesDlg by remember { mutableStateOf(false) }
    var exportMenuOpen by remember { mutableStateOf(false) }
    var forwardMsgs by remember { mutableStateOf<List<Message>>(emptyList()) }
    var showSettings by remember { mutableStateOf(false) }
    var profileMention by remember { mutableStateOf<MentionMember?>(null) }
    // A tapped name that is not (only) a member of this chat: looked up on the server, or a bot's own profile.
    var profileLookup by remember { mutableStateOf<com.cove.chat.bots.ProfileRef?>(null) }
    var botProfileId by remember { mutableStateOf<String?>(null) }
    val mentionMembers = remember(channel) {
        channel?.let { ch -> ch.memberNames.map { (id, name) -> MentionMember(id, name, ch.memberAvatars[id], ch.memberBots[id] == true, ch.memberBotParents[id], ch.memberVerified[id] == true) } }.orEmpty()
    }
    // Unread mentions of me, for the "next mention" button. Seeded when the chat opens (before the read receipt clears
    // the server counter), extended by live mentions; [mentionsSeeded] holds the receipt back until that is done.
    val mentionCycler = remember(channelId) { MentionCycler() }
    var mentionCount by remember(channelId) { mutableStateOf(0) }
    var mentionsSeeded by remember(channelId) { mutableStateOf(false) }
    val strongMentionNames = remember(channel) { MentionLogic.strongNames(channel?.memberNames?.get(me)) }
    val pageSize = 50

    fun toast(msg: String) = I18nToast.make(context, msg, Toast.LENGTH_SHORT).show()

    // Mute from the chat menu and the DM profile: the lengths come from the shared MuteSheet.
    var muteSheet by remember { mutableStateOf(false) }
    val chatMuted = channel?.let { ChatListLogic.isMuted(it, System.currentTimeMillis()) } == true
    /** Mutes for [durationMillis] (null = always), or lifts the mute when [unmute]. */
    fun saveMute(durationMillis: Long?, unmute: Boolean = false) {
        val ch = channel ?: return
        val body = if (unmute) com.cove.chat.data.model.prefsPatchBody(clearMute = true)
            else com.cove.chat.data.model.prefsPatchBody(
                mutedUntil = if (durationMillis == null) ChatListLogic.MUTED_ALWAYS else ChatListLogic.muteUntil(System.currentTimeMillis(), durationMillis)
            )
        scope.launch {
            api.updateChannelPrefs(ch.id, body)
                .onSuccess { p -> channel = channel?.withPrefs(p) }
                .onFailure { toast(it.message ?: "Couldn't save.") }
        }
    }

    /** Adds my [emoji] to [m], or takes it back when I already reacted with it. The chip changes on the server's echo. */
    fun reactTo(m: Message, emoji: String) {
        val live = messages.firstOrNull { it.id == m.id } ?: m
        val blocked = com.cove.chat.data.model.ReactionLogic.blockedCode(live.reactions, emoji)
        if (blocked != null) {
            toast("This message already has the most different reactions.")
            return
        }
        val add = !com.cove.chat.data.model.ReactionLogic.shouldRemove(live.reactions, emoji)
        scope.launch { if (!ws.setReaction(channelId, live.id, emoji, add)) toast("Couldn't add that reaction.") }
    }

    /** Pins or unpins [m]. The bar and the list change on the server's `pins_update` echo. */
    fun setPinned(m: Message, pin: Boolean) {
        scope.launch { api.setPin(channelId, m.id, pin).onFailure { toast(it.message ?: "Couldn't change the pin.") } }
    }

    // Polls: the Create poll form, the message whose votes are listed, and the one awaiting "Close poll?".
    var pollCreateOpen by remember { mutableStateOf(false) }
    // Scheduled messages: my pending ones in this chat (the socket keeps the list in step), the Schedule dialog and the list sheet.
    val allScheduled by ws.scheduled.collectAsState()
    val scheduledHere = remember(allScheduled, channelId) { com.cove.chat.data.model.ScheduledLogic.forChannel(allScheduled, channelId) }
    var scheduleOpen by remember { mutableStateOf(false) }
    var scheduleBusy by remember { mutableStateOf(false) }
    var scheduledListOpen by remember { mutableStateOf(false) }
    var pollVotesFor by remember { mutableStateOf<String?>(null) }
    var pollCloseFor by remember { mutableStateOf<String?>(null) }

    /** Sets my whole selection in a poll: shown at once, then confirmed by the server's `poll_me`. */
    fun setPollVotes(m: Message, selection: List<Int>) {
        val before = m.pollState
        messages = com.cove.chat.polls.PollLogic.applyLocalVote(messages, m.id, selection)
        scope.launch {
            if (!ws.sendPollVote(channelId, m.id, selection)) {
                messages = messages.map { if (it.id == m.id) it.copy(pollState = before) else it }
                toast("Couldn't send. Check your connection and try again.")
            }
        }
    }

    /** A tap on option [index] of a poll: replaces, retracts or toggles my choice (see [com.cove.chat.polls.PollLogic.toggle]). */
    fun votePoll(m: Message, index: Int) {
        val live = messages.firstOrNull { it.id == m.id } ?: m
        val settings = live.poll ?: return
        val state = com.cove.chat.polls.PollLogic.view(live.pollState, settings)
        if (com.cove.chat.polls.PollLogic.isClosed(settings, state, System.currentTimeMillis())) { toast("This poll is closed."); return }
        setPollVotes(live, com.cove.chat.polls.PollLogic.toggle(state.myVotes, index, settings))
    }

    /** Sends a new poll built by the Create poll form. */
    fun createPoll(body: String, settings: com.cove.chat.polls.PollSettings) {
        val reply = replyTo
        scope.launch {
            if (ws.sendChatMessage(channelId, body, type = "poll", replyToId = reply?.id, poll = settings)) {
                pollCreateOpen = false
                replyTo = null
                listState.scrollToItem(0)
            } else toast("Couldn't send. Check your connection and try again.")
        }
    }

    // ── Bots (docs/bots-api.md): slash commands, the action menu and button presses ──
    // Menu of a DM with a bot (clear history / remove conversation / block) and the action awaiting confirmation.
    var botMenuOpen by remember { mutableStateOf(false) }
    var botConfirm by remember { mutableStateOf<String?>(null) }
    var botsSupported by remember { mutableStateOf(false) }
    var commands by remember(channelId) { mutableStateOf<List<com.cove.chat.bots.ChannelCommand>>(emptyList()) }
    var keyboards by remember(channelId) { mutableStateOf<List<com.cove.chat.bots.BotKeyboard>>(emptyList()) }
    // The user's choice (menu or typing) for the keyboard with this signature, per channel.
    var keyboardChoice by remember(channelId) { mutableStateOf<Pair<String, com.cove.chat.bots.BotLogic.KeyboardMode>?>(null) }
    var botPending by remember(channelId) { mutableStateOf<String?>(null) }
    var botDone by remember(channelId) { mutableStateOf<String?>(null) }
    val activeKeyboard = com.cove.chat.bots.BotLogic.pickActiveKeyboard(keyboards)
    val keyboardSig = activeKeyboard?.let { com.cove.chat.bots.BotLogic.keyboardSignature(it) }
    val keyboardMode = keyboardChoice?.takeIf { it.first == keyboardSig }?.second
    val keyboardView = com.cove.chat.bots.BotLogic.keyboardView(activeKeyboard, keyboardMode)
    suspend fun loadBots() {
        val caps = api.getVersion().getOrNull()?.capabilities
        botsSupported = com.cove.chat.data.remote.ApiStandard.supportsBots(caps)
        if (!botsSupported) { commands = emptyList(); keyboards = emptyList(); return }
        api.getChannelCommands(channelId).onSuccess { commands = it }
        api.getChannelKeyboards(channelId).onSuccess { keyboards = it }
    }
    /** Sends an interaction to a bot; tells the user when it fails or the bot is offline. [key] marks the pressed button. */
    suspend fun interact(req: com.cove.chat.bots.InteractionRequest, botName: String, key: String? = null): Boolean {
        botPending = key
        val res = api.sendInteraction(channelId, req)
        botPending = null
        val ok = res.getOrNull()?.delivered == true
        res.onFailure { toast(it.message ?: "Couldn't send that to the bot.") }
        if (res.isSuccess && !ok) toast("$botName is offline and cannot answer right now.")
        if (ok && key != null) { botDone = key; scope.launch { delay(1500); if (botDone == key) botDone = null } }
        return ok
    }

    // Opening a chat marks it read and silences its notification; the chat counts as "active" while shown.
    DisposableEffect(channelId) {
        ActiveChat.channelId = channelId
        app.notificationHelper.clear(channelId)
        onDispose { if (ActiveChat.channelId == channelId) ActiveChat.channelId = null }
    }
    LaunchedEffect(channelId) {
        ws.connectionState.collect {
            if (it) {
                androidx.compose.runtime.snapshotFlow { mentionsSeeded }.first { seeded -> seeded }
                ws.sendReadReceipt(channelId)
            }
        }
    }

    LaunchedEffect(channelId) {
        api.getChannels().onSuccess { list -> channel = list.firstOrNull { it.id == channelId } }
        // Before the read receipt below moves the marker: the divider is placed from how things stood on opening.
        unreadAnchor = SeenLogic.anchor(channel)
        anchorResolved = true
        val unreadMentions = channel?.unreadMentions ?: 0
        if (unreadMentions > 0) {
            api.getMentionIds(channelId, unreadMentions).onSuccess { mentionCycler.seed(it); mentionCount = mentionCycler.count }
        }
        mentionsSeeded = true
        api.getMessages(channelId, pageSize).onSuccess {
            messages = it.items
            com.cove.chat.data.local.ClientCache.writeMessages(channelId, it.items)
            olderCursor = it.nextCursor
            hasMore = it.hasMore
            historyFresh = true
        }
    }
    // What was sent, edited or deleted while the socket was down is not sent again (the server also disconnects a
    // client that falls too far behind): reload the newest page after reconnecting.
    LaunchedEffect(channelId) {
        var dropped = false
        ws.connectionState.collect { up ->
            if (!up) {
                dropped = true
            } else if (dropped) {
                dropped = false
                api.getMessages(channelId, pageSize).onSuccess { page ->
                    val merged = com.cove.chat.data.mergeLatestPage(messages, page.items)
                    if (merged == null) {
                        olderCursor = page.nextCursor
                        hasMore = page.hasMore
                    }
                    messages = merged ?: page.items
                    com.cove.chat.data.local.ClientCache.writeMessages(channelId, page.items)
                }
            }
        }
    }
    LaunchedEffect(channelId) { ws.channelsChangedFlow.collect { api.getChannels().onSuccess { l -> channel = l.firstOrNull { it.id == channelId } }; loadBots() } }
    LaunchedEffect(channelId) { loadBots() }
    // Pinned messages: loaded once the chat is known (a chat shared with another server has none), again after the
    // socket came back, and kept current by `pins_update` (a new pin is fetched, an unpin is dropped).
    val pinsAvailable = channel?.let { com.cove.chat.data.model.PinLogic.available(it) } == true
    suspend fun loadPins() {
        if (pinsAvailable) api.getPins(channelId).onSuccess { pins = it }
    }
    LaunchedEffect(channelId, pinsAvailable) { loadPins() }
    // My pending scheduled messages of this chat (a refresh of what the app loaded at start).
    LaunchedEffect(channelId) {
        api.getChannelScheduled(channelId).onSuccess { mine ->
            ws.setScheduled(ws.scheduled.value.filterNot { it.channelId == channelId } + mine)
        }
    }
    LaunchedEffect(channelId, pinsAvailable) {
        var dropped = false
        ws.connectionState.collect { up -> if (!up) dropped = true else if (dropped) { dropped = false; loadPins() } }
    }
    LaunchedEffect(channelId, pinsAvailable) {
        ws.pinsFlow.collect { u ->
            if (u.channelId != channelId) return@collect
            if (u.pinned) loadPins() else pins = com.cove.chat.data.model.PinLogic.without(pins, u.messageId)
        }
    }
    LaunchedEffect(channelId) {
        ws.keyboardFlow.collect { u -> if (u.channelId == channelId) keyboards = com.cove.chat.bots.BotLogic.applyKeyboardUpdate(keyboards, u) }
    }
    // Delivery states of your own messages in a federated DM (`message_delivery`). One can arrive right after its
    // message was sent but before the message event itself is collected, so the newest states are kept briefly and
    // also applied when that message shows up.
    val notedDeliveries = remember { java.util.concurrent.ConcurrentHashMap<String, Pair<String, String?>>() }
    LaunchedEffect(channelId) {
        ws.deliveryFlow.collect { u ->
            if (u.channelId != channelId) return@collect
            if (notedDeliveries.size > 200) notedDeliveries.clear()
            val error = u.error?.takeIf { it.isNotBlank() }
            notedDeliveries[u.messageId] = u.delivery to error
            messages = messages.map { if (it.id == u.messageId) it.copy(delivery = u.delivery, deliveryError = error) else it }
        }
    }
    LaunchedEffect(channelId) {
        ws.messageFlow.collect { incoming ->
            if (incoming.channelId == channelId && messages.none { it.id == incoming.id }) {
                val m = notedDeliveries.remove(incoming.id)?.let { (d, e) -> incoming.copy(delivery = d, deliveryError = e) } ?: incoming
                messages = listOf(m) + messages
                if (MentionLogic.mentionsMe(m, me)) { mentionCycler.add(m.id); mentionCount = mentionCycler.count }
                ws.sendReadReceipt(channelId)
                if (listState.firstVisibleItemIndex <= 1) listState.animateScrollToItem(0) else if (m.senderId != me) newCount++
            }
        }
    }
    // Slow mode: my own message (from any of my devices) starts the wait; a (re)loaded channel brings the server's value.
    LaunchedEffect(channelId) {
        ws.messageFlow.collect { incoming ->
            if (incoming.channelId == channelId && incoming.senderId == me) {
                val role = channel?.let { it.memberRoles[me] ?: it.userRole } ?: 0
                val next = com.cove.chat.data.model.SlowModeLogic.deadlineAfterOwnMessage(android.os.SystemClock.elapsedRealtime(), channel?.slowModeSeconds ?: 0, role)
                if (next > 0L) slowDeadline = next
            }
        }
    }
    LaunchedEffect(channel) {
        channel?.let {
            slowDeadline = com.cove.chat.data.model.SlowModeLogic.deadlineAfterLoad(slowDeadline, android.os.SystemClock.elapsedRealtime(), it.slowModeRetryMs, it.slowModeSeconds)
        }
    }
    LaunchedEffect(channelId) {
        ws.messageUpdateFlow.collect { u ->
            if (u.channelId == channelId) {
                messages = messages.map { if (it.id == u.id) com.cove.chat.data.model.ReactionLogic.keepReactions(it, u) else it }
                if (u.type == "text") com.cove.chat.data.model.indexMessage(u.id, u.senderId, u.sentAt, u.type, u.previewText())?.let { com.cove.chat.data.local.ClientCache.updateIndexedMessage(channelId, it) }
            }
        }
    }
    // Emoji reactions: each `reaction_update` changes one chip; a refusal (limits...) is told to the user.
    LaunchedEffect(channelId) {
        ws.reactionFlow.collect { u ->
            if (u.channelId == channelId) {
                messages = messages.map { if (it.id == u.messageId) it.copy(reactions = com.cove.chat.data.model.ReactionLogic.apply(it.reactions, u, me)) else it }
            }
        }
    }
    LaunchedEffect(channelId) {
        ws.reactionErrorFlow.collect { e ->
            if (e.channelId == channelId) toast(when (e.code) {
                "reaction_limit" -> "This message already has the most different reactions."
                else -> "Couldn't add that reaction."
            })
        }
    }
    // Polls: `poll_update` carries the tally for everyone, `poll_me` my own selection (only my connections get it).
    LaunchedEffect(channelId) {
        ws.pollUpdateFlow.collect { u -> if (u.channelId == channelId) messages = com.cove.chat.polls.PollLogic.applyUpdate(messages, u) }
    }
    LaunchedEffect(channelId) {
        ws.pollMeFlow.collect { e -> if (e.channelId == channelId) messages = com.cove.chat.polls.PollLogic.applyMe(messages, e) }
    }
    LaunchedEffect(channelId) {
        ws.pollErrorFlow.collect { e ->
            if (e.channelId != channelId) return@collect
            messages = com.cove.chat.polls.PollLogic.applyError(messages, e)
            toast(when (e.code) {
                "poll_closed" -> "This poll is closed."
                "not_found" -> "That poll no longer exists."
                "forbidden" -> "You can't do that on this poll."
                "poll_unsupported" -> "Polls aren't available in shared chats."
                else -> "That poll isn't valid."
            })
            // A refused vote may leave my shown selection wrong: take the tallies from the server again.
            if (e.messageId.isNotEmpty()) api.getMessages(channelId, pageSize).onSuccess { page ->
                messages = com.cove.chat.polls.PollLogic.mergeHistory(messages, page.items)
            }
        }
    }
    // A poll refused when it was sent (a chat shared with another server, or bad settings).
    LaunchedEffect(channelId) {
        ws.messageErrorFlow.collect { e ->
            if (e.channelId != channelId) return@collect
            when (e.code) {
                "poll_unsupported" -> toast("Polls aren't available in shared chats.")
                "poll_invalid" -> toast("That poll isn't valid.")
                "slow_mode" -> {
                    slowDeadline = com.cove.chat.data.model.SlowModeLogic.deadlineAfterRefusal(android.os.SystemClock.elapsedRealtime(), e.retryAfterMs)
                    toast(com.cove.chat.data.model.SlowModeLogic.refusalText(e.retryAfterMs))
                }
            }
        }
    }
    LaunchedEffect(channelId) {
        ws.messageDeleteFlow.collect { d ->
            if (d.channelId == channelId) {
                messages = messages.filterNot { it.id == d.messageId }
                // The server dropped the pin together with the message.
                pins = com.cove.chat.data.model.PinLogic.without(pins, d.messageId)
                com.cove.chat.data.local.ClientCache.forgetIndexedMessage(channelId, d.messageId)
            }
        }
    }

    // Older page when the user scrolls to the top (end of a reversed list).
    val nearTop by remember {
        derivedStateOf {
            val info = listState.layoutInfo
            val last = info.visibleItemsInfo.lastOrNull()?.index ?: 0
            info.totalItemsCount > 0 && last >= info.totalItemsCount - 3
        }
    }
    LaunchedEffect(nearTop, messages.size) {
        if (nearTop && hasMore && !loadingMore && messages.isNotEmpty()) {
            loadingMore = true
            api.getMessages(channelId, pageSize, cursor = olderCursor).onSuccess { older ->
                messages = messages + older.items.filter { o -> messages.none { it.id == o.id } }
                olderCursor = older.nextCursor
                hasMore = older.hasMore
            }
            loadingMore = false
        }
    }

    val names = channel?.memberNames ?: emptyMap()
    fun nameOf(id: String) = if (id == me) app.preferencesManager.username ?: "You" else names[id] ?: "Unknown"
    val isDm = channel?.isDirectMessage == true
    var peerBlocked by remember(channelId) { mutableStateOf(false) }
    // A direct chat with someone the user blocked keeps the composer bar but cannot send (re-read after the profile closes).
    LaunchedEffect(channelId, isDm, showProfile) {
        val peer = channel?.takeIf { it.isDirectMessage }?.members?.firstOrNull { it != me }
        if (peer != null) app.apiClient.getRelationships().onSuccess { rels -> peerBlocked = rels.any { it.type == "blocked" && it.toUserId == peer } }
        else peerBlocked = false
    }
    // Your private Saved Messages chat: no members, invite, rename, call or delete; only Clear history.
    val isSaved = channel?.isSaved == true
    var savedMenuOpen by remember { mutableStateOf(false) }

    // "X is typing": others' state comes from the socket, ours is sent from the composer text (throttled, privacy-aware).
    val typingState by ws.typingState.collectAsState()
    val typingNow = rememberTypingNow(ws, typingState)
    val typerIds = TypingLogic.active(typingState, channelId, typingNow).filter { it != me }
    val typingText = TypingLogic.summary(typerIds.map { names[it] })
    val appStarted = rememberIsStarted()
    LaunchedEffect(appStarted) { if (!appStarted) drafts.flushAll() }
    val restriction = ComposerRestriction.of(channel?.isSystemChat == true, peerBlocked)
    val composerShown = restriction == null && editing == null
    val typingSender = remember(channelId) { TypingLogic.Sender({ System.currentTimeMillis() }, { app.preferencesManager.sendTypingIndicators }) }
    LaunchedEffect(input, appStarted, composerShown) {
        when (typingSender.onTextChanged(input, appStarted && composerShown)) {
            TypingLogic.Action.Typing -> ws.sendTyping(channelId)
            TypingLogic.Action.Stop -> ws.sendTyping(channelId, stop = true)
            TypingLogic.Action.None -> {}
        }
    }
    DisposableEffect(channelId) { onDispose { if (typingSender.stop() == TypingLogic.Action.Stop) ws.sendTypingAsync(channelId, stop = true) } }
    // The server that keeps the other side of a federated DM or mirrored channel (named in the header).
    val remoteDomain = channel?.federatedDomain?.takeIf { it.isNotBlank() }
    // Every other server this conversation crosses to: no calls or sticker sharing, and your own messages report
    // how far they got.
    val sharedWith = channel?.otherServers.orEmpty()
    val title = channel?.displayName(me) ?: channelName
    // Voice notes and audio files in this chat become the player's playlist (oldest first), so the bar can list them and
    // the next one starts when one ends.
    val playlist = remember(messages.size, keyVersion, names) {
        messages.sortedBy { it.sentAt }.mapNotNull { m ->
            val meta = m.fileMeta() ?: return@mapNotNull null
            val isVoice = m.type == "voice"
            if (!isVoice && !isInlineAudio(meta.mime)) return@mapNotNull null
            VoiceTrack(m.channelId, meta, playlistLabel(isVoice, meta.name, nameOf(m.senderId)))
        }
    }
    LaunchedEffect(playlist) { VoicePlayerController.setQueue(channelId, playlist) }

    // The ticked messages in reading order; ids of messages that have since been deleted drop out.
    val selectedMessages = remember(selectedIds, messages) { messages.filter { it.id in selectedIds }.sortedBy { it.sentAt } }
    androidx.activity.compose.BackHandler(enabled = selecting) { selectedIds = emptySet() }

    val myRole = channel?.memberRoles?.get(me) ?: channel?.userRole ?: 0
    // Slow mode: seconds a plain member still has to wait before the next message (0 for admins, who are exempt).
    val slowRemaining = if (com.cove.chat.data.model.SlowModeLogic.appliesTo(channel, myRole)) rememberSlowModeRemaining(slowDeadline) else 0

    // Who may pin: both people of a DM, the owner of Saved Messages, admins of a channel (or members when the channel
    // allows it); nobody in a chat shared with another server.
    val canPinHere = channel?.let { com.cove.chat.data.model.PinLogic.canPin(it, myRole) } == true
    val pinText: (com.cove.chat.data.model.PinnedMessage) -> String = { p ->
        if (p.message.type == "text") com.cove.chat.data.model.PinLogic.snippet(p.message.previewText()) else p.message.previewText()
    }
    val pinEvents = remember(messages, pins) { com.cove.chat.data.model.PinLogic.eventsByMessage(messages, pins) }

    val shown = messages
    val searchPanelOpen = searching && showSearchList
    // The on-device history index feeds the hits (cached entries at once, the scan fills in older ones).
    val searchIndex = rememberHistoryIndex(channelId, searchRun, enabled = searching)
    val searchResults = remember(searchIndex.entries, filters, searching) {
        if (searching && filters.isActive) com.cove.chat.data.model.filterIndexed(searchIndex.entries, filters) else emptyList()
    }
    val searchPos = com.cove.chat.data.model.SearchNavLogic.clamp(resultPos, searchResults.size)
    // The hit the navigator is on stays highlighted in the chat for as long as the search is open.
    val searchHitId = if (searching) searchResults.getOrNull(searchPos)?.id else null
    fun closeSearch() { searching = false; filters = com.cove.chat.data.model.SearchFilters(); filtersOpen = false; showSearchList = false; resultPos = 0 }
    androidx.activity.compose.BackHandler(enabled = searching && !selecting) { if (showSearchList) showSearchList = false else closeSearch() }
    LaunchedEffect(filters) { resultPos = 0 }

    /** Scrolls to a message and flashes it, loading older pages first when it is further back than what is shown. */
    fun jumpTo(id: String, onResult: ((found: Boolean) -> Unit)? = null) {
        scope.launch {
            var attempts = 0
            var failed = false
            while (messages.none { it.id == id } && hasMore && !failed && attempts < 200) {
                attempts++
                if (loadingMore) { delay(80); continue }
                loadingMore = true
                api.getMessages(channelId, pageSize, cursor = olderCursor).fold(
                    onSuccess = { older ->
                        messages = messages + older.items.filter { o -> messages.none { it.id == o.id } }
                        olderCursor = older.nextCursor
                        hasMore = older.hasMore
                    },
                    onFailure = { failed = true }
                )
                loadingMore = false
            }
            val index = messages.indexOfFirst { it.id == id }
            if (index < 0) { onResult?.invoke(false); toast("Original message isn't loaded."); return@launch }
            if (index > 40) listState.scrollToItem(index) else listState.animateScrollToItem(index)
            onResult?.invoke(true)
            highlightId = id
            delay(1600)
            if (highlightId == id) highlightId = null
        }
    }
    // Picking a search result closes the search first, so the list is on screen when it scrolls.
    LaunchedEffect(pendingJump, searchPanelOpen) {
        val id = pendingJump
        if (id != null && !searchPanelOpen) { pendingJump = null; jumpTo(id) }
    }
    // The navigator (and the first hit of a new query) scrolls the chat to the hit; typing waits a moment first.
    LaunchedEffect(searchHitId, showSearchList) {
        val id = searchHitId
        if (id != null && !showSearchList) { delay(250); jumpTo(id) }
    }

    /** Saves [batch] to Saved Messages (created on first use) with an attribution line, reusing the forward machinery. */
    fun saveToSaved(batch: List<Message>) {
        scope.launch {
            val savedChannel = api.getOrCreateSavedChannel().getOrNull()
            if (savedChannel == null || !awaitChannelKey(savedChannel.id)) { toast("Couldn't save the message."); return@launch }
            val source = SavedMessages.sourceLabel(channel?.name.orEmpty().ifBlank { title }, isDm, title)
            val label = com.cove.chat.ui.components.t("Saved from")
            val ok = batch.all { forwardMessage(it, savedChannel.id, SavedMessages.header(label, source, it.sentAt)) }
            toast(if (ok) "Saved to Saved Messages" else "Couldn't save the message.")
        }
    }

    // First unread message and where the divider goes (the message's own row carries it above its content).
    val firstUnread = remember(messages, unreadAnchor, hasMore) {
        unreadAnchor?.let { SeenLogic.findFirstUnread(messages, it.lastReadAt, me, hasMore) }
    }
    val dividerIndex = remember(messages, firstUnread) { SeenLogic.dividerIndex(messages, firstUnread?.id) }

    /** Scrolls so the divider row sits at the top edge of the list, the unread messages following below it. */
    suspend fun scrollToDivider(animated: Boolean) {
        val idx = dividerIndex
        if (idx < 0) return
        listState.scrollToItem(idx)
        delay(32)
        val size = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.index == idx }?.size ?: return
        val room = (listState.layoutInfo.viewportSize.height - size).coerceAtLeast(0)
        if (animated) listState.animateScrollToItem(idx, -room) else listState.scrollToItem(idx, -room)
    }

    // The chat opens on the divider instead of the bottom: older pages are loaded until the first unread message is
    // there, then the list scrolls to it once. The next open starts again from the new read marker.
    LaunchedEffect(anchorResolved, unreadAnchor, historyFresh, firstUnread, messages.size, hasMore, loadingMore) {
        if (!anchorResolved || placed) return@LaunchedEffect
        if (unreadAnchor == null) { placed = true; return@LaunchedEffect }
        val fu = firstUnread
        if (!historyFresh || fu == null) return@LaunchedEffect
        if (!fu.settled) {
            if (!loadingMore && hasMore) {
                loadingMore = true
                api.getMessages(channelId, pageSize, cursor = olderCursor).onSuccess { older ->
                    messages = messages + older.items.filter { o -> messages.none { it.id == o.id } }
                    olderCursor = older.nextCursor
                    hasMore = older.hasMore
                }.onFailure { hasMore = false }
                loadingMore = false
            }
            return@LaunchedEffect
        }
        placed = true
        scrollToDivider(animated = false)
    }

    // The jump control: 0 = divider on screen (or none), 1 = it is further up (older), 2 = it is further down.
    val unreadPill by remember(dividerIndex, placed) {
        derivedStateOf {
            if (!placed || dividerIndex < 0) 0
            else {
                val visible = listState.layoutInfo.visibleItemsInfo
                when {
                    visible.isEmpty() || visible.any { it.index == dividerIndex } -> 0
                    dividerIndex > visible.last().index -> 1
                    else -> 2
                }
            }
        }
    }

    // "Seen" receipts: when each member last read this chat (direct messages and small groups only).
    val readState by ws.readState.collectAsState()
    val seenOn = SeenLogic.enabled(channel, app.preferencesManager.sendReadReceipts)
    val seenInfo = remember(seenOn, messages, readState[channelId]) {
        if (seenOn) SeenLogic.compute(messages, me, readState[channelId].orEmpty()) else emptyMap()
    }
    // Loaded when the chat opens and after every reconnect (read_update events are not replayed).
    LaunchedEffect(channelId, seenOn) {
        if (!seenOn) return@LaunchedEffect
        ws.connectionState.collect { up ->
            if (up) api.getChannelMembers(channelId).onSuccess { list ->
                ws.loadReads(channelId, list.filter { it.id != me && it.lastReadAt != null }.associate { it.id to it.lastReadAt!! })
            }
        }
    }

    val showJump by remember { derivedStateOf { listState.firstVisibleItemIndex > 2 } }
    LaunchedEffect(showJump) { if (!showJump) newCount = 0 }

    var uploading by remember { mutableStateOf(false) }
    // The picked file's progress card above the composer: shown while it uploads and for a moment once it is done.
    var pendingUpload by remember { mutableStateOf<UploadUi?>(null) }
    fun upload(uri: android.net.Uri?, asPhoto: Boolean) {
        if (uri == null) return
        uploading = true
        val reply = replyTo
        scope.launch {
            val ui = kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) { describePick(context, uri) }
            pendingUpload = ui
            sendAttachment(context, uri, channelId, asPhoto, replyToId = reply?.id, onProgress = { s, t -> ui.report(s, t) })
                .onSuccess {
                    replyTo = null
                    ui.done = true
                    uploading = false
                    delay(if (ui.isImage) 3500 else 2600)
                    if (pendingUpload === ui) pendingUpload = null
                }
                .onFailure { pendingUpload = null; toast(it.message ?: "Couldn't send the file.") }
            uploading = false
        }
    }
    val pickMedia = rememberLauncherForActivityResult(ActivityResultContracts.PickVisualMedia()) { upload(it, true) }
    // OpenDocument takes several MIME filters, so Ogg audio reported as application/ogg shows up too.
    val pickAudio = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { upload(it, false) }
    val pickFile = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { upload(it, false) }

    val recorder = remember { VoiceRecorder(context) }
    val micPermission = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (!granted) toast("Allow microphone access in Settings to record voice messages.")
    }
    var recording by remember { mutableStateOf(false) }
    var elapsed by remember { mutableStateOf(0) }
    // A stopped recording waiting in the composer for review (play, trim) before it is sent.
    var pendingVoice by remember { mutableStateOf<VoiceRecorder.Result?>(null) }
    LaunchedEffect(recording) {
        elapsed = 0
        while (recording) { delay(1000); elapsed++ }
    }
    DisposableEffect(Unit) { onDispose { recorder.cancel(); pendingVoice?.file?.delete() } }
    var showVideoRecorder by remember { mutableStateOf(false) }
    // The admin sets the video length and size; asked once per chat, 60 s / 50 MB until the server answers or when it is an older one.
    var videoLimits by remember { mutableStateOf(VideoLimits()) }
    LaunchedEffect(Unit) { CoveApp.instance.apiClient.getServerInfo().onSuccess { videoLimits = it.videoLimits() } }
    if (showVideoRecorder) VideoMessageDialog(
        maxSeconds = videoLimits.maxSeconds,
        onDismiss = { showVideoRecorder = false },
        onSend = { f ->
            showVideoRecorder = false
            uploading = true
            scope.launch {
                val reply = replyTo
                runCatching { sendVideoFile(f, channelId, reply?.id, videoLimits) }.onSuccess { replyTo = null }.onFailure { toast(it.message ?: "Couldn't send the video.") }
                uploading = false
            }
        }
    )
    fun finishRecording() {
        recording = false
        val result = recorder.stop()
        if (result == null) { toast("Recording too short."); return }
        uploading = true
        val reply = replyTo
        scope.launch {
            runCatching { sendVoiceFile(result, channelId, reply?.id) }.onSuccess { replyTo = null }.onFailure { toast(it.message ?: "Couldn't send the voice message.") }
            uploading = false
        }
    }


    fun stopForPreview() {
        recording = false
        val result = recorder.stop()
        if (result == null) toast("Recording too short.") else pendingVoice = result
    }
    fun sendPending(result: VoiceRecorder.Result) {
        pendingVoice = null
        uploading = true
        val reply = replyTo
        scope.launch {
            runCatching { sendVoiceFile(result, channelId, reply?.id) }.onSuccess { replyTo = null }.onFailure { toast(it.message ?: "Couldn't send the voice message.") }
            uploading = false
        }
    }

    fun sendSticker(packId: String, item: com.cove.chat.data.model.PackItem) {
        val reply = replyTo
        scope.launch {
            val ok = ws.sendChatMessage(channelId, com.cove.chat.emoji.StickerLogic.encode(packId, item), type = "sticker", replyToId = reply?.id)
            if (ok) { replyTo = null; listState.scrollToItem(0) } else toast("Couldn't send. Check your connection and try again.")
        }
    }

    fun sendGifMessage(gif: com.cove.chat.data.model.GifResult) {
        val reply = replyTo
        scope.launch {
            sendGif(channelId, gif, reply?.id)
                .onSuccess { replyTo = null; listState.scrollToItem(0) }
                .onFailure { toast(com.cove.chat.ui.components.t("Couldn't send the GIF.")) }
        }
    }

    /** Encrypts the typed text exactly like [send] does and hands it to the server to send at [sendAtMillis]. */
    fun scheduleSend(sendAtMillis: Long) {
        val text = input.trim()
        if (text.isEmpty() || scheduleBusy) return
        val reply = replyTo
        val mentions = MentionExtractor.extract(text, mentionMembers, me, MentionLogic.canMentionAll(channel))
        scheduleBusy = true
        scope.launch {
            val enc = CryptoManager.encryptMessage(channelId, text)
            if (enc == null) {
                toast("Couldn't send. Check your connection and try again.")
                scheduleBusy = false
                return@launch
            }
            val preview = composerPreview.payloadFor(channelId, text)
            api.scheduleMessage(
                channelId,
                com.cove.chat.data.model.ScheduleRequest(
                    ciphertext = enc.first, nonce = enc.second, replyToId = reply?.id, mentions = mentions.userIds,
                    mentionEveryone = mentions.everyone, mentionHere = mentions.here, preview = preview,
                    sendAt = com.cove.chat.data.model.ScheduledLogic.toRfc3339(sendAtMillis)
                )
            ).onSuccess {
                ws.noteScheduled(it)
                // The text left the box without being sent, so the server's draft is deleted explicitly.
                drafts.cleared(channelId)
                input = ""
                replyTo = null
                scheduleOpen = false
                toast(com.cove.chat.ui.components.t("Message scheduled for") + " " + formatScheduleTime(sendAtMillis))
            }.onFailure { toast(it.message ?: "Couldn't change the scheduled message.") }
            scheduleBusy = false
        }
    }

    fun send() {
        val text = input.trim()
        if (text.isEmpty() || slowRemaining > 0) return
        val edit = editing
        val reply = replyTo
        // A known /command goes to its bot as an interaction instead of being posted as a message.
        if (edit == null && botsSupported && text.startsWith("/")) {
            val parsed = com.cove.chat.bots.BotLogic.parseSlashInput(text, commands) { name ->
                mentionMembers.firstOrNull { it.username.equals(name, ignoreCase = true) }?.id
            }
            when (parsed) {
                is com.cove.chat.bots.BotLogic.Parsed.Ok -> {
                    input = ""
                    scope.launch {
                        interact(
                            com.cove.chat.bots.InteractionRequest(
                                type = "command", botId = parsed.command.botId, command = parsed.command.name, options = parsed.options.ifEmpty { null }
                            ), parsed.command.botUsername
                        )
                    }
                    return
                }
                is com.cove.chat.bots.BotLogic.Parsed.Error -> {
                    val what = when (parsed.reason) {
                        com.cove.chat.bots.BotLogic.Reason.Missing -> "Missing value for \"${parsed.option}\"."
                        com.cove.chat.bots.BotLogic.Reason.Invalid -> "\"${parsed.option}\" has an invalid value."
                        com.cove.chat.bots.BotLogic.Reason.UnknownOption -> "Unexpected value \"${parsed.option}\"."
                        com.cove.chat.bots.BotLogic.Reason.NotAChoice -> "\"${parsed.option}\" must be one of its listed choices."
                    }
                    toast(com.cove.chat.ui.components.t(what) + " " + com.cove.chat.bots.BotLogic.usageLine(parsed.command))
                    return
                }
                com.cove.chat.bots.BotLogic.Parsed.None -> Unit
            }
        }
        val mentions = MentionExtractor.extract(text, mentionMembers, me, MentionLogic.canMentionAll(channel))
        scope.launch {
            val preview = if (edit == null) composerPreview.payloadFor(channelId, text) else null
            val ok = if (edit != null) ws.editMessage(channelId, edit.id, text, mentions)
            else ws.sendChatMessage(channelId, text, replyToId = reply?.id, mentions = mentions, preview = preview)
            if (ok) {
                // The server removes the draft with the message; this only settles a save still on its way.
                if (edit == null) drafts.sent(channelId)
                input = ""
                editing = null
                replyTo = null
                listState.scrollToItem(0)
            } else toast("Couldn't send. Check your connection and try again.")
        }
    }
    Column(
        Modifier
            .fillMaxSize()
            .background(c.chatCanvas)
            .navigationBarsPadding()
            .imePadding()
    ) {
        // Top bar: the card colour also fills the status-bar inset so it blends into the system bar.
        Column(Modifier.fillMaxWidth().background(c.chatCanvas).statusBarsPadding()) {
            if (selecting) SelectionBar(
                count = selectedIds.size, actions = selectionActions(selectedMessages.map { SelectedMessage(it.senderId, it.type) }, isAdmin = myRole >= 10), me = me,
                onClose = { selectedIds = emptySet() },
                onReply = { replyTo = selectedMessages.first(); editing = null; selectedIds = emptySet() },
                onCopy = {
                    (context.getSystemService(android.content.Context.CLIPBOARD_SERVICE) as android.content.ClipboardManager)
                        .setPrimaryClip(android.content.ClipData.newPlainText("message", selectedMessages.joinToString("\n") { bodyOf(it) }))
                    selectedIds = emptySet()
                    toast("Copied")
                },
                onForward = { forwardMsgs = selectedMessages; selectedIds = emptySet() },
                onSave = if (isSaved) null else ({ val batch = selectedMessages; selectedIds = emptySet(); saveToSaved(batch) }),
                onEdit = { val target = selectedMessages.first(); editing = target; replyTo = null; input = bodyOf(target); selectedIds = emptySet() },
                onDelete = { confirmDelete = true }
            ) else if (searching) ChatSearchTopBar(
                filters = filters, onQuery = { filters = filters.copy(query = it) },
                onFilters = { filtersOpen = true }, onClose = ::closeSearch
            ) else Row(
                Modifier.fillMaxWidth().height(56.dp).padding(end = 4.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(Modifier.size(48.dp).clip(CircleShape).clickable(onClick = onBack), contentAlignment = Alignment.Center) {
                    Icon(CoveStyledIcons.ChevronLeft, "Back", tint = c.textPrimary, modifier = Modifier.size(26.dp))
                }
                // Avatar + title open the profile (person for a DM, group profile otherwise), like the web header.
                Row(Modifier.weight(1f).fillMaxHeight().clickable(enabled = !isSaved) { showProfile = true }, verticalAlignment = Alignment.CenterVertically) {
                if (isDm) {
                    UserAvatar(channel?.members?.firstOrNull { it != me } ?: channelId, size = 38.dp, avatarId = channel?.memberAvatars?.get(channel?.members?.firstOrNull { it != me }))
                } else {
                    com.cove.chat.ui.components.ChannelAvatar(channelId, title, channel?.avatarId, size = 38.dp, saved = isSaved)
                }
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.Center) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(title, color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 1.2.em, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                        if (isDm && channel?.members?.firstOrNull { it != me }?.let { channel?.memberVerified?.get(it) } == true) {
                            Spacer(Modifier.width(5.dp))
                            com.cove.chat.ui.components.VerifiedBadgeIcon()
                        }
                        if (remoteDomain != null) {
                            Spacer(Modifier.width(6.dp))
                            com.cove.chat.ui.components.RemoteBadge(remoteDomain)
                        } else if (sharedWith.isNotEmpty()) {
                            Spacer(Modifier.width(6.dp))
                            com.cove.chat.ui.components.SharedBadge(sharedWith)
                        }
                    }
                    if (!isDm && !isSaved) Text(com.cove.chat.ui.components.countOf(channel?.members?.size ?: 0, "member"), color = c.textMuted, fontSize = CoveType.caption.fontSize, lineHeight = 1.2.em, maxLines = 1)
                }
                }
                CoveIconButton(CoveStyledIcons.Search, "Search", { searching = true }, size = 48.dp, iconSize = 22.dp)
                val botPeer = channel?.takeIf { it.isDirectMessage }?.members?.firstOrNull { it != me }?.takeIf { channel?.memberBots?.get(it) == true }
                if (botPeer != null) Box {
                    CoveIconButton(CoveStyledIcons.MoreVertical, "Bot chat options", { botMenuOpen = true }, size = 48.dp, iconSize = 21.dp)
                    DropdownMenu(expanded = botMenuOpen, onDismissRequest = { botMenuOpen = false }) {
                        DropdownMenuItem(text = { Text(if (chatMuted) "Unmute" else "Mute…") }, onClick = { botMenuOpen = false; if (chatMuted) saveMute(null, unmute = true) else muteSheet = true })
                        DropdownMenuItem(text = { Text("Files") }, onClick = { botMenuOpen = false; showFilesDlg = true })
                        DropdownMenuItem(text = { Text("Export chat") }, onClick = { botMenuOpen = false; showExport = true })
                        DropdownMenuItem(text = { Text("Clear history") }, onClick = { botMenuOpen = false; botConfirm = "clear" })
                        DropdownMenuItem(text = { Text("Remove conversation") }, onClick = { botMenuOpen = false; botConfirm = "remove" })
                        DropdownMenuItem(text = { Text("Block bot", color = MaterialTheme.colorScheme.error) }, onClick = { botMenuOpen = false; botConfirm = "block" })
                    }
                }
                // Every other chat (channel or direct message) has one overflow item: Export chat.
                if (botPeer == null && !isSaved && channel != null) Box {
                    CoveIconButton(CoveStyledIcons.MoreVertical, "Chat options", { exportMenuOpen = true }, size = 48.dp, iconSize = 21.dp)
                    DropdownMenu(expanded = exportMenuOpen, onDismissRequest = { exportMenuOpen = false }) {
                        DropdownMenuItem(text = { Text(if (chatMuted) "Unmute" else "Mute…") }, onClick = { exportMenuOpen = false; if (chatMuted) saveMute(null, unmute = true) else muteSheet = true })
                        DropdownMenuItem(text = { Text("Files") }, onClick = { exportMenuOpen = false; showFilesDlg = true })
                        DropdownMenuItem(text = { Text("Export chat") }, onClick = { exportMenuOpen = false; showExport = true })
                    }
                }
                // Saved Messages offers nothing but Clear history (no members, invite, rename, calls or delete).
                if (isSaved) Box {
                    CoveIconButton(CoveStyledIcons.MoreVertical, "Saved Messages options", { savedMenuOpen = true }, size = 48.dp, iconSize = 21.dp)
                    DropdownMenu(expanded = savedMenuOpen, onDismissRequest = { savedMenuOpen = false }) {
                        DropdownMenuItem(text = { Text("Files") }, onClick = { savedMenuOpen = false; showFilesDlg = true })
                        DropdownMenuItem(text = { Text("Clear history") }, onClick = { savedMenuOpen = false; botConfirm = "clear" })
                    }
                }
                // Members, settings and calling live in the profile (tap the header), so the bar is just search and a
                // stray tap cannot start a call.
            }
            SectionDivider()
        }

        if (searching) {
            ChatSearchNavigator(
                filters = filters, total = searchResults.size, position = searchPos, scanning = searchIndex.scanning, listOpen = showSearchList,
                onOlder = { resultPos = com.cove.chat.data.model.SearchNavLogic.older(searchPos, searchResults.size) },
                onNewer = { resultPos = com.cove.chat.data.model.SearchNavLogic.newer(searchPos, searchResults.size) },
                onToggleList = { showSearchList = !showSearchList }
            )
            if (filtersOpen) ChatSearchFilterSheet(
                channel, ::nameOf, { channel?.memberAvatars?.get(it) }, filters, onChange = { filters = it }, onDismiss = { filtersOpen = false }
            )
        }

        // Persistent voice-note player (shown while a voice note is loaded), like the web top player bar
        VoicePlayerBar()

        // Pinned bar: the current pin and "Pinned 2/5"; a tap jumps to it and moves on to the next older pin.
        PinnedBar(
            pins = pins, index = pinIndex, textOf = pinText,
            onTap = {
                val current = com.cove.chat.data.model.PinLogic.clamp(pinIndex, pins.size)
                pins.getOrNull(current)?.let { jumpTo(it.messageId) }
                pinIndex = com.cove.chat.data.model.PinLogic.nextIndex(current, pins.size)
            },
            onList = { pinsListOpen = true }
        )
        if (pinsListOpen) PinnedListDialog(
            pins = pins, textOf = pinText, senderOf = { nameOf(it.message.senderId) }, canUnpin = canPinHere,
            onJump = { p -> pinsListOpen = false; jumpTo(p.messageId) },
            onUnpin = { p -> setPinned(p.message, false) },
            onDismiss = { pinsListOpen = false }
        )

        // Messages (reversed: index 0 is the newest, drawn at the bottom)
        Box(Modifier.weight(1f).fillMaxWidth()) {
        // The wallpaper is its own layer behind the list, baked once; it does not scroll or recompose with the messages.
        com.cove.chat.ui.components.ChatWallpaperLayer(Modifier.fillMaxSize())
        LazyColumn(
            state = listState,
            reverseLayout = true,
            modifier = Modifier.fillMaxSize()
        ) {
            items(shown.size, key = { shown[it].id }) { i ->
                val m = shown[i]
                val older = shown.getOrNull(i + 1)
                val newDay = older == null || older.localDate() != m.localDate()
                val bubblesOn = com.cove.chat.ui.components.MessageLayoutSettings.bubbles
                val sameBlock = older != null && !newDay && older.senderId == m.senderId &&
                    ((parseInstant(m.sentAt)?.epochSecond ?: 0) - (parseInstant(older.sentAt)?.epochSecond ?: 0)) < 300 &&
                    // In bubbles a reply starts a new block, like the web feed.
                    !(bubblesOn && m.replyToId != null)
                val newer = shown.getOrNull(i - 1)
                val isLastOfBlock = newer == null || !(
                    newer.senderId == m.senderId && newer.localDate() == m.localDate() && newer.replyToId == null && firstUnread?.id != newer.id &&
                        ((parseInstant(newer.sentAt)?.epochSecond ?: 0) - (parseInstant(m.sentAt)?.epochSecond ?: 0)) < 300
                    )
                Column(Modifier.fillMaxWidth()) {
                    if (newDay) m.localDate()?.let { DaySeparator(dayLabel(it).let { s -> if (s == "Today" || s == "Yesterday") s else com.cove.chat.ui.components.ltr(s) }) }
                    val startsUnread = firstUnread?.id == m.id
                    if (startsUnread) unreadAnchor?.let { UnreadDivider(it.count) }
                    MessageRow(
                        m = m,
                        author = nameOf(m.senderId),
                        isBot = channel?.memberBots?.get(m.senderId) == true,
                        botParent = channel?.memberBotParents?.get(m.senderId),
                        botVerified = channel?.memberVerified?.get(m.senderId) == true,
                        remoteDomain = if (m.senderId != me) channel?.remoteDomainOf(m.senderId) else null,
                        deliveryDomain = if (m.senderId == me) sharedWith.takeIf { it.isNotEmpty() }?.joinToString(", ") else null,
                        botPendingId = botPending,
                        botDoneId = botDone,
                        onBotPress = { customId ->
                            scope.launch {
                                interact(
                                    com.cove.chat.bots.InteractionRequest(type = "button", botId = m.senderId, messageId = m.id, customId = customId),
                                    nameOf(m.senderId), customId
                                )
                            }
                        },
                        avatarId = channel?.memberAvatars?.get(m.senderId),
                        showHeader = !sameBlock || startsUnread,
                        bubbles = bubblesOn, isDm = isDm || isSaved, last = isLastOfBlock,
                        seen = seenInfo[m.id],
                        onOpenSeen = { seenOpenId = m.id },
                        selected = m.id in selectedIds,
                        selecting = selecting,
                        highlighted = highlightId == m.id || searchHitId == m.id,
                        quoted = m.replyToId?.let { rid -> messages.firstOrNull { it.id == rid } },
                        quotedAuthor = m.replyToId?.let { rid -> messages.firstOrNull { it.id == rid }?.let { nameOf(it.senderId) } },
                        keyVersion = keyVersion,
                        onQuoteClick = { m.replyToId?.let { jumpTo(it) } },
                        document = channel?.isSystemChat == true,
                        mentionsMe = MentionLogic.mentionsMe(m, me),
                        strongMentions = strongMentionNames,
                        highlightTerm = if (searchHitId == m.id) filters.query.trim() else "",
                        onOpenChat = onOpenChat,
                        onInvite = { inviteDialog = it },
                        onMention = { u ->
                            val member = mentionMembers.firstOrNull { it.username.equals(u, ignoreCase = true) }
                            if (member != null && !member.isBot) profileMention = member
                            else com.cove.chat.bots.BotDiscoveryLogic.refOf(u)?.let { profileLookup = it }
                        },
                        onOpenSender = {
                            if (channel?.memberBots?.get(m.senderId) == true) botProfileId = m.senderId
                            else profileMention = MentionMember(m.senderId, nameOf(m.senderId), channel?.memberAvatars?.get(m.senderId))
                        },
                        // A tap only matters once selecting; starting a selection is a long press, like Telegram.
                        onTap = { if (selecting) selectedIds = toggleSelected(selectedIds, m.id) },
                        onLongPress = { if (selecting) selectedIds = toggleSelected(selectedIds, m.id) else reactTarget = m },
                        onToggleReaction = { emoji -> reactTo(m, emoji) },
                        onShowWho = { r -> whoTarget = m.id to r },
                        me = me,
                        myRole = myRole,
                        onPollVote = { index -> if (selecting) selectedIds = toggleSelected(selectedIds, m.id) else votePoll(m, index) },
                        onPollRetract = { setPollVotes(m, emptyList()) },
                        onPollClose = { pollCloseFor = m.id },
                        onPollVotes = { pollVotesFor = m.id },
                        onReply = { replyTo = m; editing = null; selectedIds = emptySet() },
                        onForward = { if (isForwardable(m.type)) forwardMsgs = listOf(m) else toast("This message cannot be forwarded.") }
                    )
                    // "X pinned a message" lines come from the pin list, drawn under the message they follow.
                    pinEvents[m.id]?.forEach { p -> PinEventLine(nameOf(p.pinnedBy)) { jumpTo(p.messageId) } }
                }
            }
            item(key = "welcome") {
                // An empty chat shows the start block once its first page has loaded, centred in the feed like the web.
                if (shown.isEmpty()) {
                    if (historyFresh) Box(Modifier.fillParentMaxSize(), contentAlignment = Alignment.Center) {
                        if (isSaved) SavedEmptyState() else WelcomeHeader(title, isDm)
                    }
                } else if (isSaved) SavedEmptyState() else WelcomeHeader(title, isDm)
            }
        }

        // Jump to the first unread message while its divider is outside the view.
        androidx.compose.animation.AnimatedVisibility(
            visible = unreadPill != 0,
            modifier = Modifier.align(Alignment.TopCenter).padding(top = 10.dp),
            enter = androidx.compose.animation.scaleIn() + androidx.compose.animation.fadeIn(),
            exit = androidx.compose.animation.scaleOut() + androidx.compose.animation.fadeOut()
        ) {
            UnreadPill(unreadAnchor?.count ?: 0, above = unreadPill == 1, onClick = { scope.launch { scrollToDivider(animated = true) } })
        }

        androidx.compose.animation.AnimatedVisibility(
            visible = showJump,
            modifier = Modifier.align(Alignment.BottomEnd).padding(12.dp),
            enter = androidx.compose.animation.scaleIn() + androidx.compose.animation.fadeIn(),
            exit = androidx.compose.animation.scaleOut() + androidx.compose.animation.fadeOut()
        ) {
            Box(contentAlignment = Alignment.TopEnd) {
                Box(
                    Modifier.padding(top = 6.dp).size(44.dp).clip(CircleShape).background(c.card).border(1.dp, c.border, CircleShape)
                        .clickable { scope.launch { listState.animateScrollToItem(0); newCount = 0 } },
                    contentAlignment = Alignment.Center
                ) { Icon(CoveStyledIcons.ChevronDown, "Scroll to latest", tint = c.textPrimary, modifier = Modifier.size(26.dp)) }
                if (newCount > 0) com.cove.chat.ui.components.CoveBadge(newCount)
            }
        }
        // Jump to the next unread mention (oldest first); the button shows how many are left and goes away at 0.
        androidx.compose.animation.AnimatedVisibility(
            visible = mentionCount > 0,
            modifier = Modifier.align(Alignment.BottomEnd).padding(end = 12.dp, bottom = if (showJump) 72.dp else 12.dp),
            enter = androidx.compose.animation.scaleIn() + androidx.compose.animation.fadeIn(),
            exit = androidx.compose.animation.scaleOut() + androidx.compose.animation.fadeOut()
        ) {
            val next = com.cove.chat.ui.components.t("Next mention")
            Box(contentAlignment = Alignment.TopEnd) {
                Box(
                    Modifier.padding(top = 6.dp).size(44.dp).clip(CircleShape).background(c.card).border(1.5.dp, MENTION_ROW_COLOR, CircleShape)
                        .semantics { contentDescription = next; role = androidx.compose.ui.semantics.Role.Button }
                        .clickable {
                            mentionCycler.next()?.let { id ->
                                jumpTo(id) { _ -> mentionCycler.reached(id); mentionCount = mentionCycler.count }
                            }
                        },
                    contentAlignment = Alignment.Center
                ) { Icon(CoveStyledIcons.AtSign, null, tint = MENTION_ROW_COLOR, modifier = Modifier.size(24.dp)) }
                if (mentionCount > 0) com.cove.chat.ui.components.CoveBadge(mentionCount)
            }
        }
        reactTarget?.let { t ->
            // Long-press sheet: quick reactions on top, then every action that fits this one message.
            val live = messages.firstOrNull { it.id == t.id } ?: t
            val acts = selectionActions(listOf(SelectedMessage(t.senderId, t.type)), isAdmin = myRole >= 10)
            val icons = CoveStyledIcons
            val sheetActions = buildList {
                add(MessageSheetAction(CoveStyledIcons.Reply, "Reply") { replyTo = t; editing = null; selectedIds = emptySet() })
                if (acts.canForward) add(MessageSheetAction(CoveStyledIcons.Forward, "Forward") { forwardMsgs = listOf(t) })
                if (acts.canCopy) add(MessageSheetAction(icons.Copy, "Copy") {
                    (context.getSystemService(android.content.Context.CLIPBOARD_SERVICE) as android.content.ClipboardManager)
                        .setPrimaryClip(android.content.ClipData.newPlainText("message", bodyOf(t)))
                    toast("Copied")
                })
                if (canPinHere) {
                    val pinned = pins.any { it.messageId == t.id }
                    add(MessageSheetAction(icons.Pin, if (pinned) "Unpin" else "Pin") { setPinned(t, !pinned) })
                }
                if (!isSaved && acts.canSave) add(MessageSheetAction(icons.Bookmark, "Save") { saveToSaved(listOf(t)) })
                if (acts.canEdit(me)) add(MessageSheetAction(icons.Edit, "Edit") { editing = t; replyTo = null; input = bodyOf(t); selectedIds = emptySet() })
                add(MessageSheetAction(icons.CheckCircle, "Select") { selectedIds = toggleSelected(selectedIds, t.id) })
                if (acts.canDelete(me)) add(MessageSheetAction(icons.Trash, "Delete", destructive = true) { deleteFromSheet = true; selectedIds = setOf(t.id); confirmDelete = true })
                if (com.cove.chat.data.model.ReportLogic.canReportMessage(t, me, channel)) add(MessageSheetAction(icons.Flag, "Report", destructive = true) { reportTarget = t })
            }
            MessageActionSheet(
                current = live.reactions,
                actions = sheetActions,
                seenRow = seenSheetRow(
                    seenInfo[t.id], channel?.isDirectMessage == true, ::nameOf, { channel?.memberAvatars?.get(it) }, { seenOpenId = t.id },
                    time = ::seenTime, date = { com.cove.chat.ui.components.ltr(dayLabel(it)) }
                ),
                onReact = { e -> reactTarget = null; reactTo(t, e) },
                onDismiss = { reactTarget = null }
            )
        }
        seenOpenId?.let { id ->
            val info = seenInfo[id]
            if (info == null || info.seenBy.isEmpty()) seenOpenId = null
            else SeenReadersDialog(info, ::nameOf, { channel?.memberAvatars?.get(it) }) { seenOpenId = null }
        }
        whoTarget?.let { (mid, r) ->
            // Read the live chip, so the list follows reactions that arrive while it is open.
            val live = messages.firstOrNull { it.id == mid }?.reactions?.firstOrNull { it.emoji == r.emoji }
            if (live == null) whoTarget = null
            else ReactionWhoDialog(live, ::nameOf) { whoTarget = null }
        }
        if (searchPanelOpen) {
            ChatSearchResultList(
                results = searchResults, current = searchPos, filters = filters, scanning = searchIndex.scanning,
                complete = searchIndex.complete, failed = searchIndex.failed,
                nameOf = ::nameOf, avatarOf = { channel?.memberAvatars?.get(it) },
                onPick = { i -> resultPos = i; showSearchList = false },
                onScanOlder = { searchRun++ },
                modifier = Modifier.fillMaxSize()
            )
        }
        }

        // @mention suggestions: tapping one inserts it (the web popup needed Enter).
        val mentionQuery = detectMention(input)
        if (mentionQuery != null) {
            MentionSuggestions(
                query = mentionQuery,
                members = filterMentionMembers(mentionMembers, me, mentionQuery),
                special = if (MentionLogic.canMentionAll(channel)) filterSpecialMentions(mentionQuery) else emptyList(),
                onPick = { input = applyMention(input, it.username) },
                onPickSpecial = { input = applyMention(input, it) }
            )
        }

        // Slash-command suggestions: tapping one inserts it.
        val slashTyped = if (botsSupported && mentionQuery == null) com.cove.chat.bots.BotLogic.slashQuery(input) else null
        val slashMatches = slashTyped?.let { com.cove.chat.bots.BotLogic.filterCommands(commands, it) }.orEmpty()
        if (slashMatches.isNotEmpty()) {
            SlashSuggestions(slashMatches, onPick = { input = com.cove.chat.bots.BotLogic.commandInsertText(it, commands) })
        }
        // A persistent action menu the user closed comes back from this strip.
        if (keyboardView.showToggle && activeKeyboard != null) {
            ActionMenuToggle(activeKeyboard.botUsername, onShow = { keyboardChoice = keyboardSig?.let { it to com.cove.chat.bots.BotLogic.KeyboardMode.Menu } })
        }

        if (typingText.isNotEmpty()) TypingIndicatorRow(typingText)
        LinkPreviewChip(composerPreview.state, onDismiss = { composerPreview.dismiss() })
        if (com.cove.chat.data.model.SlowModeLogic.isOn(channel) && channel?.isSystemChat != true) SlowModeHint(channel?.slowModeSeconds ?: 0, slowRemaining, exempt = com.cove.chat.data.model.SlowModeLogic.isExempt(myRole))
        pendingUpload?.let { u ->
            Box(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 6.dp), contentAlignment = Alignment.Center) {
                if (u.isImage) ImageUploadCard(u, onClose = { pendingUpload = null }) else FileUploadPill(u)
            }
        }

        if (restriction != null) {
            ComposerNotice(restriction)
        } else if (keyboardView.showMenu && activeKeyboard != null) {
            // The bot's action menu REPLACES the composer's input area until the user switches back to typing.
            ActionMenu(
                keyboard = activeKeyboard,
                pendingId = botPending,
                onTyping = { keyboardChoice = keyboardSig?.let { it to com.cove.chat.bots.BotLogic.KeyboardMode.Typing } },
                onPress = { id ->
                    scope.launch {
                        val ok = interact(com.cove.chat.bots.InteractionRequest(type = "keyboard", botId = activeKeyboard.botId, customId = id), activeKeyboard.botUsername, id)
                        if (ok) com.cove.chat.bots.BotLogic.modeAfterPress(activeKeyboard, keyboardMode)?.let { m -> keyboardChoice = keyboardSig?.let { it to m } }
                    }
                }
            )
        } else ChatInputBar(
            // Sticker packs cannot be shared with someone on another server; null hides the Stickers tab.
            onSendSticker = if (sharedWith.isEmpty()) ({ p, i -> sendSticker(p, i) }) else null,
            onSendGif = { g -> sendGifMessage(g) },
            input = input,
            onInputChange = { input = it },
            targetLabel = if (isDm) "@$title" else if (isSaved) title else "#$title",
            context = (replyTo ?: editing)?.let { InputContext(editing != null, nameOf(it.senderId), bodyOf(it), it.id) },
            onCancelContext = { replyTo = null; if (editing != null) { editing = null; input = "" } },
            onJumpToContext = { (replyTo ?: editing)?.let { jumpTo(it.id) } },
            uploading = uploading,
            recording = recording,
            elapsedSeconds = elapsed,
            onSend = { send() },
            onPickMedia = { pickMedia.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo)) },
            onPickAudio = { pickAudio.launch(arrayOf("audio/*", "application/ogg")) },
            onPickFile = { pickFile.launch("*/*") },
            onStartRecording = {
                if (androidx.core.content.ContextCompat.checkSelfPermission(context, android.Manifest.permission.RECORD_AUDIO) != android.content.pm.PackageManager.PERMISSION_GRANTED) {
                    micPermission.launch(android.Manifest.permission.RECORD_AUDIO)
                } else if (!uploading && recorder.start()) recording = true else toast("Couldn't start the microphone.")
            },
            onCancelRecording = { recording = false; recorder.cancel() },
            onFinishRecording = { finishRecording() },
            onStopRecording = { stopForPreview() },
            liveLevels = recorder.liveLevels,
            pendingVoice = pendingVoice,
            onSendPendingVoice = { sendPending(it) },
            onDiscardPendingVoice = { pendingVoice?.file?.delete(); pendingVoice = null },
            onVideo = { if (!uploading) showVideoRecorder = true },
            // A poll's votes are not relayed to another server, so polls are not offered in a shared chat.
            onPoll = if (sharedWith.isEmpty()) ({ pollCreateOpen = true }) else null,
            // Only plain text can be scheduled, never an edit, and not in a chat shared with another server.
            onSchedule = if (com.cove.chat.data.model.ScheduledLogic.available(channel, editing != null, input.isNotBlank())) ({ scheduleOpen = true }) else null,
            scheduledCount = scheduledHere.size,
            onOpenScheduled = { scheduledListOpen = true },
            slowModeWaitSeconds = slowRemaining,
            onFocusChange = { composerFocused = it }
        )
    }

    botConfirm?.let { action ->
        val botPeerId = channel?.members?.firstOrNull { it != me }.orEmpty()
        val botName = channel?.memberNames?.get(botPeerId) ?: "the bot"
        com.cove.chat.ui.components.CoveConfirmDialog(
            title = when (action) { "clear" -> "Clear history"; "remove" -> "Remove conversation"; else -> "Block bot" },
            message = when (action) {
                "clear" -> if (isSaved) "Clear everything in Saved Messages? This can't be undone."
                    else "Clear your messages with $botName? This only affects your side; $botName keeps its own copy. The chat stays in your list."
                "remove" -> "Remove the chat with $botName from your list? You can start it again from Explore > Bots; the old messages stay hidden."
                else -> "Block $botName? It can no longer message you or be started until you unblock it."
            },
            confirmLabel = when (action) { "clear" -> "Clear history"; "remove" -> "Remove conversation"; else -> "Block bot" },
            destructive = true,
            onDismiss = { botConfirm = null },
            onConfirm = {
                botConfirm = null
                scope.launch {
                    when (action) {
                        "clear" -> api.clearHistory(channelId).onSuccess {
                            messages = emptyList(); olderCursor = null; hasMore = false
                            com.cove.chat.data.local.ClientCache.writeMessages(channelId, emptyList())
                            toast("History cleared")
                        }.onFailure { toast(it.message ?: "Couldn't clear the history.") }
                        "remove" -> api.deleteChannel(channelId).onSuccess { toast("Conversation removed"); onBack() }
                            .onFailure { toast(it.message ?: "Couldn't remove the conversation.") }
                        else -> api.relationshipAction(botPeerId, "block").onSuccess { toast("$botName blocked") }
                            .onFailure { toast(it.message ?: "Couldn't block the bot.") }
                    }
                }
            }
        )
    }

    reportTarget?.let { m ->
        ReportDialog(onDismiss = { reportTarget = null }, channel = channel, message = m, chatMessages = messages)
    }
    if (muteSheet && !showProfile) MuteSheet(onDismiss = { muteSheet = false }, onPick = { d -> saveMute(d) })
    if (showExport) channel?.let { ch -> com.cove.chat.ui.screens.ExportChatDialog(ch, me, onDismiss = { showExport = false }) }
    // Files straight from the chat menu: the shared files list on its Files tab (web reaches it from the header in two clicks too).
    if (showFilesDlg) channel?.let { ch ->
        ChannelFilesDialog(ch, onDismiss = { showFilesDlg = false }, onJump = { id -> showFilesDlg = false; pendingJump = id }, initialTab = com.cove.chat.data.model.SharedTab.Files)
    }
    if (showProfile) {
        val peer = channel?.members?.firstOrNull { it != me }
        if (isDm && peer != null) {
            val peerIsBot = channel?.memberBots?.get(peer) == true
            DmProfileScreen(
                channel = channel!!, peerId = peer, username = title, avatarId = channel?.memberAvatars?.get(peer),
                muted = com.cove.chat.ui.screens.ChatListLogic.isMuted(channel!!, System.currentTimeMillis()),
                // A person on another server cannot be called, whispered to or befriended.
                remoteDomain = remoteDomain,
                canContact = channel?.isSystemChat != true,
                isSystem = channel?.isSystemChat == true,
                onDismiss = { showProfile = false },
                onCall = { video -> showProfile = false; onCallIn(channelId, title, video) },
                onWhisper = { showProfile = false; onStartWhisper(peer, title) },
                onSearch = { showProfile = false; searching = true },
                onMute = { d -> saveMute(d) },
                onUnmute = { saveMute(null, unmute = true) },
                onExport = { showProfile = false; showExport = true },
                // The app removes or clears a conversation only for bots.
                onClearHistory = if (peerIsBot) ({ showProfile = false; botConfirm = "clear" }) else null,
                onRemoveChat = if (peerIsBot) ({ showProfile = false; botConfirm = "remove" }) else null,
                onJump = { id -> showProfile = false; pendingJump = id }
            )
        } else channel?.let { ch ->
            ChannelProfileDialog(
                ch, me, onDismiss = { showProfile = false },
                onMembers = { showProfile = false; showMembers = true },
                onSettings = { showProfile = false; showSettings = true },
                onCall = if (ch.isSystemChat || ch.otherServers.isNotEmpty()) null else ({ showProfile = false; onStartCall(false) })
            )
        }
    }
    if (forwardMsgs.isNotEmpty()) {
        ForwardDialog(channelId, onDismiss = { forwardMsgs = emptyList() }, onPick = { target ->
            val batch = forwardMsgs
            forwardMsgs = emptyList()
            scope.launch {
                // One by one in reading order, so the copies arrive in the same order they were written.
                val ok = batch.all { forwardMessage(it, target) }
                toast(if (ok) (if (batch.size == 1) "Forwarded" else "Forwarded ${batch.size} messages") else "Couldn't forward the messages.")
            }
        })
    }

    if (confirmDelete) {
        val count = selectedMessages.size
        com.cove.chat.ui.components.CoveConfirmDialog(
            title = if (count == 1) "Delete message?" else "Delete $count messages?",
            message = "This removes ${if (count == 1) "it" else "them"} for everyone in the chat.",
            confirmLabel = "Delete",
            destructive = true,
            onConfirm = {
                confirmDelete = false
                deleteFromSheet = false
                val ids = selectedMessages.map { it.id }
                selectedIds = emptySet()
                scope.launch { if (!ids.all { ws.deleteMessage(channelId, it) }) toast("Couldn't delete every message.") }
            },
            onDismiss = { confirmDelete = false; if (deleteFromSheet) { deleteFromSheet = false; selectedIds = emptySet() } }
        )
    }

    if (scheduleOpen) ScheduleMessageDialog(onDismiss = { scheduleOpen = false }, onConfirm = { scheduleSend(it) }, busy = scheduleBusy)
    if (scheduledListOpen) channel?.let { ch -> ScheduledMessagesSheet(ch, mentionMembers, onDismiss = { scheduledListOpen = false }) }
    if (pollCreateOpen) CreatePollDialog(onDismiss = { pollCreateOpen = false }, onCreate = { body, settings -> createPoll(body, settings) })
    pollVotesFor?.let { id ->
        // The live message, so the list follows votes that arrive while it is open.
        val live = messages.firstOrNull { it.id == id }
        val pollBody = live?.let { com.cove.chat.polls.PollLogic.decodeBody(CryptoManager.decryptMessage(it.channelId, it.ciphertext, it.nonce)) }
        if (live?.poll == null || pollBody == null) pollVotesFor = null
        else PollVotesDialog(pollBody, live.poll, live.pollState, ::nameOf) { pollVotesFor = null }
    }
    pollCloseFor?.let { id ->
        com.cove.chat.ui.components.CoveConfirmDialog(
            title = "Close poll?",
            message = "Nobody will be able to vote after this. This can't be undone.",
            confirmLabel = "Close poll",
            destructive = true,
            onConfirm = {
                pollCloseFor = null
                scope.launch { if (!ws.sendPollClose(channelId, id)) toast("Couldn't send. Check your connection and try again.") }
            },
            onDismiss = { pollCloseFor = null }
        )
    }

    profileMention?.let { m ->
        MemberProfileDialog(
            userId = m.id, username = m.username, avatarId = m.avatarId,
            onDismiss = { profileMention = null },
            onOpenChat = { id, name -> profileMention = null; if (id != channelId) onOpenChat(id, name) },
            onCall = { id, name, video -> profileMention = null; onCallIn(id, name, video) },
            onStartWhisper = { id, name -> profileMention = null; onStartWhisper(id, name) },
            remoteDomain = channel?.remoteDomainOf(m.id),
            reportChannel = channel, isSystem = channel?.memberSystem?.get(m.id) == true
        )
    }

    profileLookup?.let { ref ->
        ProfileLookupDialog(
            ref = ref, onDismiss = { profileLookup = null },
            onOpenChat = { id, name -> profileLookup = null; if (id != channelId) onOpenChat(id, name) },
            onCall = { id, name, video -> profileLookup = null; onCallIn(id, name, video) },
            onStartWhisper = { id, name -> profileLookup = null; onStartWhisper(id, name) },
            reportChannel = channel
        )
    }
    botProfileId?.let { id ->
        BotProfileDialog(id, onDismiss = { botProfileId = null }, onOpenChat = { cid, name -> botProfileId = null; if (cid != channelId) onOpenChat(cid, name) })
    }

    inviteDialog?.let { code ->
        com.cove.chat.ui.components.CoveDialog(onDismiss = { inviteDialog = null }, title = "Invitation") {
            Box(Modifier.padding(16.dp)) {
                InviteCard(code, onOpenChannel = { id, name -> inviteDialog = null; onOpenChat(id, name) })
            }
        }
    }

    val reloadChannel: () -> Unit = {
        scope.launch { api.getChannels().onSuccess { l -> channel = l.firstOrNull { it.id == channelId } } }
    }
    if (showMembers) channel?.let { ch ->
        MembersDialog(
            ch, me, onDismiss = { showMembers = false }, onChanged = reloadChannel,
            onViewProfile = { id -> showMembers = false; profileMention = MentionMember(id, ch.memberNames[id] ?: "Unknown", ch.memberAvatars[id]) }
        )
    }
    if (showSettings) channel?.let {
        ChannelSettingsDialog(
            channel = it,
            me = me,
            onDismiss = { showSettings = false },
            onChanged = reloadChannel,
            onDeleted = { showSettings = false; onBack() },
            onJumpToMessage = { id -> showSettings = false; pendingJump = id },
            onLeave = {
                scope.launch {
                    api.leaveChannel(channelId, me).fold(
                        onSuccess = { showSettings = false; onBack() },
                        onFailure = { e -> toast(e.message ?: "Couldn't leave the channel.") }
                    )
                }
            }
        )
    }
}

/** "Today" pill between two hairlines (Rows), or a translucent card pill that reads on the wallpaper (bubbles). */
@Composable
internal fun DaySeparator(label: String) {
    val c = CoveTheme.extendedColors
    val bubbles = com.cove.chat.ui.components.MessageLayoutSettings.bubbles
    // Web: a 1px border-border/50 rule with a bg-background pill (border-border/50) centred on it.
    val hairline = c.border.copy(alpha = 0.5f)
    Box(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 24.dp), contentAlignment = Alignment.Center) {
        if (!bubbles) Box(Modifier.fillMaxWidth().height(1.dp).background(hairline))
        Text(
            label, color = if (bubbles) c.textPrimary.copy(alpha = 0.7f) else c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.SemiBold,
            modifier = Modifier
                .then(
                    if (bubbles) Modifier.chatCard(CircleShape)
                    else Modifier.clip(CircleShape).background(c.chatCanvas).border(1.dp, hairline, CircleShape)
                )
                .padding(horizontal = 12.dp, vertical = 2.dp)
        )
    }
}

/** Start of Saved Messages: a bookmark, what the chat is for and that only you see it. */
@Composable
private fun SavedEmptyState() {
    val c = CoveTheme.extendedColors
    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp).padding(top = 24.dp, bottom = 16.dp).introCard(), horizontalAlignment = Alignment.CenterHorizontally) {
        com.cove.chat.ui.components.SavedAvatar(64.dp)
        Spacer(Modifier.height(12.dp))
        Text("Save messages here", color = c.textPrimary, fontSize = 28.sp, fontWeight = FontWeight.Bold, lineHeight = 34.sp, textAlign = androidx.compose.ui.text.style.TextAlign.Center)
        Spacer(Modifier.height(6.dp))
        Text("Forward or save messages, files and notes here. Only you can see them.", color = c.textMuted, fontSize = CoveType.body.fontSize, textAlign = androidx.compose.ui.text.style.TextAlign.Center)
    }
}

/** The "beginning of this chat" block: the wallpaper fades out in a soft clearing behind it so the text reads on the clean base. */
@Composable
private fun Modifier.introCard(): Modifier =
    this.wallpaperClearing().padding(horizontal = 24.dp, vertical = 32.dp)

/** Start-of-conversation banner ("Welcome to #general!"). */
@Composable
private fun WelcomeHeader(title: String, isDm: Boolean) {
    val c = CoveTheme.extendedColors
    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp).padding(top = 24.dp, bottom = 16.dp).introCard(), horizontalAlignment = Alignment.CenterHorizontally) {
        // Like the web: a direct chat starts with the walkie-talkie illustration, a channel with the cups.
        com.cove.chat.ui.doodles.DoodleImage(
            if (isDm) com.cove.chat.ui.doodles.Doodle.DmStart else com.cove.chat.ui.doodles.Doodle.ChatStart,
            paper = c.card, modifier = Modifier.width(176.dp),
        )
        Spacer(Modifier.height(12.dp))
        Text(
            if (isDm) title else "Welcome to #$title!",
            color = c.textPrimary, fontSize = 28.sp, fontWeight = FontWeight.Bold, lineHeight = 34.sp, textAlign = androidx.compose.ui.text.style.TextAlign.Center
        )
        Spacer(Modifier.height(6.dp))
        Text(
            if (isDm) "This is the beginning of your direct message history with $title."
            else "This is the start of the #$title channel.",
            color = c.textMuted, fontSize = CoveType.body.fontSize, textAlign = androidx.compose.ui.text.style.TextAlign.Center
        )
    }
}


@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun MessageRow(
    m: Message,
    author: String,
    isBot: Boolean,
    /** For a sub-bot: the username of the bot that created it ("via @parent"). */
    botParent: String? = null,
    /** The author is an official (verified) bot: the verified badge goes before the BOT tag. */
    botVerified: Boolean = false,
    /** The author's home server when they are on another one (federation badge next to the name). */
    remoteDomain: String?,
    /** The other server of this federated DM when the message is your own; null otherwise (no delivery UI). */
    deliveryDomain: String?,
    /** Sent / seen state of this message when it is your own in a chat with "Seen" receipts; null otherwise. */
    seen: SeenLogic.Info?,
    onOpenSeen: () -> Unit,
    botPendingId: String?,
    botDoneId: String?,
    onBotPress: (customId: String) -> Unit,
    avatarId: String?,
    showHeader: Boolean,
    /** Chat bubbles instead of the flat rows; [isDm] hides names and avatars, [last] is the newest bubble of its block (avatar, tail). */
    bubbles: Boolean = false,
    isDm: Boolean = false,
    last: Boolean = true,
    selected: Boolean,
    selecting: Boolean,
    highlighted: Boolean,
    quoted: Message?,
    quotedAuthor: String?,
    keyVersion: Int,
    onQuoteClick: () -> Unit,
    onOpenChat: (channelId: String, name: String) -> Unit,
    onInvite: (code: String) -> Unit,
    onMention: (username: String) -> Unit,
    /** Tapping the sender's name or BOT tag opens their profile. */
    onOpenSender: () -> Unit = {},
    onTap: () -> Unit,
    onLongPress: () -> Unit,
    onToggleReaction: (String) -> Unit,
    onShowWho: (com.cove.chat.data.model.Reaction) -> Unit,
    onReply: () -> Unit,
    onForward: () -> Unit,
    me: String,
    myRole: Int,
    onPollVote: (index: Int) -> Unit,
    onPollRetract: () -> Unit,
    onPollClose: () -> Unit,
    onPollVotes: () -> Unit,
    // The Cove account's notices (release notes) are curated Markdown and render as documents.
    document: Boolean = false,
    // The message mentions the reader (named, @everyone or @here): tinted row with an accent bar, own @name drawn stronger.
    mentionsMe: Boolean = false,
    strongMentions: Set<String> = emptySet(),
    highlightTerm: String = ""
) {
    val c = CoveTheme.extendedColors
    // keyVersion forces a re-decrypt once the channel key has arrived over the socket.
    val text = remember(m.id, m.ciphertext, keyVersion) { bodyOf(m) }
    val emojiClass = if (m.type == "text") com.cove.chat.emoji.rememberEmojiMessageClass(text) else com.cove.chat.emoji.EmojiMessageClass.Normal
    // Swipe towards the end edge = reply, towards the start edge = forward (mirrored in RTL); springs back on release.
    val density = androidx.compose.ui.platform.LocalDensity.current
    val trigger = with(density) { 64.dp.toPx() }
    val maxDrag = with(density) { 96.dp.toPx() }
    // The pull is plain state written the moment a drag event arrives (not through a coroutine): letting go reads the
    // value the finger actually left, and the spring back starts from it.
    val swipe = remember { androidx.compose.runtime.mutableFloatStateOf(0f) }
    val swipeScope = rememberCoroutineScope()
    val sign = if (com.cove.chat.ui.components.AppLanguage.isRtl) -1f else 1f
    val haptic = androidx.compose.ui.platform.LocalHapticFeedback.current
    var crossed by remember { mutableStateOf(false) }
    val primary = MaterialTheme.colorScheme.primary
    val flash by androidx.compose.animation.animateColorAsState(
        if (highlighted) primary.copy(alpha = 0.2f) else Color.Transparent,
        androidx.compose.animation.core.tween(350), label = "jumpFlash"
    )
    val own = m.senderId == me
    val bubbleFg = com.cove.chat.ui.components.bubbleText(c, own)
    val bubbleLink = if (own) bubbleFg else c.link
    val lastLine = com.cove.chat.ui.components.rememberLastLine(m.id to text)
    val fileMeta = remember(m.id, m.ciphertext, keyVersion) { m.fileMeta()?.let { fm -> fm.copy(mime = resolveMime(fm.mime, fm.name)) } }
    // Delivery to the other server of a federated DM (own messages only): "delivered" is the tick at the
    // end of the last text line, "pending"/"failed" render as their own little row below the bubble.
    val delivery = deliveryDomain?.let { d -> m.delivery.takeIf { it.isNotBlank() }?.let { s -> d to s } }
    // Every own message carries a sent / seen status mark, except where delivery to another server stands in for it.
    val ownStatus = own && delivery == null
    val plainTextFlow = fileMeta == null && m.type != "invite" && m.type != "bot" && m.type != "sticker" && m.type != "poll" &&
        !(m.type == "text" && com.cove.chat.emoji.StickerLogic.parseShare(text) != null) &&
        com.cove.chat.data.remote.ApiStandard.isKnownMessageType(m.type) &&
        emojiClass is com.cove.chat.emoji.EmojiMessageClass.Normal
    // Seen / sent ticks stay where they are while the bubble content slides.
    val stay = Modifier
        .offset { androidx.compose.ui.unit.IntOffset(-swipe.floatValue.toInt(), 0) }
        // ... and fade out before the sliding text can reach them, back in as the bubble springs home.
        .graphicsLayer { alpha = (1f - kotlin.math.abs(swipe.floatValue) / (trigger * 0.4f)).coerceIn(0f, 1f) }
    @Composable
    fun TypeContent() {
                if (fileMeta != null) {
                    when (m.type) {
                        "voice" -> VoiceBubble(m.channelId, fileMeta, keyVersion, author)
                        "video" -> VideoBubble(m.channelId, fileMeta, keyVersion)
                        else -> when {
                            fileMeta.mime.startsWith("video/") -> VideoBubble(m.channelId, fileMeta, keyVersion)
                            // Music and other audio files play inline like voice notes; "send as file" keeps the card.
                            isInlineAudio(fileMeta.mime) && fileMeta.asDocument != true -> AudioFileBubble(m.channelId, fileMeta, keyVersion)
                            com.cove.chat.emoji.GifLogic.opensAsGif(fileMeta.gif, fileMeta.mime, fileMeta.size, fileMeta.asDocument) -> GifBubble(m.channelId, fileMeta, keyVersion)
                            isThemeFile(fileMeta) -> ThemeFileCard(m.channelId, fileMeta, keyVersion)
                            else -> FileBubble(m.channelId, fileMeta, keyVersion, date = m.timeLabel())
                        }
                    }
                } else if (m.type == "invite") {
                    // An invitation is a card with a Join button, never text or a link.
                    val inviteCode = remember(m.id, m.ciphertext, keyVersion) { parseInviteCode(CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce)) }
                    if (inviteCode != null) InviteCard(inviteCode, onOpenChat, Modifier.padding(top = 6.dp))
                    else Text("This invitation can't be shown.", color = c.textMuted, fontSize = CoveType.label.fontSize)
                } else if (m.type == "bot") {
                    // Text plus a glass button grid; callback buttons become interactions for the bot.
                    val botBody = remember(m.id, m.ciphertext, m.editedAt, keyVersion) { CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce) }
                    BotMessageView(botBody, onBotPress, botPendingId, botDoneId, Modifier.padding(top = 2.dp), onLongPress = onLongPress)
                    if (m.editedAt != null) Text("(edited)", color = c.textMuted, fontSize = 10.sp)
                } else if (m.type == "poll") {
                    // Question and options are in the ciphertext; the settings and the tally are plaintext next to it.
                    val pollBody = remember(m.id, m.ciphertext, keyVersion) {
                        com.cove.chat.polls.PollLogic.decodeBody(CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce))
                    }
                    PollCard(
                        body = pollBody, settings = m.poll, pollState = m.pollState, senderId = m.senderId, me = me, myRole = myRole,
                        onVote = onPollVote, onRetract = onPollRetract, onClosePoll = onPollClose, onViewVotes = onPollVotes, onLongPress = onLongPress
                    )
                } else if (m.type == "sticker") {
                    val sticker = remember(m.id, m.ciphertext, keyVersion) { com.cove.chat.emoji.StickerLogic.parse(CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce)) }
                    if (sticker != null) StickerBubble(sticker, Modifier.padding(top = 4.dp))
                    else Text("This sticker can't be shown.", color = c.textMuted, fontSize = CoveType.label.fontSize)
                } else if (m.type == "text" && com.cove.chat.emoji.StickerLogic.parseShare(text) != null) {
                    PackShareCard(com.cove.chat.emoji.StickerLogic.parseShare(text)!!)
                } else if (!com.cove.chat.data.remote.ApiStandard.isKnownMessageType(m.type)) {
                    // A type from a newer Cove: keep it in the timeline as a placeholder instead of showing raw data.
                    Text("This message needs a newer version of Cove", color = c.textMuted, fontSize = CoveType.label.fontSize)
                } else if (emojiClass !is com.cove.chat.emoji.EmojiMessageClass.Normal && m.type == "text") {
                    // One animated emoji, or up to three jumbo ones: large, no bubble, tap replays the animation.
                    com.cove.chat.emoji.BigEmojiMessage(emojiClass, text)
                } else if (bubbles) {
                    // The time and ticks are the bubble's meta (see BubbleBody), so the text carries no end badge.
                    MessageText(
                        text, color = bubbleFg, fontSize = CoveType.body.fontSize, linkColor = bubbleLink,
                        onMention = onMention, onInvite = onInvite, onLongPress = onLongPress,
                        document = document,
                        strongMentions = if (mentionsMe) strongMentions else emptySet(),
                        highlightTerm = highlightTerm,
                        onTextLayout = { lastLine.layout = it }
                    )
                } else Row(verticalAlignment = Alignment.Bottom) {
                    MessageText(
                        text, color = c.textPrimary, fontSize = CoveType.body.fontSize, linkColor = CoveTheme.extendedColors.link,
                        modifier = Modifier.weight(1f, fill = false), onMention = onMention, onInvite = onInvite, onLongPress = onLongPress,
                        document = document,
                        strongMentions = if (mentionsMe) strongMentions else emptySet(),
                        highlightTerm = highlightTerm,
                        endBadge = when {
                            delivery?.second == "delivered" -> ({ Box(stay) { com.cove.chat.ui.components.DeliveryTick(delivery!!.first) } })
                            ownStatus -> ({ Box(stay) { OwnStatus(seen, onOpenSeen) } })
                            else -> null
                        }
                    )
                    if (m.editedAt != null) {
                        Spacer(Modifier.width(6.dp))
                        Text("(edited)", color = c.textMuted, fontSize = 10.sp)
                    }
                }
                // A channel invite in the text gets a card with the channel's details and a Join / Open button.
                if (fileMeta == null) InviteLinks.code(text)?.let { InviteCard(it, onOpenChat, Modifier.padding(top = 6.dp)) }
                // Link preview card: decrypted from the message's own `preview` field, never fetched by the reader.
                if (m.type == "text" && m.preview != null) MessageLinkPreview(m.channelId, text, m.preview, keyVersion, Modifier.padding(top = 6.dp))
    }

    @Composable
    fun BubbleContent() {
        val claim: com.cove.chat.ui.components.BubbleClaim? = when {
            fileMeta != null -> when {
                m.type == "voice" -> com.cove.chat.ui.components.BubbleClaim.Inline
                m.type == "video" || fileMeta.mime.startsWith("video/") -> com.cove.chat.ui.components.BubbleClaim.Bare
                isInlineAudio(fileMeta.mime) && fileMeta.asDocument != true -> com.cove.chat.ui.components.BubbleClaim.Inline
                com.cove.chat.emoji.GifLogic.opensAsGif(fileMeta.gif, fileMeta.mime, fileMeta.size, fileMeta.asDocument) -> com.cove.chat.ui.components.BubbleClaim.Bleed
                isThemeFile(fileMeta) -> com.cove.chat.ui.components.BubbleClaim.Inline
                fileMeta.mime.startsWith("image/") && !fileMeta.mime.contains("svg") -> com.cove.chat.ui.components.BubbleClaim.Bleed
                else -> com.cove.chat.ui.components.BubbleClaim.Inline
            }
            m.type == "invite" || m.type == "bot" || m.type == "poll" -> com.cove.chat.ui.components.BubbleClaim.Inline
            m.type == "sticker" -> com.cove.chat.ui.components.BubbleClaim.Bare
            m.type == "text" && com.cove.chat.emoji.StickerLogic.parseShare(text) != null -> com.cove.chat.ui.components.BubbleClaim.Inline
            !com.cove.chat.data.remote.ApiStandard.isKnownMessageType(m.type) -> null
            emojiClass !is com.cove.chat.emoji.EmojiMessageClass.Normal && m.type == "text" -> com.cove.chat.ui.components.BubbleClaim.Bare
            else -> null
        }
        val bleed = claim == com.cove.chat.ui.components.BubbleClaim.Bleed
        val grouped = !showHeader
        val tail = last && claim != com.cove.chat.ui.components.BubbleClaim.Bare && !bleed
        val shape = remember(own, grouped, tail) { com.cove.chat.ui.components.BubbleShape(own, grouped, tail) }
        val hasChips = m.reactions.isNotEmpty()
        val showName = !own && !isDm && showHeader
        val hasHeader = showName || m.replyToId != null
        val placement = when {
            bleed -> com.cove.chat.ui.components.MetaPlacement.None
            // A link preview card hangs under the text: the time and ticks go to the row under the card, not up on the text line.
            // An invite link in the text gets a Join card under it, so the same goes: the card is part of the main content, and a
            // time tucked "after the last line" would be placed over the card's button.
            claim == null && plainTextFlow && m.type == "text" && m.preview == null && InviteLinks.code(text) == null -> com.cove.chat.ui.components.MetaPlacement.Flow
            else -> com.cove.chat.ui.components.MetaPlacement.Row
        }
        val metaColor = if (claim == com.cove.chat.ui.components.BubbleClaim.Bare) c.textMuted else com.cove.chat.ui.components.bubbleMetaColor(c, own)
        val accent = if (own) bubbleFg else c.link
        val timeContent: @Composable () -> Unit = {
            Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
                val tone = com.cove.chat.ui.components.LocalBubbleMeta.current ?: metaColor
                if (m.editedAt != null) Text("(edited)", color = tone, fontSize = 11.sp, maxLines = 1)
                Text(com.cove.chat.ui.components.ltr(m.timeLabel()), color = tone, fontSize = 11.sp, maxLines = 1)
                when {
                    delivery?.second == "delivered" -> com.cove.chat.ui.components.DeliveryTick(delivery.first)
                    ownStatus -> OwnStatus(seen, onOpenSeen)
                }
            }
        }
        val maxBubble = (androidx.compose.ui.platform.LocalConfiguration.current.screenWidthDp * 0.85f).dp
        Box(
            Modifier
                .fillMaxWidth()
                .offset { androidx.compose.ui.unit.IntOffset(swipe.floatValue.toInt(), 0) }
                .combinedClickable(onClick = onTap, onLongClick = onLongPress)
                .padding(start = 12.dp, end = 12.dp, top = if (grouped) 3.dp else 7.dp, bottom = 3.dp) // 14dp: the 8.6dp tail tip hangs outside the bubble and must stay on screen
        ) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.Bottom) {
                if (selecting) Box(Modifier.width(34.dp).padding(start = 4.dp, bottom = 6.dp)) { SelectCheck(selected) }
                Row(
                    Modifier.weight(1f),
                    horizontalArrangement = if (own) Arrangement.End else Arrangement.Start,
                    verticalAlignment = Alignment.Bottom
                ) {
                    // Others sit on the leading side; in groups the avatar stands beside the last bubble of a block.
                    if (!own && !isDm) Box(Modifier.width(40.dp)) { if (last) UserAvatar(m.senderId, size = 32.dp, avatarId = avatarId) }
                    Column(Modifier.widthIn(max = maxBubble), horizontalAlignment = if (own) Alignment.End else Alignment.Start) {
                        Box(
                            (if (bleed) Modifier.width(280.dp) else Modifier)
                                .then(if (claim == com.cove.chat.ui.components.BubbleClaim.Bare) Modifier else Modifier.bubbleSurface(shape, com.cove.chat.ui.components.bubbleFill(c, own), com.cove.chat.ui.components.bubbleShadow(c)))
                                .then(if (bleed) Modifier.clip(shape) else Modifier)
                                .padding(com.cove.chat.ui.components.bubblePadding(claim))
                        ) {
                            com.cove.chat.ui.components.ProvideBubble(
                                com.cove.chat.ui.components.BubbleScope(own, claim, hasHeader, timeContent, overlayTime = !hasChips),
                                metaColor
                            ) {
                                val inset = if (bleed) Modifier.padding(horizontal = 14.dp, vertical = 8.dp) else Modifier
                                com.cove.chat.ui.components.BubbleBody(
                                    placement = placement, lastLine = lastLine,
                                    header = if (!hasHeader) null else ({
                                        Column(inset) {
                                            if (showName) Row(Modifier.clickable(onClick = onOpenSender), verticalAlignment = Alignment.CenterVertically) {
                                                Text(
                                                    author, color = com.cove.chat.ui.components.senderNameColor(m.senderId, c.dark), fontSize = 13.sp,
                                                    fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis,
                                                    style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content)
                                                )
                                                if (isBot) { Spacer(Modifier.width(6.dp)); com.cove.chat.ui.components.BotBadge(parent = botParent, verified = botVerified) }
                                                if (remoteDomain != null) { Spacer(Modifier.width(6.dp)); com.cove.chat.ui.components.RemoteBadge(remoteDomain) }
                                            }
                                            if (m.replyToId != null) {
                                                // An accent bar plus the original's name and text: no box inside the bubble.
                                                Row(
                                                    Modifier.padding(vertical = 2.dp).height(androidx.compose.foundation.layout.IntrinsicSize.Min).clickable(onClick = onQuoteClick)
                                                ) {
                                                    Box(Modifier.width(3.dp).fillMaxHeight().clip(androidx.compose.foundation.shape.RoundedCornerShape(2.dp)).background(accent))
                                                    Column(Modifier.padding(start = 8.dp)) {
                                                        Text(quotedAuthor ?: "Original message", color = accent, fontSize = 13.sp, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis, style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content))
                                                        Text(quoted?.let { bodyOf(it) } ?: "Tap to find the original", color = bubbleFg.copy(alpha = 0.8f), fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis, style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content))
                                                    }
                                                }
                                            }
                                        }
                                    }),
                                    chips = if (!hasChips) null else ({
                                        Box(inset) { ReactionChips(m.reactions, onToggleReaction, onShowWho, ownBubble = own) }
                                    }),
                                    meta = timeContent,
                                    main = { Column { TypeContent() } }
                                )
                            }
                        }
                        // Waiting / failed delivery to the other server sits under the bubble.
                        if (delivery != null && delivery.second != "delivered") {
                            com.cove.chat.ui.components.DeliveryStatusLine(
                                domain = delivery.first, state = delivery.second, error = m.deliveryError, modifier = Modifier.padding(top = 2.dp)
                            )
                        }
                    }
                }
            }
        }
    }

    // The outer box never moves: it carries the selected / jump / mention washes edge to edge, so the highlight stays
    // put (and adjacent selected rows join into one band) while the content slides, and it owns the drag so the
    // finger's position is not measured against a box that moves under it.
    Box(
        Modifier
            .fillMaxWidth()
            .background(if (selected) primary.copy(alpha = 0.16f) else flash)
            .then(
                if (!mentionsMe) Modifier else Modifier.drawBehind {
                    drawRect(MENTION_ROW_COLOR.copy(alpha = 0.12f))
                    val bar = 3.dp.toPx()
                    val x = if (layoutDirection == androidx.compose.ui.unit.LayoutDirection.Rtl) size.width - bar else 0f
                    drawRect(MENTION_ROW_COLOR, topLeft = androidx.compose.ui.geometry.Offset(x, 0f), size = androidx.compose.ui.geometry.Size(bar, size.height))
                }
            )
            .then(
                // No swipe while picking messages: a tap toggles, a drag would only fight the selection.
                if (selecting) Modifier else Modifier.pointerInput(sign, trigger) {
                    detectHorizontalDragGestures(
                        onDragStart = { crossed = false },
                        onDragEnd = {
                            val action = SwipeLogic.action(swipe.floatValue, trigger, sign)
                            crossed = false
                            swipeScope.launch {
                                when (action) {
                                    SwipeLogic.Action.Reply -> onReply()
                                    SwipeLogic.Action.Forward -> onForward()
                                    SwipeLogic.Action.None -> Unit
                                }
                                androidx.compose.animation.core.animate(swipe.floatValue, 0f, animationSpec = androidx.compose.animation.core.spring(stiffness = androidx.compose.animation.core.Spring.StiffnessMedium)) { v, _ -> swipe.floatValue = v }
                            }
                        },
                        onDragCancel = {
                            crossed = false
                            swipeScope.launch { androidx.compose.animation.core.animate(swipe.floatValue, 0f) { v, _ -> swipe.floatValue = v } }
                        }
                    ) { change, drag ->
                        change.consume()
                        val next = SwipeLogic.next(swipe.floatValue, drag, maxDrag)
                        swipe.floatValue = next
                        // One tick per crossing of the point where letting go triggers reply / forward.
                        val over = SwipeLogic.isPast(next, trigger)
                        if (SwipeLogic.crossedUp(crossed, over)) haptic.performHapticFeedback(androidx.compose.ui.hapticfeedback.HapticFeedbackType.LongPress)
                        crossed = over
                    }
                }
            )
    ) {
    SwipeIndicator(swipe.floatValue, trigger, sign, Modifier.matchParentSize())
    if (!bubbles) Box(
        Modifier
            .fillMaxWidth()
            .offset { androidx.compose.ui.unit.IntOffset(swipe.floatValue.toInt(), 0) }
            .combinedClickable(onClick = onTap, onLongClick = onLongPress)
            .padding(horizontal = 16.dp, vertical = if (showHeader) 6.dp else 1.dp)
    ) {
        Row(Modifier.fillMaxWidth()) {
            Box(Modifier.width(42.dp)) {
                if (selecting) SelectCheck(selected, Modifier.padding(top = 2.dp)) else if (showHeader) UserAvatar(m.senderId, size = 32.dp, avatarId = avatarId)
            }
            Column(Modifier.weight(1f)) {
                if (showHeader) {
                    Row(Modifier.clickable(onClick = onOpenSender), verticalAlignment = Alignment.Bottom) {
                        Text(author, color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold)
                        if (isBot) { Spacer(Modifier.width(6.dp)); com.cove.chat.ui.components.BotBadge(Modifier.align(Alignment.CenterVertically), parent = botParent, verified = botVerified) }
                        if (remoteDomain != null) { Spacer(Modifier.width(6.dp)); com.cove.chat.ui.components.RemoteBadge(remoteDomain, Modifier.align(Alignment.CenterVertically)) }
                        Spacer(Modifier.width(8.dp))
                        Text(com.cove.chat.ui.components.ltr(m.timeLabel()), color = c.textMuted, fontSize = CoveType.caption.fontSize)
                    }
                }
                if (m.replyToId != null) {
                    // Same look as the composer's reply strip; tapping jumps to the original.
                    Row(
                        Modifier
                            .padding(vertical = 3.dp)
                            .height(androidx.compose.foundation.layout.IntrinsicSize.Min)
                            .clip(CoveShapes.md)
                            .background(c.card)
                            .clickable(onClick = onQuoteClick)
                            .padding(end = 12.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(Modifier.width(3.dp).fillMaxHeight().background(MaterialTheme.colorScheme.primary))
                        Spacer(Modifier.width(8.dp))
                        Column(Modifier.padding(vertical = 6.dp)) {
                            Text(quotedAuthor ?: "Original message", color = MaterialTheme.colorScheme.primary, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold, maxLines = 1, style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content))
                            Text(quoted?.let { bodyOf(it) } ?: "Tap to find the original", color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis, style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content))
                        }
                    }
                }
                TypeContent()
                if (delivery != null && !(delivery.second == "delivered" && plainTextFlow)) {
                    com.cove.chat.ui.components.DeliveryStatusLine(
                        domain = delivery.first, state = delivery.second, error = m.deliveryError,
                        modifier = Modifier.padding(top = 2.dp).then(stay)
                    )
                }
                // Files, voice notes and the like have no text line to carry the ticks: they get a row of their own.
                if (ownStatus && !plainTextFlow) OwnStatus(seen, onOpenSeen, Modifier.padding(top = 2.dp).then(stay))
                ReactionChips(m.reactions, onToggleReaction, onShowWho)
            }
        }
    } else BubbleContent()
    }
}

/** Accent of a message that mentions you (same amber as the chat-list "@" badge). */
private val MENTION_ROW_COLOR = Color(0xFFD9822B)

/** The round tick shown at the start of every row while selecting: filled with a check once the message is picked. */
@Composable
private fun SelectCheck(selected: Boolean, modifier: Modifier = Modifier) {
    val primary = MaterialTheme.colorScheme.primary
    val c = CoveTheme.extendedColors
    Box(
        modifier.size(24.dp).clip(CircleShape)
            .background(if (selected) primary else Color.Transparent)
            .border(2.dp, if (selected) primary else c.textMuted, CircleShape),
        contentAlignment = Alignment.Center
    ) {
        if (selected) Icon(CoveStyledIcons.Check, "Selected", tint = MaterialTheme.colorScheme.onPrimary, modifier = Modifier.size(16.dp))
    }
}

/**
 * Replaces the chat header while messages are selected (Telegram style): close, the count, then only the actions
 * that fit the selection (see [selectionActions]): reply and edit for one message, copy and forward for text, delete
 * only when every selected message may be deleted.
 */
@Composable
private fun SelectionBar(
    count: Int,
    actions: SelectionActions,
    me: String,
    onClose: () -> Unit,
    onReply: () -> Unit,
    onCopy: () -> Unit,
    onForward: () -> Unit,
    onSave: (() -> Unit)?,
    onEdit: () -> Unit,
    onDelete: () -> Unit
) {
    val c = CoveTheme.extendedColors
    Row(Modifier.fillMaxWidth().height(56.dp).padding(end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        CoveIconButton(CoveStyledIcons.Close, "Cancel selection", onClose, size = 48.dp, iconSize = 24.dp)
        Text(
            if (count == 1) "1 selected" else "$count selected", color = c.textPrimary, fontSize = CoveType.body.fontSize,
            fontWeight = FontWeight.Bold, modifier = Modifier.weight(1f).padding(start = 4.dp)
        )
        if (actions.canReply) CoveIconButton(CoveStyledIcons.Reply, "Reply", onReply, iconSize = 21.dp)
        if (actions.canEdit(me)) CoveIconButton(CoveStyledIcons.Edit, "Edit", onEdit, iconSize = 21.dp)
        if (actions.canCopy) CoveIconButton(CoveStyledIcons.Copy, "Copy", onCopy, iconSize = 21.dp)
        if (actions.canForward) CoveIconButton(CoveStyledIcons.Forward, "Forward", onForward, iconSize = 21.dp)
        if (onSave != null && actions.canSave) CoveIconButton(CoveStyledIcons.Bookmark, "Save", onSave, iconSize = 21.dp)
        if (actions.canDelete(me)) CoveIconButton(CoveStyledIcons.Trash, "Delete", onDelete, iconSize = 21.dp, tint = MaterialTheme.colorScheme.error)
    }
}

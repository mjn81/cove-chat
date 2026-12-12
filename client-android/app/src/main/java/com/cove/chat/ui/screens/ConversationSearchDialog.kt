package com.cove.chat.ui.screens

import com.cove.chat.ui.components.foldForSearch
import dev.cove.kit.icons.CoveStyledIcons
import androidx.compose.material3.MaterialTheme
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.shape.CircleShape
import com.cove.chat.ui.theme.CoveExtendedColors
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.CoveBadge
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.EmptyState
import com.cove.chat.ui.components.SectionHeader
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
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
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.CreateChannelRequest
import com.cove.chat.data.model.UserSummary
import com.cove.chat.data.model.ExploreChannel
import com.cove.chat.ui.components.InitialsAvatar
import com.cove.chat.ui.components.formatFederatedAddress
import com.cove.chat.ui.components.parseFederatedAddress
import com.cove.chat.ui.components.SectionDivider
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.components.I18nToast
import android.widget.Toast
import androidx.compose.ui.platform.LocalContext
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

internal enum class SearchFilter { All, Dms, Channels, Explore, Bots }

/**
 * Conversation search + public channel explorer, the mobile layout of client-web `ConversationSearchDialog`
 * (design-reference/21..23): search box, All / Direct Messages / Channels / Explore Public filters with counts, and
 * grouped results (Direct Messages, People you can start a chat with, Channels, Public Channels with a Join button).
 * Starting a direct message happens here; the "+" button only creates channels.
 */
@Composable
fun ConversationSearchDialog(
    channels: List<Channel>,
    me: String?,
    onDismiss: () -> Unit,
    onOpenChannel: (Channel) -> Unit,
    onJoined: (channelId: String) -> Unit,
    onCreateNew: () -> Unit
) {
    val c = CoveTheme.extendedColors
    val api = CoveApp.instance.apiClient
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val focus = remember { FocusRequester() }

    var query by remember { mutableStateOf("") }
    var debounced by remember { mutableStateOf("") }
    var filter by remember { mutableStateOf(SearchFilter.All) }
    var explore by remember { mutableStateOf<List<ExploreChannel>>(emptyList()) }
    var exploring by remember { mutableStateOf(false) }
    var joining by remember { mutableStateOf<String?>(null) }
    var found by remember { mutableStateOf<List<UserSummary>>(emptyList()) }
    var startingDm by remember { mutableStateOf<String?>(null) }
    var botProfileId by remember { mutableStateOf<String?>(null) }
    var dmError by remember { mutableStateOf<String?>(null) }
    // Public bots for the Bots tab (only on servers with the Bot API).
    var botsSupported by remember { mutableStateOf(false) }
    var bots by remember { mutableStateOf<List<com.cove.chat.bots.Bot>>(emptyList()) }
    var loadingBots by remember { mutableStateOf(false) }
    var startingBot by remember { mutableStateOf<String?>(null) }
    // Federation: the server talks to other servers, so a `name@server` query offers a message to someone there.
    var federation by remember { mutableStateOf(false) }
    var lookingUp by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) { focus.requestFocus() }
    LaunchedEffect(Unit) {
        api.getVersion().getOrNull()?.capabilities?.let { caps ->
            botsSupported = com.cove.chat.data.remote.ApiStandard.supportsBots(caps)
            federation = com.cove.chat.data.remote.ApiStandard.supportsFederation(caps)
        }
    }
    LaunchedEffect(debounced, filter, botsSupported) {
        if (!botsSupported || filter != SearchFilter.Bots) return@LaunchedEffect
        loadingBots = true
        api.discoverBots(debounced).onSuccess { bots = it.items }
        loadingBots = false
    }
    LaunchedEffect(query) { delay(300); debounced = query.trim() }
    // Same as the web hook: public channels are fetched for the (debounced) query and shown unless already joined.
    LaunchedEffect(debounced) {
        exploring = true
        api.exploreChannels(debounced).onSuccess { explore = it }
        exploring = false
    }
    // People matching the query, for starting a new direct message.
    LaunchedEffect(debounced) {
        if (debounced.isBlank()) { found = emptyList(); return@LaunchedEffect }
        api.searchUsers(debounced).onSuccess { found = it }
    }

    val q = foldForSearch(query.trim())
    val filtered = channels.filter { ch ->
        if (filter == SearchFilter.Dms && !ch.isDirectMessage) return@filter false
        if (filter == SearchFilter.Channels && ch.isDirectMessage) return@filter false
        if (filter == SearchFilter.Explore || filter == SearchFilter.Bots) return@filter false
        q.isEmpty() || foldForSearch(ch.displayName(me)).contains(q) || foldForSearch(ch.description).contains(q)
    }
    val dms = filtered.filter { it.isDirectMessage }
    val groups = filtered.filter { !it.isDirectMessage }
    val joinedIds = channels.map { it.id }.toSet()
    val publicExplore = if (filter == SearchFilter.Dms) emptyList() else explore.filter { it.id !in joinedIds }
    val showExplore = (filter == SearchFilter.All && q.isNotEmpty() || filter == SearchFilter.Explore) && (publicExplore.isNotEmpty() || exploring)
    val showDms = (filter == SearchFilter.All || filter == SearchFilter.Dms) && dms.isNotEmpty()
    val showGroups = (filter == SearchFilter.All || filter == SearchFilter.Channels) && groups.isNotEmpty()
    val dmPeers = channels.filter { it.isDirectMessage }.flatMap { it.members }.toSet()
    val people = if (showsPeople(filter, q)) peopleToStart(found, me.orEmpty(), dmPeers) else emptyList()
    val showPeople = people.isNotEmpty()
    // A typed `name@server` is offered as someone on another server to message; nothing is looked up until picked.
    val address = if (federation && (filter == SearchFilter.All || filter == SearchFilter.Dms)) parseFederatedAddress(query) else null
    val empty = !showDms && !showPeople && address == null && !showGroups && publicExplore.let { !(showExplore && it.isNotEmpty()) }

    fun startDm(user: UserSummary) {
        if (startingDm != null) return
        startingDm = user.id
        dmError = null
        scope.launch {
            // The backend returns the existing DM when there is one, so this also reopens a chat.
            api.createChannel(CreateChannelRequest(name = "", members = listOf(me.orEmpty(), user.id), isPrivate = true)).fold(
                onSuccess = { onOpenChannel(it) },
                onFailure = { dmError = it.message; startingDm = null }
            )
        }
    }

    /** Looks the typed address up on its server and opens the direct message with that person. */
    fun messageAddress(target: com.cove.chat.ui.components.FederatedAddress) {
        if (lookingUp || startingDm != null) return
        lookingUp = true
        dmError = null
        scope.launch {
            api.federationLookup(formatFederatedAddress(target.name, target.domain)).fold(
                onSuccess = { user -> startDm(user) },
                onFailure = { e ->
                    // The backend's error text is already in the app language; a timeout or unreachable server
                    // (any non-API failure) gets a plain sentence instead of a raw exception message.
                    dmError = (e as? com.cove.chat.data.remote.ApiException)?.message ?: "The other server could not be reached."
                }
            )
            lookingUp = false
        }
    }

    /** Starts a chat with a bot (the server opens or finds the DM and tells the bot) and opens it. */
    fun startBot(bot: com.cove.chat.bots.Bot) {
        if (startingBot != null) return
        startingBot = bot.id
        scope.launch {
            api.startBot(bot.id).fold(
                onSuccess = { res ->
                    if (!res.delivered) I18nToast.make(context, "${bot.username} is offline right now. It will answer when it is back.", Toast.LENGTH_SHORT).show()
                    api.getChannels().onSuccess { list -> list.firstOrNull { it.id == res.channelId }?.let(onOpenChannel) }
                },
                onFailure = { dmError = it.message }
            )
            startingBot = null
        }
    }

    fun join(ch: ExploreChannel) {
        if (joining != null) return
        joining = ch.id
        scope.launch {
            // Servers no longer put an invite link in explore results: a public channel is joined by its id. Older
            // servers still send the link, which keeps working.
            api.joinChannel(ch.inviteLink.ifBlank { ch.id }).onSuccess { onJoined(ch.id) }
            joining = null
        }
    }

    CoveDialog(onDismiss = onDismiss, size = DialogSize.Lg, alignTop = true, showClose = false, container = c.card) {
        // Search input
        Row(
            Modifier.fillMaxWidth().padding(horizontal = Spacing.lg, vertical = Spacing.sm).heightIn(min = 44.dp).border(1.dp, com.cove.chat.ui.components.FieldStyle.rest(c), androidx.compose.foundation.shape.RoundedCornerShape(12.dp)).padding(horizontal = Spacing.md),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(CoveStyledIcons.Search, null, tint = c.textMuted, modifier = Modifier.size(20.dp))
            Spacer(Modifier.width(Spacing.md))
            Box(Modifier.weight(1f)) {
                if (query.isEmpty()) {
                    Text(com.cove.chat.ui.components.JoinSearchHint, color = c.textMuted.copy(alpha = 0.7f), style = CoveType.body, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                BasicTextField(
                    value = query, onValueChange = { query = it }, singleLine = true,
                    textStyle = TextStyle(color = c.textPrimary, fontSize = CoveType.body.fontSize),
                    cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
                    modifier = Modifier.fillMaxWidth().focusRequester(focus)
                )
            }
            if (query.isNotEmpty()) {
                // A round 32dp button (the glyph alone was an 18dp target): clears the text and keeps the keyboard.
                Box(
                    Modifier.padding(start = Spacing.sm).size(32.dp).clip(CircleShape).background(c.textMuted.copy(alpha = 0.18f))
                        .clickable { query = "" },
                    contentAlignment = Alignment.Center
                ) { Icon(CoveStyledIcons.Close, com.cove.chat.ui.components.t("Clear"), tint = c.textMuted, modifier = Modifier.size(16.dp)) }
            }
        }
        SectionDivider()

        // Filter chips
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(horizontal = Spacing.lg, vertical = Spacing.sm), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            CoveChip("All", filter == SearchFilter.All, { filter = SearchFilter.All }, count = channels.size)
            CoveChip("Direct Messages", filter == SearchFilter.Dms, { filter = SearchFilter.Dms }, icon = CoveStyledIcons.User, count = channels.count { it.isDirectMessage })
            CoveChip("Channels", filter == SearchFilter.Channels, { filter = SearchFilter.Channels }, icon = CoveStyledIcons.Hash, count = channels.count { !it.isDirectMessage })
            CoveChip("Explore Public", filter == SearchFilter.Explore, { filter = SearchFilter.Explore }, icon = CoveStyledIcons.Compass)
            if (botsSupported) CoveChip("Bots", filter == SearchFilter.Bots, { filter = SearchFilter.Bots }, icon = CoveStyledIcons.Bot)
        }
        SectionDivider()

        val pastedInvite = remember(query) { InviteLinks.codeOfPastedLink(query) }
        if (pastedInvite != null) {
            // A pasted invite link opens as the join card (the same card an invite in a message has).
            Column(Modifier.fillMaxWidth().padding(Spacing.md)) {
                InviteCard(pastedInvite, onOpenChannel = { id, _ ->
                    scope.launch { api.getChannels().onSuccess { list -> list.firstOrNull { it.id == id }?.let(onOpenChannel) } }
                })
            }
        } else if (filter == SearchFilter.Bots) {
            LazyColumn(Modifier.fillMaxWidth().heightIn(max = 420.dp).padding(Spacing.sm), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                item { SectionHeader("Public bots", loading = loadingBots) }
                if (bots.isEmpty() && !loadingBots) item { Text("No public bots found.", color = c.textMuted, style = CoveType.label, modifier = Modifier.padding(Spacing.lg)) }
                items(bots, key = { "bot-" + it.id }) { b ->
                    CoveListRow(
                        title = b.username,
                        subtitle = (b.description.ifBlank { "No description" }) + "\n" + (if (b.commandCount == 1) "1 command" else "${b.commandCount} commands"),
                        titleBadge = { com.cove.chat.ui.components.BotBadge() },
                        compact = true, onClick = { startBot(b) },
                        contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                        leading = { UserAvatar(b.id, size = 36.dp, avatarId = b.avatarId) },
                        trailing = { CoveButton("Message", { startBot(b) }, size = ButtonSize.Sm, loading = startingBot == b.id) }
                    )
                }
                dmError?.let { err -> item { Text(err, color = MaterialTheme.colorScheme.error, fontSize = CoveType.caption.fontSize, modifier = Modifier.padding(Spacing.md)) } }
            }
        } else if (empty && !(filter == SearchFilter.Explore && exploring)) {
            EmptyState(
                title = "No conversations found",
                message = if (query.trim().isNotEmpty()) "Try a different word or check the spelling." else "You have no conversations in this category yet.",
                doodle = com.cove.chat.ui.doodles.Doodle.NoSearchResults,
                actions = {
                    CoveButton("New Channel", onCreateNew, size = ButtonSize.Sm)
                }
            )
        } else {
            LazyColumn(Modifier.fillMaxWidth().heightIn(max = 420.dp).padding(Spacing.sm), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                if (showDms) {
                    item { SectionHeader("Direct Messages") }
                    items(dms, key = { "dm-" + it.id }) { ch ->
                        val other = ch.members.firstOrNull { it != me } ?: ch.members.firstOrNull() ?: ch.id
                        val status = ch.memberStatuses[other] ?: "offline"
                        CoveListRow(
                            title = ch.displayName(me), subtitle = status.replaceFirstChar { it.uppercase() },
                            titleBadge = if (ch.isFederated) ({ com.cove.chat.ui.components.RemoteBadge(ch.federatedDomain) }) else null,
                            compact = true, onClick = { onOpenChannel(ch) },
                            contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                            leading = {
                                Box {
                                    UserAvatar(other, size = 36.dp, avatarId = ch.memberAvatars[other])
                                    Box(Modifier.align(Alignment.BottomEnd).size(12.dp).clip(CircleShape).background(c.card).padding(1.5.dp).clip(CircleShape).background(statusColor(status, c)))
                                }
                            },
                            trailing = if (ch.unreadCount > 0) ({ CoveBadge(ch.unreadCount) }) else null
                        )
                    }
                }
                if (showPeople) {
                    item { SectionHeader("Start a conversation") }
                    items(people, key = { "user-" + it.id }) { u ->
                        CoveListRow(
                            title = u.username, subtitle = u.status.replaceFirstChar { it.uppercase() },
                            titleBadge = if (u.isBot) ({ com.cove.chat.ui.components.BotBadge(parent = u.parentUsername, verified = u.verified) }) else null,
                            compact = true, onClick = { if (u.isBot) botProfileId = u.id else startDm(u) },
                            contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                            leading = { UserAvatar(u.id, size = 36.dp, avatarId = u.avatarId) },
                            trailing = {
                                if (startingDm == u.id) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(18.dp))
                                else Text("Message", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                            }
                        )
                    }
                    dmError?.let { err -> item { Text(err, color = MaterialTheme.colorScheme.error, fontSize = CoveType.caption.fontSize, modifier = Modifier.padding(Spacing.md)) } }
                }
                if (address != null) {
                    item { SectionHeader("On another server") }
                    item(key = "address") {
                        CoveListRow(
                            title = formatFederatedAddress(address.name, address.domain),
                            subtitle = "Look this person up on ${address.domain}",
                            compact = true, onClick = { messageAddress(address) },
                            contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                            leading = {
                                Box(
                                    Modifier.size(36.dp).clip(CircleShape).background(c.card),
                                    contentAlignment = Alignment.Center
                                ) { Icon(CoveStyledIcons.Globe, null, tint = c.textMuted, modifier = Modifier.size(20.dp)) }
                            },
                            trailing = {
                                if (lookingUp) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(18.dp))
                                else Text("Message", color = c.textMuted, fontSize = CoveType.caption.fontSize)
                            }
                        )
                    }
                    dmError?.let { err -> item(key = "address-error") { Text(err, color = MaterialTheme.colorScheme.error, fontSize = CoveType.caption.fontSize, modifier = Modifier.padding(Spacing.md)) } }
                }
                if (showGroups) {
                    item { SectionHeader("Channels") }
                    items(groups, key = { "ch-" + it.id }) { ch ->
                        CoveListRow(
                            title = if (ch.isSaved) ch.displayName(me) else ch.name,
                            subtitle = if (ch.isSaved) "" else ch.description.ifBlank { com.cove.chat.ui.components.countOf(ch.members.size, "member") },
                            titleIcon = if (ch.isSaved) CoveStyledIcons.Bookmark else CoveStyledIcons.Hash, titleIconTint = c.textMuted,
                            compact = true, onClick = { onOpenChannel(ch) },
                            contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                            leading = { com.cove.chat.ui.components.ChannelAvatar(ch.id, ch.name, ch.avatarId, size = 36.dp, saved = ch.isSaved) },
                            trailing = if (ch.unreadCount > 0) ({ CoveBadge(ch.unreadCount) }) else null
                        )
                    }
                }
                if (showExplore) {
                    item { SectionHeader("Public Channels", loading = exploring) }
                    items(publicExplore, key = { "ex-" + it.id }) { ch ->
                        CoveListRow(
                            title = ch.name, subtitle = ch.description.ifBlank { com.cove.chat.ui.components.countOf(ch.memberCount, "member") },
                            titleIcon = CoveStyledIcons.Compass, titleIconTint = MaterialTheme.colorScheme.primary,
                            compact = true, onClick = { join(ch) },
                            contentPadding = PaddingValues(horizontal = Spacing.md, vertical = Spacing.sm),
                            leading = { InitialsAvatar(ch.id, ch.name, size = 36.dp) },
                            trailing = { CoveButton("Join", { join(ch) }, size = ButtonSize.Sm, loading = joining == ch.id) }
                        )
                    }
                }
            }
        }
    }

    botProfileId?.let { id ->
        BotProfileDialog(
            botId = id, onDismiss = { botProfileId = null },
            onOpenChat = { channelId, _ ->
                botProfileId = null
                scope.launch { api.getChannels().onSuccess { list -> list.firstOrNull { it.id == channelId }?.let(onOpenChannel) } }
            }
        )
    }
}

private fun statusColor(status: String, c: CoveExtendedColors): Color = when (status) {
    "online" -> c.statusOnline
    "away" -> c.statusIdle
    "dnd" -> c.statusDnd
    else -> c.statusOffline
}

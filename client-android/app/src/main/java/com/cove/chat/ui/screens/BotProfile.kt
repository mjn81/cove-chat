package com.cove.chat.ui.screens

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.bots.BotCard
import com.cove.chat.bots.BotDiscoveryLogic
import com.cove.chat.bots.BotScopes
import com.cove.chat.bots.ProfileRef
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.UserSummary
import com.cove.chat.data.remote.ApiException
import com.cove.chat.ui.components.BotBadge
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.ErrorBanner
import com.cove.chat.ui.components.I18nToast
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch

/** What a profile fetch came back with. A 404 is its own state: unknown, blocked and unlisted accounts all look alike. */
private sealed interface Loaded<out T> {
    data object Loading : Loaded<Nothing>
    data object NotFound : Loaded<Nothing>
    data class Failed(val message: String) : Loaded<Nothing>
    data class Ok<T>(val value: T) : Loaded<T>
}

private fun <T> Result<T>.toLoaded(): Loaded<T> = fold(
    onSuccess = { Loaded.Ok(it) },
    onFailure = { e -> if ((e as? ApiException)?.status == 404) Loaded.NotFound else Loaded.Failed(e.message ?: "Couldn't load the profile.") }
)

/**
 * The profile of a bot as a member sees it (web `UserProfileModal` bot variant): description, author, who added it,
 * commands, the verified line, a Message button and, for chat admins, "Add to a chat".
 *
 * @param onOpenChat receives the DM id and the bot's name once Message has opened or created the chat.
 */
@Composable
fun BotProfileDialog(botId: String, onDismiss: () -> Unit, onOpenChat: (channelId: String, name: String) -> Unit) {
    val c = CoveTheme.extendedColors
    val app = CoveApp.instance
    val api = app.apiClient
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    var state by remember(botId) { mutableStateOf<Loaded<BotCard>>(Loaded.Loading) }
    var tick by remember { mutableStateOf(0) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var groups by remember { mutableStateOf<List<Channel>>(emptyList()) }
    var picking by remember { mutableStateOf(false) }

    LaunchedEffect(botId, tick) { state = api.botProfile(botId).toLoaded() }
    // An admin listing or unlisting the bot changes who may see it: ask the server again.
    LaunchedEffect(botId) {
        app.webSocketManager.botListedFlow.collect { if (it.userId == botId) tick++ }
    }
    // Chats the caller administers; "Add to a chat" only makes sense when there is one.
    LaunchedEffect(Unit) {
        api.getChannels().onSuccess { all -> groups = all.filter { !it.isDirectMessage && !it.isSaved && it.userRole >= MentionLogic.ROLE_ADMIN } }
    }

    fun message(card: BotCard) {
        if (busy) return
        busy = true; error = null
        scope.launch {
            api.startBot(card.id).fold(
                onSuccess = { res ->
                    if (!res.delivered) I18nToast.make(context, "${card.title} is offline right now. It will answer when it is back.", Toast.LENGTH_SHORT).show()
                    onOpenChat(res.channelId, card.title)
                },
                onFailure = { error = it.message; busy = false }
            )
        }
    }

    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "Bot profile") {
        when (val s = state) {
            Loaded.Loading -> Box(Modifier.fillMaxWidth().padding(Spacing.xl), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.width(24.dp))
            }
            Loaded.NotFound -> NotFoundBody(onDismiss)
            is Loaded.Failed -> Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                ErrorBanner(s.message)
                CoveButton("Try again", { state = Loaded.Loading; tick++ }, variant = ButtonVariant.Outline, size = ButtonSize.Sm)
            }
            is Loaded.Ok -> {
                val b = s.value
                Column(
                    Modifier.heightIn(max = 560.dp).verticalScroll(rememberScrollState()).padding(Spacing.lg),
                    verticalArrangement = Arrangement.spacedBy(Spacing.md)
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        UserAvatar(b.id, size = 64.dp, avatarId = b.avatarId)
                        Spacer(Modifier.width(Spacing.md))
                        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(Spacing.xxs)) {
                            Text(b.title, color = c.textPrimary, style = CoveType.title, fontWeight = FontWeight.Bold)
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Text("@" + b.username, color = c.textMuted, style = CoveType.label)
                                Spacer(Modifier.width(Spacing.sm))
                                BotBadge(parent = b.parentUsername, verified = b.verified)
                            }
                            Text(if (b.online) "Online" else "Offline", color = if (b.online) c.statusOnline else c.textMuted, style = CoveType.caption)
                        }
                    }
                    if (b.verified) Text("Official bot, verified by this server", color = c.textMuted, style = CoveType.caption)
                    if (b.description.isNotBlank()) Text(b.description, color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Normal)
                    if (b.author.isNotBlank()) Fact("Author", b.author)
                    if (b.addedBy.isNotBlank()) Fact("Added by", b.addedBy)
                    if (b.version.isNotBlank()) Fact("Version", b.version)
                    if (b.homepage.isNotBlank()) Fact("Website", b.homepage)
                    if (b.commands.isNotEmpty()) {
                        Text("Commands", color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.SemiBold)
                        b.commands.forEach { cmd ->
                            Text(
                                "/${cmd.name}" + if (cmd.description.isNotBlank()) " - ${cmd.description}" else "",
                                color = c.textMuted, style = CoveType.label, fontWeight = FontWeight.Normal
                            )
                        }
                    }
                    error?.let { ErrorBanner(it) }
                    CoveButton("Message", { message(b) }, loading = busy, enabled = b.canMessage && !busy, modifier = Modifier.fillMaxWidth())
                    if (!b.canMessage) Text("You can't message this bot right now.", color = c.textMuted, style = CoveType.caption)
                    if (BotDiscoveryLogic.showAddToChat(b, groups.size)) {
                        CoveButton("Add to a chat", { picking = true }, variant = ButtonVariant.Outline, modifier = Modifier.fillMaxWidth())
                    }
                }
                if (picking) AddToChatDialog(b, groups, onDismiss = { picking = false }, onAdded = {
                    picking = false
                    I18nToast.make(context, "Bot added", Toast.LENGTH_SHORT).show()
                })
            }
        }
    }
}

@Composable
private fun Fact(label: String, value: String) {
    val c = CoveTheme.extendedColors
    Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
        Text(label, color = c.textMuted, style = CoveType.label, fontWeight = FontWeight.Medium)
        Text(value, color = c.textPrimary, style = CoveType.label, fontWeight = FontWeight.Normal, modifier = Modifier.weight(1f))
    }
}

@Composable
private fun NotFoundBody(onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    Column(Modifier.fillMaxWidth().padding(Spacing.xl), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
        Text("This account was not found.", color = c.textPrimary, style = CoveType.body, textAlign = TextAlign.Center)
        Text("It may not exist, or you may not be able to see it.", color = c.textMuted, style = CoveType.caption, textAlign = TextAlign.Center)
        CoveButton("Close", onDismiss, variant = ButtonVariant.Outline, size = ButtonSize.Sm)
    }
}

/** Picks one of the chats the caller administers and adds the bot to it (the server decides the permissions of a server bot). */
@Composable
private fun AddToChatDialog(bot: BotCard, groups: List<Channel>, onDismiss: () -> Unit, onAdded: () -> Unit) {
    val c = CoveTheme.extendedColors
    val api = CoveApp.instance.apiClient
    val scope = rememberCoroutineScope()
    var busyId by remember { mutableStateOf<String?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    CoveDialog(onDismiss, title = "Add to a chat", size = DialogSize.Sm) {
        Column(Modifier.heightIn(max = 480.dp).verticalScroll(rememberScrollState()).padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.xs)) {
            Text("Choose a chat to add this bot to.", color = c.textMuted, style = CoveType.label)
            error?.let { ErrorBanner(it) }
            groups.forEach { ch ->
                CoveListRow(
                    title = ch.name, compact = true,
                    onClick = {
                        if (busyId == null) {
                            busyId = ch.id; error = null
                            scope.launch {
                                api.installBot(ch.id, bot.id, listOf(BotScopes.SEND)).fold({ onAdded() }, { error = it.message; busyId = null })
                            }
                        }
                    },
                    trailing = { if (busyId == ch.id) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.width(18.dp)) }
                )
            }
        }
    }
}

/**
 * Opens the profile of whoever a tapped name points to, even when they are not in the current chat: the account is
 * looked up by username (this server) or by address (federation). A bot gets the bot profile, anyone else the member
 * profile; an unknown, blocked or unlisted account shows the same plain "not found" message.
 */
@Composable
fun ProfileLookupDialog(
    ref: ProfileRef,
    onDismiss: () -> Unit,
    onOpenChat: (channelId: String, name: String) -> Unit,
    onCall: (channelId: String, name: String, withVideo: Boolean) -> Unit = { _, _, _ -> },
    onStartWhisper: (userId: String, name: String) -> Unit = { _, _ -> },
    reportChannel: Channel? = null
) {
    val api = CoveApp.instance.apiClient
    var state by remember(ref) { mutableStateOf<Loaded<UserSummary>>(Loaded.Loading) }
    LaunchedEffect(ref) {
        state = when (ref) {
            is ProfileRef.Local -> api.userLookup(ref.username)
            is ProfileRef.Remote -> api.federationLookup(ref.address)
        }.toLoaded()
    }
    when (val s = state) {
        is Loaded.Ok -> {
            val u = s.value
            if (u.isBot) BotProfileDialog(u.id, onDismiss, onOpenChat)
            else MemberProfileDialog(
                userId = u.id, username = u.username, avatarId = u.avatarId, onDismiss = onDismiss,
                onOpenChat = onOpenChat, onCall = onCall, onStartWhisper = onStartWhisper,
                remoteDomain = if (u.isRemote) u.domain else null, reportChannel = reportChannel
            )
        }
        else -> CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm) {
            when (s) {
                Loaded.Loading -> Box(Modifier.fillMaxWidth().padding(Spacing.xl), contentAlignment = Alignment.Center) {
                    CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.width(24.dp))
                }
                is Loaded.Failed -> Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                    ErrorBanner(s.message)
                    CoveButton("Close", onDismiss, variant = ButtonVariant.Outline, size = ButtonSize.Sm)
                }
                else -> NotFoundBody(onDismiss)
            }
        }
    }
}

package com.cove.chat.data.remote

import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.TypingLogic
import com.cove.chat.data.local.PreferencesManager
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import com.cove.chat.data.model.ChannelKeyPayload
import com.cove.chat.data.model.DeliveryUpdate
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.MessageDeletePayload
import com.cove.chat.data.model.OutboundChatMessagePayload
import com.cove.chat.data.model.OutboundDeletePayload
import com.cove.chat.data.model.OutboundEditPayload
import com.cove.chat.data.model.OutboundWSMessage
import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import io.ktor.client.plugins.websocket.DefaultClientWebSocketSession
import io.ktor.client.plugins.websocket.WebSockets
import io.ktor.client.plugins.websocket.webSocket
import io.ktor.client.request.header
import io.ktor.websocket.CloseReason
import io.ktor.websocket.Frame
import io.ktor.websocket.readText
import io.ktor.websocket.send
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.channels.Channel as SignalChannel
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.decodeFromJsonElement
import kotlinx.serialization.json.encodeToJsonElement
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

/**
 * Authenticated duplex channel to the backend hub (`/ws`). Auth uses the same Bearer token as
 * REST (the backend never accepts tokens in the query string).
 */
class WebSocketManager(private val prefs: PreferencesManager) {
    private val scope = CoroutineScope(Dispatchers.IO + SupervisorJob())
    private val json = Json {
        ignoreUnknownKeys = true
        isLenient = true
    }

    private val client = HttpClient(OkHttp) {
        install(WebSockets) {
            pingIntervalMillis = 25_000
        }
    }

    private var activeSession: DefaultClientWebSocketSession? = null
    private var connectionJob: Job? = null

    private val _messageFlow = MutableSharedFlow<Message>(extraBufferCapacity = 64)
    val messageFlow: SharedFlow<Message> = _messageFlow.asSharedFlow()

    /** `message_update` (edit) events carry the full updated message. */
    private val _messageUpdateFlow = MutableSharedFlow<Message>(extraBufferCapacity = 64)
    val messageUpdateFlow: SharedFlow<Message> = _messageUpdateFlow.asSharedFlow()

    /** `message_delivery`: how far one of your own messages got towards the other server (federation). */
    private val _deliveryFlow = MutableSharedFlow<DeliveryUpdate>(extraBufferCapacity = 64)
    val deliveryFlow: SharedFlow<DeliveryUpdate> = _deliveryFlow.asSharedFlow()

    private val _messageDeleteFlow = MutableSharedFlow<MessageDeletePayload>(extraBufferCapacity = 64)
    val messageDeleteFlow: SharedFlow<MessageDeletePayload> = _messageDeleteFlow.asSharedFlow()

    /** `reaction_update`: someone added or removed an emoji reaction. */
    private val _reactionFlow = MutableSharedFlow<com.cove.chat.data.model.ReactionUpdate>(extraBufferCapacity = 64)
    val reactionFlow: SharedFlow<com.cove.chat.data.model.ReactionUpdate> = _reactionFlow.asSharedFlow()

    /** `reaction_error`: the server refused your reaction (limits, unknown message...). */
    private val _reactionErrorFlow = MutableSharedFlow<com.cove.chat.data.model.ReactionError>(extraBufferCapacity = 16)
    val reactionErrorFlow: SharedFlow<com.cove.chat.data.model.ReactionError> = _reactionErrorFlow.asSharedFlow()

    /** `pins_update`: a message was pinned or unpinned in a chat. */
    private val _pinsFlow = MutableSharedFlow<com.cove.chat.data.model.PinsUpdate>(extraBufferCapacity = 16)
    val pinsFlow: SharedFlow<com.cove.chat.data.model.PinsUpdate> = _pinsFlow.asSharedFlow()

    /** `bot_listed`: an admin listed or unlisted a server bot; bot lists and profiles reload. */
    private val _botListedFlow = MutableSharedFlow<com.cove.chat.bots.BotListedEvent>(extraBufferCapacity = 16)
    val botListedFlow: SharedFlow<com.cove.chat.bots.BotListedEvent> = _botListedFlow.asSharedFlow()

    /** `poll_update`: the tally of a poll changed (someone voted or retracted, or it closed). */
    private val _pollUpdateFlow = MutableSharedFlow<com.cove.chat.polls.PollUpdate>(extraBufferCapacity = 64)
    val pollUpdateFlow: SharedFlow<com.cove.chat.polls.PollUpdate> = _pollUpdateFlow.asSharedFlow()

    /** `poll_me`: my own selection in a poll (sent only to my connections). */
    private val _pollMeFlow = MutableSharedFlow<com.cove.chat.polls.PollMe>(extraBufferCapacity = 64)
    val pollMeFlow: SharedFlow<com.cove.chat.polls.PollMe> = _pollMeFlow.asSharedFlow()

    /** `poll_error`: the server refused my vote or close. */
    private val _pollErrorFlow = MutableSharedFlow<com.cove.chat.polls.PollError>(extraBufferCapacity = 16)
    val pollErrorFlow: SharedFlow<com.cove.chat.polls.PollError> = _pollErrorFlow.asSharedFlow()

    /** `message_error`: the server refused a message I sent (e.g. a poll in a shared chat). */
    private val _messageErrorFlow = MutableSharedFlow<com.cove.chat.polls.MessageError>(extraBufferCapacity = 16)
    val messageErrorFlow: SharedFlow<com.cove.chat.polls.MessageError> = _messageErrorFlow.asSharedFlow()

    /** The server's capability list from each `hello` event: sent on connect and again when an admin switches a feature. */
    private val _capabilitiesFlow = MutableSharedFlow<List<String>>(extraBufferCapacity = 8)
    val capabilitiesFlow: SharedFlow<List<String>> = _capabilitiesFlow.asSharedFlow()

    /** Whisper (ephemeral E2EE) relay events, handled by WhisperManager. */
    private val _whisperFlow = MutableSharedFlow<Pair<String, JsonElement>>(extraBufferCapacity = 64)
    val whisperFlow: SharedFlow<Pair<String, JsonElement>> = _whisperFlow.asSharedFlow()

    /** `keyboard_update`: a bot set or removed its action menu in a channel. */
    private val _keyboardFlow = MutableSharedFlow<com.cove.chat.bots.KeyboardUpdate>(extraBufferCapacity = 16)
    val keyboardFlow: SharedFlow<com.cove.chat.bots.KeyboardUpdate> = _keyboardFlow.asSharedFlow()

    /** Fires when the channel list changed server-side (joined, kicked, renamed, ...). */
    private val _channelsChangedFlow = MutableSharedFlow<Unit>(extraBufferCapacity = 8)
    val channelsChangedFlow: SharedFlow<Unit> = _channelsChangedFlow.asSharedFlow()

    /** `channel_prefs`: your mute / pin / archive prefs of a chat changed (on this or another device). */
    private val _channelPrefsFlow = MutableSharedFlow<com.cove.chat.data.model.ChannelPrefs>(extraBufferCapacity = 32)
    val channelPrefsFlow: SharedFlow<com.cove.chat.data.model.ChannelPrefs> = _channelPrefsFlow.asSharedFlow()

    /** `invite_refused`: a remote server did not accept a federated invitation. */
    private val _inviteRefusedFlow = MutableSharedFlow<InviteRefused>(extraBufferCapacity = 8)
    val inviteRefusedFlow: SharedFlow<InviteRefused> = _inviteRefusedFlow.asSharedFlow()

    /** (channelId, user ids currently in that channel's call) from `voice_update`. */
    private val _voiceFlow = MutableSharedFlow<Pair<String, List<String>>>(extraBufferCapacity = 64)
    val voiceFlow: SharedFlow<Pair<String, List<String>>> = _voiceFlow.asSharedFlow()

    private val _signalingFlow =MutableSharedFlow<Pair<String, JsonElement>>(extraBufferCapacity = 64)
    val signalingFlow: SharedFlow<Pair<String, JsonElement>> = _signalingFlow.asSharedFlow()

    /** Per chat, per member: when they last read it (`read_update` events). Only chats with "Seen" receipts appear. */
    /** My pending scheduled messages (every chat), kept in step by `scheduled_update` and [setScheduled]. */
    private val _scheduled = MutableStateFlow<List<com.cove.chat.data.model.ScheduledItem>>(emptyList())
    val scheduled: StateFlow<List<com.cove.chat.data.model.ScheduledItem>> = _scheduled.asStateFlow()

    /** `scheduled_update` with action "dropped": a scheduled message could not be sent (the reason says why). */
    private val _scheduledDroppedFlow = MutableSharedFlow<com.cove.chat.data.model.ScheduledUpdate>(extraBufferCapacity = 16)
    val scheduledDroppedFlow: SharedFlow<com.cove.chat.data.model.ScheduledUpdate> = _scheduledDroppedFlow.asSharedFlow()

    /** Replaces the list with what `GET /api/me/scheduled` answered. */
    fun setScheduled(items: List<com.cove.chat.data.model.ScheduledItem>) { _scheduled.value = com.cove.chat.data.model.ScheduledLogic.sorted(items) }

    /** Adds or replaces one item (the answer of a create or edit; the same event also arrives over the socket). */
    fun noteScheduled(item: com.cove.chat.data.model.ScheduledItem) {
        _scheduled.update { com.cove.chat.data.model.ScheduledLogic.sorted(com.cove.chat.data.model.ScheduledLogic.upsert(it, item)) }
    }

    /** `draft_update`: my draft of a chat changed on one of my devices (or here: the event is echoed). */
    private val _draftUpdateFlow = MutableSharedFlow<com.cove.chat.data.model.DraftUpdate>(extraBufferCapacity = 32)
    val draftUpdateFlow: SharedFlow<com.cove.chat.data.model.DraftUpdate> = _draftUpdateFlow.asSharedFlow()

    /** Drops one item (after a delete or send-now answered). */
    fun forgetScheduled(id: String) { _scheduled.update { l -> l.filterNot { it.id == id } } }

    private val _readState = MutableStateFlow<Map<String, Map<String, String>>>(emptyMap())
    val readState: StateFlow<Map<String, Map<String, String>>> = _readState.asStateFlow()

    /** Loads what the member list says about a chat, keeping anything newer a live event delivered meanwhile. */
    fun loadReads(channelId: String, reads: Map<String, String>) {
        _readState.update { com.cove.chat.data.SeenLogic.loadReads(it, channelId, reads) }
    }

    /** Forgets every member's read time (the user turned read receipts off). */
    fun clearReads() { _readState.value = emptyMap() }

    /** Who is typing where (`typing` / `typing_stop` events); readers apply [TypingLogic.active] for expiry. */
    private val _typingState = MutableStateFlow(TypingLogic.State())
    val typingState: StateFlow<TypingLogic.State> = _typingState.asStateFlow()

    /** Drops expired entries; called by the UI ticker. */
    fun pruneTyping() { _typingState.update { TypingLogic.prune(it, System.currentTimeMillis()) } }

    private val _authFailedFlow = MutableSharedFlow<Unit>(extraBufferCapacity = 1)

    /** Emits once when the server rejects or ends this device's session (terminated elsewhere, password change). */
    val authFailedFlow: SharedFlow<Unit> = _authFailedFlow.asSharedFlow()

    private val _connectionState = MutableSharedFlow<Boolean>(replay = 1)
    val connectionState: SharedFlow<Boolean> = _connectionState.asSharedFlow()

    private val backoff = ReconnectBackoff()

    /** Wakes the loop out of its wait before the next attempt (see [reconnectNow]). */
    private val wake = SignalChannel<Unit>(SignalChannel.CONFLATED)

    /** When the server last sent anything (any frame); [reconnectNow] uses it to tell a live socket from a dead one. */
    @Volatile private var lastInboundAt = 0L

    /** Starts the reconnect loop. Safe to call repeatedly; only one loop ever runs. */
    fun connect() {
        if (connectionJob?.isActive == true) return
        backoff.reset()
        connectionJob = scope.launch {
            while (isActive) {
                val token = prefs.authToken
                val baseUrl = prefs.serverUrl
                if (token.isNullOrBlank() || baseUrl.isBlank()) {
                    withTimeoutOrNull(3000) { wake.receive() }
                    continue
                }

                var sessionEnded = false
                try {
                    val wsUrl = baseUrl.replaceFirst("http", "ws") + "/ws"
                    client.webSocket(urlString = wsUrl, request = {
                        header("Authorization", "Bearer $token")
                    }) {
                        activeSession = this
                        lastInboundAt = System.currentTimeMillis()
                        backoff.reset()
                        _connectionState.emit(true)

                        // App-level heartbeat: the hub tracks presence through "ping" frames.
                        val heartbeat = launch {
                            while (isActive) {
                                delay(20_000)
                                sendRaw("""{"type":"ping","payload":{}}""")
                            }
                        }
                        try {
                            for (frame in incoming) {
                                if (frame is Frame.Text) handleIncomingFrame(frame.readText())
                            }
                        } finally {
                            heartbeat.cancel()
                        }
                        // The server closes with "policy violation" when it terminates this session.
                        sessionEnded = closeReason.await()?.code == CloseReason.Codes.VIOLATED_POLICY.code
                    }
                } catch (e: Exception) {
                    // A 401 on the upgrade means the token is no longer valid; anything else is a network blip.
                    if (e.message?.contains("401") == true) sessionEnded = true
                } finally {
                    activeSession = null
                    _typingState.value = TypingLogic.State()
                    _connectionState.emit(false)
                }
                if (sessionEnded) {
                    _authFailedFlow.emit(Unit)
                    return@launch
                }
                // Backs off while the server stays unreachable instead of retrying every few seconds forever, but a
                // call to reconnectNow() (app in the foreground again, network back) ends the wait at once.
                withTimeoutOrNull(backoff.next()) { wake.receive() }
            }
        }
    }

    /**
     * The user came back (app in the foreground, network available again): be live now. Ends the wait before the
     * next attempt and, when the socket looks open, checks that the server still answers and drops the socket if not
     * (a phone that slept or changed network is often left holding a dead one that nothing reports). It never starts
     * the loop: whether the app keeps a connection while it is away is [connect]'s and [disconnect]'s decision.
     */
    fun reconnectNow() {
        if (prefs.authToken.isNullOrBlank() || connectionJob?.isActive != true) return
        val session = activeSession
        if (session == null) {
            backoff.reset()
            wake.trySend(Unit)
            return
        }
        // Heard from the server a moment ago: it is alive.
        if (System.currentTimeMillis() - lastInboundAt < LIVE_WINDOW_MS) return
        val askedAt = System.currentTimeMillis()
        scope.launch {
            if (!sendRaw("""{"type":"ping","payload":{}}""")) return@launch
            delay(PROBE_TIMEOUT_MS)
            if (lastInboundAt < askedAt && activeSession === session) {
                // No answer: give up on this socket; the loop below reconnects without a wait.
                backoff.reset()
                wake.trySend(Unit)
                session.cancel()
            }
        }
    }

    /** Stops the reconnect loop and closes the socket (used on logout / server change). */
    fun disconnect() {
        connectionJob?.cancel()
        connectionJob = null
        activeSession = null
        CryptoManager.clearKeys()
    }

    private suspend fun handleIncomingFrame(rawJson: String) {
        lastInboundAt = System.currentTimeMillis()
        try {
            val root = json.parseToJsonElement(rawJson).jsonObject
            val type = root["type"]?.jsonPrimitive?.content ?: return
            val payload = root["payload"] ?: JsonObject(emptyMap())

            when (type) {
                "channel_key" -> {
                    val keyPayload = json.decodeFromJsonElement<ChannelKeyPayload>(payload)
                    CryptoManager.setChannelKeyBase64(keyPayload.channelId, keyPayload.aesKey)
                }
                "message" -> {
                    val m = json.decodeFromJsonElement<Message>(payload)
                    // A sent message ends that sender's "typing".
                    _typingState.update { TypingLogic.onCleared(it, m.channelId, m.senderId) }
                    _messageFlow.emit(m)
                }
                "typing", "typing_stop" -> {
                    val obj = payload.jsonObject
                    val ch = obj["channel_id"]?.jsonPrimitive?.content ?: return
                    val user = obj["user_id"]?.jsonPrimitive?.content ?: return
                    if (type == "typing") _typingState.update { TypingLogic.onTyping(it, ch, user, System.currentTimeMillis()) }
                    else _typingState.update { TypingLogic.onCleared(it, ch, user) }
                }
                "read_update" -> {
                    // Another member read a direct message or small group (sent only when both of you share receipts).
                    val obj = payload.jsonObject
                    val ch = obj["channel_id"]?.jsonPrimitive?.content ?: return
                    val user = obj["user_id"]?.jsonPrimitive?.content ?: return
                    val at = obj["last_read_at"]?.jsonPrimitive?.content ?: return
                    _readState.update { com.cove.chat.data.SeenLogic.noteRead(it, ch, user, at) }
                }
                "message_update" -> _messageUpdateFlow.emit(json.decodeFromJsonElement<Message>(payload))
                "message_delivery" -> _deliveryFlow.emit(json.decodeFromJsonElement<DeliveryUpdate>(payload))
                "message_delete" -> _messageDeleteFlow.emit(json.decodeFromJsonElement<MessageDeletePayload>(payload))
                "reaction_update" -> _reactionFlow.emit(json.decodeFromJsonElement<com.cove.chat.data.model.ReactionUpdate>(payload))
                "reaction_error" -> _reactionErrorFlow.emit(json.decodeFromJsonElement<com.cove.chat.data.model.ReactionError>(payload))
                "poll_update" -> _pollUpdateFlow.emit(json.decodeFromJsonElement<com.cove.chat.polls.PollUpdate>(payload))
                "poll_me" -> _pollMeFlow.emit(json.decodeFromJsonElement<com.cove.chat.polls.PollMe>(payload))
                "poll_error" -> _pollErrorFlow.emit(json.decodeFromJsonElement<com.cove.chat.polls.PollError>(payload))
                "message_error" -> _messageErrorFlow.emit(json.decodeFromJsonElement<com.cove.chat.polls.MessageError>(payload))
                "bot_listed" -> _botListedFlow.emit(json.decodeFromJsonElement<com.cove.chat.bots.BotListedEvent>(payload))
                "pins_update" -> _pinsFlow.emit(json.decodeFromJsonElement<com.cove.chat.data.model.PinsUpdate>(payload))
                "scheduled_update" -> {
                    val u = json.decodeFromJsonElement<com.cove.chat.data.model.ScheduledUpdate>(payload)
                    _scheduled.update { com.cove.chat.data.model.ScheduledLogic.sorted(com.cove.chat.data.model.ScheduledLogic.apply(it, u)) }
                    if (u.action == "dropped") _scheduledDroppedFlow.emit(u)
                }
                "draft_update" -> _draftUpdateFlow.emit(json.decodeFromJsonElement<com.cove.chat.data.model.DraftUpdate>(payload))
                "channel_update", "channel_delete" -> _channelsChangedFlow.emit(Unit)
                "server_role_changed" -> {
                    // Staff role of this account changed (granted, changed or removed): keep the cached role in step.
                    val obj = payload.jsonObject
                    if (obj["user_id"]?.jsonPrimitive?.content == prefs.userId) {
                        prefs.serverRole = com.cove.chat.data.model.ServerRoles.normalize(obj["server_role"]?.jsonPrimitive?.contentOrNull)
                    }
                }
                "channel_prefs" -> _channelPrefsFlow.emit(json.decodeFromJsonElement<com.cove.chat.data.model.ChannelPrefs>(payload))
                "invite_refused" -> {
                    parseInviteRefused(root)?.let { _inviteRefusedFlow.emit(it) }
                    // The server removed the member again: reload the channel and its member list.
                    _channelsChangedFlow.emit(Unit)
                }
                "keyboard_update" -> _keyboardFlow.emit(json.decodeFromJsonElement<com.cove.chat.bots.KeyboardUpdate>(payload))
                "voice_update" -> {
                    val obj = payload.jsonObject
                    val ch = obj["channel_id"]?.jsonPrimitive?.content ?: return
                    val users = (obj["users"] as? kotlinx.serialization.json.JsonArray)?.map { it.jsonPrimitive.content }.orEmpty()
                    _voiceFlow.emit(ch to users)
                }
                "hello" -> {
                    val caps = (payload.jsonObject["capabilities"] as? kotlinx.serialization.json.JsonArray)
                        ?.mapNotNull { (it as? kotlinx.serialization.json.JsonPrimitive)?.content }
                    if (caps != null) _capabilitiesFlow.emit(caps)
                }
                "whisper_init", "whisper_accept", "whisper_reject", "whisper_msg", "whisper_close", "whisper_error" ->
                    _whisperFlow.emit(Pair(type, payload))
                // WebRTC signaling events (names match backend/internal/rtc)
                "call_joined", "call_publish_answer", "call_subscribe_offer", "call_ice_candidate",
                "call_participant_joined", "call_participant_left", "call_track_state", "call_error",
                "call_offer", "call_answer", "call_candidate", "call_user_joined", "call_user_left",
                "call_tracks_updated" -> _signalingFlow.emit(Pair(type, payload))
            }
        } catch (_: Exception) {
        }
    }

    /** Encrypts [text] with the channel key and sends it. Returns false if offline or the key is missing. */
    suspend fun sendChatMessage(
        channelId: String,
        text: String,
        type: String = "text",
        compression: String = "none",
        replyToId: String? = null,
        mentions: com.cove.chat.ui.screens.MentionExtractor.Result = com.cove.chat.ui.screens.MentionExtractor.Result.NONE,
        /** Encrypted link preview (text messages only); see LinkPreviewPayload. */
        preview: String? = null,
        poll: com.cove.chat.polls.PollSettings? = null
    ): Boolean {
        val (ciphertext, nonce) = CryptoManager.encryptMessage(channelId, text) ?: return false
        val payload = OutboundChatMessagePayload(
            channelId = channelId,
            type = type,
            ciphertext = ciphertext,
            nonce = nonce,
            compression = compression,
            replyToId = replyToId,
            mentions = mentions.userIds,
            mentionEveryone = mentions.everyone,
            mentionHere = mentions.here,
            preview = if (type == "text") preview else null,
            poll = poll
        )
        return sendSignaling("message", json.encodeToJsonElement(payload))
    }

    suspend fun editMessage(
        channelId: String, messageId: String, text: String,
        mentions: com.cove.chat.ui.screens.MentionExtractor.Result = com.cove.chat.ui.screens.MentionExtractor.Result.NONE
    ): Boolean {
        val (ciphertext, nonce) = CryptoManager.encryptMessage(channelId, text) ?: return false
        val payload = OutboundEditPayload(
            channelId, messageId, ciphertext, nonce,
            mentions = mentions.userIds, mentionEveryone = mentions.everyone, mentionHere = mentions.here
        )
        return sendSignaling("message_edit", json.encodeToJsonElement(payload))
    }

    /** Marks the channel read for this user (clears the unread badge server-side). */
    suspend fun sendReadReceipt(channelId: String): Boolean =
        sendSignaling("read_receipt", kotlinx.serialization.json.buildJsonObject {
            put("channel_id", kotlinx.serialization.json.JsonPrimitive(channelId))
        })

    /** `typing` (started/continuing) or `typing_stop`; the caller decides when (see [TypingLogic.Sender]). */
    suspend fun sendTyping(channelId: String, stop: Boolean = false): Boolean =
        sendSignaling(if (stop) "typing_stop" else "typing", kotlinx.serialization.json.buildJsonObject {
            put("channel_id", kotlinx.serialization.json.JsonPrimitive(channelId))
        })

    /** Fire-and-forget [sendTyping] that outlives the calling composable (used when leaving a chat). */
    fun sendTypingAsync(channelId: String, stop: Boolean = false) {
        scope.launch { sendTyping(channelId, stop) }
    }

    suspend fun deleteMessage(channelId: String, messageId: String): Boolean =
        sendSignaling("message_delete", json.encodeToJsonElement(OutboundDeletePayload(channelId, messageId)))

    /** Adds ([add] = true) or removes my [emoji] reaction; the change shows when the server's `reaction_update` arrives. */
    suspend fun setReaction(channelId: String, messageId: String, emoji: String, add: Boolean): Boolean =
        sendSignaling(
            if (add) "reaction_add" else "reaction_remove",
            json.encodeToJsonElement(com.cove.chat.data.model.OutboundReactionPayload(channelId, messageId, emoji))
        )

    /** Sets my WHOLE selection in a poll ([optionIndexes] empty = retract); the server answers with `poll_me` and `poll_update`. */
    suspend fun sendPollVote(channelId: String, messageId: String, optionIndexes: List<Int>): Boolean =
        sendSignaling("poll_vote", json.encodeToJsonElement(com.cove.chat.polls.OutboundPollVote(channelId, messageId, optionIndexes)))

    /** Closes a poll early (its creator, or an admin or owner of the chat). */
    suspend fun sendPollClose(channelId: String, messageId: String): Boolean =
        sendSignaling("poll_close", json.encodeToJsonElement(com.cove.chat.polls.OutboundPollClose(channelId, messageId)))

    suspend fun sendSignaling(type: String, payload: JsonElement): Boolean {
        val outMsg = OutboundWSMessage(type = type, payload = payload)
        return sendRaw(json.encodeToString(OutboundWSMessage.serializer(), outMsg))
    }

    private companion object {
        const val LIVE_WINDOW_MS = 1_000L
        const val PROBE_TIMEOUT_MS = 2_500L
    }

    private suspend fun sendRaw(text: String): Boolean {
        val session = activeSession ?: return false
        return try {
            session.send(Frame.Text(text))
            true
        } catch (_: Exception) {
            false
        }
    }
}

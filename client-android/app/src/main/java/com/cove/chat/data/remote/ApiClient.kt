package com.cove.chat.data.remote

import com.cove.chat.data.local.PreferencesManager
import com.cove.chat.data.model.AuthUser
import com.cove.chat.data.model.ChannelFile
import com.cove.chat.ui.components.t
import com.cove.chat.data.model.AdminAccount
import com.cove.chat.data.model.AnimatedEmojiResponse
import com.cove.chat.data.model.CreatePackRequest
import com.cove.chat.data.model.CustomEmojiResponse
import com.cove.chat.data.model.EmojiStylesResponse
import com.cove.chat.data.model.ItemUploadResponse
import com.cove.chat.data.model.Pack
import com.cove.chat.data.model.PackListResponse
import com.cove.chat.data.model.AdminOverview
import com.cove.chat.data.model.AdminsResponse
import com.cove.chat.data.model.AuditEntry
import com.cove.chat.data.model.MAX_PAGE_LIMIT
import com.cove.chat.data.model.PageResponse
import com.cove.chat.data.model.collectAllPages
import com.cove.chat.data.model.DeleteAccountRequest
import com.cove.chat.data.model.BackupRequest
import com.cove.chat.data.model.ConfigResponse
import com.cove.chat.data.model.ConfigSetting
import com.cove.chat.data.model.ConfirmRequest
import com.cove.chat.data.model.CreateInviteRequest
import com.cove.chat.data.model.Invite
import com.cove.chat.data.model.NoticeRequest
import com.cove.chat.data.model.NoticeResult
import com.cove.chat.data.model.PasswordRequest
import com.cove.chat.data.model.ServerUpdateInfo
import com.cove.chat.data.model.ServerUpdateStarted
import com.cove.chat.data.model.ServerUploadInfo
import com.cove.chat.data.model.StartUpdateRequest
import com.cove.chat.data.CaptchaChallenge
import com.cove.chat.data.model.ServerInfo
import com.cove.chat.data.model.TransferOwnerRequest
import com.cove.chat.data.model.UpdateConfigRequest
import com.cove.chat.data.model.UpdateConfigResult
import io.ktor.http.encodeURLPath
import com.cove.chat.bots.BotPage
import com.cove.chat.bots.BotKeyboard
import com.cove.chat.bots.BotTokenResponse
import com.cove.chat.bots.ChannelBot
import com.cove.chat.bots.ChannelBotsResponse
import com.cove.chat.bots.ChannelCommand
import com.cove.chat.bots.CommandsResponse
import com.cove.chat.bots.CreateBotRequest
import com.cove.chat.bots.CreateBotResponse
import com.cove.chat.bots.InstallBotRequest
import com.cove.chat.bots.InteractionRequest
import com.cove.chat.bots.InteractionResult
import com.cove.chat.bots.KeyboardsResponse
import com.cove.chat.bots.UpdateBotRequest
import com.cove.chat.bots.StartBotResult
import com.cove.chat.bots.UpdateBotResponse
import kotlinx.serialization.json.JsonElement
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.CreateChannelRequest
import com.cove.chat.data.model.ErrorBody
import com.cove.chat.data.model.ExploreChannel
import com.cove.chat.data.model.LoginRequest
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.RegisterRequest
import com.cove.chat.data.model.RegisteredUser
import com.cove.chat.data.model.ServerVersion
import com.cove.chat.data.model.UserSummary
import io.ktor.client.HttpClient
import io.ktor.client.call.body
import io.ktor.client.engine.okhttp.OkHttp
import io.ktor.client.plugins.HttpTimeout
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.client.plugins.DefaultRequest
import io.ktor.client.plugins.onUpload
import io.ktor.client.request.HttpRequestBuilder
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.request.parameter
import io.ktor.client.request.forms.MultiPartFormDataContent
import io.ktor.client.request.forms.formData
import io.ktor.client.request.patch
import io.ktor.client.request.post
import io.ktor.client.request.put
import io.ktor.http.Headers
import io.ktor.http.HttpHeaders
import com.cove.chat.data.model.AddMembersRequest
import com.cove.chat.data.model.Relationship
import com.cove.chat.data.model.RelationshipActionRequest
import com.cove.chat.data.model.UpdateChannelRequest
import com.cove.chat.data.model.SessionInfo
import com.cove.chat.data.model.AddMembersResponse
import com.cove.chat.data.model.InvitePreview
import com.cove.chat.data.model.UpdateProfileRequest
import com.cove.chat.data.model.UpdateMemberRequest
import com.cove.chat.data.model.UploadedFile
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.client.statement.bodyAsText
import io.ktor.http.ContentType
import io.ktor.http.contentType
import io.ktor.http.isSuccess
import io.ktor.serialization.kotlinx.json.json
import kotlinx.serialization.json.Json

/** A non-2xx API answer. [message] is the backend's `{"error": "..."}` text, safe to show to users. */
class ApiException(
    message: String,
    val status: Int,
    val code: String? = null,
    /** The error envelope's `details` (for example the setting a marketplace config was refused for). */
    val details: kotlinx.serialization.json.JsonObject? = null
) : Exception(message)

class ApiClient(private val prefs: PreferencesManager) {
    private val json = Json {
        ignoreUnknownKeys = true
        isLenient = true
        coerceInputValues = true
    }

    /** "Google Pixel 8 (Android 15)": what the user sees in their Devices list. */
    private val deviceLabel: String by lazy {
        val maker = android.os.Build.MANUFACTURER.replaceFirstChar { it.uppercase() }
        val model = android.os.Build.MODEL.removePrefix(android.os.Build.MANUFACTURER).trim()
        "$maker $model (Android ${android.os.Build.VERSION.RELEASE})"
    }

    private val appVersion: String? by lazy {
        val app = com.cove.chat.CoveApp.instance
        runCatching { app.packageManager.getPackageInfo(app.packageName, 0).versionName }.getOrNull()?.takeIf { it.isNotBlank() }
    }

    private val appLabel: String by lazy { appVersion?.let { "Cove Android $it" } ?: "Cove Android" }

    private val client = HttpClient(OkHttp) {
        install(ContentNegotiation) { json(json) }
        // The server records these at login for the Devices list and login notices.
        install(DefaultRequest) {
            header("X-Cove-Device", deviceLabel)
            header("X-Cove-App", appLabel)
            // Lets the server warn or refuse outdated clients (docs/api-standard.md).
            header(ApiStandard.CLIENT_HEADER, ApiStandard.clientHeader(appVersion ?: "0.0.0"))
        }
        install(HttpTimeout) {
            connectTimeoutMillis = 8_000
            requestTimeoutMillis = 120_000
        }
    }

    private fun url(path: String): String = "${prefs.serverUrl}$path"

    private fun HttpRequestBuilder.bearer() {
        prefs.authToken?.takeIf { it.isNotBlank() }?.let { header("Authorization", "Bearer $it") }
    }

    /** Throws [ApiException] carrying the backend error text for any non-2xx answer. */
    private suspend fun HttpResponse.ok(): HttpResponse {
        if (status.isSuccess()) return this
        val text = runCatching { bodyAsText() }.getOrDefault("")
        val body = runCatching { json.decodeFromString<ErrorBody>(text) }.getOrNull()
        // The backend sends i18n keys for its user-facing errors; show them in the app language.
        val msg = body?.error?.takeIf { it.isNotBlank() }?.let { ApiErrors.localize(it, ::t) } ?: "Request failed (${status.value})"
        val code = body?.code?.takeIf { it.isNotBlank() }
        // 426 / client_outdated: tell the root UI to explain it instead of leaving every screen with a vague failure.
        if (ApiStandard.isClientOutdated(status.value, code)) ClientOutdatedState.report(ApiStandard.minClientVersion(body?.details))
        throw ApiException(msg, status.value, code, body?.details)
    }

    suspend fun getVersion(): Result<ServerVersion> = runCatching {
        client.get(url("/api/version")).ok().body()
    }

    /** Logs in and stores the Bearer token (mobile/desktop auth path, no cookies). */
    suspend fun login(req: LoginRequest): Result<AuthUser> = runCatching {
        val resp: AuthUser = client.post(url("/api/login")) {
            contentType(ContentType.Application.Json)
            setBody(req)
        }.ok().body()
        resp.token?.let { prefs.authToken = it }
        prefs.userId = resp.id
        prefs.username = resp.username
        prefs.avatarId = resp.avatarId?.takeIf { it.isNotBlank() }
        prefs.serverRole = resp.serverRole.orEmpty()
        resp.sendTypingIndicators?.let { prefs.sendTypingIndicators = it }
        resp.sendReadReceipts?.let { prefs.sendReadReceipts = it }
        resp
    }

    suspend fun register(req: RegisterRequest): Result<RegisteredUser> = runCatching {
        client.post(url("/api/register")) {
            contentType(ContentType.Application.Json)
            setBody(req)
        }.ok().body()
    }

    suspend fun logout(): Result<Unit> = runCatching {
        client.post(url("/api/logout")) { bearer() }.ok()
        Unit
    }

    /** Registers this device's UnifiedPush endpoint so the server can wake it for new messages (one per session). */
    suspend fun pushSubscribe(req: com.cove.chat.data.model.PushSubscribeRequest): Result<Unit> = runCatching {
        client.post(url("/api/push/subscriptions")) {
            bearer()
            contentType(ContentType.Application.Json)
            setBody(req)
        }.ok()
        Unit
    }

    /** Removes this device's push subscription on the server. */
    suspend fun pushUnsubscribe(): Result<Unit> = runCatching {
        client.delete(url("/api/push/subscriptions")) { bearer() }.ok()
        Unit
    }

    suspend fun getMe(): Result<AuthUser> = runCatching {
        client.get(url("/api/me")) { bearer() }.ok().body<AuthUser>().also {
            prefs.serverRole = it.serverRole.orEmpty()
            it.sendTypingIndicators?.let { v -> prefs.sendTypingIndicators = v }
            it.sendReadReceipts?.let { v -> prefs.sendReadReceipts = v }
        }
    }

    /** The signed-in devices of this account, most recently active first. */
    suspend fun getSessions(): Result<List<SessionInfo>> = runCatching {
        client.get(url("/api/sessions")) { bearer() }.ok().body()
    }

    /** Ends one of this account's sessions by its public id. */
    suspend fun terminateSession(id: String): Result<Unit> = runCatching {
        client.delete(url("/api/sessions/$id")) { bearer() }.ok()
        Unit
    }

    /**
     * Deletes this account. The server re-checks [password] (step-up), so a stolen session cannot erase it:
     * a wrong password is a 403 ApiException, repeated failures a 429.
     */
    suspend fun deleteAccount(password: String): Result<Unit> = runCatching {
        client.delete(url("/api/users/me")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(DeleteAccountRequest(password))
        }.ok()
        Unit
    }

    /** Ends every session except this phone's. */
    suspend fun terminateOtherSessions(): Result<Unit> = runCatching {
        client.post(url("/api/sessions/terminate-others")) { bearer() }.ok()
        Unit
    }

    /** One page of a paged list endpoint (API standard section 9); [query] adds endpoint specific parameters. */
    private suspend inline fun <reified T> page(
        path: String,
        cursor: String?,
        limit: Int = MAX_PAGE_LIMIT,
        crossinline extra: HttpRequestBuilder.() -> Unit = {}
    ): PageResponse<T> = client.get(url(path)) {
        bearer()
        parameter("limit", limit)
        cursor?.let { parameter("cursor", it) }
        extra()
    }.ok().body()

    suspend fun getChannels(): Result<List<Channel>> = runCatching {
        collectAllPages { c -> page<Channel>("/api/channels", c) }
    }

    /**
     * The members of a chat. In a direct message or small group (up to 20, this server only) each entry also carries
     * `lastReadAt` for members who share read receipts with you; see [com.cove.chat.data.SeenLogic].
     */
    suspend fun getChannelMembers(channelId: String): Result<List<UserSummary>> = runCatching {
        collectAllPages { c -> page<UserSummary>("/api/channels/$channelId/members", c) }
    }

    /** Ids of the newest [limit] messages (1..50) that mention you in a chat, newest first. */
    suspend fun getMentionIds(channelId: String, limit: Int): Result<List<String>> = runCatching {
        client.get(url("/api/channels/$channelId/mentions")) {
            bearer()
            parameter("limit", limit.coerceIn(1, 50))
        }.ok().body<com.cove.chat.data.model.MentionIdsResponse>().items
    }

    /** Changes your own prefs of one chat (mute, pin, archive); see [com.cove.chat.data.model.prefsPatchBody]. */
    suspend fun updateChannelPrefs(channelId: String, body: kotlinx.serialization.json.JsonObject): Result<com.cove.chat.data.model.ChannelPrefs> = runCatching {
        client.patch(url("/api/channels/$channelId/me")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(body)
        }.ok().body()
    }

    /** Sets the order of your pinned chats (top first); answers with the chats whose position changed. */
    suspend fun reorderPins(channelIds: List<String>): Result<List<com.cove.chat.data.model.ChannelPrefs>> = runCatching {
        client.put(url("/api/channels/pins/order")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(com.cove.chat.data.model.PinOrderRequest(channelIds))
        }.ok().body<com.cove.chat.data.model.PinOrderResponse>().items
    }

    suspend fun createChannel(req: CreateChannelRequest): Result<Channel> = runCatching {
        client.post(url("/api/channels")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(req)
        }.ok().body()
    }

    /** Gets (201 on first call) or opens (200) your private Saved Messages channel. */
    suspend fun getOrCreateSavedChannel(): Result<Channel> = runCatching {
        client.post(url("/api/me/saved")) { bearer() }.ok().body()
    }

    /** A search palette never needs more than a few pages, so the walk is bounded (500 results). */
    suspend fun exploreChannels(query: String = ""): Result<List<ExploreChannel>> = runCatching {
        collectAllPages(maxPages = 5) { c ->
            page<ExploreChannel>("/api/channels/explore", c) { if (query.isNotBlank()) parameter("q", query) }
        }
    }

    /** Joins the channel behind an invite link and returns it. */
    suspend fun joinChannel(inviteLink: String): Result<Channel> = runCatching {
        client.post(url("/api/join/$inviteLink")) { bearer() }.ok().body()
    }

    /** What an invite link points to (name, photo, member count, whether you are already in it). */
    suspend fun previewInvite(inviteLink: String): Result<InvitePreview> = runCatching {
        client.get(url("/api/join/$inviteLink")) { bearer() }.ok().body()
    }

    /** Replaces a channel's invite link (admins); the old link stops working. Returns the updated channel. */
    suspend fun regenerateInvite(channelId: String): Result<Channel> = runCatching {
        client.post(url("/api/channels/$channelId/invite/regenerate")) { bearer() }.ok().body()
    }

    suspend fun leaveChannel(channelId: String, userId: String): Result<Unit> = runCatching {
        client.delete(url("/api/channels/$channelId/members/$userId")) { bearer() }.ok()
        Unit
    }

    /** The server caps a user search at 50 results in total, so this is at most one page. */
    suspend fun searchUsers(query: String): Result<List<UserSummary>> = runCatching {
        collectAllPages { c -> page<UserSummary>("/api/users", c) { parameter("q", query) } }
    }

    /**
     * Looks up someone on another server by their `name@server` address (federation); this server asks theirs,
     * if its federation policy allows it. 404 unknown/undeliverable, 403 peer not allowed, 400 bad address.
     */
    suspend fun federationLookup(address: String): Result<UserSummary> = runCatching {
        client.get(url("/api/federation/lookup")) { bearer(); parameter("address", address) }.ok().body()
    }

    /**
     * Newest-first page of messages. [cursor] is the previous page's `nextCursor` (opaque); the answer's
     * [PageResponse.nextCursor] leads to the next older page and is empty once the conversation start is reached.
     */
    suspend fun getMessages(channelId: String, limit: Int = 50, cursor: String? = null): Result<PageResponse<Message>> = runCatching {
        page<Message>("/api/channels/$channelId/messages", cursor, limit)
    }

    /** The pinned messages of a chat, newest pinned first (bodies still encrypted). */
    suspend fun getPins(channelId: String): Result<List<com.cove.chat.data.model.PinnedMessage>> = runCatching {
        client.get(url("/api/channels/$channelId/pins")) { bearer() }.ok().body<com.cove.chat.data.model.PinList>().items
    }

    /** Schedules an (already encrypted) text message; the server sends it at [ScheduleRequest.sendAt]. */
    suspend fun scheduleMessage(channelId: String, req: com.cove.chat.data.model.ScheduleRequest): Result<com.cove.chat.data.model.ScheduledItem> = runCatching {
        client.post(url("/api/channels/$channelId/scheduled")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    /** My pending scheduled messages of one chat, soonest first. */
    suspend fun getChannelScheduled(channelId: String): Result<List<com.cove.chat.data.model.ScheduledItem>> = runCatching {
        client.get(url("/api/channels/$channelId/scheduled")) { bearer() }.ok().body<com.cove.chat.data.model.ScheduledList>().items
    }

    /** All my pending scheduled messages, every chat. */
    suspend fun getMyScheduled(): Result<List<com.cove.chat.data.model.ScheduledItem>> = runCatching {
        client.get(url("/api/me/scheduled")) { bearer() }.ok().body<com.cove.chat.data.model.ScheduledList>().items
    }

    /** Changes the text (ciphertext and nonce together) and/or the time of a pending scheduled message. */
    suspend fun updateScheduled(id: String, patch: com.cove.chat.data.model.ScheduledPatch): Result<com.cove.chat.data.model.ScheduledItem> = runCatching {
        client.patch(url("/api/me/scheduled/${id.encodeURLPath()}")) { contentType(ContentType.Application.Json); bearer(); setBody(patch) }.ok().body()
    }

    /** Cancels a pending scheduled message. */
    suspend fun deleteScheduled(id: String): Result<Unit> = runCatching {
        client.delete(url("/api/me/scheduled/${id.encodeURLPath()}")) { bearer() }.ok(); Unit
    }

    /** Sends a pending scheduled message right now. */
    suspend fun sendScheduledNow(id: String): Result<com.cove.chat.data.model.ScheduledSendResult> = runCatching {
        client.post(url("/api/me/scheduled/${id.encodeURLPath()}/send")) { bearer() }.ok().body()
    }

    /** Saves my draft of a chat (encrypted). `applied` is false when the server already holds a newer one. */
    suspend fun putDraft(channelId: String, req: com.cove.chat.data.model.PutDraftRequest): Result<com.cove.chat.data.model.PutDraftResult> = runCatching {
        client.put(url("/api/channels/${channelId.encodeURLPath()}/draft")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    /** Removes my draft of a chat. */
    suspend fun deleteDraft(channelId: String): Result<Unit> = runCatching {
        client.delete(url("/api/channels/${channelId.encodeURLPath()}/draft")) { bearer() }.ok(); Unit
    }

    /** My saved drafts, every chat. */
    suspend fun getMyDrafts(): Result<List<com.cove.chat.data.model.DraftItem>> = runCatching {
        client.get(url("/api/me/drafts")) { bearer() }.ok().body<com.cove.chat.data.model.DraftList>().items
    }

    /** Pins ([pin] = true) or unpins a message. The chat changes when the server's `pins_update` arrives. */
    suspend fun setPin(channelId: String, messageId: String, pin: Boolean): Result<Unit> = runCatching {
        val u = url("/api/channels/$channelId/pins/$messageId")
        if (pin) client.post(u) { bearer() }.ok() else client.delete(u) { bearer() }.ok()
        Unit
    }

    /** Reports a message or a person to this server's moderators (201). 409 `report_duplicate`, 429 `report_rate_limited`. */
    suspend fun createReport(req: com.cove.chat.data.model.ReportRequest): Result<com.cove.chat.data.model.ReportResult> = runCatching {
        client.post(url("/api/reports")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    /**
     * One page of a moderation queue, newest first: the whole server's (server admins) or [channelId]'s (its owner and
     * admins). [status] is "open" or "closed".
     */
    suspend fun getReports(channelId: String?, status: String, cursor: String? = null): Result<com.cove.chat.data.model.ReportPage> = runCatching {
        val path = if (channelId != null) "/api/channels/${channelId.encodeURLPath()}/reports" else "/api/admin/reports"
        client.get(url(path)) {
            bearer()
            parameter("status", status)
            parameter("limit", 25)
            cursor?.let { parameter("cursor", it) }
        }.ok().body()
    }

    /** Closes a report: [action] is dismiss, resolve, delete_message or warn (with [note]). 409 `report_closed` if someone did already. */
    suspend fun closeReport(id: String, action: String, note: String? = null): Result<Unit> = runCatching {
        client.post(url("/api/reports/${id.encodeURLPath()}/close")) {
            contentType(ContentType.Application.Json); bearer(); setBody(com.cove.chat.data.model.ReportCloseRequest(action, note))
        }.ok(); Unit
    }

    /** One page of a channel's files (newest first). [kind] is "media", "audio", "document" or null for all. */
    suspend fun getChannelFiles(channelId: String, kind: String?, cursor: String? = null): Result<PageResponse<ChannelFile>> = runCatching {
        page<ChannelFile>("/api/channels/$channelId/files", cursor, 50) { kind?.let { parameter("kind", it) } }
    }

    // ── Friends ─────────────────────────────────────────────────────────────

    suspend fun getRelationships(): Result<List<Relationship>> = runCatching {
        collectAllPages { c -> page<Relationship>("/api/relationships", c) }
    }

    suspend fun getIncomingRequests(): Result<List<Relationship>> = runCatching {
        collectAllPages { c -> page<Relationship>("/api/relationships/incoming", c) }
    }

    /** action: request | accept | decline | cancel | remove | block | unblock */
    suspend fun relationshipAction(userId: String, action: String): Result<Unit> = runCatching {
        client.put(url("/api/users/$userId/relationship")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(RelationshipActionRequest(action))
        }.ok()
        Unit
    }

    // ── Channel management ──────────────────────────────────────────────────

    suspend fun updateChannel(channelId: String, req: UpdateChannelRequest): Result<Unit> = runCatching {
        client.patch(url("/api/channels/$channelId")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(req)
        }.ok()
        Unit
    }

    suspend fun deleteChannel(channelId: String): Result<Unit> = runCatching {
        client.delete(url("/api/channels/$channelId")) { bearer() }.ok()
        Unit
    }

    /** Clears a direct message's history for the caller only; the chat stays in their list. */
    suspend fun clearHistory(channelId: String): Result<Unit> = runCatching {
        client.post(url("/api/channels/$channelId/clear")) { bearer() }.ok()
        Unit
    }

    suspend fun addMembers(channelId: String, userIds: List<String>): Result<AddMembersResponse> = runCatching {
        client.post(url("/api/channels/$channelId/members")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(AddMembersRequest(userIds))
        }.ok().body()
    }

    suspend fun setMemberRole(channelId: String, userId: String, role: Int): Result<Unit> = runCatching {
        client.patch(url("/api/channels/$channelId/members/$userId")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(UpdateMemberRequest(role))
        }.ok()
        Unit
    }

    // ── Files (end-to-end encrypted blobs) ──────────────────────────────────

    /** Uploads an already compressed + encrypted blob; returns the stored file id. */
    suspend fun uploadFile(
        blob: ByteArray, mime: String, channelId: String, isVideo: Boolean = false,
        thumbCipher: String? = null, thumbNonce: String? = null,
        onProgress: ((Long, Long) -> Unit)? = null
    ): Result<UploadedFile> = runCatching {
        client.post(url("/api/files")) {
            bearer()
            if (onProgress != null) onUpload { sent, total -> onProgress(sent, total ?: 0L) }
            setBody(MultiPartFormDataContent(formData {
                append("channel_id", channelId)
                if (isVideo) append("is_video", "true")
                // Encrypted preview (blur thumbnail or voice waveform peaks), same fields the web client sends.
                thumbCipher?.let { append("thumb_ciphertext", it) }
                thumbNonce?.let { append("thumb_nonce", it) }
                append("file", blob, Headers.build {
                    append(HttpHeaders.ContentType, mime)
                    append(HttpHeaders.ContentDisposition, "filename=\"upload.bin\"")
                })
            }))
        }.ok().body()
    }

    /** Downloads the encrypted blob of a file. */
    suspend fun downloadFile(fileId: String): Result<ByteArray> = runCatching {
        client.get(url("/api/files/$fileId")) { bearer() }.ok().body<ByteArray>()
    }

    // ── GIF search (optional; the server proxies the provider, the app never contacts it) ───────────────────────────

    /** Trending (blank [query]) or search results; fails with 404 when the admin has GIFs off. */
    suspend fun getGifs(query: String, pos: String?): Result<com.cove.chat.data.model.GifPage> = runCatching {
        client.get(url(com.cove.chat.emoji.GifLogic.listPath(query, pos))) { bearer() }.ok().body()
    }

    /** The bytes of one GIF through the proxy: the small preview rendition, or the full GIF to send. */
    suspend fun getGifBytes(id: String, full: Boolean): Result<ByteArray> = getBytes(com.cove.chat.emoji.GifLogic.mediaPath(id, full))

    // ── Emoji, stickers and packs (docs/packs-api.md) ────────────────────────

    /** Raw bytes of a server-relative asset path (sprite sheets, sticker images, animated emoji); needs the session. */
    suspend fun getBytes(path: String): Result<ByteArray> = runCatching {
        client.get(url(path)) { bearer() }.ok().body<ByteArray>()
    }

    // ── Bots (docs/bots-api.md) ─────────────────────────────────────────────────────────────────────────────────────

    /** My bots plus what the caller may do (`can_create`); server admins may ask for every bot with [all]. */
    suspend fun getBots(all: Boolean = false): Result<BotPage> = runCatching {
        client.get(url("/api/bots")) { bearer(); parameter("limit", MAX_PAGE_LIMIT); if (all) parameter("all", 1) }.ok().body()
    }

    /** Public bots a channel admin can install, filtered by [query]. */
    suspend fun discoverBots(query: String = ""): Result<BotPage> = runCatching {
        client.get(url("/api/bots/discover")) { bearer(); parameter("limit", MAX_PAGE_LIMIT); if (query.isNotBlank()) parameter("q", query) }.ok().body()
    }

    /** Starts a chat with a public bot: opens or creates the DM and sends the bot a start event. */
    suspend fun startBot(id: String): Result<StartBotResult> = runCatching {
        client.post(url("/api/bots/${id.encodeURLPath()}/start")) { bearer() }.ok().body()
    }

    /** One bot's profile; 404 when it is not visible to the caller (unlisted, disabled or blocked). */
    suspend fun botProfile(id: String): Result<com.cove.chat.bots.BotCard> = runCatching {
        client.get(url("/api/bots/${id.encodeURLPath()}/profile")) { bearer() }.ok().body()
    }

    /** Finds an account on this server by exact username; 404 for anything the caller may not see. */
    suspend fun userLookup(username: String): Result<UserSummary> = runCatching {
        client.get(url("/api/users/lookup")) { bearer(); parameter("username", username) }.ok().body()
    }

    /** Server admin or owner: lists or unlists a server bot. */
    suspend fun setBotListed(id: String, listed: Boolean): Result<Unit> = runCatching {
        client.put(url("/api/admin/bots/${id.encodeURLPath()}/listed")) {
            contentType(ContentType.Application.Json); bearer(); setBody(com.cove.chat.bots.SetBotListedRequest(listed))
        }.ok(); Unit
    }

    suspend fun createBot(req: CreateBotRequest): Result<CreateBotResponse> = runCatching {
        client.post(url("/api/bots")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    suspend fun updateBot(id: String, req: UpdateBotRequest): Result<UpdateBotResponse> = runCatching {
        client.patch(url("/api/bots/${id.encodeURLPath()}")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    suspend fun deleteBot(id: String): Result<Unit> = runCatching { client.delete(url("/api/bots/${id.encodeURLPath()}")) { bearer() }.ok(); Unit }

    /** Issues a new token (shown once) and invalidates the old one at once. */
    suspend fun rotateBotToken(id: String): Result<BotTokenResponse> = runCatching {
        client.post(url("/api/bots/${id.encodeURLPath()}/token")) { bearer() }.ok().body()
    }

    suspend fun getChannelBots(channelId: String): Result<List<ChannelBot>> = runCatching {
        client.get(url("/api/channels/$channelId/bots")) { bearer() }.ok().body<ChannelBotsResponse>().items
    }

    suspend fun installBot(channelId: String, botId: String, scopes: List<String>): Result<ChannelBot> = runCatching {
        client.put(url("/api/channels/$channelId/bots/${botId.encodeURLPath()}")) { contentType(ContentType.Application.Json); bearer(); setBody(InstallBotRequest(scopes)) }.ok().body()
    }

    suspend fun uninstallBot(channelId: String, botId: String): Result<Unit> = runCatching {
        client.delete(url("/api/channels/$channelId/bots/${botId.encodeURLPath()}")) { bearer() }.ok(); Unit
    }

    /** Slash commands usable in the channel (autocomplete). */
    suspend fun getChannelCommands(channelId: String): Result<List<ChannelCommand>> = runCatching {
        client.get(url("/api/channels/$channelId/commands")) { bearer() }.ok().body<CommandsResponse>().items
    }

    /** Action menus bots show in the channel. */
    suspend fun getChannelKeyboards(channelId: String): Result<List<BotKeyboard>> = runCatching {
        client.get(url("/api/channels/$channelId/keyboards")) { bearer() }.ok().body<KeyboardsResponse>().items
    }

    /** Sends a slash command, a button press or an action-menu key to a bot. */
    suspend fun sendInteraction(channelId: String, req: InteractionRequest): Result<InteractionResult> = runCatching {
        client.post(url("/api/channels/$channelId/interactions")) { contentType(ContentType.Application.Json); bearer(); setBody(req) }.ok().body()
    }

    suspend fun getEmojiStyles(): Result<EmojiStylesResponse> = runCatching { client.get(url("/api/emoji/styles")) { bearer() }.ok().body() }

    suspend fun getAnimatedEmoji(): Result<AnimatedEmojiResponse> = runCatching { client.get(url("/api/emoji/animated")) { bearer() }.ok().body() }

    suspend fun getCustomEmoji(): Result<CustomEmojiResponse> = runCatching { client.get(url("/api/emoji/custom")) { bearer() }.ok().body() }

    /** The caller's sticker picker (built-in, server and added/own user packs) with quota; items are left out. */
    suspend fun getPacks(): Result<PackListResponse> = runCatching { client.get(url("/api/packs")) { bearer() }.ok().body() }

    /** One pack with its stickers. Any user pack id works (the id is the share link). */
    suspend fun getPack(id: String): Result<Pack> = runCatching { client.get(url("/api/packs/${id.encodeURLPath()}")) { bearer() }.ok().body() }

    suspend fun installPack(id: String): Result<Unit> = runCatching { client.put(url("/api/packs/${id.encodeURLPath()}/install")) { bearer() }.ok(); Unit }

    suspend fun uninstallPack(id: String): Result<Unit> = runCatching { client.delete(url("/api/packs/${id.encodeURLPath()}/install")) { bearer() }.ok(); Unit }

    suspend fun createPack(name: String): Result<Pack> = runCatching {
        client.post(url("/api/packs")) { contentType(ContentType.Application.Json); bearer(); setBody(CreatePackRequest(name)) }.ok().body()
    }

    suspend fun deletePack(id: String): Result<Unit> = runCatching { client.delete(url("/api/packs/${id.encodeURLPath()}")) { bearer() }.ok(); Unit }

    suspend fun deleteSticker(packId: String, itemId: String): Result<Unit> = runCatching {
        client.delete(url("/api/packs/${packId.encodeURLPath()}/items/${itemId.encodeURLPath()}")) { bearer() }.ok(); Unit
    }

    /** Uploads one sticker image (PNG/JPEG/GIF/WebP, normalised by the server) with an optional emoji. */
    suspend fun uploadSticker(packId: String, bytes: ByteArray, mime: String, emoji: String?): Result<ItemUploadResponse> = runCatching {
        client.post(url("/api/packs/${packId.encodeURLPath()}/items")) {
            bearer()
            setBody(MultiPartFormDataContent(formData {
                emoji?.takeIf { it.isNotBlank() }?.let { append("emoji", it) }
                append("file", bytes, Headers.build {
                    append(HttpHeaders.ContentType, mime)
                    append(HttpHeaders.ContentDisposition, "filename=\"sticker.webp\"")
                })
            }))
        }.ok().body()
    }

    // ── Profile ─────────────────────────────────────────────────────────────

    suspend fun updateProfile(req: UpdateProfileRequest): Result<AuthUser> = runCatching {
        client.patch(url("/api/users/me")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(req)
        }.ok().body()
    }

    /** Uploads an unencrypted, channel-less file (profile avatars are public to signed-in users). */
    suspend fun uploadAvatar(bytes: ByteArray, mime: String, onProgress: ((Long, Long) -> Unit)? = null): Result<UploadedFile> = runCatching {
        client.post(url("/api/files")) {
            bearer()
            if (onProgress != null) onUpload { sent, total -> onProgress(sent, total ?: 0L) }
            setBody(MultiPartFormDataContent(formData {
                append("file", bytes, Headers.build {
                    append(HttpHeaders.ContentType, mime)
                    append(HttpHeaders.ContentDisposition, "filename=\"avatar.webp\"")
                })
            }))
        }.ok().body()
    }

    // ── Server administration (owner / admin only; the server enforces the role) ──

    /** Public: whether sign-up is open, invite-only or closed, and whether the next account becomes the owner. */
    suspend fun getServerInfo(): Result<ServerInfo> = runCatching {
        client.get(url("/api/server-info")).ok().body()
    }

    /** Fetches a sign-up proof-of-work challenge; fails when the server has the check turned off (404). */
    suspend fun getCaptchaChallenge(): Result<CaptchaChallenge> = runCatching {
        client.get(url("/api/captcha/challenge")).ok().body()
    }

    suspend fun adminOverview(): Result<AdminOverview> = runCatching {
        client.get(url("/api/admin/overview")) { bearer() }.ok().body()
    }

    suspend fun adminConfig(): Result<List<ConfigSetting>> = runCatching {
        client.get(url("/api/admin/config")) { bearer() }.ok().body<ConfigResponse>().settings
    }

    /** [password] is only needed when a change touches an owner-only setting. */
    suspend fun adminUpdateConfig(changes: Map<String, JsonElement>, password: String? = null): Result<UpdateConfigResult> = runCatching {
        client.patch(url("/api/admin/config")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(UpdateConfigRequest(changes, password))
        }.ok().body()
    }

    suspend fun adminInvites(): Result<List<Invite>> = runCatching {
        collectAllPages { c -> page<Invite>("/api/admin/invites", c) }
    }

    suspend fun adminCreateInvite(req: CreateInviteRequest): Result<Invite> = runCatching {
        client.post(url("/api/admin/invites")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(req)
        }.ok().body()
    }

    suspend fun adminRevokeInvite(code: String): Result<Unit> = runCatching {
        client.delete(url("/api/admin/invites/${code.encodeURLPath()}")) { bearer() }.ok()
        Unit
    }

    suspend fun adminAudit(): Result<List<AuditEntry>> = runCatching {
        // The panel shows the recent trail; the walk is bounded (500 entries) instead of paging on scroll.
        collectAllPages(maxPages = 5) { c -> page<AuditEntry>("/api/admin/audit", c) }
    }

    suspend fun adminAdmins(): Result<List<AdminAccount>> = runCatching {
        client.get(url("/api/admin/admins")) { bearer() }.ok().body<AdminsResponse>().admins
    }

    suspend fun adminGrant(username: String, password: String, role: String): Result<Unit> = runCatching {
        client.put(url("/api/admin/admins/${username.encodeURLPath()}")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(com.cove.chat.data.model.GrantRoleRequest(password, role))
        }.ok()
        Unit
    }

    suspend fun adminRevoke(username: String, password: String): Result<Unit> = runCatching {
        client.delete(url("/api/admin/admins/${username.encodeURLPath()}")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(PasswordRequest(password))
        }.ok()
        Unit
    }

    suspend fun adminTransferOwner(username: String, password: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/owner/transfer")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(TransferOwnerRequest(username, password, "TRANSFER"))
        }.ok()
        Unit
    }

    // ── Bot Marketplace (admins only) ──

    /** The catalog; [refresh] makes the server fetch it again instead of using its one-hour copy. */
    suspend fun marketplaceList(refresh: Boolean = false): Result<com.cove.chat.data.model.MarketList> = runCatching {
        client.get(url("/api/admin/marketplace")) { bearer(); if (refresh) parameter("refresh", 1) }.ok().body()
    }

    suspend fun marketplaceInstalled(): Result<List<com.cove.chat.data.model.MarketInstalled>> = runCatching {
        client.get(url("/api/admin/marketplace/installed")) { bearer() }.ok().body<com.cove.chat.data.model.MarketInstalledList>().items
    }

    suspend fun marketplaceInstall(id: String, config: Map<String, JsonElement>, listed: Boolean = true): Result<com.cove.chat.data.model.MarketInstalled> = runCatching {
        client.post(url("/api/admin/marketplace/install")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(com.cove.chat.data.model.MarketInstallRequest(id, config, listed))
        }.ok().body()
    }

    suspend fun marketplaceConfigure(botId: String, config: Map<String, JsonElement>): Result<com.cove.chat.data.model.MarketInstalled> = runCatching {
        client.patch(url("/api/admin/marketplace/installed/${botId.encodeURLPath()}")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(com.cove.chat.data.model.MarketConfigRequest(config))
        }.ok().body()
    }

    suspend fun marketplaceUpdate(botId: String): Result<com.cove.chat.data.model.MarketInstalled> = runCatching {
        client.post(url("/api/admin/marketplace/installed/${botId.encodeURLPath()}/update")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(com.cove.chat.data.model.MarketConfigRequest())
        }.ok().body()
    }

    suspend fun marketplaceUninstall(botId: String): Result<Unit> = runCatching {
        client.delete(url("/api/admin/marketplace/installed/${botId.encodeURLPath()}")) { bearer() }.ok()
        Unit
    }

    /** The encrypted archive bytes, protected by [passphrase]. */
    suspend fun adminBackup(password: String, passphrase: String): Result<ByteArray> = runCatching {
        client.post(url("/api/admin/backup")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(BackupRequest(password, passphrase))
        }.ok().body<ByteArray>()
    }

    /** Replaces ALL server data with an encrypted backup; the server then ends every session. */
    suspend fun adminRestore(file: ByteArray, passphrase: String, password: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/restore")) {
            bearer()
            setBody(MultiPartFormDataContent(formData {
                append("passphrase", passphrase)
                append("password", password)
                append("confirm", "RESTORE")
                append("file", file, Headers.build {
                    append(HttpHeaders.ContentType, "application/octet-stream")
                    append(HttpHeaders.ContentDisposition, "filename=\"restore.cove-backup\"")
                })
            }))
        }.ok()
        Unit
    }

    suspend fun adminFederation(): Result<com.cove.chat.data.model.FederationOverview> = runCatching {
        client.get(url("/api/admin/federation")) { bearer() }.ok().body()
    }

    suspend fun adminAddFederationPeer(domain: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/federation/peers")) {
            contentType(ContentType.Application.Json); bearer(); setBody(com.cove.chat.data.model.FederationAddPeerRequest(domain))
        }.ok(); Unit
    }

    /** [action] is pause, resume, remove or accept-key; the last two are the owner's and need [password] (accept-key also [keyId]). */
    suspend fun adminFederationPeerAction(domain: String, action: String, password: String? = null, keyId: String? = null): Result<Unit> = runCatching {
        client.post(url("/api/admin/federation/peers/${domain.encodeURLPath()}/$action")) {
            contentType(ContentType.Application.Json); bearer(); setBody(com.cove.chat.data.model.FederationPeerActionRequest(password, keyId))
        }.ok(); Unit
    }

    suspend fun adminReset(password: String, confirm: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/reset")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(ConfirmRequest(password, confirm))
        }.ok()
        Unit
    }

    suspend fun adminDeleteServer(password: String, confirm: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/delete")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(ConfirmRequest(password, confirm))
        }.ok()
        Unit
    }

    /** Owner only: delivers [text] from the server's Cove account to every user's Cove chat. */
    suspend fun adminSendNotice(text: String): Result<NoticeResult> = runCatching {
        client.post(url("/api/admin/notices")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(NoticeRequest(text))
        }.ok().body()
    }

    /** Installed vs latest server release; [refresh] bypasses the server's 10-minute release cache. */
    suspend fun adminUpdateInfo(refresh: Boolean = false): Result<ServerUpdateInfo> = runCatching {
        client.get(url("/api/admin/update")) {
            bearer()
            if (refresh) parameter("refresh", 1)
        }.ok().body()
    }

    /** Owner only: [source] is `release` or `upload`; the password is required because the program file is replaced. */
    suspend fun adminStartUpdate(source: String, password: String): Result<ServerUpdateStarted> = runCatching {
        client.post(url("/api/admin/update")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(StartUpdateRequest(source, password))
        }.ok().body()
    }

    /** Owner only, non-Docker installs: stages a release zip or binary for an offline update; nothing is applied yet. */
    suspend fun adminUploadUpdate(
        file: ByteArray, version: String, password: String, sha256: String?, sums: String?
    ): Result<ServerUploadInfo> = runCatching {
        client.post(url("/api/admin/update/upload")) {
            bearer()
            // The server checks the password before reading the file, so the small fields go first and the file last.
            setBody(MultiPartFormDataContent(formData {
                append("password", password)
                append("version", version)
                sha256?.let { append("sha256", it) }
                sums?.let { append("sums", it) }
                append("file", file, Headers.build {
                    append(HttpHeaders.ContentType, "application/octet-stream")
                    append(HttpHeaders.ContentDisposition, "filename=\"update.bin\"")
                })
            }))
        }.ok().body<UploadResponse>().upload
    }

    /** Owner only: gracefully restarts the server process; it answers first and goes down a moment later. */
    suspend fun adminRestartServer(password: String): Result<Unit> = runCatching {
        client.post(url("/api/admin/restart")) {
            contentType(ContentType.Application.Json)
            bearer()
            setBody(PasswordRequest(password))
        }.ok()
        Unit
    }
}

@kotlinx.serialization.Serializable
private data class UploadResponse(val status: String = "", val upload: ServerUploadInfo)

package com.cove.chat.data

import com.cove.chat.data.model.DraftItem
import com.cove.chat.data.model.DraftLogic
import com.cove.chat.data.model.DraftUpdate
import com.cove.chat.data.model.PutDraftRequest
import com.cove.chat.data.model.PutDraftResult
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.ConcurrentHashMap

/** What the draft sync needs from the server. A failed request answers null / false / null. */
interface DraftTransport {
    suspend fun put(channelId: String, req: PutDraftRequest): PutDraftResult?
    suspend fun delete(channelId: String): Boolean
    suspend fun list(): List<DraftItem>?
}

/** Encryption with the chat key, the same as for a message. Never plaintext: without the key both answer null. */
interface DraftCrypto {
    fun encrypt(channelId: String, text: String): Pair<String, String>?
    fun decrypt(channelId: String, base64Ciphertext: String, base64Nonce: String): String?
}

/** Runs one action per key after a delay; scheduling a key again replaces the waiting action. */
interface DraftScheduler {
    fun schedule(key: String, delayMs: Long, action: () -> Unit)
    fun cancel(key: String): Boolean
    fun cancelAll()
}

/** [DraftScheduler] on coroutines. */
class CoroutineDraftScheduler(private val scope: CoroutineScope) : DraftScheduler {
    private val jobs = ConcurrentHashMap<String, Job>()

    override fun schedule(key: String, delayMs: Long, action: () -> Unit) {
        jobs.remove(key)?.cancel()
        lateinit var job: Job
        job = scope.launch {
            delay(delayMs)
            jobs.remove(key, job)
            action()
        }
        jobs[key] = job
    }

    override fun cancel(key: String): Boolean = jobs.remove(key)?.also { it.cancel() } != null

    override fun cancelAll() {
        jobs.values.forEach { it.cancel() }
        jobs.clear()
    }
}

/** The text of one chat's draft on this device and when it last changed (ms since the epoch). */
data class LocalDraft(val text: String, val updatedAt: Long)

/**
 * Synced drafts. The typed text is kept here at once (no lag) and sent to the server, encrypted with the chat key, a
 * moment after typing stops, when the composer loses focus, the chat is left or the app goes to the background. A
 * draft another device saved is taken unless the user is typing here, and a chat's deletion (the message was sent
 * elsewhere) empties it. See [DraftLogic] for the rules.
 */
class DraftSync(
    private val transport: DraftTransport,
    private val crypto: DraftCrypto,
    private val scheduler: DraftScheduler,
    private val scope: CoroutineScope,
    private val clock: () -> Long = System::currentTimeMillis
) {
    private val _drafts = MutableStateFlow<Map<String, LocalDraft>>(emptyMap())

    /** Every chat's local draft; a chat without one is absent. The chat list shows these. */
    val drafts: StateFlow<Map<String, LocalDraft>> = _drafts.asStateFlow()

    private val _applied = MutableSharedFlow<Pair<String, String>>(extraBufferCapacity = 16)

    /** (chat id, text) whenever a draft from another device replaced the local one; the open composer shows it. */
    val applied: SharedFlow<Pair<String, String>> = _applied.asSharedFlow()

    private val busy = ConcurrentHashMap.newKeySet<String>()
    private val onServer = ConcurrentHashMap.newKeySet<String>()
    private val inflight = ConcurrentHashMap<String, Int>()
    private val locks = ConcurrentHashMap<String, Mutex>()
    private val replyIds = ConcurrentHashMap<String, String>()
    private val waitingForKey = ConcurrentHashMap<String, DraftItem>()

    /** What another device sent while the user was typing here: looked at again once the composer is idle. */
    private sealed interface Held {
        data class Put(val item: DraftItem) : Held
        data class Delete(val at: Long) : Held
    }
    private val deferred = ConcurrentHashMap<String, Held>()

    /** The chat's draft text on this device, or "". */
    fun text(channelId: String): String = _drafts.value[channelId]?.text.orEmpty()

    /** True while the chat has a change the server does not have yet (waiting for the quiet period, or on its way). */
    fun isDirty(channelId: String): Boolean = pending.contains(channelId) || (inflight[channelId] ?: 0) > 0

    private val pending = ConcurrentHashMap.newKeySet<String>()

    /** The composer of this chat has focus or a message in it is being edited: remote text must not replace what is there. */
    fun setBusy(channelId: String, isBusy: Boolean) {
        if (isBusy) { busy.add(channelId) } else { busy.remove(channelId); reconsider(channelId) }
    }

    /** Looks again at a remote change held back while the user typed, once the composer is idle and saved. */
    private fun reconsider(channelId: String) {
        val held = deferred[channelId] ?: return
        if (channelId in busy || isDirty(channelId)) return
        deferred.remove(channelId)
        when (held) {
            is Held.Put -> applyPut(held.item)
            // Nothing typed since the deletion: the text is stale.
            is Held.Delete -> if ((_drafts.value[channelId]?.updatedAt ?: 0L) <= held.at) applyDelete(channelId)
        }
    }

    /** The user changed the text of a chat's composer (not while editing a sent message). Starts the quiet period. */
    fun typed(channelId: String, text: String, replyToId: String? = null) {
        if (replyToId != null) replyIds[channelId] = replyToId else replyIds.remove(channelId)
        if (text == this.text(channelId)) return
        setLocal(channelId, text, clock())
        pending.add(channelId)
        scheduler.schedule(channelId, DraftLogic.SYNC_DELAY_MS) {
            pending.remove(channelId)
            launchPush(channelId)
        }
    }

    /** Sends the chat's waiting change now (focus lost, chat left, app to the background). */
    fun flush(channelId: String) {
        if (scheduler.cancel(channelId) || pending.contains(channelId)) {
            pending.remove(channelId)
            launchPush(channelId)
        }
    }

    fun flushAll() {
        for (id in pending.toList()) flush(id)
    }

    /**
     * A message was sent from the text and the box emptied. The server removes the draft with the message, so a
     * request is only needed when a save is still waiting or on its way: it must not land after the message and
     * bring the draft back, so the deletion is queued behind it.
     */
    fun sent(channelId: String) {
        val dirty = isDirty(channelId)
        scheduler.cancel(channelId)
        pending.remove(channelId)
        setLocal(channelId, "", clock())
        onServer.remove(channelId)
        if (dirty) launchPush(channelId)
    }

    /** The box was emptied without sending (a message was scheduled): the server's draft is deleted explicitly. */
    fun cleared(channelId: String) {
        scheduler.cancel(channelId)
        pending.remove(channelId)
        setLocal(channelId, "", clock())
        launchPush(channelId)
    }

    /** The `draft_update` event. */
    fun onUpdate(u: DraftUpdate) {
        when {
            u.action == "put" && u.item != null -> applyPut(u.item.copy(channelId = u.channelId))
            u.action == "delete" -> applyDelete(u.channelId)
        }
    }

    /** Takes a draft another device saved, unless the user is typing here or has something newer. */
    fun applyPut(item: DraftItem) {
        val channelId = item.channelId
        val plain = crypto.decrypt(channelId, item.ciphertext, item.nonce)
        if (plain == null) {
            waitingForKey[channelId] = item // the chat key has not arrived yet: retried by retryWaiting()
            return
        }
        waitingForKey.remove(channelId)
        onServer.add(channelId)
        val at = DraftLogic.parseMillis(item.updatedAt) ?: return
        val local = _drafts.value[channelId]
        val busyNow = channelId in busy
        val dirtyNow = isDirty(channelId)
        val localAt = local?.updatedAt ?: 0L
        if (DraftLogic.shouldTakeRemote(busyNow, dirtyNow, localAt, at)) {
            deferred.remove(channelId)
            if (plain != (local?.text ?: "")) {
                setLocal(channelId, plain, at)
                _applied.tryEmit(channelId to plain)
            }
        } else if ((busyNow || dirtyNow) && at > localAt) {
            deferred[channelId] = Held.Put(item)
        }
    }

    /** Another device removed its draft (sent the message, or emptied the box). */
    fun applyDelete(channelId: String) {
        onServer.remove(channelId)
        waitingForKey.remove(channelId)
        deferred.remove(channelId)
        val local = _drafts.value[channelId] ?: return
        if (local.text.isEmpty()) return
        if (DraftLogic.shouldDropForRemoteDelete(channelId in busy, isDirty(channelId))) {
            setLocal(channelId, "", clock())
            _applied.tryEmit(channelId to "")
        } else {
            deferred[channelId] = Held.Delete(clock())
        }
    }

    /** Called when chat keys arrive: drafts that could not be decrypted before are tried again. */
    fun retryWaiting() {
        for (item in waitingForKey.values.toList()) applyPut(item)
    }

    /** Loads the drafts from the server (when the socket connects, and again after a reconnect, which catches up). */
    suspend fun load() {
        val items = transport.list() ?: return // offline or an older server: the next connect retries
        val present = items.map { it.channelId }.toSet()
        // A draft this device knew the server had, now gone: it was sent or deleted elsewhere while we were away.
        for (id in onServer.toList()) if (id !in present) applyDelete(id)
        items.forEach { applyPut(it) }
    }

    /** Forgets everything (sign-out): nothing typed in one account may show in the next. */
    fun reset() {
        scheduler.cancelAll()
        pending.clear()
        busy.clear()
        onServer.clear()
        inflight.clear()
        replyIds.clear()
        waitingForKey.clear()
        deferred.clear()
        _drafts.value = emptyMap()
    }

    private fun setLocal(channelId: String, text: String, at: Long) {
        _drafts.update { m -> if (text.isEmpty()) m - channelId else m + (channelId to LocalDraft(text, at)) }
    }

    private fun launchPush(channelId: String) {
        inflight.merge(channelId, 1, Int::plus)
        scope.launch {
            try {
                locks.getOrPut(channelId) { Mutex() }.withLock { push(channelId) }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Throwable) {
                // dropped: the next edit tries again
            } finally {
                inflight.compute(channelId) { _, n -> if (n == null || n <= 1) null else n - 1 }
                reconsider(channelId)
            }
        }
    }

    /** Reads the current local text and saves or deletes it on the server. */
    private suspend fun push(channelId: String) {
        val d = _drafts.value[channelId]
        if (d == null || d.text.isBlank()) {
            if (onServer.remove(channelId) || d == null) transport.delete(channelId)
            return
        }
        val enc = crypto.encrypt(channelId, d.text) ?: return // never sent unencrypted
        val res = transport.put(channelId, PutDraftRequest(enc.first, enc.second, replyIds[channelId], DraftLogic.toRfc3339(d.updatedAt))) ?: return
        onServer.add(channelId)
        // The server kept a newer draft than ours: take it by the same rule as an event.
        if (!res.applied) applyPut(res.item.copy(channelId = channelId))
    }
}

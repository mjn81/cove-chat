package com.cove.chat.push

import android.content.Context
import android.os.PowerManager
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.notify.ActiveChat
import com.cove.chat.notify.notifyIncoming
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.util.ArrayDeque

/**
 * Turns a content-free push wake-up into a local notification: connect briefly, wait for the chat's key, fetch the
 * newest messages over the normal API, decrypt them here and notify through the usual rules (mute, @mentions).
 * When only push is in use, the short-lived connection is closed again a moment later.
 */
object PushWakeHandler {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private const val KEY_WAIT_MS = 15_000L
    private const val LINGER_MS = 20_000L
    private const val WAKE_LOCK_MS = 60_000L
    private const val SEEN_LIMIT = 200

    private val seen = ArrayDeque<String>()
    private var closeJob: Job? = null

    /** Remembers [id]; false when it was already notified (a retried or duplicated push). */
    @Synchronized
    internal fun firstTime(id: String): Boolean {
        if (seen.contains(id)) return false
        seen.addLast(id)
        while (seen.size > SEEN_LIMIT) seen.removeFirst()
        return true
    }

    fun handle(context: Context, wake: PushWake) {
        val app = CoveApp.instance
        val prefs = app.preferencesManager
        if (prefs.authToken.isNullOrBlank() || !prefs.notificationsEnabled) return
        val lock = (context.getSystemService(Context.POWER_SERVICE) as PowerManager)
            .newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "cove:push")
        lock.setReferenceCounted(false)
        lock.acquire(WAKE_LOCK_MS)
        closeJob?.cancel()
        scope.launch {
            try {
                app.webSocketManager.connect()
                // The channel key arrives over the socket; without it nothing can be decrypted.
                withTimeoutOrNull(KEY_WAIT_MS) {
                    while (CryptoManager.getChannelKey(wake.channelId) == null) delay(200)
                }
                val page = app.apiClient.getMessages(wake.channelId, limit = wake.unread).getOrNull()
                val fresh = page?.items.orEmpty().sortedBy { it.sentAt }.takeLast(wake.unread)
                for (m in fresh) if (firstTime(m.id)) app.notifyIncoming(m)
            } finally {
                runCatching { if (lock.isHeld) lock.release() }
                scheduleClose()
            }
        }
    }

    /** With only push in use and the app not on screen, closes the socket a little after the last wake-up. */
    private fun scheduleClose() {
        closeJob?.cancel()
        closeJob = scope.launch {
            delay(LINGER_MS)
            val app = CoveApp.instance
            if (ActiveChat.foreground) return@launch
            if (BackgroundMode.plan(app).pushOnly) app.webSocketManager.disconnect()
        }
    }
}

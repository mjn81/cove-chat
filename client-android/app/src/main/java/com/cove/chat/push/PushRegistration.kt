package com.cove.chat.push

import android.content.Context
import com.cove.chat.CoveApp
import com.cove.chat.data.model.PushKeys
import com.cove.chat.data.model.PushSubscribeRequest
import com.cove.chat.data.remote.ApiException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import org.unifiedpush.android.connector.UnifiedPush

/**
 * The UnifiedPush side of the "Background connection" setting: registers this device with the chosen distributor and
 * hands the resulting endpoint to the Cove server. Nothing here leaves the device except the endpoint and the Web Push
 * keys the server needs to encrypt the (content-free) wake-ups.
 */
object PushRegistration {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    /** How long a cached /api/server-info answer about push is trusted. */
    private const val INFO_TTL_MS = 6 * 60 * 60 * 1000L

    /** A distributor app is installed and one is chosen (or it is the only one), so [register] can work. */
    fun distributorReady(context: Context): Boolean = runCatching {
        UnifiedPush.getSavedDistributor(context) != null || UnifiedPush.getDistributors(context).size == 1
    }.getOrDefault(false)

    /** Installed distributor package names (for the picker). */
    fun distributors(context: Context): List<String> = runCatching { UnifiedPush.getDistributors(context) }.getOrDefault(emptyList())

    fun selectedDistributor(context: Context): String? = runCatching { UnifiedPush.getSavedDistributor(context) }.getOrNull()

    fun chooseDistributor(context: Context, pkg: String) {
        runCatching { UnifiedPush.saveDistributor(context, pkg) }
        CoveApp.instance.preferencesManager.pushRegistered = false
    }

    /** Asks the distributor for an endpoint; [onEndpoint] receives it. No-op without a VAPID key or distributor. */
    fun register(context: Context) {
        val vapid = CoveApp.instance.preferencesManager.pushVapidKey
        if (vapid.isBlank()) return
        runCatching {
            UnifiedPush.tryUseCurrentOrDefaultDistributor(context) { ok ->
                if (ok) runCatching { UnifiedPush.register(context, vapid = vapid) }
            }
        }
    }

    /** Drops the registration at the distributor and on the server. Safe to call when nothing is registered. */
    fun unregister(context: Context) {
        val prefs = CoveApp.instance.preferencesManager
        val had = prefs.pushRegistered
        runCatching { UnifiedPush.unregister(context) }
        prefs.pushRegistered = false
        if (had && !prefs.authToken.isNullOrBlank()) scope.launch { CoveApp.instance.apiClient.pushUnsubscribe() }
    }

    /** Signing out: tell the distributor to forget this app (the server drops the subscription with the session). */
    fun forget(context: Context) {
        runCatching { UnifiedPush.unregister(context) }
    }

    /** The distributor gave this device an endpoint: store it on the server. A refusal (400) means push cannot be used here. */
    fun onEndpoint(url: String, pubKey: String?, auth: String?) {
        val app = CoveApp.instance
        val prefs = app.preferencesManager
        if (prefs.authToken.isNullOrBlank()) return
        scope.launch {
            val keys = if (!pubKey.isNullOrBlank() && !auth.isNullOrBlank()) PushKeys(pubKey, auth) else null
            val req = PushSubscribeRequest(endpoint = url, keys = keys, notifyAllInMuted = prefs.notifyEveryoneInMuted)
            val err = app.apiClient.pushSubscribe(req).exceptionOrNull()
            when {
                err == null -> { prefs.pushRegistered = true; prefs.pushEndpointRejected = false }
                err is ApiException && err.status == 400 -> { prefs.pushRegistered = false; prefs.pushEndpointRejected = true }
                else -> prefs.pushRegistered = false
            }
            com.cove.chat.service.BackgroundConnection.sync(app)
        }
    }

    /** The distributor lost or dropped this registration: fall back to the persistent connection until it is redone. */
    fun onLost() {
        val app = CoveApp.instance
        app.preferencesManager.pushRegistered = false
        com.cove.chat.service.BackgroundConnection.sync(app)
    }

    /** Re-reads the server's push support (cached for hours) and re-syncs when it changed. */
    fun refreshServerInfo(force: Boolean = false) {
        val app = CoveApp.instance
        val prefs = app.preferencesManager
        if (prefs.serverUrl.isBlank()) return
        val now = System.currentTimeMillis()
        if (!force && now - prefs.pushInfoCheckedMs < INFO_TTL_MS) return
        scope.launch {
            val info = app.apiClient.getServerInfo().getOrNull() ?: return@launch
            prefs.pushInfoCheckedMs = System.currentTimeMillis()
            val push = info.push
            val key = if (push != null && push.unifiedPush) push.vapidPublicKey else ""
            if (key != prefs.pushVapidKey) {
                prefs.pushVapidKey = key
                // A new key means the old endpoint registration is useless to the server.
                prefs.pushRegistered = false
                prefs.pushEndpointRejected = false
            }
            com.cove.chat.service.BackgroundConnection.sync(app)
        }
    }
}

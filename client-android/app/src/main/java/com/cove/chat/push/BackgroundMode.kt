package com.cove.chat.push

/** The user's "Background connection" choice (Settings > Notifications). */
object BackgroundChoice {
    /** UnifiedPush when the server and a push distributor are available, otherwise the persistent connection. Default. */
    const val AUTO = "auto"
    /** UnifiedPush where possible (falls back to the persistent connection when it cannot be used). */
    const val UNIFIED_PUSH = "unifiedpush"
    /** Keep the WebSocket open in a foreground service (works without any push service; uses more battery). */
    const val PERSISTENT = "persistent"

    val all = listOf(AUTO, UNIFIED_PUSH, PERSISTENT)

    /** Unknown stored values read as [AUTO]. */
    fun normalize(value: String?): String = if (value in all) value!! else AUTO
}

/** What the app should run to receive messages while it is closed. */
data class BackgroundPlan(
    /** Run [com.cove.chat.service.ConnectionService] (the persistent connection). */
    val runService: Boolean,
    /** Have a UnifiedPush registration with the distributor and the server. */
    val usePush: Boolean,
) {
    /** Only the push is needed: the foreground service has been stopped. */
    val pushOnly: Boolean get() = usePush && !runService
}

/** Inputs of [BackgroundModeLogic.plan]. */
data class BackgroundInputs(
    /** Signed in on this device. */
    val signedIn: Boolean,
    /** The "notify me when Cove is closed" switch (the former "Stay connected in the background"). */
    val enabled: Boolean,
    /** One of [BackgroundChoice]. */
    val choice: String,
    /** The server reported push support in /api/server-info (it has a VAPID key). */
    val serverPush: Boolean,
    /** A UnifiedPush distributor is installed and chosen, or the only one installed. */
    val distributorReady: Boolean,
    /** The server refused this device's push endpoint (for instance a private address), so push cannot work. */
    val endpointRejected: Boolean,
    /** The server already holds this device's push endpoint, so wake-ups will reach it. */
    val registered: Boolean,
)

object BackgroundModeLogic {
    /**
     * Decides what to run. Push is used when the user did not insist on the persistent connection, the server
     * supports it and a distributor is ready. The persistent connection keeps running until the server has confirmed
     * the push registration, so no message is missed during the switch; once it has, the service is stopped.
     */
    fun plan(i: BackgroundInputs): BackgroundPlan {
        if (!i.signedIn || !i.enabled) return BackgroundPlan(runService = false, usePush = false)
        val wantsPush = BackgroundChoice.normalize(i.choice) != BackgroundChoice.PERSISTENT &&
            i.serverPush && i.distributorReady && !i.endpointRejected
        if (!wantsPush) return BackgroundPlan(runService = true, usePush = false)
        return BackgroundPlan(runService = !i.registered, usePush = true)
    }
}

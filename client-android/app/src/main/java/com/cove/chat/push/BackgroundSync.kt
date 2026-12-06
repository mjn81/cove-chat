package com.cove.chat.push

import android.content.Context
import com.cove.chat.CoveApp
import com.cove.chat.service.ConnectionService

/** Reads the device state for [BackgroundModeLogic] and applies its plan (foreground service and UnifiedPush registration). */
object BackgroundMode {
    fun inputs(app: CoveApp): BackgroundInputs {
        val prefs = app.preferencesManager
        return BackgroundInputs(
            signedIn = !prefs.authToken.isNullOrBlank(),
            enabled = prefs.keepConnected,
            choice = prefs.backgroundChoice,
            serverPush = prefs.pushVapidKey.isNotBlank(),
            distributorReady = PushRegistration.distributorReady(app),
            endpointRejected = prefs.pushEndpointRejected,
            registered = prefs.pushRegistered,
        )
    }

    fun plan(app: CoveApp): BackgroundPlan = BackgroundModeLogic.plan(inputs(app))

    /** Starts or stops the persistent connection and the push registration so they match the current plan. */
    fun apply(context: Context) {
        val app = context.applicationContext as CoveApp
        val plan = plan(app)
        if (plan.runService) ConnectionService.start(app) else ConnectionService.stop(app)
        val prefs = app.preferencesManager
        if (plan.usePush) {
            if (!prefs.pushRegistered) PushRegistration.register(app)
        } else if (prefs.pushRegistered) {
            PushRegistration.unregister(app)
        }
    }
}

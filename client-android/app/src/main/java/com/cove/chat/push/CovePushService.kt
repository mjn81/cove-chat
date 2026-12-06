package com.cove.chat.push

import org.unifiedpush.android.connector.FailedReason
import org.unifiedpush.android.connector.PushService
import org.unifiedpush.android.connector.data.PushEndpoint
import org.unifiedpush.android.connector.data.PushMessage

/** Receives the UnifiedPush distributor's callbacks (declared in the manifest for `org.unifiedpush.android.connector.PUSH_EVENT`). */
class CovePushService : PushService() {
    override fun onNewEndpoint(endpoint: PushEndpoint, instance: String) {
        PushRegistration.onEndpoint(endpoint.url, endpoint.pubKeySet?.pubKey, endpoint.pubKeySet?.auth)
    }

    override fun onMessage(message: PushMessage, instance: String) {
        // The body is the content-free wake-up (see PushWake); anything else is ignored.
        val wake = PushWake.parse(message.content) ?: return
        PushWakeHandler.handle(applicationContext, wake)
    }

    override fun onRegistrationFailed(reason: FailedReason, instance: String) = PushRegistration.onLost()

    override fun onUnregistered(instance: String) = PushRegistration.onLost()
}

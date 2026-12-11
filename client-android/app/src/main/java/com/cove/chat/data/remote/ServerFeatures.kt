package com.cove.chat.data.remote

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/**
 * The optional server features an admin can switch off, as the app currently knows them. Fed from the capability
 * list of every WebSocket `hello` event (sent on connect and again when an admin changes a switch), so a change
 * reaches open apps at once. Every Whisper entry point reads [whisper]; nothing else decides.
 */
class ServerFeatures {
    private val _whisper = MutableStateFlow(true)

    /** True while Whisper is available (also before the server has said anything). */
    val whisper: StateFlow<Boolean> = _whisper.asStateFlow()

    private val _botUploads = MutableStateFlow(false)

    /** True while the server lets admins upload bots (managed on the web; Android only points there). */
    val botUploads: StateFlow<Boolean> = _botUploads.asStateFlow()

    /** Applies a capability list; null or empty (unknown) changes nothing visible. Returns true when Whisper changed. */
    fun update(capabilities: List<String>?): Boolean {
        _botUploads.value = ApiStandard.hasCapability(capabilities, "bot_uploads")
        val on = ApiStandard.supportsWhisper(capabilities)
        val changed = _whisper.value != on
        _whisper.value = on
        return changed
    }

    /** Forgets what the last server said (signing out, switching server). */
    fun reset() {
        _botUploads.value = false
        _whisper.value = true
    }
}

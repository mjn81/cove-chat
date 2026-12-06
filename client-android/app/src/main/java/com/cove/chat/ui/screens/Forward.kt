package com.cove.chat.ui.screens

import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.SavedMessages
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.fileMeta
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext

/**
 * Re-sends [m] into [targetChannelId] and reports whether it went out.
 *
 * Text and invitations are decrypted and encrypted again with the target chat's key. Media (files, voice notes, video
 * messages) is downloaded, decrypted with the source key and uploaded again for the target chat, together with its
 * preview (thumbnail or waveform) and duration, so it arrives exactly as if it had been sent there.
 *
 * With an [attribution] line (Saved Messages) a text goes out as one message "attribution, newline, text"; every other
 * type is preceded by a plain text message holding just the line.
 */
suspend fun forwardMessage(m: Message, targetChannelId: String, attribution: String? = null): Boolean = withContext(Dispatchers.IO) {
    runCatching {
        val ws = CoveApp.instance.webSocketManager
        val plan = attribution?.let {
            SavedMessages.plan(m.type, it, if (m.type == "text") CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce) else null)
        }
        if (plan is SavedMessages.Plan.Combined) return@runCatching ws.sendChatMessage(targetChannelId, plan.text, type = "text")
        if (plan is SavedMessages.Plan.HeaderThenCopy && !ws.sendChatMessage(targetChannelId, plan.header, type = "text")) {
            return@runCatching false
        }
        when (m.type) {
            "text", "invite", "sticker" ->
                ws.sendChatMessage(
                    targetChannelId, CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce), type = m.type
                )
            "file", "voice", "video" -> {
                val meta = m.fileMeta()
                val bytes = meta?.let { loadAttachment(m.channelId, it) }
                if (meta == null || bytes == null) false
                else {
                    sendPrepared(
                        targetChannelId, bytes, meta.mime, meta.name, m.type,
                        asDocument = meta.asDocument == true, durationSec = meta.duration, preview = decryptPreview(m.channelId, meta)
                    )
                    true
                }
            }
            else -> false
        }
    }.getOrDefault(false)
}

/** Waits (up to [timeoutMs]) for the server to deliver [channelId]'s key, which follows a freshly created chat. */
suspend fun awaitChannelKey(channelId: String, timeoutMs: Long = 5000): Boolean {
    var waited = 0L
    while (CryptoManager.getChannelKey(channelId) == null) {
        if (waited >= timeoutMs) return false
        delay(100)
        waited += 100
    }
    return true
}

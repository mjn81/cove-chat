package com.cove.chat.push

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

/**
 * The content-free wake-up the server sends through the UnifiedPush distributor: `{type, channel_id, message_id, unread}`
 * (see docs: self-hosting > push notifications). It never carries message text, a sender or a chat name; the app
 * reconnects, fetches the new message over its normal API, decrypts it with the channel key and notifies locally.
 */
data class PushWake(val channelId: String, val messageId: String?, val unread: Int) {
    companion object {
        /** Channel and message ids are server-generated; anything else in a push is ignored. */
        private val ID = Regex("^[A-Za-z0-9_-]{1,128}$")
        private val json = Json { ignoreUnknownKeys = true }

        /** Largest `unread` the app acts on: one wake-up never fetches more than this many messages. */
        const val MAX_UNREAD = 20

        /** Parses a push body; null when it is not a message wake-up (wrong type, bad ids, not JSON). */
        fun parse(body: ByteArray): PushWake? {
            val raw = runCatching { json.decodeFromString<Wire>(body.toString(Charsets.UTF_8)) }.getOrNull() ?: return null
            if (raw.type != "message" || !ID.matches(raw.channelId)) return null
            val message = raw.messageId.takeIf { ID.matches(it) }
            return PushWake(raw.channelId, message, raw.unread.coerceIn(1, MAX_UNREAD))
        }
    }

    @Serializable
    private data class Wire(
        val type: String = "",
        @SerialName("channel_id") val channelId: String = "",
        @SerialName("message_id") val messageId: String = "",
        val unread: Int = 1,
    )
}

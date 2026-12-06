package com.cove.chat.data.model

import com.cove.chat.ui.components.foldForSearch
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * One entry of `GET /api/channels/{id}/files`: the file plus the still-encrypted message that carries it. The file
 * name and caption are inside that message, so they are read with the same decryption as the chat ([toMessage]).
 */
@Serializable
data class ChannelFile(
    val id: String,
    @SerialName("owner_id") val ownerId: String = "",
    @SerialName("channel_id") val channelId: String,
    val size: Long = 0,
    val mime: String = "application/octet-stream",
    @SerialName("message_id") val messageId: String,
    @SerialName("message_type") val messageType: String = "file",
    @SerialName("message_sent_at") val messageSentAt: String = "",
    @SerialName("message_ciphertext") val messageCiphertext: String,
    @SerialName("message_nonce") val messageNonce: String,
    @SerialName("message_compression") val messageCompression: String = "none"
) {
    /** The carrying message in the shape the chat code expects. */
    fun toMessage() = Message(
        id = messageId, channelId = channelId, senderId = ownerId, type = messageType,
        ciphertext = messageCiphertext, nonce = messageNonce, compression = messageCompression, sentAt = messageSentAt
    )

    /** Images and videos go in the media grid; everything else in the list. */
    val isMedia: Boolean get() = mime.startsWith("image/") || mime.startsWith("video/")
}

/** The chips of the Files tab and the `kind` the server is asked for. */
enum class ChannelFileFilter(val label: String, val kind: String?) {
    All("All", null), Media("Media", "media"), Gifs("GIFs", "media"), Audio("Audio", "audio"), Documents("Documents", "document");

    /** GIFs and other animations count as GIFs: they have their own chip and are not among the ordinary media. */
    fun keeps(animated: Boolean): Boolean = when (this) {
        Gifs -> animated
        Media -> !animated
        else -> true
    }
}

/** Whether a file called [name] (with an optional [caption]) matches [query]; accent- and case-insensitive. */
fun matchesFileSearch(name: String, caption: String?, query: String): Boolean {
    val q = foldForSearch(query.trim())
    return q.isEmpty() || foldForSearch("$name ${caption.orEmpty()}").contains(q)
}

package com.cove.chat.data.model

import com.cove.chat.crypto.CryptoManager
import kotlinx.serialization.json.Json

private val metaJson = Json { ignoreUnknownKeys = true }

/** Parses the decrypted JSON body of a `file` message; null when it isn't valid file metadata. */
fun Message.fileMeta(): FileMeta? {
    if (type != "file" && type != "voice" && type != "video") return null
    return parseFileMeta(CryptoManager.decryptMessage(channelId, ciphertext, nonce))
}

fun parseFileMeta(raw: String): FileMeta? = runCatching { metaJson.decodeFromString<FileMeta>(raw) }.getOrNull()

/** Preview wording of a `file` message: a GIF says "GIF", other images "Sent a photo", anything else names the file. */
fun filePreviewText(meta: FileMeta?): String = when {
    meta == null -> "Sent a file"
    meta.gif == true -> "GIF"
    meta.mime.startsWith("image/") -> "Sent a photo"
    else -> "Sent a file: ${meta.name}"
}

/** One-line description of a message for notifications and list previews (decrypts client-side). */
fun Message.previewText(): String = when (type) {
    "text" -> CryptoManager.decryptMessage(channelId, ciphertext, nonce)
    // A bot message is JSON ({text, buttons}); previews show its text.
    "bot" -> com.cove.chat.bots.BotLogic.preview(CryptoManager.decryptMessage(channelId, ciphertext, nonce)).ifBlank { "Sent a bot message" }
    "file" -> filePreviewText(fileMeta())
    "voice" -> "Sent a voice message"
    "video" -> "Sent a video message"
    "invite" -> "Sent an invitation"
    "sticker" -> "Sent a sticker"
    "poll" -> com.cove.chat.polls.PollLogic.previewText(CryptoManager.decryptMessage(channelId, ciphertext, nonce))
    else -> "Sent a $type"
}

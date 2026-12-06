package com.cove.chat.notify

import com.cove.chat.CoveApp
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.previewText
import com.cove.chat.ui.screens.MentionKind
import com.cove.chat.ui.screens.MentionLogic

/**
 * Raises the local notification for a new message that arrived over the WebSocket, or that a push wake-up made the app
 * fetch. Everything the notification shows is decrypted on this device. Does nothing for your own messages, for the
 * chat you are looking at, or when the chat's mute rules say to stay quiet.
 */
suspend fun CoveApp.notifyIncoming(m: Message) {
    val me = preferencesManager.userId
    val watching = ActiveChat.foreground && ActiveChat.channelId == m.channelId
    if (m.senderId == me || watching) return
    // The channel list gives the display name (DM partner or channel name).
    val channel = apiClient.getChannels().getOrNull()?.firstOrNull { it.id == m.channelId }
    // Muted chats stay silent (no notification, no sound), except a direct @mention of me; @everyone / @here
    // follow the mute unless the "Notify for @everyone in muted chats" setting is on.
    val kind = MentionLogic.kindFor(m, me.orEmpty())
    val allowed = MentionLogic.mentionNotifyDecision(
        channel, kind, preferencesManager.notifyEveryoneInMuted, System.currentTimeMillis()
    )
    if (!allowed) return
    val title = channel?.displayName(me) ?: "Cove"
    val sender = channel?.memberNames?.get(m.senderId) ?: title
    val photo = channel?.memberAvatars?.get(m.senderId)?.let { id -> kotlinx.coroutines.withTimeoutOrNull(3000) { com.cove.chat.data.remote.AvatarCache.load(id) } }
    val headline = if (kind != MentionKind.NONE) {
        val chat = if (channel?.isDirectMessage == false) "#$title" else title
        com.cove.chat.ui.components.t("{sender} mentioned you in {chat}").replace("{sender}", sender).replace("{chat}", chat)
    } else null
    notificationHelper.showMessage(m.channelId, title, channel?.isDirectMessage == false, sender, m.previewText().let { if (m.type == "text") it else com.cove.chat.ui.components.t(it) }, avatar = photo, mentionHeadline = headline)
}

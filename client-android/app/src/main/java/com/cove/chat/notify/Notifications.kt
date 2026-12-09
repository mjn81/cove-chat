package com.cove.chat.notify

import com.cove.chat.R
import android.Manifest
import android.app.Activity
import android.app.Application
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.media.AudioAttributes
import android.media.RingtoneManager
import android.os.Build
import android.os.Bundle
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.core.app.NotificationCompat
import com.cove.chat.whisper.WhisperInvite
import androidx.core.app.NotificationManagerCompat
import androidx.core.app.Person
import androidx.core.graphics.drawable.IconCompat
import androidx.core.app.RemoteInput
import androidx.core.content.ContextCompat
import com.cove.chat.MainActivity
import com.cove.chat.CoveApp
import com.cove.chat.ui.components.t

/** What the user is looking at right now; used to suppress notifications for the open chat. */
object ActiveChat {
    @Volatile var channelId: String? = null
    @Volatile var foreground: Boolean = false
}

/** A chat the app was asked to open (notification tap). Observed by the nav graph. */
object OpenChatRequest {
    var channelId by mutableStateOf<String?>(null)
    var channelName by mutableStateOf("")
}

/**
 * Native notifications for Cove. There is no push service on a self-hosted server, so these are raised by the
 * app's own WebSocket (kept alive by `ConnectionService`). Messages use `MessagingStyle` with inline reply and
 * mark-as-read actions and are grouped; incoming DM calls raise a ringing, heads-up call notification with
 * Answer / Decline actions.
 */
class NotificationHelper(private val app: Application) {
    private val manager = NotificationManagerCompat.from(app)

    /**
     * Posts [n] unless the user has not granted (or has taken back) the notification permission. Without the check the
     * call can throw a SecurityException on Android 13+, and the posts run from message handling, which must not crash.
     */
    private fun safeNotify(id: Int, n: Notification) {
        if (Build.VERSION.SDK_INT >= 33 &&
            ContextCompat.checkSelfPermission(app, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) return
        try { manager.notify(id, n) } catch (_: SecurityException) { /* permission revoked between the check and the call */ }
    }

    /** One line of a conversation notification (kept in memory only; cleared when the chat is read). */
    private class Line(val sender: String?, val text: String, val time: Long, val avatar: android.graphics.Bitmap? = null)
    private class Conversation(var title: String, var isGroup: Boolean) {
        val lines = ArrayList<Line>(); var unread = 0
        /** "<Sender> mentioned you in <chat>" while the latest alert here was a mention; shown instead of the chat name. */
        var headline: String? = null
    }
    private val conversations = LinkedHashMap<String, Conversation>()

    init {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val nm = app.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
            nm.createNotificationChannel(
                NotificationChannel(CHANNEL_MESSAGES, t("Messages"), NotificationManager.IMPORTANCE_HIGH).apply {
                    description = t("New messages in your conversations")
                    enableLights(true); lightColor = Color.rgb(0x58, 0x65, 0xF2)
                }
            )
            // A channel's sound cannot change once created, so the calls channel got a new id when Cove's own ring replaced
            // the system ringtone; the old one is removed.
            nm.deleteNotificationChannel(LEGACY_CHANNEL_CALLS)
            nm.createNotificationChannel(
                NotificationChannel(CHANNEL_CALLS, t("Incoming calls"), NotificationManager.IMPORTANCE_HIGH).apply {
                    description = t("Rings when a friend calls you")
                    setSound(
                        rawSound(R.raw.call_ring),
                        AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_NOTIFICATION_RINGTONE).setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build()
                    )
                    enableVibration(true); vibrationPattern = longArrayOf(0, 700, 500, 700, 500, 700)
                    lockscreenVisibility = Notification.VISIBILITY_PUBLIC
                }
            )
            nm.createNotificationChannel(
                NotificationChannel(CHANNEL_WHISPERS, t("Whisper requests"), NotificationManager.IMPORTANCE_HIGH).apply {
                    description = t("Tells you when someone wants to start a Whisper, and when one has a new message")
                    setSound(
                        rawSound(R.raw.whisper_request),
                        AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_NOTIFICATION).setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build()
                    )
                    enableVibration(true); vibrationPattern = longArrayOf(0, 120, 80, 120)
                    lockscreenVisibility = Notification.VISIBILITY_PRIVATE
                }
            )
            nm.createNotificationChannel(
                NotificationChannel(CHANNEL_SERVICE, t("Background connection"), NotificationManager.IMPORTANCE_MIN).apply {
                    description = t("Keeps Cove connected so messages and calls arrive while the app is closed")
                    setShowBadge(false)
                }
            )
        }
        // Track whether any activity is visible so notifications fire only when they are useful.
        app.registerActivityLifecycleCallbacks(object : Application.ActivityLifecycleCallbacks {
            private var started = 0
            override fun onActivityStarted(a: Activity) { started++; ActiveChat.foreground = true }
            override fun onActivityStopped(a: Activity) { started--; if (started <= 0) ActiveChat.foreground = false }
            override fun onActivityCreated(a: Activity, s: Bundle?) {}
            override fun onActivityResumed(a: Activity) {}
            override fun onActivityPaused(a: Activity) {}
            override fun onActivitySaveInstanceState(a: Activity, s: Bundle) {}
            override fun onActivityDestroyed(a: Activity) {}
        })
    }

    /** A sound bundled in `res/raw`, as a URI a notification channel can use. */
    private fun rawSound(resId: Int): android.net.Uri = android.net.Uri.parse("android.resource://${app.packageName}/$resId")

    private fun canNotify(): Boolean =
        Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
            ContextCompat.checkSelfPermission(app, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

    private fun openChatIntent(channelId: String, name: String, requestCode: Int): PendingIntent {
        val open = Intent(app, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP
            putExtra(EXTRA_CHANNEL_ID, channelId)
            putExtra(EXTRA_CHANNEL_NAME, name)
        }
        return PendingIntent.getActivity(app, requestCode, open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
    }

    private fun actionIntent(action: String, channelId: String, mutable: Boolean = false): PendingIntent {
        val i = Intent(app, NotificationActionReceiver::class.java).setAction(action).putExtra(EXTRA_CHANNEL_ID, channelId)
        val flags = PendingIntent.FLAG_UPDATE_CURRENT or (if (mutable && Build.VERSION.SDK_INT >= 31) PendingIntent.FLAG_MUTABLE else PendingIntent.FLAG_IMMUTABLE)
        return PendingIntent.getBroadcast(app, (action + channelId).hashCode(), i, flags)
    }

    /**
     * Shows (or updates) the notification for [channelId]. [sender] is the author's display name (null for the
     * user's own lines); DMs read as a plain chat, groups get a conversation title.
     */
    fun showMessage(channelId: String, title: String, isGroup: Boolean, sender: String, text: String, silent: Boolean = false, avatar: android.graphics.Bitmap? = null, mentionHeadline: String? = null) {
        val prefs = (app as CoveApp).preferencesManager
        if (!prefs.notificationsEnabled || !canNotify()) return
        val convo = conversations.getOrPut(channelId) { Conversation(title, isGroup) }
        convo.title = title; convo.isGroup = isGroup
        if (mentionHeadline != null) convo.headline = mentionHeadline
        convo.lines.add(Line(sender, text, System.currentTimeMillis(), avatar))
        convo.unread++
        while (convo.lines.size > MAX_LINES) convo.lines.removeAt(0)
        post(channelId, convo, alert = !silent && prefs.notificationSound)
    }

    /** Appends the user's own inline reply to the visible notification without alerting again. */
    fun onReplySent(channelId: String, text: String) {
        val convo = conversations[channelId] ?: return
        convo.lines.add(Line(null, text, System.currentTimeMillis()))
        while (convo.lines.size > MAX_LINES) convo.lines.removeAt(0)
        post(channelId, convo, alert = false)
    }

    private fun post(channelId: String, convo: Conversation, alert: Boolean) {
        val me = Person.Builder().setName(t("You")).setKey("me").build()
        val style = NotificationCompat.MessagingStyle(me)
        if (convo.isGroup) style.setConversationTitle(convo.title).setGroupConversation(true)
        convo.lines.forEach { l ->
            val person = l.sender?.let { name ->
                // The sender's profile photo shows next to their name; without one Android draws its initial-letter placeholder.
                Person.Builder().setName(name).setKey(name).apply { l.avatar?.let { setIcon(IconCompat.createWithBitmap(circleCrop(it))) } }.build()
            } // null = me
            style.addMessage(l.text, l.time, person)
        }
        val reply = NotificationCompat.Action.Builder(
            android.R.drawable.ic_menu_send, t("Reply"), actionIntent(ACTION_REPLY, channelId, mutable = true)
        ).addRemoteInput(RemoteInput.Builder(KEY_REPLY).setLabel(t("Reply")).build())
            .setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_REPLY).setShowsUserInterface(false).build()
        val markRead = NotificationCompat.Action.Builder(
            android.R.drawable.ic_menu_view, t("Mark as read"), actionIntent(ACTION_MARK_READ, channelId)
        ).setSemanticAction(NotificationCompat.Action.SEMANTIC_ACTION_MARK_AS_READ).setShowsUserInterface(false).build()

        // A long-lived conversation shortcut with the sender's photo is what makes Android 11+ draw that photo in the
        // collapsed notification header and the conversation section, instead of the app icon.
        val peer = convo.lines.lastOrNull { it.sender != null }
        runCatching {
            val shortcut = androidx.core.content.pm.ShortcutInfoCompat.Builder(app, channelId)
                .setShortLabel(convo.title).setLongLived(true).setIsConversation()
                .setIntent(Intent(app, MainActivity::class.java).setAction(Intent.ACTION_VIEW).putExtra(EXTRA_CHANNEL_ID, channelId).putExtra(EXTRA_CHANNEL_NAME, convo.title))
                .apply {
                    peer?.sender?.let { name -> setPerson(Person.Builder().setName(name).setKey(name).apply { peer.avatar?.let { setIcon(IconCompat.createWithBitmap(circleCrop(it))) } }.build()) }
                    peer?.avatar?.let { setIcon(IconCompat.createWithBitmap(circleCrop(it))) }
                }.build()
            androidx.core.content.pm.ShortcutManagerCompat.pushDynamicShortcut(app, shortcut)
        }
        val n = NotificationCompat.Builder(app, CHANNEL_MESSAGES)
            .setShortcutId(channelId)
            .setSmallIcon(com.cove.chat.R.drawable.ic_notification)
            .setColor(0xFFB54B30.toInt())
            .setStyle(style)
            .setContentTitle(convo.headline ?: convo.title)
            .setLargeIcon(convo.lines.lastOrNull { it.avatar != null }?.avatar?.let { circleCrop(it) })
            .setContentText(convo.lines.lastOrNull()?.text)
            .setContentIntent(openChatIntent(channelId, convo.title, channelId.hashCode()))
            .setDeleteIntent(actionIntent(ACTION_DISMISSED, channelId))
            .addAction(reply).addAction(markRead)
            .setAutoCancel(true)
            .setCategory(NotificationCompat.CATEGORY_MESSAGE)
            .setNumber(convo.unread) // launcher icon badge count (shown by Pixel/Samsung/etc. launchers)
            .setBadgeIconType(NotificationCompat.BADGE_ICON_SMALL)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setGroup(GROUP_MESSAGES)
            .setOnlyAlertOnce(!alert)
            .setSilent(!alert)
            .setWhen(convo.lines.last().time).setShowWhen(true)
            .build()
        safeNotify(channelId.hashCode(), n)
        postSummary()
    }

    /** Square-crops [src] to its centre and masks it round, so a photo reads as a profile picture in the large-icon slot. */
    private fun circleCrop(src: android.graphics.Bitmap): android.graphics.Bitmap {
        val size = minOf(src.width, src.height)
        val out = android.graphics.Bitmap.createBitmap(size, size, android.graphics.Bitmap.Config.ARGB_8888)
        val canvas = android.graphics.Canvas(out)
        val paint = android.graphics.Paint(android.graphics.Paint.ANTI_ALIAS_FLAG)
        canvas.drawCircle(size / 2f, size / 2f, size / 2f, paint)
        paint.xfermode = android.graphics.PorterDuffXfermode(android.graphics.PorterDuff.Mode.SRC_IN)
        canvas.drawBitmap(src, -(src.width - size) / 2f, -(src.height - size) / 2f, paint)
        return out
    }

    /** Group summary so several conversations collapse into one expandable stack. */
    private fun postSummary() {
        if (conversations.size < 2) { manager.cancel(SUMMARY_ID); return }
        val inbox = NotificationCompat.InboxStyle().setBigContentTitle("Cove")
        conversations.values.forEach { inbox.addLine("${it.title}: ${it.lines.lastOrNull()?.text.orEmpty()}") }
        val n = NotificationCompat.Builder(app, CHANNEL_MESSAGES)
            .setSmallIcon(com.cove.chat.R.drawable.ic_notification)
            .setColor(0xFFB54B30.toInt())
            .setStyle(inbox)
            .setContentTitle("Cove")
            .setContentText(t("${conversations.size} conversations"))
            .setGroup(GROUP_MESSAGES).setGroupSummary(true)
            .setNumber(conversations.values.sumOf { it.unread })
            .setAutoCancel(true)
            .setContentIntent(PendingIntent.getActivity(app, 0, Intent(app, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT))
            .build()
        safeNotify(SUMMARY_ID, n)
    }

    /** Clears the notification (and its in-memory history) once the chat is read or opened. */
    fun clear(channelId: String) {
        conversations.remove(channelId)
        manager.cancel(channelId.hashCode())
        postSummary()
    }

    /** Called when the user swipes a conversation notification away. */
    fun dismissed(channelId: String) {
        conversations.remove(channelId)
        postSummary()
    }

    // ── Calls ────────────────────────────────────────────────────────────────

    /** Heads-up ringing notification for an incoming DM call, with Answer and Decline actions. */
    fun showIncomingCall(channelId: String, callerName: String) {
        if (!canNotify()) return
        val answer = Intent(app, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP
            action = ACTION_ANSWER_CALL
            putExtra(EXTRA_CHANNEL_ID, channelId)
            putExtra(EXTRA_CHANNEL_NAME, callerName)
        }
        val answerPi = PendingIntent.getActivity(app, ("answer" + channelId).hashCode(), answer, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val person = Person.Builder().setName(callerName).setImportant(true).build()
        val builder = NotificationCompat.Builder(app, CHANNEL_CALLS)
            .setSmallIcon(com.cove.chat.R.drawable.ic_notification)
            .setColor(0xFFB54B30.toInt())
            .setContentTitle(t("Incoming call"))
            .setContentText("$callerName ${t("is calling you…")}")
            .setCategory(NotificationCompat.CATEGORY_CALL)
            .setPriority(NotificationCompat.PRIORITY_MAX)
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
            .setOngoing(true)
            .setAutoCancel(false)
            .setTimeoutAfter(CALL_RING_TIMEOUT_MS)
            .setContentIntent(answerPi)
            .setFullScreenIntent(answerPi, true)
            .setStyle(NotificationCompat.CallStyle.forIncomingCall(person, actionIntent(ACTION_DECLINE_CALL, channelId), answerPi))
        val n = builder.build()
        n.flags = n.flags or Notification.FLAG_INSISTENT // keep ringing until answered/declined/timeout
        safeNotify(CALL_ID_BASE + channelId.hashCode(), n)
    }

    fun cancelIncomingCall(channelId: String) = manager.cancel(CALL_ID_BASE + channelId.hashCode())

    // ── Whisper ──────────────────────────────────────────────────────────────

    /**
     * Heads-up notification for a Whisper request with Accept (opens the app on the new session) and Decline
     * (answered from the notification without opening the app). Works from the background through ConnectionService.
     */
    fun showWhisperRequest(inv: WhisperInvite) {
        if (!canNotify()) return
        val accept = Intent(app, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP
            action = ACTION_ACCEPT_WHISPER
            putExtra(EXTRA_WHISPER_ID, inv.sessionId)
        }
        val acceptPi = PendingIntent.getActivity(app, ("wa" + inv.sessionId).hashCode(), accept, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val decline = Intent(app, NotificationActionReceiver::class.java).setAction(ACTION_DECLINE_WHISPER).putExtra(EXTRA_WHISPER_ID, inv.sessionId)
        val declinePi = PendingIntent.getBroadcast(app, ("wd" + inv.sessionId).hashCode(), decline, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val n = NotificationCompat.Builder(app, CHANNEL_WHISPERS)
            .setSmallIcon(com.cove.chat.R.drawable.ic_notification)
            .setColor(0xFFB54B30.toInt())
            .setContentTitle(t("Whisper request"))
            .setContentText("${inv.initiatorName} ${t("wants to start an end-to-end encrypted Whisper.")}")
            .setCategory(NotificationCompat.CATEGORY_MESSAGE)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
            .setAutoCancel(true)
            .setContentIntent(acceptPi)
            .addAction(NotificationCompat.Action.Builder(android.R.drawable.ic_menu_close_clear_cancel, t("Decline"), declinePi).build())
            .addAction(NotificationCompat.Action.Builder(android.R.drawable.ic_menu_send, t("Accept"), acceptPi).build())
            .build()
        safeNotify(WHISPER_ID_BASE + inv.sessionId.hashCode(), n)
    }

    fun cancelWhisperRequest(sessionId: String) = manager.cancel(WHISPER_ID_BASE + sessionId.hashCode())

    /** "New Whisper message" with no text: Whisper content must never reach the notification shade. */
    fun showWhisperMessage(sessionId: String, peerName: String) {
        if (!canNotify()) return
        val open = Intent(app, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP
            action = ACTION_OPEN_WHISPER
            putExtra(EXTRA_WHISPER_ID, sessionId)
        }
        val pi = PendingIntent.getActivity(app, ("wo" + sessionId).hashCode(), open, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val n = NotificationCompat.Builder(app, CHANNEL_WHISPERS)
            .setSmallIcon(com.cove.chat.R.drawable.ic_notification)
            .setColor(0xFFB54B30.toInt())
            .setContentTitle(peerName)
            .setContentText(t("New Whisper message"))
            .setCategory(NotificationCompat.CATEGORY_MESSAGE)
            .setVisibility(NotificationCompat.VISIBILITY_PRIVATE)
            .setOnlyAlertOnce(true)
            .setAutoCancel(true)
            .setContentIntent(pi)
            .build()
        safeNotify(WHISPER_ID_BASE + 1 + sessionId.hashCode(), n)
    }

    companion object {
        const val CHANNEL_MESSAGES = "messages"
        const val CHANNEL_CALLS = "calls_v2"
        private const val LEGACY_CHANNEL_CALLS = "calls"
        const val CHANNEL_WHISPERS = "whispers"
        const val CHANNEL_SERVICE = "background_connection"
        const val GROUP_MESSAGES = "cove_messages"
        const val SUMMARY_ID = 1
        const val CALL_ID_BASE = 100_000
        const val WHISPER_ID_BASE = 200_000
        const val MAX_LINES = 8
        const val CALL_RING_TIMEOUT_MS = 45_000L

        const val EXTRA_CHANNEL_ID = "open_channel_id"
        const val EXTRA_CHANNEL_NAME = "open_channel_name"
        const val KEY_REPLY = "reply_text"
        const val ACTION_REPLY = "com.cove.chat.REPLY"
        const val ACTION_MARK_READ = "com.cove.chat.MARK_READ"
        const val ACTION_DISMISSED = "com.cove.chat.DISMISSED"
        const val ACTION_DECLINE_CALL = "com.cove.chat.DECLINE_CALL"
        const val ACTION_ANSWER_CALL = "com.cove.chat.ANSWER_CALL"
        const val ACTION_ACCEPT_WHISPER = "com.cove.chat.ACCEPT_WHISPER"
        const val ACTION_DECLINE_WHISPER = "com.cove.chat.DECLINE_WHISPER"
        const val ACTION_OPEN_WHISPER = "com.cove.chat.OPEN_WHISPER"
        const val EXTRA_WHISPER_ID = "whisper_session_id"
    }
}

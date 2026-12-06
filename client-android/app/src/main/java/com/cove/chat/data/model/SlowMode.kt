package com.cove.chat.data.model

/**
 * Pure slow-mode logic, free of Android types so it is unit-tested directly. Deadlines are on a monotonic clock
 * (`SystemClock.elapsedRealtime()`), so a changed wall clock never shortens or lengthens a wait; 0 means "no wait".
 */
object SlowModeLogic {
    /** The intervals the server accepts, in seconds (0 = off). */
    val INTERVALS: List<Int> = listOf(0, 10, 30, 60, 300, 900, 3600)

    /** Role of an admin; admins and the owner are exempt from slow mode. */
    private const val ROLE_ADMIN = 10

    /** The settings picker label of an interval, in English (translated by the UI). */
    fun optionLabel(seconds: Int): String = when (seconds) {
        0 -> "Off"
        10 -> "10 seconds"
        30 -> "30 seconds"
        60 -> "1 minute"
        300 -> "5 minutes"
        900 -> "15 minutes"
        3600 -> "1 hour"
        else -> intervalLabel(seconds)
    }

    /** Short interval for the composer hint: 10s, 30s, 1m, 5m, 15m, 1h. */
    fun intervalLabel(seconds: Int): String = when {
        seconds >= 3600 && seconds % 3600 == 0 -> "${seconds / 3600}h"
        seconds >= 60 && seconds % 60 == 0 -> "${seconds / 60}m"
        else -> "${seconds}s"
    }

    /** Owners and admins may send as often as they like. */
    fun isExempt(myRole: Int): Boolean = myRole >= ROLE_ADMIN

    /** Whether [channel] is in slow mode at all. */
    fun isOn(channel: Channel?): Boolean = (channel?.slowModeSeconds ?: 0) > 0

    /** Whether the countdown applies to this user: slow mode is on and they are a plain member. */
    fun appliesTo(channel: Channel?, myRole: Int): Boolean = isOn(channel) && !isExempt(myRole)

    /**
     * Whether the slow-mode picker is offered: owners and admins, in a group channel that is not Saved Messages and
     * not shared with another server (the server refuses slow mode in those).
     */
    fun canConfigure(channel: Channel, myRole: Int): Boolean =
        isExempt(myRole) && !channel.isSaved && !channel.isDirectMessage && channel.otherServers.isEmpty()

    /** Whole seconds left until [deadline] (rounded up so "0" is only shown when sending is allowed); 0 when it has passed. */
    fun remainingSeconds(deadline: Long, now: Long): Int {
        if (deadline <= 0L || deadline <= now) return 0
        return (((deadline - now) + 999) / 1000).toInt()
    }

    /** "45s" under a minute, "05:00" from a minute up (mm:ss). */
    fun countdownLabel(remainingSeconds: Int): String {
        val s = remainingSeconds.coerceAtLeast(0)
        return if (s < 60) "${s}s" else String.format(java.util.Locale.ROOT, "%02d:%02d", s / 60, s % 60)
    }

    /** The deadline after my own message arrived (from any device): one full interval from [now]; none when exempt or off. */
    fun deadlineAfterOwnMessage(now: Long, intervalSeconds: Int, myRole: Int): Long =
        if (intervalSeconds <= 0 || isExempt(myRole)) 0L else now + intervalSeconds * 1000L

    /** The deadline after the server refused a send: [retryAfterMs] from [now] (at least a moment, so the countdown shows). */
    fun deadlineAfterRefusal(now: Long, retryAfterMs: Long): Long = now + retryAfterMs.coerceAtLeast(1L)

    /**
     * The deadline after the channel was (re)loaded: the server's own [retryMs] when it says to wait; otherwise the
     * [current] one is kept (it runs out by itself), and 0 once slow mode is off.
     */
    fun deadlineAfterLoad(current: Long, now: Long, retryMs: Long, intervalSeconds: Int): Long = when {
        intervalSeconds <= 0 -> 0L
        retryMs > 0 -> now + retryMs
        else -> current
    }

    /** Words for a wait: "30 seconds", "5 minutes", "1 hour" (rounded up to the next whole unit). */
    fun waitPhrase(retryAfterMs: Long): String {
        val secs = ((retryAfterMs.coerceAtLeast(1L) + 999) / 1000).toInt()
        return when {
            secs >= 3600 -> plural((secs + 3599) / 3600, "hour")
            secs >= 60 -> plural((secs + 59) / 60, "minute")
            else -> plural(secs, "second")
        }
    }

    private fun plural(n: Int, unit: String) = "$n $unit" + if (n == 1) "" else "s"

    /** The English toast for a slow-mode refusal (translated by the UI through a pattern). */
    fun refusalText(retryAfterMs: Long): String = "Slow mode is on: wait ${waitPhrase(retryAfterMs)} before sending again"
}

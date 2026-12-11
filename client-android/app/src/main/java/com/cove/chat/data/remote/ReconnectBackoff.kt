package com.cove.chat.data.remote

/**
 * How long the WebSocket waits before the next reconnect attempt. The first retry is near-immediate (a network blip or
 * a dropped connection heals without the user noticing), then the wait doubles up to [maxMillis] while the server
 * stays unreachable, so a phone with no network (or a server that is down) does not wake the radio and CPU every few
 * seconds. [reset] is called once a connection is established, and when the user comes back to the app.
 */
class ReconnectBackoff(private val initialMillis: Long = 250, private val maxMillis: Long = 30_000) {
    private var current = initialMillis

    /** The delay to use now; the following call waits twice as long (capped). */
    fun next(): Long {
        val delay = current
        current = (current * 2).coerceAtMost(maxMillis)
        return delay
    }

    fun reset() {
        current = initialMillis
    }
}

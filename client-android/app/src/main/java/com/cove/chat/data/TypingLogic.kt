package com.cove.chat.data

/**
 * Pure logic of the "X is typing..." feature (no Android dependencies, clock passed in so it is unit-testable).
 * Protocol: docs/api-standard.md (WS events `typing` / `typing_stop`).
 */
object TypingLogic {
    /** The client sends at most one `typing` per channel this often. */
    const val SEND_THROTTLE_MS = 3_000L

    /** An incoming typing entry disappears this long after the last event for that user. */
    const val EXPIRY_MS = 6_000L

    /** channel id -> (user id -> time of the last typing event, ms). */
    data class State(val byChannel: Map<String, Map<String, Long>> = emptyMap()) {
        val isEmpty: Boolean get() = byChannel.isEmpty()
    }

    /** A user typed: refresh their entry (and prune stale ones). */
    fun onTyping(state: State, channelId: String, userId: String, now: Long): State {
        val pruned = prune(state, now)
        val users = (pruned.byChannel[channelId] ?: emptyMap()) + (userId to now)
        return State(pruned.byChannel + (channelId to users))
    }

    /** `typing_stop`, or the user's message arrived: drop the entry at once. */
    fun onCleared(state: State, channelId: String, userId: String): State {
        val users = state.byChannel[channelId] ?: return state
        if (userId !in users) return state
        val left = users - userId
        return State(if (left.isEmpty()) state.byChannel - channelId else state.byChannel + (channelId to left))
    }

    /** Removes entries older than [EXPIRY_MS]; returns the same instance when nothing expired. */
    fun prune(state: State, now: Long): State {
        var changed = false
        val out = LinkedHashMap<String, Map<String, Long>>()
        for ((ch, users) in state.byChannel) {
            val live = users.filterValues { now - it < EXPIRY_MS }
            if (live.size != users.size) changed = true
            if (live.isNotEmpty()) out[ch] = live
        }
        return if (changed) State(out) else state
    }

    /** User ids typing in [channelId] right now, oldest event first. */
    fun active(state: State, channelId: String, now: Long): List<String> =
        state.byChannel[channelId].orEmpty().entries.filter { now - it.value < EXPIRY_MS }.sortedBy { it.value }.map { it.key }

    /** English source text for the typers (translated afterwards by the UI language tables). [names] null = unknown. */
    fun summary(names: List<String?>): String {
        if (names.isEmpty()) return ""
        val known = names.filterNotNull().filter { it.isNotBlank() }
        return when {
            known.size != names.size -> if (names.size == 1) "Someone is typing" else "${names.size} people are typing"
            known.size == 1 -> "${known[0]} is typing"
            known.size == 2 -> "${known[0]} and ${known[1]} are typing"
            else -> "${known.size} people are typing"
        }
    }

    /** What the sender should do after a composer change or lifecycle event. */
    enum class Action { None, Typing, Stop }

    /**
     * Decides when to send our own `typing` / `typing_stop`. One instance per open chat.
     * [enabled] is the privacy setting; [active] is true while the app is in the foreground with a composer shown.
     */
    class Sender(
        private val clock: () -> Long,
        private val enabled: () -> Boolean,
        private val throttleMs: Long = SEND_THROTTLE_MS
    ) {
        private var lastSent = Long.MIN_VALUE
        private var sentAny = false

        fun onTextChanged(text: String, active: Boolean = true): Action {
            if (!enabled() || !active) return stop()
            // Empty drafts and slash commands are never "typing".
            if (text.isBlank() || text.trimStart().startsWith("/")) return stop()
            val now = clock()
            if (sentAny && now - lastSent < throttleMs) return Action.None
            lastSent = now
            sentAny = true
            return Action.Typing
        }

        /** Message sent, composer cleared, chat left or app backgrounded: stop only if a typing was sent. */
        fun stop(): Action {
            if (!sentAny) return Action.None
            sentAny = false
            lastSent = Long.MIN_VALUE
            return Action.Stop
        }
    }
}

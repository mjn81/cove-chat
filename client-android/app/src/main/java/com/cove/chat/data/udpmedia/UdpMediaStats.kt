package com.cove.chat.data.udpmedia

/**
 * A snapshot of a [UdpMediaClient]'s counters for the call statistics panel. Counters are cumulative since the client
 * was created. Mirrors Go `udpmedia.Stats` (backend/pkg/udpmedia/stats.go).
 *
 * [packetsLost] counts gaps in the sequence numbers the server stamped on packets to us (every packet type) that never
 * filled in later. [packetsRecovered] counts media packets that arrived after we had asked for them with a NACK; a
 * merely late packet may be counted. [nacksSent] counts NACK items (fragments or whole frames asked for). [rttMillis]
 * comes from the HELLO timestamp the server echoes in HELLO_ACK (docs/udp-media.md); it refreshes with each keepalive,
 * about every 5 s, and is 0 until the first answer.
 */
data class UdpMediaStats(
    val cipher: String,
    val epoch: Int,
    val ratchets: Long,
    val packetsSent: Long,
    val packetsReceived: Long,
    val packetsLost: Long,
    val nacksSent: Long,
    val packetsRecovered: Long,
    val bytesSent: Long,
    val bytesReceived: Long,
    val bytesPerSecUp: Double,
    val bytesPerSecDown: Double,
    val rttMillis: Double,
    val droppedFrames: Long,
) {
    companion object {
        const val CIPHER = "AES-256-GCM"
    }
}

/**
 * Counts packets lost from gaps in the received sequence numbers. Reordered packets that arrive late fill their gap
 * again, so only packets that never arrive are lost. Thread safe.
 */
internal class SeqTracker {
    private class EpochSeq(val epoch: Int, var first: Long, var max: Long) {
        var got = 0L
        fun lost(): Long = ((max - first + 1) - got).coerceAtLeast(0)
    }

    private val epochs = ArrayList<EpochSeq>() // oldest first, at most 3
    private var folded = 0L

    @Synchronized fun record(epoch: Int, seq: Long) {
        var e = epochs.firstOrNull { it.epoch == epoch }
        if (e == null) {
            e = EpochSeq(epoch, seq, seq)
            epochs += e
            if (epochs.size > 3) folded += epochs.removeAt(0).lost()
        }
        e.got++
        if (seq > e.max) e.max = seq
        if (seq < e.first) e.first = seq
    }

    @Synchronized fun lost(): Long = folded + epochs.sumOf { it.lost() }
}

/** Byte rates between two snapshots; a snapshot taken sooner than [MIN_WINDOW_MS] after the last reuses its rates. */
internal class RateTracker {
    private var initialised = false
    private var at = 0L
    private var sent = 0L
    private var recv = 0L
    private var up = 0.0
    private var down = 0.0

    /** Returns (up, down) in bytes per second. The first call has no interval and reports zeros. */
    @Synchronized fun update(nowMs: Long, bytesSent: Long, bytesReceived: Long): Pair<Double, Double> {
        if (!initialised) {
            initialised = true; at = nowMs; sent = bytesSent; recv = bytesReceived
        } else if (nowMs - at >= MIN_WINDOW_MS) {
            val secs = (nowMs - at) / 1000.0
            up = (bytesSent - sent) / secs
            down = (bytesReceived - recv) / secs
            at = nowMs; sent = bytesSent; recv = bytesReceived
        }
        return up to down
    }

    companion object {
        const val MIN_WINDOW_MS = 200L
    }
}

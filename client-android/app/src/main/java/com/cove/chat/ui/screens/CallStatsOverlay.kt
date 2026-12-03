package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.data.udpmedia.UdpMediaStats
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import java.util.Locale

/** Bytes per second as a KB/s string with one decimal ("1536" -> "1.5 KB/s"); locale independent so digits stay put. */
internal fun formatKBps(bytesPerSec: Double): String =
    String.format(Locale.US, "%.1f KB/s", if (bytesPerSec.isFinite() && bytesPerSec > 0) bytesPerSec / 1024.0 else 0.0)

/** The round trip in whole milliseconds ("12 ms"), or null while no HELLO_ACK has answered yet. */
internal fun formatRtt(rttMillis: Double): String? =
    if (!rttMillis.isFinite() || rttMillis <= 0.0) null else "${Math.round(rttMillis).coerceAtLeast(1)} ms"

/** Share of packets the server sent that never arrived, as a percentage with one decimal. */
internal fun lossPercent(lost: Long, received: Long): String {
    val total = lost + received
    return if (total <= 0) "0.0" else String.format(Locale.US, "%.1f", lost * 100.0 / total)
}

/** The label/value rows of the call statistics panel, in display order. Labels are English keys for the translator. */
internal fun statRows(s: UdpMediaStats): List<Pair<String, String>> = listOf(
    "Encryption" to s.cipher,
    "Key epoch" to s.epoch.toString(),
    "Key changes" to s.ratchets.toString(),
    "Packets sent" to s.packetsSent.toString(),
    "Packets received" to s.packetsReceived.toString(),
    "Packets lost" to "${s.packetsLost} (${lossPercent(s.packetsLost, s.packetsReceived)}%)",
    "Resend requests" to s.nacksSent.toString(),
    "Recovered by resend" to s.packetsRecovered.toString(),
    "Upload" to formatKBps(s.bytesPerSecUp),
    "Download" to formatKBps(s.bytesPerSecDown),
    "Round trip" to (formatRtt(s.rttMillis) ?: "–"),
)

/** The call statistics panel shown over the call screen in encrypted UDP mode. [stats] is null until the first reading. */
@Composable
internal fun CallStatsOverlay(stats: UdpMediaStats?, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    Column(
        modifier.widthIn(max = 300.dp).background(c.card, RoundedCornerShape(12.dp)).padding(Spacing.md),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Text("Call statistics", color = c.textPrimary, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Bold)
        if (stats == null) {
            Text("Waiting for data…", color = c.textMuted, fontSize = CoveType.label.fontSize)
        } else {
            for ((label, value) in statRows(stats)) {
                Row(horizontalArrangement = Arrangement.spacedBy(Spacing.md)) {
                    Text(label, color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = Modifier.weight(1f))
                    Text(value, color = c.textPrimary, fontSize = CoveType.label.fontSize, fontFamily = FontFamily.Monospace)
                }
            }
        }
    }
}

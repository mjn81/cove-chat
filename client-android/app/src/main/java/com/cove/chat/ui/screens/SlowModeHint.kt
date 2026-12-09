package com.cove.chat.ui.screens

import android.os.SystemClock
import com.cove.chat.ui.icons.CoveStyledIcons
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.cove.chat.data.model.SlowModeLogic
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.delay

/**
 * Whole seconds left until [deadline] (an `elapsedRealtime` moment, 0 = none), re-read every second while counting so a
 * wall-clock change never matters. 0 means sending is allowed.
 */
@Composable
fun rememberSlowModeRemaining(deadline: Long): Int {
    var remaining by remember(deadline) { mutableStateOf(SlowModeLogic.remainingSeconds(deadline, SystemClock.elapsedRealtime())) }
    LaunchedEffect(deadline) {
        while (true) {
            val now = SystemClock.elapsedRealtime()
            remaining = SlowModeLogic.remainingSeconds(deadline, now)
            if (remaining == 0) break
            // Wake up when the displayed second changes.
            delay(((deadline - now) % 1000).let { if (it <= 0L) 1000L else it })
        }
    }
    return remaining
}

/**
 * The line above the composer of a chat in slow mode: "Slow mode: 30s" and, while a plain member has to wait, the
 * countdown. Owners and admins see the interval and that they are exempt.
 */
@Composable
fun SlowModeHint(intervalSeconds: Int, remainingSeconds: Int, modifier: Modifier = Modifier, exempt: Boolean = false) {
    val c = CoveTheme.extendedColors
    Row(modifier.fillMaxWidth().padding(horizontal = Spacing.lg, vertical = 2.dp), verticalAlignment = Alignment.CenterVertically) {
        Icon(CoveStyledIcons.Clock, null, tint = c.textMuted, modifier = Modifier.size(14.dp))
        Text(
            "Slow mode: " + SlowModeLogic.intervalLabel(intervalSeconds) + if (exempt) " · you are exempt as an admin" else "", color = c.textMuted, style = CoveType.caption,
            modifier = Modifier.padding(start = 6.dp)
        )
        if (!exempt && remainingSeconds > 0) Text(
            " · " + SlowModeLogic.countdownLabel(remainingSeconds), color = c.textPrimary, style = CoveType.caption
        )
    }
}

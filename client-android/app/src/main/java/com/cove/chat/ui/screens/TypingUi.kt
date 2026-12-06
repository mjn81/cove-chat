package com.cove.chat.ui.screens

import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.keyframes
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import com.cove.chat.data.TypingLogic
import com.cove.chat.data.remote.WebSocketManager
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.delay

/** True while the app is at least STARTED (visible); animations and tickers only run then. */
@Composable
fun rememberIsStarted(): Boolean {
    val owner = LocalLifecycleOwner.current
    var started by remember { mutableStateOf(owner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) }
    DisposableEffect(owner) {
        val observer = LifecycleEventObserver { _, _ -> started = owner.lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED) }
        owner.lifecycle.addObserver(observer)
        onDispose { owner.lifecycle.removeObserver(observer) }
    }
    return started
}

/**
 * Current time that advances once a second while typing entries exist and the app is visible, so expired entries
 * disappear without a new event. Pass the result to [TypingLogic.active].
 */
@Composable
fun rememberTypingNow(ws: WebSocketManager, state: TypingLogic.State): Long {
    val started = rememberIsStarted()
    var now by remember { mutableStateOf(System.currentTimeMillis()) }
    val any = !state.isEmpty
    LaunchedEffect(any, started) {
        now = System.currentTimeMillis()
        while (any && started) {
            delay(1_000)
            now = System.currentTimeMillis()
            ws.pruneTyping()
        }
    }
    return now
}

/** Subtle three-dot "typing" animation; static while the app is in the background. */
@Composable
fun TypingDots(modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val started = rememberIsStarted()
    Row(modifier, horizontalArrangement = Arrangement.spacedBy(3.dp), verticalAlignment = Alignment.CenterVertically) {
        if (started) {
            val transition = rememberInfiniteTransition(label = "typing-dots")
            repeat(3) { i ->
                val a by transition.animateFloat(
                    initialValue = 0.3f, targetValue = 0.3f, label = "dot$i",
                    animationSpec = infiniteRepeatable(
                        keyframes {
                            durationMillis = 1200
                            0.3f at 0
                            1f at 200 + i * 150
                            0.3f at 500 + i * 150
                        },
                        RepeatMode.Restart
                    )
                )
                Box(Modifier.size(4.dp).alpha(a).clip(CircleShape).background(c.textMuted))
            }
        } else {
            repeat(3) { Box(Modifier.size(4.dp).alpha(0.5f).clip(CircleShape).background(c.textMuted)) }
        }
    }
}

/** "Alice is typing" + dots, shown above the composer. Start/end padding only, so it mirrors in RTL. */
@Composable
fun TypingIndicatorRow(text: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    Row(
        modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 3.dp),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(text, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, modifier = Modifier.weight(1f, fill = false))
        TypingDots()
    }
}

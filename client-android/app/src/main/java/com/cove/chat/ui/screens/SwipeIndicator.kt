package com.cove.chat.ui.screens

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.width
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.lerp
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Forward
import androidx.compose.material.icons.automirrored.outlined.Reply
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.theme.CoveTheme

/**
 * The strip revealed behind a swiping message, like the native iOS / Telegram swipe actions: a solid fill the full row
 * height that grows with the drag, with a plain white icon at its outer edge. Reply (the accent colour) is revealed at
 * the start edge, forward (a second colour) at the end edge, both mirrored in RTL through [sign]. The icon does a small
 * scale bump when the pull passes the threshold (the haptic tick is fired by the gesture).
 */
@Composable
internal fun SwipeIndicator(drag: Float, trigger: Float, sign: Float, modifier: Modifier = Modifier) {
    if (drag == 0f) return
    val past = SwipeLogic.isPast(drag, trigger)
    val reply = SwipeLogic.isReplySide(drag, sign)
    val replyColor = lerp(MaterialTheme.colorScheme.primary, Color.Black, 0.18f)
    val forwardColor = Color(0xFF2F7F8F)
    val fill by animateColorAsState(if (reply) replyColor else forwardColor, tween(120), label = "swipeFill")
    val bump by animateFloatAsState(if (past) 1.25f else 1f, spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium), label = "swipeBump")
    val alpha = SwipeLogic.alpha(drag, trigger)
    val widthDp = with(LocalDensity.current) { kotlin.math.abs(drag).toDp() }
    // The content slides right (drag > 0): the strip is revealed on the left. Reply is at the start edge by sign.
    val atLeft = drag > 0f
    Box(modifier, contentAlignment = if (atLeft) Alignment.CenterStart else Alignment.CenterEnd) {
        Box(
            Modifier.fillMaxHeight().width(widthDp).clipToBounds().background(fill),
            contentAlignment = if (atLeft) Alignment.CenterStart else Alignment.CenterEnd
        ) {
            Icon(
                if (reply) Icons.AutoMirrored.Outlined.Reply else Icons.AutoMirrored.Outlined.Forward, null, tint = Color.White,
                modifier = Modifier.padding(horizontal = 16.dp).size(22.dp).graphicsLayer { this.alpha = alpha; scaleX = bump; scaleY = bump }
            )
        }
    }
}

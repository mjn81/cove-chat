package com.cove.chat.ui.screens

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.Forward
import androidx.compose.material.icons.automirrored.outlined.Reply
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.theme.CoveTheme

/**
 * The round hint behind a swiping message: a 32dp icon that fades and scales in over the first part of the drag,
 * pops slightly when the pull passes the threshold and turns primary-tinted. Reply sits at the start edge, forward at
 * the end edge (mirrored in RTL through [sign] and the start / end alignment).
 */
@Composable
internal fun SwipeIndicator(drag: Float, trigger: Float, sign: Float, modifier: Modifier = Modifier) {
    if (drag == 0f) return
    val primary = MaterialTheme.colorScheme.primary
    val past = SwipeLogic.isPast(drag, trigger)
    val reply = SwipeLogic.isReplySide(drag, sign)
    val pop by animateFloatAsState(if (past) 1.14f else 1f, spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium), label = "swipePop")
    val bg by animateColorAsState(if (past) primary.copy(alpha = 0.22f) else MaterialTheme.colorScheme.onSurface.copy(alpha = 0.10f), tween(120), label = "swipeBg")
    val tint by animateColorAsState(if (past) primary else CoveTheme.extendedColors.textMuted, tween(120), label = "swipeTint")
    val scale = SwipeLogic.scale(drag, trigger) * pop
    val alpha = SwipeLogic.alpha(drag, trigger)
    Box(modifier, contentAlignment = if (reply) Alignment.CenterStart else Alignment.CenterEnd) {
        Box(
            Modifier
                .padding(horizontal = 14.dp)
                .size(32.dp)
                .graphicsLayer { this.alpha = alpha; scaleX = scale; scaleY = scale }
                .clip(CircleShape)
                .background(bg),
            contentAlignment = Alignment.Center
        ) {
            Icon(if (reply) Icons.AutoMirrored.Outlined.Reply else Icons.AutoMirrored.Outlined.Forward, null, tint = tint, modifier = Modifier.size(18.dp))
        }
    }
}

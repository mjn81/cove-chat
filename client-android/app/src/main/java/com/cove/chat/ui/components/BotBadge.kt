package com.cove.chat.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.remember
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.Dp
import com.cove.chat.ui.icons.CoveVerifiedBadge
import androidx.compose.ui.Alignment
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.bots.SubBotLogic
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme

/**
 * The BOT badge shown next to every bot name (messages, members, DM list, profile). Flat, primary-coloured. A sub-bot
 * ([parent] = the parent bot's username) also gets a small "via @parent" label after it.
 */
@Composable
fun BotBadge(modifier: Modifier = Modifier, parent: String? = null, marketplace: Boolean = false, verified: Boolean = false) {
    val via = SubBotLogic.viaLabel(parent)
    if (via == null && !marketplace && !verified) {
        PlainBotBadge(modifier)
        return
    }
    Row(modifier, verticalAlignment = Alignment.CenterVertically) {
        if (verified) {
            VerifiedBadgeIcon()
            Spacer(Modifier.width(4.dp))
        }
        PlainBotBadge()
        if (via != null) {
            Spacer(Modifier.width(6.dp))
            Text(via, color = CoveTheme.extendedColors.textMuted, fontSize = 11.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        if (marketplace) {
            Spacer(Modifier.width(6.dp))
            // Same English text as the admin tab, so it follows the app language.
            Text(
                "Marketplace", color = CoveTheme.extendedColors.textMuted, fontSize = 10.sp, fontWeight = FontWeight.Medium, maxLines = 1,
                modifier = Modifier.clip(CoveShapes.sm).border(1.dp, CoveTheme.extendedColors.border, CoveShapes.sm).padding(horizontal = 4.dp, vertical = 1.dp)
            )
        }
    }
}

/**
 * The verified badge of an official bot, about 1em (15 dp) tall next to a name. The seal takes the theme's fixed
 * `verified` colour and the check stays white. Its description is "Verified" for screen readers.
 */
@Composable
fun VerifiedBadgeIcon(modifier: Modifier = Modifier, size: Dp = 15.dp) {
    val seal = CoveTheme.extendedColors.verified
    val vector = remember(seal) { CoveVerifiedBadge.imageVector(seal) }
    androidx.compose.foundation.Image(
        imageVector = vector, contentDescription = t("Verified"),
        modifier = modifier.size(size).semantics { contentDescription = t("Official bot, verified by this server") }
    )
}

@Composable
private fun PlainBotBadge(modifier: Modifier = Modifier) {
    Text(
        "BOT",
        color = MaterialTheme.colorScheme.onPrimary,
        fontSize = 10.sp,
        fontWeight = FontWeight.Bold,
        modifier = modifier.clip(CoveShapes.sm).background(MaterialTheme.colorScheme.primary).padding(horizontal = 5.dp, vertical = 1.dp)
    )
}

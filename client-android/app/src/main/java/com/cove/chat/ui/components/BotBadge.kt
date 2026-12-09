package com.cove.chat.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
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
fun BotBadge(modifier: Modifier = Modifier, parent: String? = null, marketplace: Boolean = false) {
    val via = SubBotLogic.viaLabel(parent)
    if (via == null && !marketplace) {
        PlainBotBadge(modifier)
        return
    }
    Row(modifier, verticalAlignment = Alignment.CenterVertically) {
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

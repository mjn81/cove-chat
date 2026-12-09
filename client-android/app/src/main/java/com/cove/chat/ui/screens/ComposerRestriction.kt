package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.icons.CoveStyledIcons
import com.cove.chat.ui.theme.CoveTheme

/** Why the user cannot write in a chat (web `composer-restriction.ts`); the text is the `composerNotice.*` locale string. */
enum class ComposerRestriction(val message: String) {
    System("This is a system conversation. You can't reply here."),
    Blocked("You blocked this person. Unblock them to send a message.");

    companion object {
        /** Whether the composer must give way to a one-line notice; the bar keeps its place and height. */
        fun of(isSystemChat: Boolean, peerBlocked: Boolean): ComposerRestriction? =
            if (isSystemChat) System else if (peerBlocked) Blocked else null
    }
}

/**
 * Stands in for the composer where the user cannot write (web `ComposerNotice`): the same bar (secondary fill, hairline
 * on top, 52dp), no input, and one muted line, centred, that says why.
 */
@Composable
fun ComposerNotice(reason: ComposerRestriction, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    Column(modifier.fillMaxWidth().background(MaterialTheme.colorScheme.secondary).navigationBarsPadding()) {
        Box(Modifier.fillMaxWidth().height(1.dp).background(c.border.copy(alpha = 0.5f)))
        Row(
            Modifier.fillMaxWidth().height(52.dp).padding(horizontal = 16.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
            verticalAlignment = Alignment.CenterVertically
        ) {
            androidx.compose.material3.Icon(CoveStyledIcons.Lock, null, tint = c.textMuted, modifier = Modifier.size(14.dp))
            Text(reason.message, color = c.textMuted, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
        }
    }
}

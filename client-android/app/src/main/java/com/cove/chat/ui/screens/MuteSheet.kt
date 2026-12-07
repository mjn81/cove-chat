package com.cove.chat.ui.screens

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.NotificationsOff
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing

/** The mute lengths every entry point offers (chat list, chat menu, DM profile), in one place. */
object MuteChoices {
    private const val HOUR = 3_600_000L

    /** English label (translated when drawn) and the length; null means "always". */
    val all: List<Pair<String, Long?>> = listOf(
        "Mute for 1 hour" to HOUR,
        "Mute for 8 hours" to 8 * HOUR,
        "Mute for 1 day" to 24 * HOUR,
        "Mute always" to null
    )
}

/**
 * The mute lengths as a bottom sheet. A dropdown anchored to a small button, tile or list row got clipped by its
 * container and the screen edge; a sheet always has the room. Picking a row calls [onPick] (null = always) and closes.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MuteSheet(onDismiss: () -> Unit, onPick: (durationMillis: Long?) -> Unit) {
    val c = CoveTheme.extendedColors
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = c.card,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    ) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(bottom = Spacing.md)) {
            Text(
                "Mute notifications", color = c.textPrimary, style = CoveType.title,
                modifier = Modifier.padding(horizontal = Spacing.xl, vertical = Spacing.sm)
            )
            MuteChoices.all.forEach { (label, duration) ->
                Row(
                    Modifier.fillMaxWidth().heightIn(min = 56.dp).clickable { onDismiss(); onPick(duration) }.padding(horizontal = Spacing.xl),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Outlined.NotificationsOff, null, tint = c.textMuted, modifier = Modifier.size(22.dp))
                    Spacer(Modifier.width(Spacing.lg))
                    Text(label, color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f))
                }
            }
        }
    }
}

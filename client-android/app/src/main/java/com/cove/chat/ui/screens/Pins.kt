package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.List
import androidx.compose.material.icons.outlined.PushPin
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.cove.chat.data.model.PinLogic
import com.cove.chat.data.model.PinnedMessage
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.mirrorInRtl
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType

/**
 * The bar under the chat's top bar when the chat has pinned messages: a coloured rule, the "Pinned 2/5" counter and the
 * current pin's snippet. Tapping it jumps to that message ([onTap]; the caller then moves [index] on to the next older
 * pin, wrapping after the oldest) and the list button opens every pin ([onList]).
 *
 * @param textOf one line naming a pinned message (its text, or what kind of message it is).
 */
@Composable
internal fun PinnedBar(
    pins: List<PinnedMessage>,
    index: Int,
    textOf: (PinnedMessage) -> String,
    onTap: () -> Unit,
    onList: () -> Unit
) {
    if (pins.isEmpty()) return
    val c = CoveTheme.extendedColors
    val current = PinLogic.clamp(index, pins.size)
    val (position, total) = PinLogic.position(current, pins.size)
    Column(Modifier.fillMaxWidth().background(c.chatCanvas)) {
        Row(Modifier.fillMaxWidth().heightIn(min = 52.dp).padding(start = 4.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            Row(
                Modifier.weight(1f).clip(com.cove.chat.ui.theme.CoveShapes.inset).clickable(onClick = onTap).padding(horizontal = 10.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(Modifier.width(2.dp).height(32.dp).background(androidx.compose.material3.MaterialTheme.colorScheme.primary))
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        "Pinned $position/$total", color = androidx.compose.material3.MaterialTheme.colorScheme.primary,
                        fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Medium, maxLines = 1
                    )
                    Text(textOf(pins[current]), color = c.textPrimary, fontSize = CoveType.label.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
            CoveIconButton(Icons.AutoMirrored.Outlined.List, "All pinned messages", onList, size = 44.dp, iconSize = 20.dp)
        }
        com.cove.chat.ui.components.SectionDivider()
    }
}

/** "All pinned messages": each pin with who sent it (tap to jump), and Unpin for people who may pin. */
@Composable
internal fun PinnedListDialog(
    pins: List<PinnedMessage>,
    textOf: (PinnedMessage) -> String,
    senderOf: (PinnedMessage) -> String,
    canUnpin: Boolean,
    onJump: (PinnedMessage) -> Unit,
    onUnpin: (PinnedMessage) -> Unit,
    onDismiss: () -> Unit
) {
    val c = CoveTheme.extendedColors
    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "All pinned messages") {
        if (pins.isEmpty()) {
            Box(Modifier.fillMaxWidth().padding(24.dp), contentAlignment = Alignment.Center) {
                Text("No pinned messages", color = c.textMuted, fontSize = CoveType.body.fontSize)
            }
        } else {
            LazyColumn(Modifier.heightIn(max = 460.dp)) {
                items(pins.size, key = { pins[it].messageId }) { i ->
                    val pin = pins[i]
                    Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f).clickable { onJump(pin) }.padding(vertical = 10.dp)) {
                            Text(textOf(pin), color = c.textPrimary, fontSize = CoveType.body.fontSize, maxLines = 2, overflow = TextOverflow.Ellipsis)
                            Text(senderOf(pin), color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1)
                        }
                        if (canUnpin) {
                            Text(
                                "Unpin", color = androidx.compose.material3.MaterialTheme.colorScheme.primary, fontSize = CoveType.label.fontSize,
                                modifier = Modifier.clip(CircleShape).clickable { onUnpin(pin) }.padding(horizontal = 12.dp, vertical = 10.dp)
                            )
                        }
                    }
                }
            }
        }
    }
}

/** The small "Alice pinned a message" line under a message; tapping it jumps to the pinned message. */
@Composable
internal fun PinEventLine(actor: String, onClick: () -> Unit) {
    val c = CoveTheme.extendedColors
    Box(Modifier.fillMaxWidth().padding(vertical = 6.dp), contentAlignment = Alignment.Center) {
        Row(
            Modifier.clip(CircleShape).background(if (com.cove.chat.ui.components.MessageLayoutSettings.bubbles) c.card.copy(alpha = 0.7f) else c.card).clickable(onClick = onClick).padding(horizontal = 12.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            Icon(Icons.Outlined.PushPin, null, tint = c.textMuted, modifier = Modifier.size(12.dp).mirrorInRtl())
            Text("$actor pinned a message", color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

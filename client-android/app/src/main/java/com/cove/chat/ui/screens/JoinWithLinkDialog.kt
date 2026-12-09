package com.cove.chat.ui.screens

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing

/** "Join with invite link": paste a link (or the bare code) and the same join card an invite in a message has appears. */
@Composable
fun JoinWithLinkDialog(onDismiss: () -> Unit, onOpenChannel: (channelId: String, name: String) -> Unit) {
    val c = com.cove.chat.ui.components.bubbleColors(CoveTheme.extendedColors)
    var text by remember { mutableStateOf("") }
    val code = InviteLinks.codeOfPastedInput(text)
    CoveDialog(onDismiss = onDismiss, title = "Join with an invite link") {
        Column(Modifier.fillMaxWidth().padding(Spacing.lg)) {
            Text("Paste the invite link or code you were sent.", color = c.textMuted, style = CoveType.label)
            CoveTextField(
                value = text, onValueChange = { text = it },
                placeholder = "https://chat.example.com/join/...",
                modifier = Modifier.fillMaxWidth().padding(top = Spacing.md)
            )
            if (code != null) {
                Column(Modifier.fillMaxWidth().padding(top = Spacing.md)) {
                    InviteCard(code, onOpenChannel = onOpenChannel)
                }
            }
        }
    }
}

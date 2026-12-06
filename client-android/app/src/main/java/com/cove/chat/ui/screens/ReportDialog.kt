package com.cove.chat.ui.screens

import android.widget.Toast
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Checkbox
import androidx.compose.material3.RadioButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.Message
import com.cove.chat.data.model.ReportLogic
import com.cove.chat.data.remote.ApiException
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.I18nToast
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch

/** The decrypted text of [m] for a report: only text messages that decrypted; null otherwise. */
internal fun reportTextOf(m: Message): String? {
    if (m.type != "text") return null
    val body = CryptoManager.decryptMessage(m.channelId, m.ciphertext, m.nonce)
    return if (body == "[encrypted]" || body == "[decryption failed]") null else body
}

/**
 * "Report message" (when [message] is set) or "Report user": a reason, an optional note and, for a message, a switch to
 * also share the decrypted text of the message and the ones around it. The server cannot read the messages, so what is
 * shared is built here from [chatMessages] (newest first) and only when the box is checked.
 *
 * @param userId the reported person (user reports); a message report names the message and the server finds its sender.
 * @param channel the chat the report was started from; its id goes with the report and a shared chat adds a note.
 */
@Composable
fun ReportDialog(
    onDismiss: () -> Unit,
    channel: Channel?,
    message: Message? = null,
    chatMessages: List<Message> = emptyList(),
    userId: String? = null
) {
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val api = CoveApp.instance.apiClient
    val scope = rememberCoroutineScope()
    var reason by remember { mutableStateOf(ReportLogic.DEFAULT_REASON) }
    var note by remember { mutableStateOf("") }
    var share by remember { mutableStateOf(true) }
    var busy by remember { mutableStateOf(false) }
    val isMessage = message != null

    fun toast(msg: String) = I18nToast.make(context, msg, Toast.LENGTH_LONG).show()

    fun submit() {
        if (busy) return
        val req = if (message != null) {
            val evidence = if (share) ReportLogic.buildEvidence(chatMessages, message.id, ::reportTextOf) else null
            ReportLogic.messageRequest(message.channelId, message.id, reason, note, evidence)
        } else {
            ReportLogic.userRequest(userId.orEmpty(), channel?.id, reason, note)
        }
        busy = true
        scope.launch {
            api.createReport(req).fold(
                onSuccess = { toast("Report sent"); onDismiss() },
                onFailure = { e ->
                    val ex = e as? ApiException
                    toast(ReportLogic.errorText(ex?.status ?: 0, ex?.code, e.message))
                    // Nothing more to do for one already filed; the others may be retried.
                    if (ex?.code == "report_duplicate") onDismiss() else busy = false
                }
            )
        }
    }

    CoveDialog(
        onDismiss = { if (!busy) onDismiss() }, title = if (isMessage) "Report message" else "Report user", size = DialogSize.Sm,
        footer = {
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !busy)
            CoveButton("Send report", ::submit, size = ButtonSize.Sm, enabled = !busy, loading = busy)
        }
    ) {
        Column(
            Modifier.heightIn(max = 520.dp).verticalScroll(rememberScrollState()).padding(Spacing.lg),
            verticalArrangement = Arrangement.spacedBy(Spacing.md)
        ) {
            Text("Why are you reporting this?", color = c.textPrimary, style = CoveType.body)
            Column(Modifier.fillMaxWidth()) {
                for (r in ReportLogic.REASONS) {
                    Row(
                        Modifier.fillMaxWidth().clickable(enabled = !busy, role = Role.RadioButton) { reason = r.code },
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        RadioButton(selected = reason == r.code, onClick = null, enabled = !busy, modifier = Modifier.padding(end = Spacing.sm, top = 8.dp, bottom = 8.dp))
                        Text(r.label, color = c.textPrimary, style = CoveType.body)
                    }
                }
            }
            CoveTextField(
                note, { if (it.codePointCount(0, it.length) <= ReportLogic.NOTE_MAX) note = it },
                placeholder = "Add a note (optional)", singleLine = false, enabled = !busy, height = 88.dp
            )
            if (isMessage) {
                Row(
                    Modifier.fillMaxWidth().clickable(enabled = !busy, role = Role.Checkbox) { share = !share },
                    verticalAlignment = Alignment.Top
                ) {
                    Checkbox(checked = share, onCheckedChange = null, enabled = !busy, modifier = Modifier.padding(end = Spacing.sm))
                    Column {
                        Text("Include the message text and the messages around it", color = c.textPrimary, style = CoveType.body)
                        Text(
                            "The server cannot read end-to-end encrypted messages. If checked, the decrypted text of this message and up to 3 messages before and after it is sent to this server's moderators. It is stored only with the report and deleted when the report is closed.",
                            color = c.textMuted, style = CoveType.caption
                        )
                    }
                }
            }
            if (ReportLogic.showFederatedNote(channel)) {
                Text("Reports stay on this server; the other server will not see them.", color = c.textMuted, style = CoveType.caption)
            }
        }
    }
}

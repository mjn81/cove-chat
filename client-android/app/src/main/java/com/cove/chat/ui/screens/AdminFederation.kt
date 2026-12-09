package com.cove.chat.ui.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import com.cove.chat.CoveApp
import com.cove.chat.data.model.FederationAdminLogic
import com.cove.chat.data.model.FederationPeerInfo
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.adm
import com.cove.chat.ui.components.adminError
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

private val fedDateFormat: DateTimeFormatter = DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)

private fun fedWhen(iso: String?): String =
    if (iso.isNullOrBlank()) adm("admin.federation.never")
    else runCatching { OffsetDateTime.parse(iso).atZoneSameInstant(ZoneId.systemDefault()).format(fedDateFormat) }.getOrDefault(iso)

/** The password step of the owner's peer actions (resume, accept a new key). */
private data class PeerStepUp(val peer: FederationPeerInfo, val action: String)

/**
 * The servers this one talks to (mirrors client-web `FederationPanel`): their state and last contact, connecting a new
 * one, pausing and removing, and, for the owner, resuming or accepting a changed key. Switching federation on and the
 * allow / deny lists are in the Config tab.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun FederationPanel(isOwner: Boolean) {
    val api = CoveApp.instance.apiClient
    val context = LocalContext.current
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    val loader = rememberLoader { api.adminFederation() }
    var domain by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var removing by remember { mutableStateOf<FederationPeerInfo?>(null) }
    var stepUp by remember { mutableStateOf<PeerStepUp?>(null) }
    var password by remember { mutableStateOf("") }
    var stepError by remember { mutableStateOf<String?>(null) }

    fun run(peer: FederationPeerInfo, action: String) {
        busy = true
        scope.launch {
            api.adminFederationPeerAction(peer.domain, action).onFailure { toast(context, adminError(it.message)) }
            busy = false
            loader.reload()
        }
    }

    loader.Await { data ->
        Text(adm(if (data.enabled) "admin.federation.description" else "admin.federation.disabled"), color = c.textMuted, style = CoveType.caption)
        Spacer(Modifier.height(Spacing.md))
        AdminCard {
            fedRow(adm("admin.federation.domain"), data.domain.ifBlank { "-" })
            fedRow(adm("admin.federation.mode"), adm("admin.federation.modes.${data.mode.ifBlank { "allowlist" }}"))
            data.keyId?.takeIf { it.isNotBlank() }?.let { fedRow(adm("admin.federation.key"), it, mono = true) }
        }
        Spacer(Modifier.height(Spacing.md))

        if (data.peers.isEmpty()) {
            Text(adm("admin.federation.no_peers"), color = c.textMuted, style = CoveType.body)
        } else {
            Column(verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                data.peers.forEach { p ->
                    AdminCard {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                            Text(p.domain, color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
                            Text(
                                adm("admin.federation.status.${p.status}"),
                                color = if (p.status == "active") c.textMuted else MaterialThemeError(),
                                style = CoveType.caption, fontWeight = FontWeight.SemiBold
                            )
                        }
                        Text(
                            adm("admin.federation.last_contact", "when" to fedWhen(p.lastContact)) +
                                (if (p.queued > 0) " · " + adm("admin.federation.queued", "count" to p.queued.toString()) else "") +
                                (p.version?.takeIf { it.isNotBlank() }?.let { " · $it" } ?: ""),
                            color = c.textMuted, style = CoveType.caption
                        )
                        p.keyId?.takeIf { it.isNotBlank() }?.let { Text(it, color = c.textMuted, style = CoveType.caption, fontFamily = FontFamily.Monospace) }
                        p.pendingKeyId?.takeIf { it.isNotBlank() }?.let {
                            Text(adm("admin.federation.new_key", "key" to it), color = MaterialThemeError(), style = CoveType.caption)
                        }
                        p.lastError?.takeIf { it.isNotBlank() }?.let {
                            Text(adm("admin.federation.last_error", "when" to fedWhen(p.lastErrorAt)) + " $it", color = MaterialThemeError(), style = CoveType.caption)
                        }
                        Spacer(Modifier.height(Spacing.sm))
                        FlowRow(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                            if (FederationAdminLogic.canAcceptKey(p, isOwner)) {
                                CoveButton(adm("admin.federation.accept_key"), { password = ""; stepError = null; stepUp = PeerStepUp(p, "accept-key") }, size = ButtonSize.Sm)
                            }
                            if (FederationAdminLogic.canResume(p, isOwner)) {
                                CoveButton(adm("admin.federation.resume"), { password = ""; stepError = null; stepUp = PeerStepUp(p, "resume") }, variant = ButtonVariant.Outline, size = ButtonSize.Sm)
                            }
                            if (FederationAdminLogic.canPause(p)) {
                                CoveButton(adm("admin.federation.pause"), { run(p, "pause") }, variant = ButtonVariant.Outline, size = ButtonSize.Sm, enabled = !busy)
                            }
                            if (FederationAdminLogic.canRemove(p)) {
                                CoveButton(adm("admin.federation.remove"), { removing = p }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !busy)
                            }
                        }
                    }
                }
            }
        }

        if (data.enabled) {
            Spacer(Modifier.height(Spacing.lg))
            Text(adm("admin.federation.add"), color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.height(Spacing.sm))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.sm)) {
                CoveTextField(
                    domain, { domain = it }, Modifier.weight(1f), placeholder = "chat.example.org", enabled = !busy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false)
                )
                CoveButton(adm("admin.federation.connect"), {
                    val name = FederationAdminLogic.cleanDomain(domain)
                    busy = true
                    scope.launch {
                        api.adminAddFederationPeer(name).fold({
                            domain = ""
                            toast(context, adm("admin.federation.added", "domain" to name))
                        }, { toast(context, adminError(it.message)) })
                        busy = false
                        loader.reload()
                    }
                }, enabled = domain.isNotBlank() && !busy, loading = busy)
            }
        }
    }

    removing?.let { p ->
        CoveConfirmDialog(
            title = adm("admin.federation.remove_title", "domain" to p.domain), message = adm("admin.federation.remove_message"),
            confirmLabel = adm("admin.federation.remove"), destructive = true,
            onDismiss = { removing = null }, onConfirm = { removing = null; run(p, "remove") }
        )
    }

    stepUp?.let { s ->
        val key = s.peer.pendingKeyId ?: ""
        CoveDialog(
            onDismiss = { stepUp = null },
            title = adm("admin.federation.confirm.${s.action}_title", "domain" to s.peer.domain),
            footer = {
                CoveButton(t("Cancel"), { stepUp = null }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                CoveButton(
                    t("Confirm"),
                    {
                        busy = true
                        scope.launch {
                            api.adminFederationPeerAction(s.peer.domain, s.action, password, key.ifBlank { null }).fold({
                                stepUp = null
                            }, { stepError = adminError(it.message) })
                            busy = false
                            loader.reload()
                        }
                    },
                    size = ButtonSize.Sm, enabled = password.isNotEmpty() && !busy, loading = busy,
                    variant = if (s.action == "accept-key") ButtonVariant.Destructive else ButtonVariant.Default
                )
            }
        ) {
            Column(Modifier.padding(Spacing.lg), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                Text(adm("admin.federation.confirm.${s.action}_description", "key" to key), color = c.textMuted, style = CoveType.body)
                CoveTextField(
                    password, { password = it }, Modifier.fillMaxWidth(), password = true, enabled = !busy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, autoCorrectEnabled = false)
                )
                stepError?.let { Text(it, color = MaterialThemeError(), style = CoveType.caption) }
            }
        }
    }
}

@Composable
private fun MaterialThemeError() = androidx.compose.material3.MaterialTheme.colorScheme.error

@Composable
private fun fedRow(label: String, value: String, mono: Boolean = false) {
    val c = CoveTheme.extendedColors
    Row(Modifier.fillMaxWidth().padding(vertical = Spacing.xs), horizontalArrangement = Arrangement.spacedBy(Spacing.md)) {
        Text(label, color = c.textMuted, style = CoveType.body)
        Text(value, color = c.textPrimary, style = CoveType.body, fontFamily = if (mono) FontFamily.Monospace else null, modifier = Modifier.weight(1f))
    }
}

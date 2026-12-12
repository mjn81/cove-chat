package com.cove.chat.ui.screens

import android.content.Intent
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.compose.runtime.collectAsState
import android.util.Base64
import androidx.compose.foundation.Image
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.data.model.Channel
import com.cove.chat.data.model.MarketField
import com.cove.chat.data.model.MarketInstalled
import com.cove.chat.data.model.MarketItem
import com.cove.chat.data.model.MarketTranslation
import com.cove.chat.data.remote.ApiException
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveChip
import com.cove.chat.ui.components.CoveChoiceList
import com.cove.chat.ui.components.CoveConfirmDialog
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveSwitchRow
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.FormField
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.adm
import com.cove.chat.ui.components.adminError
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import kotlinx.coroutines.launch
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull

/** What the server refused in a settings request: the setting and why (`details` of `marketplace_config_invalid`). */
private fun ApiException.configProblem(): Pair<String, String>? {
    val info = details ?: return null
    val key = (info["key"] as? JsonPrimitive)?.contentOrNull ?: return null
    val reason = (info["reason"] as? JsonPrimitive)?.contentOrNull ?: return null
    val path = "admin.marketplace.reasons.$reason"
    val text = adm(path)
    return key to if (text == path) adm("admin.marketplace.reasons.invalid") else text
}

/** Server admin > Marketplace (mirrors client-web `MarketplacePanel`): ready-made bots from covechat.dev. */
@Composable
internal fun MarketplacePanel(canInstall: Boolean) {
    val api = CoveApp.instance.apiClient
    val c = CoveTheme.extendedColors
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val list = rememberLoader { api.marketplaceList() }
    val installed = rememberLoader { api.marketplaceInstalled() }
    var query by remember { mutableStateOf("") }
    var category by remember { mutableStateOf("all") }
    var openId by remember { mutableStateOf<String?>(null) }
    var refreshing by remember { mutableStateOf(false) }
    val language = AppLanguage.code

    Text(adm("admin.marketplace.description"), color = c.textMuted, style = CoveType.label)
    Spacer(Modifier.height(Spacing.lg))
    val uploadsOn by CoveApp.instance.serverFeatures.botUploads.collectAsState()
    if (uploadsOn && canInstall) {
        // Bots the admin uploads themselves are managed in the web app only; this just points there.
        AdminCard {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.md)) {
                Text(adm("admin.bot_packages.android_note"), color = c.textMuted, style = CoveType.label, modifier = Modifier.weight(1f))
                CoveButton(
                    adm("admin.bot_packages.android_open"),
                    {
                        val url = CoveApp.instance.preferencesManager.serverUrl.trim()
                        runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) }
                    },
                    variant = ButtonVariant.Outline,
                    size = ButtonSize.Sm,
                )
            }
        }
        Spacer(Modifier.height(Spacing.md))
    }
    if (!canInstall) {
        AdminCard { Text(adm("admin.marketplace.admin_only"), color = c.textMuted, style = CoveType.label) }
        Spacer(Modifier.height(Spacing.md))
    }
    list.Await { data ->
        if (!data.enabled) {
            AdminCard {
                Text(adm("admin.marketplace.disabled_title"), color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
                Text(adm("admin.marketplace.disabled_description"), color = c.textMuted, style = CoveType.label)
            }
            return@Await
        }
        if (data.source != "remote") {
            AdminCard {
                Text(
                    adm(if (data.source == "stale") "admin.marketplace.showing_saved" else "admin.marketplace.showing_builtin"),
                    color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium
                )
                if (data.error.isNotEmpty()) {
                    val key = "admin.marketplace.problems.${data.error}"
                    val text = adm(key).let { if (it == key) adm("admin.marketplace.problems.fetch_failed") else it }
                    Text(text, color = c.textMuted, style = CoveType.label)
                }
            }
            Spacer(Modifier.height(Spacing.md))
        }

        CoveTextField(query, { query = it }, placeholder = adm("admin.marketplace.search"))
        Spacer(Modifier.height(Spacing.sm))
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(Spacing.xs), verticalAlignment = Alignment.CenterVertically) {
            CoveChip(adm("admin.marketplace.all_categories"), selected = category == "all", onClick = { category = "all" })
            data.categories.forEach { cat ->
                CoveChip(adm("admin.marketplace.categories.$cat"), selected = category == cat, onClick = { category = cat })
            }
            CoveButton(
                adm("admin.marketplace.refresh"), onClick = {
                    refreshing = true
                    scope.launch {
                        api.marketplaceList(refresh = true).fold({ list.data = it }, { toast(context, adminError(it.message)) })
                        installed.reload()
                        refreshing = false
                    }
                },
                variant = ButtonVariant.Ghost, size = ButtonSize.Sm, loading = refreshing
            )
        }
        Spacer(Modifier.height(Spacing.md))

        val items = MarketplaceLogic.filter(data.items, query, category, language)
        if (items.isEmpty()) {
            val none = data.items.isEmpty()
            Text(adm(if (none) "admin.marketplace.empty_title" else "admin.marketplace.no_match_title"), color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
            Text(adm(if (none) "admin.marketplace.empty_description" else "admin.marketplace.no_match_description"), color = c.textMuted, style = CoveType.label)
        }
        Column(verticalArrangement = Arrangement.spacedBy(Spacing.sm)) {
            items.forEach { item -> MarketCard(item, language) { openId = item.id } }
        }

        data.items.firstOrNull { it.id == openId }?.let { item ->
            val ref = item.installs.firstOrNull()
            val mine = ref?.let { r -> installed.data?.firstOrNull { it.botId == r.botId } }
            // A fresh form for another bot and after the saved config or version changed (saving, updating).
            androidx.compose.runtime.key(item.id, mine?.botId, mine?.version, mine?.config) {
                MarketDetail(
                    item = item, mine = mine, canInstall = canInstall, updateAvailable = ref?.updateAvailable == true, language = language,
                    onDone = { list.reload(); installed.reload() },
                    onClose = { openId = null }
                )
            }
        }
    }
}

/** The picture the server sends inline ("data:image/png;base64,..."), or null when there is none or it cannot be read. */
private fun marketAvatarBitmap(dataUrl: String): ImageBitmap? {
    val raw = dataUrl.substringAfter("base64,", "")
    if (raw.isEmpty()) return null
    return runCatching {
        val bytes = Base64.decode(raw, Base64.DEFAULT)
        BitmapFactory.decodeByteArray(bytes, 0, bytes.size)?.asImageBitmap()
    }.getOrNull()
}

@Composable
private fun MarketAvatar(name: String, dataUrl: String) {
    val image = remember(dataUrl) { marketAvatarBitmap(dataUrl) }
    if (image != null) {
        Image(image, contentDescription = null, modifier = Modifier.size(44.dp).clip(RoundedCornerShape(10.dp)))
        return
    }
    Box(
        Modifier.size(44.dp).clip(RoundedCornerShape(10.dp)).background(MaterialTheme.colorScheme.primary),
        contentAlignment = Alignment.Center
    ) {
        Text(name.take(1).uppercase(), color = MaterialTheme.colorScheme.onPrimary, style = CoveType.title)
    }
}

@Composable
private fun Pill(text: String, filled: Boolean) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    Text(
        text, color = if (filled) MaterialTheme.colorScheme.onPrimary else c.textMuted, style = CoveType.caption, fontWeight = FontWeight.Medium,
        modifier = Modifier.clip(CoveShapes.sm).then(if (filled) Modifier.background(primary) else Modifier.border(1.dp, c.border, CoveShapes.sm))
            .padding(horizontal = 6.dp, vertical = 2.dp)
    )
}

@Composable
private fun MarketCard(item: MarketItem, language: String, onOpen: () -> Unit) {
    val c = CoveTheme.extendedColors
    val text = MarketplaceLogic.text(item, language)
    Column(
        Modifier.fillMaxWidth().clip(CoveShapes.md).border(1.dp, c.border, CoveShapes.md).background(c.card).clickable(onClick = onOpen).padding(Spacing.md),
        verticalArrangement = Arrangement.spacedBy(Spacing.sm)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.md)) {
            MarketAvatar(text.name, item.avatarUrl)
            Column(Modifier.weight(1f)) {
                Text(text.name, color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.SemiBold)
                Text(
                    adm("admin.marketplace.categories.${item.category}") + " · " + adm("admin.marketplace.version", "version" to item.version),
                    color = c.textMuted, style = CoveType.caption
                )
            }
        }
        Text(text.short, color = c.textMuted, style = CoveType.label, fontWeight = FontWeight.Normal)
        Row(horizontalArrangement = Arrangement.spacedBy(Spacing.xs)) {
            if (item.installs.isNotEmpty()) Pill(adm("admin.marketplace.installed"), filled = true)
            if (item.installs.any { it.updateAvailable }) Pill(adm("admin.marketplace.update_available"), filled = false)
            if (!item.compatible) Pill(adm("admin.marketplace.needs_newer_badge", "version" to item.minServerVersion), filled = false)
        }
    }
}

@Composable
private fun MarketDetail(
    item: MarketItem,
    mine: MarketInstalled?,
    canInstall: Boolean,
    updateAvailable: Boolean,
    language: String,
    onDone: () -> Unit,
    onClose: () -> Unit
) {
    val api = CoveApp.instance.apiClient
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val text = MarketplaceLogic.text(item, language)
    val tr = MarketplaceLogic.translation(item.translations, language)
    val fields = mine?.configSchema ?: item.config
    val draft = remember { mutableStateMapOf<String, String>().apply { putAll(MarketplaceLogic.initialDraft(fields, mine?.config)) } }
    var problem by remember { mutableStateOf<Pair<String, String>?>(null) }
    var busy by remember { mutableStateOf(false) }
    var confirmRemove by remember { mutableStateOf(false) }
    // Whether every member can find and message the bot (on by default for a new install).
    var listed by remember { mutableStateOf(mine?.listed ?: true) }
    var channels by remember { mutableStateOf<List<Channel>>(emptyList()) }
    LaunchedEffect(Unit) {
        if (fields.any { it.type == "channel" }) api.getChannels().onSuccess { all -> channels = all.filter { !it.isDirectMessage && !it.isSaved } }
    }

    fun fail(err: Throwable) {
        val p = (err as? ApiException)?.configProblem()
        if (p != null) {
            problem = p
            toast(context, adm("admin.marketplace.config_invalid", "field" to p.first, "reason" to p.second))
        } else toast(context, adminError(err.message))
    }

    fun run(done: String?, closeAfter: Boolean = false, call: suspend () -> Result<*>) {
        busy = true
        scope.launch {
            call().fold({
                if (done != null) toast(context, done)
                onDone()
                if (closeAfter) onClose()
            }, { fail(it) })
            busy = false
        }
    }

    fun checked(): Boolean {
        val miss = MarketplaceLogic.missingRequired(fields, draft)
        problem = miss?.let { it.key to adm("admin.marketplace.reasons.required") }
        return miss == null
    }

    CoveDialog(
        onDismiss = onClose, title = text.name, size = DialogSize.Lg,
        footer = {
            if (canInstall && mine != null) {
                CoveButton(adm("admin.marketplace.remove"), { confirmRemove = true }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !busy)
            }
            CoveButton("Close", onClose, variant = ButtonVariant.Outline, size = ButtonSize.Sm)
            if (!canInstall) {
                // Read-only for moderators: no install, update, save or remove.
            } else if (mine != null) {
                if (updateAvailable) {
                    CoveButton(
                        adm("admin.marketplace.update_to", "version" to mine.latestVersion.ifEmpty { item.version }),
                        { run(adm("admin.marketplace.updated_toast", "version" to item.version)) { api.marketplaceUpdate(mine.botId) } },
                        size = ButtonSize.Sm, variant = ButtonVariant.Secondary, enabled = !busy && item.compatible
                    )
                }
                CoveButton(
                    adm("admin.marketplace.save"),
                    {
                        if (checked()) run(adm("admin.marketplace.saved_toast")) { api.marketplaceConfigure(mine.botId, MarketplaceLogic.buildConfig(fields, draft, configuring = true)) }
                    },
                    size = ButtonSize.Sm, loading = busy
                )
            } else {
                CoveButton(
                    adm("admin.marketplace.install"),
                    {
                        if (checked()) run(adm("admin.marketplace.installed_toast", "name" to text.name)) { api.marketplaceInstall(item.id, MarketplaceLogic.buildConfig(fields, draft, configuring = false), listed) }
                    },
                    size = ButtonSize.Sm, loading = busy, enabled = item.compatible
                )
            }
        }
    ) {
        Column(
            Modifier.heightIn(max = 480.dp).verticalScroll(rememberScrollState()).padding(Spacing.lg),
            verticalArrangement = Arrangement.spacedBy(Spacing.md)
        ) {
            Row(horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalAlignment = Alignment.CenterVertically) {
                Text(adm("admin.marketplace.categories.${item.category}"), color = c.textMuted, style = CoveType.caption)
                Text(adm("admin.marketplace.version", "version" to item.version), color = c.textMuted, style = CoveType.caption)
                Text(adm("admin.marketplace.by", "author" to item.author), color = c.textMuted, style = CoveType.caption)
            }
            if (mine != null) Pill(adm("admin.marketplace.installed_as", "username" to mine.username), filled = true)
            if (updateAvailable) Pill(adm("admin.marketplace.update_available"), filled = false)
            if (!item.compatible) {
                Text(adm("admin.marketplace.needs_newer_server", "version" to item.minServerVersion), color = MaterialTheme.colorScheme.error, style = CoveType.label)
            }
            Text(text.long, color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Normal)
            if (item.commands.isNotEmpty()) {
                Text(adm("admin.marketplace.commands"), color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.SemiBold)
                item.commands.forEach {
                    Text("/${it.name}" + if (it.description.isNotEmpty()) " - ${it.description}" else "", color = c.textMuted, style = CoveType.label, fontWeight = FontWeight.Normal)
                }
            }
            CoveSwitchRow(
                "Anyone on this server can find and message this bot", listed,
                caption = "Members see it in search and the Bots list and can open its profile. Turn this off to keep it hidden.",
                enabled = !busy && canInstall
            ) { on ->
                listed = on
                // An installed bot changes at once; a new install sends the choice with the install.
                if (mine != null) scope.launch {
                    api.setBotListed(mine.botId, on).fold({ onDone() }, { listed = !on; toast(context, adminError(it.message)) })
                }
            }
            Text(adm("admin.marketplace.settings"), color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.SemiBold)
            if (fields.isEmpty()) Text(adm("admin.marketplace.no_settings"), color = c.textMuted, style = CoveType.label)
            fields.forEach { f ->
                MarketFieldEditor(f, tr, draft[f.key].orEmpty(), channels, !busy && canInstall, problem?.takeIf { it.first == f.key }?.second) {
                    draft[f.key] = it
                    if (problem?.first == f.key) problem = null
                }
            }
            if (canInstall) Text(
                adm(if (mine != null) "admin.marketplace.add_to_chat_hint" else "admin.marketplace.after_install_hint"),
                color = c.textMuted, style = CoveType.caption, fontWeight = FontWeight.Normal
            )
        }
    }

    if (confirmRemove) {
        CoveConfirmDialog(
            title = adm("admin.marketplace.remove_title", "name" to text.name), message = adm("admin.marketplace.remove_message"),
            confirmLabel = adm("admin.marketplace.remove"), destructive = true,
            onConfirm = {
                confirmRemove = false
                mine?.let { run(adm("admin.marketplace.removed_toast", "name" to text.name), closeAfter = true) { api.marketplaceUninstall(it.botId) } }
            },
            onDismiss = { confirmRemove = false }
        )
    }
}

@Composable
private fun MarketFieldEditor(
    f: MarketField,
    tr: MarketTranslation?,
    value: String,
    channels: List<Channel>,
    enabled: Boolean,
    error: String?,
    onChange: (String) -> Unit
) {
    val label = MarketplaceLogic.fieldLabel(f, tr)
    val hint = MarketplaceLogic.fieldHelp(f, tr).ifEmpty { null }
    when (f.type) {
        "bool" -> CoveSwitchRow(label, value == "true", caption = hint, enabled = enabled) { onChange(it.toString()) }
        "select" -> FormField(label, required = f.required, hint = hint, error = error) {
            val options = f.options.map { it.value to MarketplaceLogic.optionLabel(f, it.value, tr) }
            CoveChoiceList(if (f.required || f.defaultValue != null) options else listOf("" to "-") + options, value, enabled = enabled, onSelect = onChange)
        }
        "channel" -> FormField(label, hint = hint, error = error) {
            val userId = CoveApp.instance.preferencesManager.userId
            CoveChoiceList(listOf("" to adm("admin.marketplace.all_chats")) + channels.map { it.id to it.displayName(userId) }, value, enabled = enabled, onSelect = onChange)
        }
        else -> FormField(label, required = f.required, hint = hint, error = error) {
            CoveTextField(
                value, onChange, enabled = enabled, singleLine = f.type != "text",
                keyboardOptions = if (f.type == "number") KeyboardOptions(keyboardType = KeyboardType.Decimal) else KeyboardOptions(autoCorrectEnabled = f.type == "text"),
                isError = error != null
            )
        }
    }
}

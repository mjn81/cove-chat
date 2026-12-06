package com.cove.chat.ui.screens

import android.graphics.BitmapFactory
import android.util.Base64
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.Link
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.cove.chat.CoveApp
import com.cove.chat.crypto.CryptoManager
import com.cove.chat.data.model.domainOf
import com.cove.chat.data.model.extractLinks
import com.cove.chat.data.preview.LinkPreview
import com.cove.chat.data.preview.LinkPreviews
import com.cove.chat.data.preview.PreviewImage
import com.cove.chat.data.preview.ReadyPreview
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import androidx.compose.material3.Text as RawText

/** What the composer's preview chip shows for the link in the input. */
sealed interface ChipState {
    data object None : ChipState
    data class Loading(val url: String) : ChipState
    data class Ready(val url: String, val ready: ReadyPreview) : ChipState
    /** The user closed the chip for this link; stays closed until the first link changes or the input is cleared. */
    data class Dismissed(val url: String) : ChipState
}

/**
 * Composer side of link previews: watches the input, fetches the first link's preview after a pause (600 ms,
 * restarted by every change) and hands the encrypted payload to the send. Sending never waits more than 1.5 s for a
 * fetch that is still running; without a ready preview the message goes out as plain text.
 */
class ComposerPreview {
    var state: ChipState by mutableStateOf(ChipState.None)
        private set

    fun dismiss() {
        val s = state
        if (s is ChipState.Loading) state = ChipState.Dismissed(s.url)
        if (s is ChipState.Ready) state = ChipState.Dismissed(s.url)
    }

    internal suspend fun track(input: String, active: Boolean) {
        val url = if (active) extractLinks(input).firstOrNull()?.url else null
        val cur = state
        if (url == null) { state = ChipState.None; return }
        if (cur is ChipState.Dismissed && cur.url == url) return
        if (cur is ChipState.Ready && cur.url == url) return
        state = ChipState.None
        if (!LinkPreviews.cached(url)) delay(DEBOUNCE_MS)
        state = ChipState.Loading(url)
        val ready = LinkPreviews.load(url)
        // The user may have closed the chip while it was loading; keep that.
        if (state == ChipState.Loading(url)) state = if (ready != null) ChipState.Ready(url, ready) else ChipState.None
    }

    /** The `preview` value to send with [text] in [channelId], or null (setting off, dismissed, not ready in time, no card). */
    suspend fun payloadFor(channelId: String, text: String): String? {
        val url = extractLinks(text).firstOrNull()?.url ?: return null
        var s = state
        if (s is ChipState.Loading && s.url == url) {
            s = withTimeoutOrNull(SEND_WAIT_MS) { snapshotFlow { state }.first { it !is ChipState.Loading } } ?: return null
        }
        val ready = (s as? ChipState.Ready)?.takeIf { it.url == url } ?: return null
        return LinkPreviews.buildPayload(channelId, url, ready.ready)
    }

    companion object {
        const val DEBOUNCE_MS = 600L
        const val SEND_WAIT_MS = 1500L
    }
}

/** Remembers a [ComposerPreview] bound to [input]; [active] is false for edits, when the setting is off, etc. */
@Composable
fun rememberComposerPreview(input: String, active: Boolean): ComposerPreview {
    val cp = remember { ComposerPreview() }
    LaunchedEffect(input, active) { cp.track(input, active) }
    return cp
}

/** Small chip above the input: spinner while loading, then site and title, with an x that drops the preview for this message. */
@Composable
fun LinkPreviewChip(state: ChipState, onDismiss: () -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    if (state !is ChipState.Loading && state !is ChipState.Ready) return
    val label = when (state) {
        is ChipState.Ready -> state.ready.page.meta.let { m -> listOfNotNull(m.siteName, m.title).joinToString(" · ").ifEmpty { domainOf(state.url) } }
        else -> t("Loading preview…")
    }
    Row(
        modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp).clip(CoveShapes.md).background(c.card).border(1.dp, c.border, CoveShapes.md)
            .padding(start = 12.dp, end = 2.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (state is ChipState.Loading) CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp, color = c.textMuted)
        else Icon(Icons.Outlined.Link, null, tint = c.textMuted, modifier = Modifier.size(16.dp))
        RawText(
            label, color = c.textMuted, fontSize = CoveType.label.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f).padding(horizontal = 8.dp)
        )
        CoveIconButton(Icons.Outlined.Close, t("Remove link preview"), onDismiss, size = 36.dp, iconSize = 16.dp)
    }
}

/** Decrypted thumbnail of a preview card; cached with the other decrypted images. */
@Composable
private fun rememberThumb(channelId: String, img: PreviewImage?): ImageBitmap? {
    if (img == null) return null
    val key = "preview:${img.fileId}"
    return produceState<ImageBitmap?>(initialValue = imageCache.get(key)?.asImageBitmap(), img.fileId) {
        if (value != null) return@produceState
        val bmp = withContext(Dispatchers.IO) {
            val blob = CoveApp.instance.apiClient.downloadFile(img.fileId).getOrNull() ?: return@withContext null
            val nonce = runCatching { Base64.decode(img.nonce, Base64.NO_WRAP) }.getOrNull() ?: return@withContext null
            val plain = CryptoManager.decryptBytes(channelId, blob, nonce) ?: return@withContext null
            if (plain.size > 1_000_000) return@withContext null
            BitmapFactory.decodeByteArray(plain, 0, plain.size)
        }
        if (bmp != null) { imageCache.put(key, bmp); value = bmp.asImageBitmap() }
    }.value
}

/** The card under a message's text: site, title, description and thumbnail; tapping opens the link like a link in the text. */
@Composable
fun LinkPreviewCard(channelId: String, card: LinkPreview, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val uri = LocalUriHandler.current
    val thumb = rememberThumb(channelId, card.img)
    val site = card.site?.takeIf { it.isNotBlank() } ?: domainOf(card.url)
    val summary = card.title?.takeIf { it.isNotBlank() } ?: site
    val described = t("Link preview: $summary")
    Row(
        modifier.widthIn(max = 320.dp).fillMaxWidth().clip(CoveShapes.lg).background(c.card).border(1.dp, c.border, CoveShapes.lg)
            .clickable { runCatching { uri.openUri(card.url) } }
            .semantics(mergeDescendants = true) { contentDescription = described; role = Role.Button }
            .padding(10.dp),
        horizontalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        if (thumb != null) {
            Box(Modifier.size(72.dp).clip(CoveShapes.md)) {
                Image(thumb, null, contentScale = ContentScale.Crop, modifier = Modifier.size(72.dp))
            }
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            RawText(site, color = c.textMuted, fontSize = CoveType.caption.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (!card.title.isNullOrBlank()) {
                RawText(card.title, color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
            if (!card.desc.isNullOrBlank()) {
                RawText(card.desc, color = c.textMuted, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Normal, maxLines = 3, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}

/** Card for [m]'s preview when it decrypts and its url is still the message's first link; nothing otherwise. */
@Composable
fun MessageLinkPreview(channelId: String, text: String, preview: String?, keyVersion: Int, modifier: Modifier = Modifier) {
    val card = remember(preview, text, keyVersion) { LinkPreviews.cardFor(channelId, text, preview) }
    if (card != null) LinkPreviewCard(channelId, card, modifier)
}

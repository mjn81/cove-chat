package com.cove.chat.ui.screens

import android.graphics.BitmapFactory
import android.util.Base64
import androidx.compose.foundation.Image
import androidx.compose.ui.graphics.Color
import androidx.compose.material3.MaterialTheme
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.IntrinsicSize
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

/** What the preview image is doing: still loading (skeleton), loaded, or failed (nothing is drawn). */
private sealed interface ThumbState {
    data object Loading : ThumbState
    data object Failed : ThumbState
    data object None : ThumbState
    data class Ready(val bitmap: ImageBitmap) : ThumbState
}

/** Decrypted thumbnail of a preview card; cached with the other decrypted images. */
@Composable
private fun rememberThumb(channelId: String, img: PreviewImage?): ThumbState {
    if (img == null) return ThumbState.None
    val key = "preview:${img.fileId}"
    return produceState<ThumbState>(initialValue = imageCache.get(key)?.let { ThumbState.Ready(it.asImageBitmap()) } ?: ThumbState.Loading, img.fileId) {
        if (value is ThumbState.Ready) return@produceState
        val bmp = withContext(Dispatchers.IO) {
            val blob = CoveApp.instance.apiClient.downloadFile(img.fileId).getOrNull() ?: return@withContext null
            val nonce = runCatching { Base64.decode(img.nonce, Base64.NO_WRAP) }.getOrNull() ?: return@withContext null
            val plain = CryptoManager.decryptBytes(channelId, blob, nonce) ?: return@withContext null
            if (plain.size > 1_000_000) return@withContext null
            BitmapFactory.decodeByteArray(plain, 0, plain.size)
        }
        value = if (bmp != null) { imageCache.put(key, bmp); ThumbState.Ready(bmp.asImageBitmap()) } else ThumbState.Failed
    }.value
}

/** Layout decisions of the Telegram-style link card, pure so they can be tested. */
object LinkCardLayout {
    /** A wide picture spans the card; a square or small one becomes a thumbnail on the trailing side. */
    fun isWide(w: Int, h: Int): Boolean = w >= 300 && h > 0 && w.toFloat() / h >= 1.3f

    private val videoHosts = listOf("youtube.com", "youtu.be", "vimeo.com", "twitch.tv", "dailymotion.com", "tiktok.com")
    fun isVideoLink(url: String): Boolean = domainOf(url).lowercase().removePrefix("www.").let { host -> videoHosts.any { host == it || host.endsWith(".$it") } }
}

/**
 * The card under a message's text, Telegram style: a thin accent bar on the leading edge (no inner box), the site in
 * the accent colour, a bold title (2 lines), the description (3 lines) and the picture - full width when it is wide, a
 * 60dp thumbnail on the trailing side when it is square or small - on a light accent tint. A video link gets a play
 * badge. The text follows its own direction; tapping opens the link like a link in the text.
 */
@Composable
fun LinkPreviewCard(channelId: String, card: LinkPreview, modifier: Modifier = Modifier) {
    val c0 = CoveTheme.extendedColors
    val pal = com.cove.chat.ui.components.bubblePalette()
    // Inside a bubble the card is an accent bar plus text: no tinted box, the bubble's own text colours.
    val c = if (pal.inBubble) c0.copy(textPrimary = pal.text, textMuted = pal.muted) else c0
    val uri = LocalUriHandler.current
    val accent = if (pal.inBubble) pal.accent.let { if (com.cove.chat.ui.components.LocalBubble.current?.own == true) it else c0.link } else c0.link
    val thumb = rememberThumb(channelId, card.img)
    val site = card.site?.takeIf { it.isNotBlank() } ?: domainOf(card.url)
    val summary = card.title?.takeIf { it.isNotBlank() } ?: site
    val described = t("Link preview: $summary")
    val wide = card.img != null && LinkCardLayout.isWide(card.img.w, card.img.h)
    val video = LinkCardLayout.isVideoLink(card.url)
    val dir = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content)
    val shape = RoundedCornerShape(topStart = 4.dp, bottomStart = 4.dp, topEnd = 12.dp, bottomEnd = 12.dp)
    Row(
        modifier.widthIn(max = 320.dp).fillMaxWidth().height(IntrinsicSize.Min).clip(shape).then(if (pal.inBubble) Modifier else Modifier.background(accent.copy(alpha = 0.08f)))
            .clickable { runCatching { uri.openUri(card.url) } }
            .semantics(mergeDescendants = true) { contentDescription = described; role = Role.Button }
    ) {
        Box(Modifier.width(3.dp).fillMaxHeight().background(accent))
        Column(Modifier.weight(1f).padding(horizontal = 10.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    RawText(site, color = accent, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis, style = dir)
                    if (!card.title.isNullOrBlank()) {
                        RawText(card.title, color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold, maxLines = 2, overflow = TextOverflow.Ellipsis, style = dir)
                    }
                    if (!card.desc.isNullOrBlank()) {
                        RawText(card.desc, color = c.textMuted, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Normal, maxLines = 3, overflow = TextOverflow.Ellipsis, style = dir)
                    }
                }
                // A square or small picture sits on the trailing side; nothing is drawn when it failed to load.
                if (!wide && thumb !is ThumbState.None && thumb !is ThumbState.Failed) {
                    PreviewPicture(thumb, video, Modifier.size(60.dp).clip(CoveShapes.md))
                }
            }
            if (wide && thumb !is ThumbState.Failed) {
                PreviewPicture(thumb, video, Modifier.padding(top = 6.dp).fillMaxWidth().aspectRatio((card.img!!.w.toFloat() / card.img.h).coerceIn(1.3f, 2.4f)).clip(CoveShapes.md))
            }
        }
    }
}

/** The picture of a link card: a skeleton block while it loads, the image after, with a play badge for video links. */
@Composable
private fun PreviewPicture(state: ThumbState, video: Boolean, modifier: Modifier) {
    val c = CoveTheme.extendedColors
    Box(modifier.background(c.border.copy(alpha = 0.5f)), contentAlignment = Alignment.Center) {
        if (state is ThumbState.Ready) Image(state.bitmap, null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        if (video) Box(Modifier.size(32.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.55f)), contentAlignment = Alignment.Center) {
            Icon(Icons.Rounded.PlayArrow, null, tint = Color.White, modifier = Modifier.size(20.dp))
        }
    }
}

/** Card for [m]'s preview when it decrypts and its url is still the message's first link; nothing otherwise. */
@Composable
fun MessageLinkPreview(channelId: String, text: String, preview: String?, keyVersion: Int, modifier: Modifier = Modifier) {
    val card = remember(preview, text, keyVersion) { LinkPreviews.cardFor(channelId, text, preview) }
    if (card != null) LinkPreviewCard(channelId, card, modifier)
}

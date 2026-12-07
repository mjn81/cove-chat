package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.FileDownload
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.graphics.Color
import androidx.compose.foundation.layout.width
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.data.model.FileMeta
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.launch

/**
 * Inline player for a music / audio *file* (voice notes keep [VoiceBubble]): a round play button, the title with its
 * size and type, a scrubber (the file's waveform when it has one, a plain bar otherwise) and the duration. It plays
 * through [VoicePlayerController], so the bar at the top of the chat shows and controls the same track.
 */
@Composable
fun AudioFileBubble(channelId: String, meta: FileMeta, keyVersion: Int) = LtrMedia { AudioFileBubbleBody(channelId, meta, keyVersion) }

/**
 * Media controls (play, scrubber, progress, time) keep their left-to-right order in an RTL layout: a track runs from
 * left to right in every language. Text inside still follows its own direction.
 */
/** The current text style with the direction taken from the first strong character of the text itself. */
@Composable
internal fun contentDirectionStyle() = androidx.compose.material3.LocalTextStyle.current.copy(textDirection = androidx.compose.ui.text.style.TextDirection.Content)

@Composable
internal fun LtrMedia(content: @Composable () -> Unit) {
    androidx.compose.runtime.CompositionLocalProvider(androidx.compose.ui.platform.LocalLayoutDirection provides androidx.compose.ui.unit.LayoutDirection.Ltr, content = content)
}

@Composable
private fun AudioFileBubbleBody(channelId: String, meta: FileMeta, keyVersion: Int) {
    val c0 = CoveTheme.extendedColors
    val pal = com.cove.chat.ui.components.bubblePalette()
    val c = if (pal.inBubble) c0.copy(textPrimary = pal.text, textMuted = pal.muted, card = Color.Transparent) else c0
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val ctl = VoicePlayerController
    val active = ctl.track?.meta?.fileId == meta.fileId
    val playing = active && ctl.isPlaying
    val loading = active && ctl.isLoading
    val live = if (active && ctl.durationMs > 0) ctl.positionMs.toFloat() / ctl.durationMs else 0f
    var dragging by remember { mutableStateOf(false) }
    var dragFraction by remember { mutableFloatStateOf(0f) }
    val fraction = if (dragging) dragFraction else live
    val peaks = remember(meta.fileId, keyVersion) { decryptPreview(channelId, meta)?.map { (it.toInt() and 0xFF).coerceIn(0, 100) } }
    val shown = if (active && ctl.durationMs > 0) (if (ctl.positionMs > 0) ctl.positionMs / 1000 else ctl.durationMs / 1000).toInt() else meta.duration ?: 0
    val primary = pal.accent

    Row(
        if (pal.inBubble) Modifier.width(260.dp) else Modifier.padding(top = 8.dp).widthIn(max = 320.dp).fillMaxWidth().clip(CoveShapes.lg).background(c.card)
            .border(1.dp, c.border, CoveShapes.lg).padding(12.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically
    ) {
        Box(
            Modifier.size(44.dp).clip(CircleShape).background(primary).clickable(enabled = !loading) {
                ctl.play(context, VoiceTrack(channelId, meta, meta.name))
            },
            contentAlignment = Alignment.Center
        ) {
            if (loading) CircularProgressIndicator(color = pal.onAccent, strokeWidth = 2.dp, modifier = Modifier.size(22.dp))
            else Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, t(if (playing) "Pause" else "Play"), tint = pal.onAccent, modifier = Modifier.size(26.dp))
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(meta.name, color = c.textPrimary, fontSize = 14.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, style = contentDirectionStyle())
            // Scrubber: tap or drag to seek the playing track; idle it only shows the waveform.
            Box(
                Modifier.fillMaxWidth().height(26.dp).pointerInput(active) {
                    if (!active) return@pointerInput
                    detectTapGestures { off -> ctl.seek((off.x / size.width).coerceIn(0f, 1f)) }
                }.pointerInput(active) {
                    if (!active) return@pointerInput
                    detectHorizontalDragGestures(
                        onDragStart = { off -> dragging = true; dragFraction = (off.x / size.width).coerceIn(0f, 1f) },
                        onDragEnd = { ctl.seek(dragFraction); dragging = false },
                        onDragCancel = { dragging = false },
                        onHorizontalDrag = { ch, _ -> dragFraction = (ch.position.x / size.width).coerceIn(0f, 1f) }
                    )
                },
                contentAlignment = Alignment.CenterStart
            ) {
                if (peaks != null && peaks.isNotEmpty()) {
                    Row(Modifier.fillMaxWidth().fillMaxHeight(), horizontalArrangement = Arrangement.spacedBy(1.5.dp), verticalAlignment = Alignment.CenterVertically) {
                        peaks.forEachIndexed { i, peak ->
                            Box(
                                Modifier.weight(1f).fillMaxHeight(maxOf(15, peak) / 100f).clip(CircleShape)
                                    .background(if (fraction > i.toFloat() / peaks.size) primary else c.textMuted.copy(alpha = 0.3f))
                            )
                        }
                    }
                } else {
                    Box(Modifier.fillMaxWidth().height(4.dp).clip(CircleShape).background(c.textMuted.copy(alpha = 0.2f)))
                    Box(Modifier.fillMaxWidth(fraction.coerceIn(0f, 1f)).height(4.dp).clip(CircleShape).background(primary))
                    Box(Modifier.fillMaxWidth()) {
                        Row(Modifier.fillMaxWidth()) {
                            if (fraction > 0f) androidx.compose.foundation.layout.Spacer(Modifier.weight(fraction.coerceAtLeast(0.0001f)))
                            Box(Modifier.size(10.dp).clip(CircleShape).background(primary))
                            if (fraction < 1f) androidx.compose.foundation.layout.Spacer(Modifier.weight((1f - fraction).coerceAtLeast(0.0001f)))
                        }
                    }
                }
            }
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                Text(com.cove.chat.ui.components.ltr(UploadLogic.sizeLabel(meta.size) + " · " + UploadLogic.badge(meta.name)), color = c.textMuted, fontSize = 11.sp, maxLines = 1)
                Text(com.cove.chat.ui.components.ltr(mmss(shown)), color = c.textMuted, fontSize = 11.sp, fontWeight = FontWeight.Medium)
            }
        }
        Icon(
            Icons.Outlined.FileDownload, t("Download"), tint = c.textMuted,
            modifier = Modifier.size(20.dp).clickable { scope.launch { openAttachment(context, channelId, meta) } }
        )
    }
}

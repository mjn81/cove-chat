package com.cove.chat.ui.screens

import android.graphics.Bitmap
import android.provider.Settings
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.CloudUpload
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.FileUpload
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ColorFilter
import androidx.compose.ui.graphics.ColorMatrix
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.ltr
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import kotlin.math.roundToInt

/** Live state of one outgoing file: what was picked, how many bytes went out and the time they took. */
@Stable
class UploadUi(val name: String, val total: Long, val isImage: Boolean, val preview: Bitmap?, val width: Int = 0, val height: Int = 0) {
    var sent by mutableLongStateOf(0L)
    var done by mutableStateOf(false)
    var failed by mutableStateOf(false)
    private val startNs = System.nanoTime()
    val fraction: Float get() = if (done) 1f else UploadLogic.fraction(sent, total)
    val bytesPerSec: Double get() {
        val s = (System.nanoTime() - startNs) / 1e9
        return if (s <= 0.0) 0.0 else sent / s
    }
    fun report(s: Long, t: Long) { sent = if (t > 0) (s.toDouble() / t * total).toLong().coerceAtMost(total) else s }
}

/** The progress card model of a cropped avatar / icon about to be uploaded: its bytes, size and dimensions. */
fun avatarUploadUi(name: String, bytes: ByteArray): UploadUi {
    val bmp = android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size)
    return UploadUi(name, bytes.size.toLong(), isImage = true, preview = bmp, width = bmp?.width ?: 0, height = bmp?.height ?: 0)
}

@Composable
private fun rememberReduceMotion(): Boolean {
    val ctx = LocalContext.current
    return remember { runCatching { Settings.Global.getFloat(ctx.contentResolver, Settings.Global.ANIMATOR_DURATION_SCALE, 1f) }.getOrDefault(1f) == 0f }
}

private val Mono = FontFamily.Monospace
private val UploadGreen = Color(0xFF1FA354)
private val UploadAmber = Color(0xFFC98A12)

private fun secLeftLabel(n: Int) = "$n ${t("sec")} ${t("left")}"

/**
 * Image upload card: a white rounded card whose picture "develops" from coarse pixel blocks (grey) to the full colour
 * picture as the progress rises, with the file name in mono, the speed and time left, "1.6 of 8.4 MB" and a thin
 * progress bar with a dithered leading edge. When done it reads "Uploaded - size - dimensions" with a close button.
 */
@Composable
fun ImageUploadCard(u: UploadUi, onClose: () -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val reduce = rememberReduceMotion()
    val target = u.fraction
    // Kept as State and read only in draw lambdas (or derived state), so the animation does not recompose the card per frame.
    val shown = animateFloatAsState(target, tween(if (reduce) 0 else 300), label = "uploadFraction")
    val shape = RoundedCornerShape(20.dp)
    Column(
        modifier.widthIn(max = 360.dp).fillMaxWidth().shadow(8.dp, shape, clip = false).clip(shape)
            .background(MaterialTheme.colorScheme.surface).padding(12.dp)
    ) {
        Box(Modifier.fillMaxWidth().aspectRatio(1.6f).clip(RoundedCornerShape(12.dp)).background(c.card)) {
            val bmp = u.preview
            if (bmp != null) DevelopingImage(bmp, shown) else Icon(Icons.Outlined.FileUpload, null, tint = c.textMuted, modifier = Modifier.align(Alignment.Center).size(32.dp))
        }
        Spacer(Modifier.height(10.dp))
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Text(u.name, color = c.textPrimary, fontFamily = Mono, fontSize = 13.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
            if (u.done) {
                Box(Modifier.size(28.dp).clip(RoundedCornerShape(8.dp)).background(c.card).clickable(onClick = onClose), contentAlignment = Alignment.Center) {
                    Icon(Icons.Outlined.Close, t("Close"), tint = c.textMuted, modifier = Modifier.size(16.dp))
                }
            } else {
                Text(
                    ltr("${UploadLogic.speedLabel(u.bytesPerSec)} MB/s") + " · " + ltr(secLeftLabel(UploadLogic.secondsLeft(u.sent, u.total, u.bytesPerSec))),
                    color = c.textMuted, fontSize = 12.sp, maxLines = 1
                )
            }
        }
        Spacer(Modifier.height(4.dp))
        if (u.done) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Outlined.Check, null, tint = UploadGreen, modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(4.dp))
                val dims = if (u.width > 0) " · " + ltr("${u.width} × ${u.height}") else ""
                Text(t("Uploaded") + " · " + ltr(UploadLogic.sizeLabel(u.total)) + dims, color = UploadGreen, fontSize = 12.sp)
            }
        } else {
            Text(ltr("${UploadLogic.mb(u.sent)} ${t("of")} ${UploadLogic.mb(u.total)} MB"), color = c.textMuted, fontSize = 12.sp)
        }
        Spacer(Modifier.height(8.dp))
        DitheredBar({ shown.value }, Modifier.fillMaxWidth().height(6.dp))
    }
}

/** Draws [bmp] pixelated to the block size for [fraction] and fading from grey to full colour. */
@Composable
private fun DevelopingImage(bmp: Bitmap, fraction: State<Float>) {
    // Only a change of block size (a handful of steps) recomposes; the colour fade is drawn straight from the State.
    val block by remember { derivedStateOf { UploadLogic.blockSize(fraction.value) } }
    val small = remember(bmp, block) {
        Bitmap.createScaledBitmap(bmp, maxOf(1, bmp.width / block), maxOf(1, bmp.height / block), true).asImageBitmap()
    }
    val matrix = remember { ColorMatrix() }
    Canvas(Modifier.fillMaxWidth().aspectRatio(1.6f)) {
        matrix.setToSaturation(UploadLogic.saturation(fraction.value))
        // Cover-crop to the 1.6 frame.
        val frame = size.width / size.height
        val sw = small.width.toFloat(); val sh = small.height.toFloat()
        val srcW: Float; val srcH: Float
        if (sw / sh > frame) { srcH = sh; srcW = sh * frame } else { srcW = sw; srcH = sw / frame }
        val sx = ((sw - srcW) / 2f).roundToInt(); val sy = ((sh - srcH) / 2f).roundToInt()
        drawImage(
            small, IntOffset(sx, sy), IntSize(srcW.roundToInt().coerceAtLeast(1), srcH.roundToInt().coerceAtLeast(1)),
            IntOffset.Zero, IntSize(size.width.roundToInt(), size.height.roundToInt()),
            filterQuality = FilterQuality.None, colorFilter = ColorFilter.colorMatrix(matrix)
        )
    }
}

/** Thin progress bar: solid up to the progress, then a stipple of dots that thins out over the next stretch. */
@Composable
private fun DitheredBar(fractionOf: () -> Float, modifier: Modifier) {
    val track = CoveTheme.extendedColors.border.copy(alpha = 0.5f)
    val ink = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.85f)
    Canvas(modifier) {
        val fraction = fractionOf()
        drawRoundRect(track, size = size, cornerRadius = androidx.compose.ui.geometry.CornerRadius(size.height / 2))
        val w = size.width * fraction
        drawRect(ink, Offset.Zero, Size(w, size.height))
        if (fraction in 0.001f..0.999f) {
            val dot = size.height / 3f
            val span = minOf(size.width - w, 28.dp.toPx())
            var x = w
            var col = 0
            while (x < w + span) {
                val density = 1f - (x - w) / span
                var row = 0
                var y = 0f
                while (y < size.height) {
                    if (((col + row) % 2 == 0) && ((col * 7 + row * 3) % 10) / 10f < density) drawRect(ink, Offset(x, y), Size(dot, dot))
                    y += dot; row++
                }
                x += dot; col++
            }
        }
    }
}

/**
 * File upload pill: a capsule with a cloud-upload segment and a label segment. A document icon with its type badge
 * slides along the pill with the percentage above it (amber near the end). On completion the pill fills green from the
 * start edge, then shrinks to a compact "Uploaded" pill with a small bubble burst. Under reduced motion it just
 * switches between states.
 */
@Composable
fun FileUploadPill(u: UploadUi, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val reduce = rememberReduceMotion()
    val shown = animateFloatAsState(u.fraction, tween(if (reduce) 0 else 250), label = "pillFraction")
    var compact by remember(u) { mutableStateOf(false) }
    val fill = animateFloatAsState(if (u.done) 1f else 0f, tween(if (reduce) 0 else 450, easing = FastOutSlowInEasing), label = "pillFill")
    // Derived so the pill recomposes when the whole percent or the phase changes, not on every animation frame.
    val percent by remember { derivedStateOf { UploadLogic.percent(shown.value) } }
    val amber by remember { derivedStateOf { UploadLogic.isAmber(shown.value) } }
    val travelling by remember { derivedStateOf { fill.value < 1f } }
    LaunchedEffect(u.done) { if (u.done) { kotlinx.coroutines.delay(if (reduce) 400 else 900); compact = true } }
    val ringShape = RoundedCornerShape(50)
    val sheet = MaterialTheme.colorScheme.surface
    Box(modifier.padding(vertical = 14.dp)) {
        if (compact) {
            Box {
                Row(
                    Modifier.shadow(6.dp, ringShape, clip = false).clip(ringShape).background(sheet).padding(3.dp).clip(ringShape).background(UploadGreen).padding(horizontal = 16.dp, vertical = 10.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Outlined.Check, null, tint = Color.White, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(t("Uploaded"), color = Color.White, fontSize = 15.sp, fontWeight = FontWeight.Medium)
                }
                if (!reduce) BubbleBurst(Modifier.align(Alignment.TopEnd))
            }
        } else {
            BoxWithConstraints(Modifier.fillMaxWidth().widthIn(max = 360.dp)) {
                val barW = maxWidth
                val iconW = 34.dp
                Row(
                    Modifier.fillMaxWidth().shadow(6.dp, ringShape, clip = false).clip(ringShape).background(sheet).padding(4.dp),
                    horizontalArrangement = Arrangement.spacedBy(4.dp)
                ) {
                    Box(Modifier.size(width = 52.dp, height = 44.dp).clip(RoundedCornerShape(topStartPercent = 50, bottomStartPercent = 50, topEndPercent = 20, bottomEndPercent = 20)).background(c.card), contentAlignment = Alignment.Center) {
                        Icon(Icons.Outlined.CloudUpload, null, tint = c.textPrimary, modifier = Modifier.size(20.dp))
                    }
                    Box(Modifier.weight(1f).height(44.dp).clip(RoundedCornerShape(topStartPercent = 20, bottomStartPercent = 20, topEndPercent = 50, bottomEndPercent = 50)).background(c.card), contentAlignment = Alignment.CenterStart) {
                        // Green sweep on completion, drawn behind the label without recomposing.
                        Box(Modifier.matchParentSize().drawBehind { drawRect(UploadGreen, size = Size(size.width * fill.value, size.height)) })
                        Text(u.name, color = c.textPrimary, fontSize = 15.sp, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(horizontal = 20.dp))
                    }
                }
                if (travelling) {
                    val travel = barW - iconW - 16.dp
                    Column(
                        Modifier.offset { androidx.compose.ui.unit.IntOffset((8.dp + travel * shown.value).roundToPx(), (-14).dp.roundToPx()) }
                            .graphicsLayer { alpha = 1f - fill.value },
                        horizontalAlignment = Alignment.CenterHorizontally
                    ) {
                        Text(
                            "$percent%", fontSize = 11.sp, fontWeight = FontWeight.Medium,
                            color = if (amber) UploadAmber else c.textMuted, modifier = Modifier.width(iconW), textAlign = androidx.compose.ui.text.style.TextAlign.Center
                        )
                        Box(Modifier.offset(y = 2.dp)) { DocumentIcon(u.name, Modifier.size(width = iconW, height = 44.dp)) }
                    }
                }
            }
        }
    }
}

/** Little bubbles rising off the corner of the finished pill. */
@Composable
private fun BubbleBurst(modifier: Modifier) {
    val t = animateFloatAsState(1f, tween(900), label = "burst")
    Box(modifier.size(24.dp).offset(x = 4.dp, y = (-14).dp)) {
        listOf(Triple(2.dp, 12f, 6.dp), Triple(10.dp, 22f, 9.dp), Triple(16.dp, 8f, 5.dp)).forEach { (x, rise, d) ->
            Box(
                Modifier.offset(x = x).size(d).graphicsLayer { translationY = -rise * t.value * density; alpha = 1f - t.value * 0.8f }.clip(CircleShape)
                    .background(UploadGreen.copy(alpha = 0.25f)).border(1.dp, UploadGreen, CircleShape)
            )
        }
    }
}

/**
 * A document icon: a white sheet with grey text lines and a type-coloured badge showing the extension. Used by the pill,
 * the pending preview and the document bubbles.
 */
@Composable
fun DocumentIcon(name: String, modifier: Modifier = Modifier) {
    val color = Color(UploadLogic.typeColor(name))
    val ink = CoveTheme.extendedColors.textMuted.copy(alpha = 0.35f)
    Box(modifier.clip(RoundedCornerShape(6.dp)).background(Color.White).border(1.dp, Color.Black.copy(alpha = 0.12f), RoundedCornerShape(6.dp))) {
        Column(Modifier.padding(start = 5.dp, top = 6.dp, end = 5.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Box(Modifier.fillMaxWidth(0.8f).height(2.dp).background(ink))
            Box(Modifier.fillMaxWidth().height(2.dp).background(ink))
            Box(Modifier.fillMaxWidth(0.6f).height(2.dp).background(ink))
        }
        Text(
            UploadLogic.badge(name), color = Color.White, fontSize = 7.sp, fontWeight = FontWeight.Bold, maxLines = 1,
            modifier = Modifier.align(Alignment.BottomStart).padding(start = 3.dp, bottom = 4.dp).clip(RoundedCornerShape(3.dp)).background(color).padding(horizontal = 3.dp, vertical = 1.dp)
        )
    }
}

/** The empty avatar / image picker: a dashed dot-grid card with the upload glyph and "Tap to choose an image". */
@Composable
fun ImagePickerCard(onClick: () -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val shape = RoundedCornerShape(20.dp)
    Box(modifier.fillMaxWidth().shadow(4.dp, shape, clip = false).clip(shape).background(MaterialTheme.colorScheme.surface).padding(10.dp)) {
        val dash = c.border
        val dot = c.border.copy(alpha = 0.6f)
        Box(
            Modifier.fillMaxWidth().height(150.dp).clip(RoundedCornerShape(14.dp)).clickable(onClick = onClick)
                .drawDots(dot, dash),
            contentAlignment = Alignment.Center
        ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                Box(Modifier.size(40.dp).shadow(2.dp, RoundedCornerShape(12.dp)).clip(RoundedCornerShape(12.dp)).background(MaterialTheme.colorScheme.surface), contentAlignment = Alignment.Center) {
                    Icon(Icons.Outlined.FileUpload, null, tint = c.textPrimary, modifier = Modifier.size(20.dp))
                }
                Spacer(Modifier.height(10.dp))
                Text("Tap to choose an image", color = c.textPrimary, fontSize = 14.sp, fontWeight = FontWeight.Medium)
            }
        }
    }
}

private fun Modifier.drawDots(dot: Color, dash: Color): Modifier = this.drawBehind {
    val step = 9.dp.toPx()
    var y = step
    while (y < size.height - step / 2) {
        var x = step
        while (x < size.width - step / 2) { drawCircle(dot, 0.9.dp.toPx(), Offset(x, y)); x += step }
        y += step
    }
    drawRoundRect(
        dash, style = Stroke(1.2.dp.toPx(), pathEffect = PathEffect.dashPathEffect(floatArrayOf(6.dp.toPx(), 4.dp.toPx()))),
        cornerRadius = androidx.compose.ui.geometry.CornerRadius(14.dp.toPx())
    )
}

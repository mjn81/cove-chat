package com.cove.chat.ui.screens

import android.graphics.Bitmap
import android.provider.Settings
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.LinearEasing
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
import androidx.compose.foundation.layout.fillMaxSize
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
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.FilterQuality
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.PathOperation
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.ltr
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlin.math.max
import kotlin.math.min
import kotlin.math.pow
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

private fun secLeftLabel(n: Int) = "$n ${t("sec")} ${t("left")}"

/**
 * Image upload card (the web client's re-pixel card): a rounded panel whose picture "develops" as the upload runs, 1-bit
 * dither, grey, colour blocks, fine pixels, sharp ([Repixel]), with the file name in mono, speed and time left,
 * "1.6 of 8.4 MB" and a thin progress bar with a dithered leading edge. When done it reads "Uploaded - size -
 * dimensions" with a close button; closing runs the picture backwards before the card goes.
 */
@Composable
fun ImageUploadCard(u: UploadUi, onClose: () -> Unit, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val reduce = rememberReduceMotion()
    // Kept as State and read only in draw lambdas, so the animation does not recompose the card per frame.
    val shown = animateFloatAsState(u.fraction, tween(if (reduce) 0 else 300), label = "uploadFraction")
    val leave = remember { Animatable(0f) }
    var closing by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val progress: () -> Float = { if (closing) (1f - leave.value).pow(1.5f) else shown.value }
    val shape = RoundedCornerShape(28.dp)
    Column(
        modifier.widthIn(max = 360.dp).fillMaxWidth().shadow(8.dp, shape, clip = false).clip(shape)
            .background(c.popover).border(1.dp, c.border.copy(alpha = 0.5f), shape).padding(12.dp)
    ) {
        Box(Modifier.fillMaxWidth().aspectRatio(1.6f).clip(RoundedCornerShape(20.dp)).background(c.card)) {
            val bmp = u.preview
            if (bmp != null) RePixelImage(bmp, progress, reduce, ink = c.textPrimary, paper = c.card, Modifier.fillMaxSize())
            else Icon(Icons.Outlined.FileUpload, null, tint = c.textMuted, modifier = Modifier.align(Alignment.Center).size(32.dp))
        }
        Spacer(Modifier.height(12.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 6.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(u.name, color = c.textPrimary, fontFamily = Mono, fontSize = 13.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
            if (u.done) {
                Box(
                    Modifier.size(28.dp).clip(RoundedCornerShape(8.dp)).background(c.accent).clickable(enabled = !closing) {
                        if (reduce) onClose() else {
                            closing = true
                            scope.launch { leave.animateTo(1f, tween(420, easing = LinearEasing)); onClose() }
                        }
                    },
                    contentAlignment = Alignment.Center
                ) {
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
        Row(Modifier.padding(horizontal = 6.dp), verticalAlignment = Alignment.CenterVertically) {
            if (u.done) {
                Icon(Icons.Outlined.Check, null, tint = c.success, modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(6.dp))
                val dims = if (u.width > 0) " · " + ltr("${u.width} × ${u.height}") else ""
                Text(t("Uploaded") + " · " + ltr(UploadLogic.sizeLabel(u.total)) + dims, color = c.success, fontSize = 12.sp)
            } else {
                Text(ltr("${UploadLogic.mb(u.sent)} ${t("of")} ${UploadLogic.mb(u.total)} MB"), color = c.textMuted, fontSize = 12.sp)
            }
        }
        Spacer(Modifier.height(10.dp))
        DitheredBar(progress, Modifier.padding(horizontal = 6.dp).fillMaxWidth().height(8.dp))
    }
}

/**
 * The picture scaled to [w] x [h] pixels, cropped to fill (like `object-fit: cover`). Large pictures are halved first so
 * the final scale is at most 2:1 and does not alias.
 */
internal fun coverPixels(bmp: Bitmap, w: Int, h: Int): Pixels {
    var src = bmp
    val k = max(w.toFloat() / bmp.width, h.toFloat() / bmp.height)
    if (k < 0.5f) src = Bitmap.createScaledBitmap(bmp, max(1, (bmp.width * k * 2).roundToInt()), max(1, (bmp.height * k * 2).roundToInt()), true)
    val s = max(w.toFloat() / src.width, h.toFloat() / src.height)
    val dw = src.width * s
    val dh = src.height * s
    val out = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
    val canvas = android.graphics.Canvas(out)
    canvas.drawColor(android.graphics.Color.WHITE)
    canvas.drawBitmap(src, null, android.graphics.RectF((w - dw) / 2f, (h - dh) / 2f, (w + dw) / 2f, (h + dh) / 2f), android.graphics.Paint(android.graphics.Paint.FILTER_BITMAP_FLAG))
    val px = IntArray(w * h)
    out.getPixels(px, 0, w, 0, 0, w, h)
    out.recycle()
    for (i in px.indices) px[i] = px[i] or (0xFF shl 24)
    return Pixels(w, h, px)
}

private fun Pixels.toImage(): ImageBitmap = Bitmap.createBitmap(data, width, height, Bitmap.Config.ARGB_8888).asImageBitmap()

/**
 * The picture "re-pixelling" as it uploads ([Repixel]). The 1-bit first look is built synchronously so the card is never
 * blank; the other looks are built off the main thread (Dispatchers.Default); a frame is composed, also off the main
 * thread, only when the front moves to a new whole percent, and the canvas redraws only then.
 */
@Composable
private fun RePixelImage(bmp: Bitmap, progress: () -> Float, reduce: Boolean, ink: Color, paper: Color, modifier: Modifier) {
    var size by remember { mutableStateOf(IntSize.Zero) }
    val scale = LocalDensity.current.density
    val inkArgb = ink.toArgb()
    val paperArgb = paper.toArgb()
    val base = remember(bmp, size) { if (size.width > 0 && size.height > 0) coverPixels(bmp, size.width, size.height) else null }
    val first = remember(base, inkArgb, paperArgb) { base?.let { Repixel.buildFirst(it, inkArgb, paperArgb, scale) } }
    var frame by remember(first) { mutableStateOf(first?.toImage()) }
    val stages by produceState<List<Pixels>?>(null, base, inkArgb, paperArgb, reduce) {
        value = null
        if (base != null && !reduce) value = withContext(Dispatchers.Default) { Repixel.buildStages(base, inkArgb, paperArgb, scale) }
    }
    val sharp = remember(base) { base?.toImage() }
    LaunchedEffect(stages) {
        val st = stages ?: return@LaunchedEffect
        val b = base ?: return@LaunchedEffect
        val w = b.width
        val h = b.height
        val out = IntArray(w * h)
        // Two bitmaps taking turns, so the one being drawn is never the one being written.
        val bitmaps = arrayOf(Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888), Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888))
        var flip = 0
        snapshotFlow { UploadLogic.frontStep(progress()) }.distinctUntilChanged().collectLatest { step ->
            val bm = bitmaps[flip]
            withContext(Dispatchers.Default) {
                Repixel.composeFrame(st, out, w, h, step / UploadLogic.FRONT_STEPS.toFloat(), scale)
                bm.setPixels(out, 0, w, 0, 0, w, h)
            }
            frame = bm.asImageBitmap()
            flip = flip xor 1
        }
    }
    Canvas(modifier.onSizeChanged { size = it }) {
        if (reduce) {
            sharp?.let { drawImage(it, alpha = 0.25f + 0.75f * progress().coerceIn(0f, 1f), filterQuality = FilterQuality.None) }
        } else {
            frame?.let { drawImage(it, filterQuality = FilterQuality.None) }
        }
    }
}

/** Thin progress bar: solid up to the progress, then a stipple of dots that thins out over the next stretch. */
@Composable
private fun DitheredBar(fractionOf: () -> Float, modifier: Modifier) {
    val track = CoveTheme.extendedColors.border.copy(alpha = 0.5f)
    val ink = MaterialTheme.colorScheme.primary
    val rtl = LocalLayoutDirection.current == LayoutDirection.Rtl
    Canvas(modifier) {
        val fraction = fractionOf().coerceIn(0f, 1f)
        val mirror = if (rtl) -1f else 1f
        scale(mirror, 1f, Offset(size.width / 2f, size.height / 2f)) {
            drawRoundRect(track, size = size, cornerRadius = CornerRadius(2.dp.toPx()))
            val edge = if (fraction >= 1f) 0f else 18.dp.toPx()
            val solid = (size.width * fraction - edge).coerceAtLeast(0f)
            drawRoundRect(ink, Offset.Zero, Size(solid, size.height), CornerRadius(2.dp.toPx()))
            if (edge > 0f && fraction > 0f) {
                val dot = size.height / 3f
                val span = min(edge, size.width - solid)
                var x = solid
                var col = 0
                while (x < solid + span) {
                    val density = 1f - (x - solid) / span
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
}

// ---------------------------------------------------------------------------------------------------------------------
// File pill
// ---------------------------------------------------------------------------------------------------------------------

private val PILL_H = 60.dp
private val PILL_BLOB = 52.dp
private val PILL_ICON_W = 30.dp
private val PILL_SEGMENT = 44.dp
private val PILL_INSET = 7.dp
private const val PILL_LABEL_SP = 14

/**
 * The capsule and the bulges around the document as ONE outline: the capsule united with a bump above and below
 * [centre] (the web's goo filter, drawn as a merged path, no blur per frame). A rounded bulb sits on the document and a
 * flared foot on each flat side melts it into the capsule; near a rounded end of the capsule the bulb alone is used.
 *
 * @param bumpTop height of the bump above the capsule, 0 for none.
 * @param bumpBottom height of the bump below the capsule.
 */
internal fun pillOutline(w: Float, h: Float, centre: Float, blob: Float, bumpTop: Float, bumpBottom: Float): Path {
    val r = h / 2f
    val capsule = Path().apply { addRoundRect(androidx.compose.ui.geometry.RoundRect(0f, 0f, w, h, CornerRadius(r))) }
    if (bumpTop <= 0.5f && bumpBottom <= 0.5f) return capsule
    val bw = blob * 0.55f
    val sw = blob * 0.9f
    // A flared foot is only used where it lands on the flat part of the capsule.
    val leftFoot = centre - bw >= r * 0.6f
    val rightFoot = centre + bw <= w - r * 0.6f
    fun bump(height: Float, down: Boolean): Path {
        // The bump below the capsule is the one above, mirrored about the middle of the capsule.
        fun y(v: Float) = if (down) h - v else v
        val bulb = Path().apply {
            addRoundRect(androidx.compose.ui.geometry.RoundRect(centre - sw / 2f, min(y(-height), r), centre + sw / 2f, max(y(-height), r), CornerRadius(sw / 2f)))
        }
        var out = bulb
        if (leftFoot) {
            val x0 = centre - bw
            out = Path.combine(PathOperation.Union, out, Path().apply {
                moveTo(x0, y(0f))
                cubicTo(x0 + bw * 0.5f, y(0f), centre - bw * 0.3f, y(-height), centre, y(-height))
                lineTo(centre, r); lineTo(x0, r); close()
            })
        }
        if (rightFoot) {
            val x1 = centre + bw
            out = Path.combine(PathOperation.Union, out, Path().apply {
                moveTo(centre, y(-height))
                cubicTo(centre + bw * 0.3f, y(-height), x1 - bw * 0.5f, y(0f), x1, y(0f))
                lineTo(x1, r); lineTo(centre, r); close()
            })
        }
        return out
    }
    var out = capsule
    if (bumpTop > 0.5f) out = Path.combine(PathOperation.Union, out, bump(bumpTop, false))
    if (bumpBottom > 0.5f) out = Path.combine(PathOperation.Union, out, bump(bumpBottom, true))
    return out
}

private fun DrawScope.pillSurface(path: Path, fill: Color, edge: Color, glow: Color) {
    // Soft drop shadow: a few strokes of growing width, shifted down, at low alpha (cheaper than a blur).
    translate(top = 7.dp.toPx()) {
        for (k in 1..6) drawPath(path, glow.copy(alpha = glow.alpha * 0.10f), style = Stroke(k * 2.dp.toPx(), join = StrokeJoin.Round))
        drawPath(path, glow.copy(alpha = glow.alpha * 0.18f))
    }
    drawPath(path, fill)
    drawPath(path, edge, style = Stroke(0.75.dp.toPx()))
}

private val EaseOutBack = CubicBezierEasing(0.34f, 1.4f, 0.64f, 1f)
private val EaseOutSoft = CubicBezierEasing(0f, 0f, 0.58f, 1f)

/**
 * File upload pill (the web client's), while uploading ONE capsule with no divider. The document bulges out of the
 * outline and slides along it with the progress, under the file name, which sits start-aligned after the cloud glyph; the
 * percentage rides above it (muted, warning from 70%, success at 100%). At 100% the bulb reaches the end, then the success
 * colour fills the capsule from the start side with a check, and it settles into a compact "Uploaded" pill with a few
 * bubbles. Under reduced motion the states just switch. Mirrors in right-to-left layouts.
 */
@Composable
fun FileUploadPill(u: UploadUi, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val reduce = rememberReduceMotion()
    val rtl = LocalLayoutDirection.current == LayoutDirection.Rtl
    val progress = animateFloatAsState(u.fraction, tween(if (reduce) 0 else 260, easing = LinearEasing), label = "pillFraction")
    val hold = remember { Animatable(0f) }
    LaunchedEffect(u.done) { hold.animateTo(if (u.done) 0f else 1f, tween(if (reduce) 0 else 500, easing = EaseOutBack)) }
    val fill = animateFloatAsState(if (u.done) 1f else 0f, tween(if (reduce) 0 else 600, easing = EaseOutSoft), label = "pillFill")
    var shrunk by remember(u) { mutableStateOf(false) }
    LaunchedEffect(u.done) { if (u.done) { delay(if (reduce) 0 else 650); shrunk = true } }
    val shrink = animateFloatAsState(if (shrunk) 1f else 0f, tween(if (reduce) 0 else 450, easing = CubicBezierEasing(0.34f, 1.3f, 0.64f, 1f)), label = "pillShrink")
    val nameAlpha = animateFloatAsState(if (u.done || u.fraction >= 1f) 0f else 1f, tween(if (reduce) 0 else 300), label = "pillName")
    val bubbles = remember(u) { List(PILL_BUBBLES.size) { Animatable(0f) } }
    LaunchedEffect(shrunk) {
        if (shrunk && !reduce) PILL_BUBBLES.forEachIndexed { i, b -> launch { delay(b.delay.toLong()); bubbles[i].animateTo(1f, tween(900, easing = EaseOutSoft)) } }
    }
    val percent by remember { androidx.compose.runtime.derivedStateOf { UploadLogic.percent(progress.value) } }
    val tone by remember { androidx.compose.runtime.derivedStateOf { UploadLogic.percentTone(progress.value) } }
    val surface = c.card
    val segment = MaterialTheme.colorScheme.secondary

    BoxWithConstraints(modifier.fillMaxWidth().padding(top = 30.dp, bottom = 14.dp), contentAlignment = Alignment.Center) {
        val full = min(maxWidth.value, 280f)
        val width = (full + (150f - full) * shrink.value).dp
        val labelStyle = TextStyle(fontSize = PILL_LABEL_SP.sp)
        Box(Modifier.width(width).height(PILL_H)) {
            // Outline layer: capsule and bulges fused into one path, then the inner segment (a single capsule, no divider).
            Box(Modifier.fillMaxSize().drawBehind {
                val w = size.width
                val h = size.height
                val blob = PILL_BLOB.toPx()
                val travel = max(0f, w - blob) * progress.value.coerceIn(0f, 1f)
                val bump = (h * 0.2f).roundToInt() * hold.value.coerceIn(0f, 1.3f)
                val path = pillOutline(w, h, blob / 2f + travel, blob, bump, bump)
                scale(if (rtl) -1f else 1f, 1f, Offset(w / 2f, h / 2f)) {
                    pillSurface(path, surface, c.border, c.textPrimary.copy(alpha = 0.16f))
                    val inset = PILL_INSET.toPx()
                    val a = 1f - shrink.value
                    if (a > 0f) drawRoundRect(segment.copy(alpha = a), Offset(inset, inset), Size(w - inset * 2, h - inset * 2), CornerRadius((h - inset * 2) / 2f))
                }
            })
            // The upload glyph at the start of the capsule.
            Box(
                Modifier.align(Alignment.CenterStart).padding(start = PILL_INSET).width(PILL_SEGMENT)
                    .graphicsLayer { alpha = (1f - shrink.value) * (1f - fill.value) },
                contentAlignment = Alignment.Center
            ) { Icon(Icons.Outlined.CloudUpload, null, tint = c.textPrimary, modifier = Modifier.size(17.dp)) }
            // The document and its percentage, sliding along the capsule (under the file name).
            Box(
                Modifier.align(Alignment.CenterStart).width(PILL_BLOB)
                    .offset { IntOffset((max(0f, width.toPx() - PILL_BLOB.toPx()) * progress.value.coerceIn(0f, 1f)).roundToInt(), 0) },
                contentAlignment = Alignment.Center
            ) {
                // Separate layers: a faded layer is clipped to its own bounds, and the percentage sits outside the capsule.
                Text(
                    "$percent%", fontSize = 15.sp, fontWeight = FontWeight.SemiBold, maxLines = 1, softWrap = false,
                    color = when (tone) { UploadLogic.PercentTone.Success -> c.success; UploadLogic.PercentTone.Warning -> c.warning; else -> c.textMuted },
                    style = TextStyle(textDirection = TextDirection.Ltr),
                    modifier = Modifier.offset(y = (-34).dp).graphicsLayer { alpha = hold.value.coerceIn(0f, 1f) }
                )
                DocumentIcon(
                    u.name,
                    Modifier.width(PILL_ICON_W).height(PILL_ICON_W * 1.25f)
                        .graphicsLayer { alpha = 0.62f * hold.value.coerceIn(0f, 1f); translationY = -(1f - hold.value.coerceIn(0f, 1f)) * 1.2f * PILL_ICON_W.toPx() }
                )
            }
            // The file name, start-aligned just after the cloud glyph, above the document.
            Text(
                u.name, color = c.textPrimary, fontSize = PILL_LABEL_SP.sp, fontWeight = FontWeight.Medium, maxLines = 1, overflow = TextOverflow.Ellipsis,
                style = labelStyle.copy(textDirection = TextDirection.Content),
                modifier = Modifier.align(Alignment.CenterStart).padding(start = PILL_INSET + PILL_SEGMENT + 20.dp, end = PILL_INSET + 20.dp)
                    .graphicsLayer { alpha = nameAlpha.value * (1f - shrink.value) }
            )
            // Success fill, growing from the start side; the "Uploaded" label shows once the pill has shrunk.
            Box(Modifier.fillMaxSize().padding(PILL_INSET).clip(CircleShape)) {
                Box(
                    Modifier.fillMaxSize().graphicsLayer {
                        transformOrigin = TransformOrigin(if (rtl) 1f else 0f, 0.5f)
                        if (reduce) alpha = fill.value else scaleX = fill.value
                    }.background(c.success),
                    contentAlignment = Alignment.Center
                ) {
                    Row(Modifier.graphicsLayer { alpha = shrink.value }, verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Outlined.Check, null, tint = c.successForeground, modifier = Modifier.size(15.dp))
                        Spacer(Modifier.width(8.dp))
                        Text(t("Uploaded"), color = c.successForeground, fontSize = PILL_LABEL_SP.sp, fontWeight = FontWeight.SemiBold, maxLines = 1)
                    }
                }
            }
            // The big check that pops in while the fill is solid and the pill has not shrunk yet.
            Icon(
                Icons.Outlined.Check, null, tint = c.successForeground,
                modifier = Modifier.align(Alignment.Center).size(24.dp).graphicsLayer {
                    val k = fill.value * (1f - shrink.value)
                    alpha = k; scaleX = 0.5f + 0.5f * k; scaleY = 0.5f + 0.5f * k
                }
            )
            // Bubbles that rise off the compact pill.
            if (shrunk) Canvas(Modifier.fillMaxSize()) {
                PILL_BUBBLES.forEachIndexed { i, b ->
                    val t = bubbles[i].value
                    if (t <= 0f) return@forEachIndexed
                    val alpha = if (t < 0.25f) t / 0.25f else 1f - (t - 0.25f) / 0.75f
                    val x = size.width * b.x / 100f
                    val centre = Offset(if (rtl) size.width - x else x, -1.dp.toPx() + (6f - 40f * t).dp.toPx() + b.size.dp.toPx() / 2f)
                    val radius = b.size.dp.toPx() / 2f * (0.4f + 0.6f * t)
                    drawCircle(c.success.copy(alpha = 0.2f * alpha), radius, centre)
                    drawCircle(c.success.copy(alpha = 0.6f * alpha), radius, centre, style = Stroke(1.dp.toPx()))
                }
            }
        }
    }
}

private class PillBubble(val x: Float, val delay: Int, val size: Float)

private val PILL_BUBBLES = listOf(PillBubble(78f, 0, 9f), PillBubble(88f, 90, 6f), PillBubble(70f, 170, 5f))

/** Theme colours of a document icon's badge: background and text, by file kind (the web `badgeClass`). */
@Composable
private fun badgeColors(kind: UploadLogic.Kind): Pair<Color, Color> {
    val c = CoveTheme.extendedColors
    val scheme = MaterialTheme.colorScheme
    return when (kind) {
        UploadLogic.Kind.Pdf -> scheme.error to scheme.onError
        UploadLogic.Kind.Doc -> scheme.primary to scheme.onPrimary
        UploadLogic.Kind.Sheet -> c.success to c.successForeground
        UploadLogic.Kind.Slides -> c.warning to (if (c.warning.luminance() > 0.5f) Color(0xFF1A1200) else Color.White)
        UploadLogic.Kind.Other -> c.textMuted to c.chatCanvas
    }
}

private fun Color.luminance(): Float = 0.299f * red + 0.587f * green + 0.114f * blue

/**
 * A document icon (the web `FileTypeIcon`): a 4:5 page with a folded corner, grey text lines and a badge showing the
 * extension, coloured by file kind from theme tokens. Used by the pill, the pending preview and the document bubbles.
 */
@Composable
fun DocumentIcon(name: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    val (badgeBg, badgeFg) = badgeColors(UploadLogic.kind(name))
    val page = c.popover
    val edge = c.border
    val lines = c.textMuted.copy(alpha = 0.25f)
    BoxWithConstraints(modifier) {
        val w = maxWidth
        val h = maxHeight
        Canvas(Modifier.fillMaxSize()) {
            val k = size.width / 44f
            scale(k, k, Offset.Zero) {
                val outline = Path().apply {
                    moveTo(5f, 1.5f); lineTo(29.5f, 1.5f); lineTo(42.5f, 14.5f); lineTo(42.5f, 50f)
                    arcTo(Rect(35.5f, 46.5f, 42.5f, 53.5f), 0f, 90f, false)
                    lineTo(5f, 53.5f)
                    arcTo(Rect(1.5f, 46.5f, 8.5f, 53.5f), 90f, 90f, false)
                    lineTo(1.5f, 5f)
                    arcTo(Rect(1.5f, 1.5f, 8.5f, 8.5f), 180f, 90f, false)
                    close()
                }
                translate(top = 1f) { drawPath(outline, Color.Black.copy(alpha = 0.10f)) }
                drawPath(outline, page)
                drawPath(outline, edge, style = Stroke(1.5f))
                val fold = Path().apply {
                    moveTo(29.5f, 1.5f); lineTo(29.5f, 11f)
                    arcTo(Rect(29.5f, 7.5f, 36.5f, 14.5f), 180f, -90f, false)
                    lineTo(42.5f, 14.5f)
                }
                drawPath(fold, edge, style = Stroke(1.5f))
                drawRoundRect(lines, Offset(8f, 14f), Size(19f, 3f), CornerRadius(1.5f))
                drawRoundRect(lines, Offset(8f, 21f), Size(26f, 3f), CornerRadius(1.5f))
                drawRoundRect(lines, Offset(8f, 28f), Size(15f, 3f), CornerRadius(1.5f))
            }
        }
        val fontSp = max(6f, (w.value * 0.2f).roundToInt().toFloat())
        Text(
            UploadLogic.badge(name), color = badgeFg, fontSize = fontSp.sp, lineHeight = fontSp.sp, fontWeight = FontWeight.Bold, maxLines = 1, softWrap = false,
            letterSpacing = 0.4.sp, style = TextStyle(textDirection = TextDirection.Ltr),
            modifier = Modifier.align(Alignment.BottomStart).padding(start = w * 0.12f, bottom = h * 0.10f)
                .clip(RoundedCornerShape(3.dp)).background(badgeBg).padding(horizontal = (fontSp * 0.28f).dp, vertical = (fontSp * 0.08f).dp)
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
        cornerRadius = CornerRadius(14.dp.toPx())
    )
}

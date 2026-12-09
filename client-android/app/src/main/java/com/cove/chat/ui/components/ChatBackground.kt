package com.cove.chat.ui.components

import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapShader
import android.graphics.Canvas
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PorterDuff
import android.graphics.PorterDuffColorFilter
import android.graphics.Shader
import androidx.compose.foundation.layout.Box
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.graphics.drawscope.drawIntoCanvas
import androidx.compose.ui.graphics.nativeCanvas
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import androidx.core.graphics.PathParser
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import com.cove.chat.themes.ChatBackground
import com.cove.chat.themes.ChatWallpaper
import com.cove.chat.themes.ChatWallpapers
import com.cove.chat.themes.ImageFit
import com.cove.chat.themes.ThemeColor
import com.cove.chat.themes.ThemeState
import com.cove.chat.ui.theme.CoveTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** Ids shared with the web client's `chatBackground` setting (`app.slice.ts`). */
val ChatBackgroundIds = listOf("none") + com.cove.chat.themes.ChatPatternIds

/** Picker label of a pattern (translated through [t]); the Cove set is called "Coastal", like on the web. */
fun chatBackgroundLabel(id: String): String = when (id) {
    "theme" -> "Theme"
    "cove" -> "Coastal"
    else -> id.replaceFirstChar { it.uppercase() }
}

/** The chosen chat background id (persisted in `PreferencesManager.chatBackground`). */
object ChatBackgroundSettings {
    var id by mutableStateOf("theme")
}

/** Message layout choice (persisted in `PreferencesManager.messageLayout`): bubbles by default, or the flat rows. */
object MessageLayoutSettings {
    var bubbles by mutableStateOf(true)
}

/** Icon style choice (persisted in `PreferencesManager.iconStyle`): Standard line icons by default, or the hand-drawn set. */
object IconStyleSettings {
    var handDrawn by mutableStateOf(false)
}

/**
 * Doodle tile for one pattern. The web client masks `client-web/src/assets/patterns` SVGs at 360x740 css px;
 * converted copies (path data with transforms baked in, see the `assets/patterns` text files) are rasterised
 * once into a single bitmap and tiled by a [BitmapShader], so scrolling never re-parses or re-draws any path.
 */
private object PatternTiles {
    private const val TILE_W_DP = 360f
    private const val TILE_H_DP = 740f
    private const val STROKE = 4f // viewBox units; slightly bolder than the source's 3 so it survives the downscale

    private var cachedId: String? = null
    private var cachedScale = 0f
    private var cached: Bitmap? = null

    /** Rasterises [id] at [scale] px per dp (capped at 3 to bound memory at ~9.6 MB). Call off the main thread. */
    @Synchronized
    fun load(context: Context, id: String, scale: Float): Bitmap? {
        if (cachedId == id && cachedScale == scale) return cached
        val w = (TILE_W_DP * scale).toInt()
        val h = (TILE_H_DP * scale).toInt()
        val bmp = runCatching {
            val lines = context.assets.open("patterns/$id.txt").bufferedReader().use { it.readLines() }
            val vb = lines.first().removePrefix("#viewbox ").split(' ')
            val sx = w / vb[0].toFloat()
            val sy = h / vb[1].toFloat()
            val out = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888)
            val canvas = Canvas(out)
            // The Recraft sticker sets (cove, botanical, ...) are filled shapes with cut-outs, not Lucide strokes.
            if (lines.getOrNull(1)?.startsWith("#sym") == true) { drawStickers(lines, canvas, sx, sy); return@runCatching out }
            val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
                style = Paint.Style.STROKE
                strokeCap = Paint.Cap.ROUND
                strokeJoin = Paint.Join.ROUND
                strokeWidth = STROKE * (sx + sy) / 2f
                color = 0xFF000000.toInt()
            }
            val m = FloatArray(9)
            val matrix = Matrix()
            for (i in 1 until lines.size) {
                val line = lines[i]
                val bar = line.indexOf('|')
                if (bar < 0) continue
                val path: Path = runCatching { PathParser.createPathFromPathData(line.substring(bar + 1)) }.getOrNull() ?: continue
                val v = line.substring(0, bar).split(' ').map { it.toFloat() }
                // SVG matrix(a b c d e f) -> android 3x3, then scaled from viewBox units to bitmap pixels.
                m[0] = v[0] * sx; m[1] = v[2] * sx; m[2] = v[4] * sx
                m[3] = v[1] * sy; m[4] = v[3] * sy; m[5] = v[5] * sy
                m[6] = 0f; m[7] = 0f; m[8] = 1f
                matrix.setValues(m)
                path.transform(matrix)
                canvas.drawPath(path, paint)
            }
            out
        }.getOrNull()
        cachedId = id; cachedScale = scale; cached = bmp
        return bmp
    }
}

/**
 * Draws a sticker pattern (see `scripts/gen-chat-patterns.mjs`): every `#use` places a symbol's pieces under a matrix; a
 * piece is filled and/or stroked in white, or in black, which cuts the details out of what is already drawn (the web
 * renders the same shapes as a luminance mask).
 */
private fun drawStickers(lines: List<String>, canvas: Canvas, sx: Float, sy: Float) {
    class Piece(val fill: Char, val stroke: Char, val width: Float, val path: Path)
    val symbols = HashMap<String, MutableList<Piece>>()
    var current: MutableList<Piece>? = null
    val white = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFFFFFFF.toInt() }
    val clear = Paint(Paint.ANTI_ALIAS_FLAG).apply { xfermode = android.graphics.PorterDuffXfermode(PorterDuff.Mode.CLEAR) }
    val m = FloatArray(9)
    val matrix = Matrix()
    val avg = (sx + sy) / 2f
    for (i in 1 until lines.size) {
        val line = lines[i]
        when {
            line.startsWith("#sym ") -> current = symbols.getOrPut(line.substring(5).trim()) { mutableListOf() }
            line.startsWith("P ") -> {
                val bar = line.indexOf('|')
                val head = line.substring(2, bar).split(' ')
                val path = runCatching { PathParser.createPathFromPathData(line.substring(bar + 1)) }.getOrNull() ?: continue
                current?.add(Piece(head[0][0], head[1][0], head[2].toFloat(), path))
            }
            line.startsWith("#use ") -> {
                val parts = line.split(' ')
                val v = FloatArray(6) { parts[2 + it].toFloat() }
                m[0] = v[0] * sx; m[1] = v[2] * sx; m[2] = v[4] * sx
                m[3] = v[1] * sy; m[4] = v[3] * sy; m[5] = v[5] * sy
                m[6] = 0f; m[7] = 0f; m[8] = 1f
                matrix.setValues(m)
                val k = kotlin.math.sqrt(kotlin.math.abs(v[0] * v[3] - v[1] * v[2])) * avg
                // Optional stroke of this placement ("w|k width"), which pieces whose own stroke is `i` (inherit) take, like an SVG <use> stroke.
                val useStroke = parts.getOrNull(8)?.firstOrNull() ?: 'n'
                val useWidth = parts.getOrNull(9)?.toFloatOrNull() ?: 0f
                for (p in symbols[parts[1]] ?: continue) {
                    val path = Path(p.path).also { it.transform(matrix) }
                    if (p.fill != 'n') {
                        val paint = if (p.fill == 'k') clear else white
                        paint.style = Paint.Style.FILL
                        canvas.drawPath(path, paint)
                    }
                    val stroke = if (p.stroke == 'i') useStroke else p.stroke
                    val width = if (p.stroke == 'i') useWidth else p.width
                    if (stroke != 'n' && width > 0f) {
                        val paint = if (stroke == 'k') clear else white
                        paint.style = Paint.Style.STROKE
                        paint.strokeJoin = Paint.Join.ROUND
                        paint.strokeWidth = width * k
                        canvas.drawPath(path, paint)
                    }
                }
            }
        }
    }
}

/** The id that selects the active theme's own background instead of a doodle pattern. */
private const val THEME_BACKGROUND_ID = "theme"

/**
 * Draws the selected chat background behind this composable: the tile is built once on a background thread, then
 * painted as one shader-filled rect tinted with the foreground colour at very low alpha, so it follows the theme
 * and costs one GPU draw per frame. Does nothing for `none`. `theme` draws the active (or previewed) theme's own
 * background: a pattern, flat colour, gradient or image from its `.covetheme` assets.
 */
@Composable
fun Modifier.chatBackgroundPattern(id: String = ChatBackgroundSettings.id, alpha: Float = 0.035f, wallpaper: Boolean = true): Modifier {
    // While a theme preview runs, show that theme's background even if the user's own choice is a pattern.
    val effectiveId = if (id == ChatBackgroundSettings.id && ThemeState.preview != null) THEME_BACKGROUND_ID else id
    if (effectiveId == THEME_BACKGROUND_ID) return themeBackground(alpha, wallpaper)
    return patternBackground(effectiveId, alpha, wallpaper)
}

/** What the "theme" choice shows: the theme's own background, else the default doodle wallpaper. */
private fun themeConfig(): ChatBackground = ThemeState.effective.chat?.background ?: ChatBackground.Pattern(ChatWallpapers.DEFAULT_PATTERN)

/** The pattern id the active choice draws as a doodle wallpaper, or null when it is a colour, gradient, image or nothing. */
@Composable
fun activeWallpaperPattern(id: String = ChatBackgroundSettings.id): String? {
    val effectiveId = if (id == ChatBackgroundSettings.id && ThemeState.preview != null) THEME_BACKGROUND_ID else id
    if (effectiveId != THEME_BACKGROUND_ID) return effectiveId.takeIf { it in ChatBackgroundIds }
    return (themeConfig() as? ChatBackground.Pattern)?.pattern?.takeIf { it in ChatBackgroundIds }
}

/** The wallpaper colours of the theme on screen (the preview's while one runs): authored for Cove and Telegram, derived otherwise. */
@Composable
fun rememberWallpaper(): ChatWallpaper {
    val resolved = ThemeState.resolved
    val id = ThemeState.effective.id
    return remember(id, resolved) { ChatWallpapers.forTheme(id, resolved) }
}

/**
 * Opacity of the translucent card that carries text sitting on the wallpaper (date chips, service lines, the start-of-chat
 * block): 85% of the card colour, 92% over a photograph where the usual wash would let it show through (web `--chat-pill-alpha`).
 */
@Composable
fun chatPillAlpha(): Float {
    val onPhoto = ChatBackgroundSettings.id == THEME_BACKGROUND_ID || ThemeState.preview != null
    return if (onPhoto && themeConfig() is ChatBackground.Image) 0.92f else 0.85f
}

/**
 * The readable card behind centre text on the wallpaper: [alpha] of the card colour with the hairline border of the web's
 * `bg-card/85 border-border/40`. The web adds a backdrop blur; Compose has no cheap blur of what is behind a node, so the
 * card is simply a little more opaque than a blurred one would need to be.
 */
@Composable
fun Modifier.chatCard(shape: androidx.compose.ui.graphics.Shape, alpha: Float = chatPillAlpha()): Modifier {
    val c = CoveTheme.extendedColors
    return this.clip(shape).background(c.card.copy(alpha = alpha)).border(1.dp, c.border.copy(alpha = 0.4f), shape)
}

/**
 * Colour stops of the clearing: solid to 45% of the radius, then the alpha falls along a smootherstep curve over many stops.
 * Two linear stops leave a visible kink where the fade starts and a coarse 8-bit step per ring on a dark base; an eased curve
 * with a stop every few percent has no kink and changes alpha by well under one level between neighbouring rings.
 */
internal fun clearingStops(base: Color): Array<Pair<Float, Color>> {
    val solid = 0.45f
    val steps = 24
    return Array(steps + 2) { i ->
        if (i == 0) 0f to base
        else {
            val t = (i - 1) / steps.toFloat()
            val pos = solid + (1f - solid) * t
            val e = t * t * t * (t * (t * 6f - 15f) + 10f)
            pos to base.copy(alpha = 1f - e)
        }
    }
}

/**
 * Fades the wallpaper pattern out in a soft elliptical clearing behind centre text (the empty chat pane, the start-of-chat
 * block): the base colour is solid over the middle ~45% and feathers to nothing at the edge, about 420 x 260 dp, so the
 * text sits on the clean base instead of on a card.
 */
@Composable
fun Modifier.wallpaperClearing(): Modifier {
    val base = Color(ThemeColor.tripletToArgb(rememberWallpaper().base))
    return this.drawBehind {
        // Sized from the text block: the box's corners sit inside the solid core, so no pattern runs behind a letter.
        val rx = maxOf(210.dp.toPx(), size.width / 2f * 1.3f + 40.dp.toPx())
        val ry = maxOf(130.dp.toPx(), size.height / 2f * 1.5f + 30.dp.toPx())
        val cx = size.width / 2f
        val cy = size.height / 2f
        val brush = Brush.radialGradient(
            colorStops = clearingStops(base), center = androidx.compose.ui.geometry.Offset.Zero, radius = rx
        )
        withTransform({
            translate(cx, cy)
            scale(1f, ry / rx, androidx.compose.ui.geometry.Offset.Zero)
        }) { drawCircle(brush, radius = rx, center = androidx.compose.ui.geometry.Offset.Zero) }
    }
}

@Composable
private fun Modifier.themeBackground(alpha: Float, wallpaper: Boolean): Modifier {
    val cfg = themeConfig()
    return when (cfg) {
        ChatBackground.None -> if (wallpaper) patternBackground("none", alpha, true) else this
        is ChatBackground.Pattern -> patternBackground(cfg.pattern, alpha, wallpaper)
        is ChatBackground.Color -> this.background(Color(ThemeColor.tripletToArgb(cfg.color)))
        is ChatBackground.Gradient -> {
            val from = Color(ThemeColor.tripletToArgb(cfg.from))
            val to = Color(ThemeColor.tripletToArgb(cfg.to))
            // CSS angle: 0deg points up, 180deg (the default) runs top to bottom.
            this.drawBehind {
                val rad = Math.toRadians(cfg.angle.toDouble())
                val dx = Math.sin(rad).toFloat()
                val dy = -Math.cos(rad).toFloat()
                val half = (Math.abs(size.width * dx) + Math.abs(size.height * dy)) / 2f
                val mid = androidx.compose.ui.geometry.Offset(size.width / 2f, size.height / 2f)
                val d = androidx.compose.ui.geometry.Offset(dx * half, dy * half)
                drawRect(Brush.linearGradient(listOf(from, to), start = mid - d, end = mid + d))
            }
        }
        is ChatBackground.Image -> {
            val asset = ThemeState.effectiveAssets[cfg.asset] ?: return this
            val image by produceState<ImageBitmap?>(null, asset) {
                value = withContext(Dispatchers.Default) { decodeThemeImage(asset.bytes, cfg.blur) }
            }
            val bmp = image ?: return this
            this.drawBehind { drawThemeImage(bmp, cfg) }
        }
    }
}

/** Decodes a theme image (already sniffed and bounded) at a size the screen can use; blur is a down/up-scale blur. */
private fun decodeThemeImage(bytes: ByteArray, blur: Float): ImageBitmap? {
    val bounds = android.graphics.BitmapFactory.Options().apply { inJustDecodeBounds = true }
    android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, bounds)
    var sample = 1
    while (bounds.outWidth / sample > 2048 || bounds.outHeight / sample > 2048) sample *= 2
    val bmp = android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, android.graphics.BitmapFactory.Options().apply { inSampleSize = sample }) ?: return null
    if (blur <= 0f) return bmp.asImageBitmap()
    // Cheap blur that works on every API level: shrink, then draw back up with bilinear filtering.
    val k = 1f + blur / 2f
    return Bitmap.createScaledBitmap(bmp, maxOf(1, (bmp.width / k).toInt()), maxOf(1, (bmp.height / k).toInt()), true).asImageBitmap()
}

private fun androidx.compose.ui.graphics.drawscope.DrawScope.drawThemeImage(img: ImageBitmap, cfg: ChatBackground.Image) {
    val w = size.width
    val h = size.height
    val iw = img.width.toFloat()
    val ih = img.height.toFloat()
    when (cfg.fit) {
        ImageFit.Cover, ImageFit.Contain -> {
            val scale = if (cfg.fit == ImageFit.Cover) maxOf(w / iw, h / ih) else minOf(w / iw, h / ih)
            val dw = (iw * scale).toInt()
            val dh = (ih * scale).toInt()
            drawImage(
                img, dstOffset = androidx.compose.ui.unit.IntOffset(((w - dw) / 2).toInt(), ((h - dh) / 2).toInt()),
                dstSize = androidx.compose.ui.unit.IntSize(dw, dh), alpha = cfg.opacity,
                filterQuality = androidx.compose.ui.graphics.FilterQuality.Medium,
            )
        }
        ImageFit.Tile -> {
            var y = 0f
            while (y < h) {
                var x = 0f
                while (x < w) { drawImage(img, topLeft = androidx.compose.ui.geometry.Offset(x, y), alpha = cfg.opacity); x += iw }
                y += ih
            }
        }
    }
}

/**
 * Bakes the whole wallpaper into one opaque bitmap, once: the calm base, then the doodle tile used as a mask over the
 * multi-colour gradient (135deg, like the web's CSS), laid over the base at the wallpaper's opacity. Scrolling and
 * recomposition afterwards cost a single image draw. Call off the main thread.
 */
private fun renderWallpaper(tile: Bitmap, tileScale: Float, density: Float, wPx: Int, hPx: Int, w: ChatWallpaper): Bitmap {
    val out = Bitmap.createBitmap(wPx, hPx, Bitmap.Config.ARGB_8888)
    val canvas = Canvas(out)
    canvas.drawColor(ThemeColor.tripletToArgb(w.base))
    val layer = canvas.saveLayerAlpha(0f, 0f, wPx.toFloat(), hPx.toFloat(), (w.opacity * 255).toInt().coerceIn(0, 255))
    val mask = Paint(Paint.FILTER_BITMAP_FLAG).apply {
        shader = BitmapShader(tile, Shader.TileMode.REPEAT, Shader.TileMode.REPEAT)
            .apply { setLocalMatrix(Matrix().apply { setScale(density / tileScale, density / tileScale) }) }
    }
    canvas.drawRect(0f, 0f, wPx.toFloat(), hPx.toFloat(), mask)
    // CSS linear-gradient(135deg): runs towards the bottom-right; its length makes the corners hit the end stops.
    val rad = Math.toRadians(135.0)
    val dx = Math.sin(rad).toFloat()
    val dy = (-Math.cos(rad)).toFloat()
    val half = (Math.abs(wPx * dx) + Math.abs(hPx * dy)) / 2f
    val cx = wPx / 2f
    val cy = hPx / 2f
    val n = w.fill.size
    val grad = Paint().apply {
        shader = android.graphics.LinearGradient(
            cx - dx * half, cy - dy * half, cx + dx * half, cy + dy * half,
            IntArray(n) { ThemeColor.tripletToArgb(w.fill[it]) }, FloatArray(n) { it.toFloat() / (n - 1) }, Shader.TileMode.CLAMP
        )
        xfermode = android.graphics.PorterDuffXfermode(PorterDuff.Mode.SRC_IN)
    }
    canvas.drawRect(0f, 0f, wPx.toFloat(), hPx.toFloat(), grad)
    canvas.restoreToCount(layer)
    return out
}

/** The wallpaper bitmap for a pattern at a pixel size, built on a background thread; null until ready. */
@Composable
private fun rememberWallpaperBitmap(id: String, wPx: Int, hPx: Int, w: ChatWallpaper): ImageBitmap? {
    val context = LocalContext.current.applicationContext
    val density = LocalDensity.current.density
    val scale = minOf(density, 3f)
    val bitmap by produceState<ImageBitmap?>(null, id, wPx, hPx, w, density) {
        if (wPx <= 0 || hPx <= 0) return@produceState
        value = withContext(Dispatchers.Default) {
            PatternTiles.load(context, id, scale)?.let { renderWallpaper(it, scale, density, wPx, hPx, w).asImageBitmap() }
        }
    }
    return bitmap
}

/**
 * The chat wallpaper as its own layer behind the message list (not part of the scrolling content). Sized to the whole
 * screen, so the keyboard resizing the chat never rebuilds it, and drawn from the top-left of the layer.
 */
@Composable
fun ChatWallpaperLayer(modifier: Modifier = Modifier) {
    val pattern = activeWallpaperPattern()
    val w = rememberWallpaper()
    val cfg = LocalConfiguration.current
    val density = LocalDensity.current.density
    val wPx = (cfg.screenWidthDp * density).toInt()
    val hPx = (cfg.screenHeightDp * density).toInt()
    val base = Color(ThemeColor.tripletToArgb(w.base))
    // A colour, gradient, image or "none" keeps its modifier; only a doodle pattern is baked into a bitmap.
    if (pattern == null) { Box(modifier.chatBackgroundPattern()); return }
    val bmp = rememberWallpaperBitmap(pattern, wPx, hPx, w)
    Box(modifier.background(base).drawBehind { bmp?.let { drawImage(it) } })
}

@Composable
private fun Modifier.patternBackground(id: String, alpha: Float, wallpaper: Boolean): Modifier {
    if (wallpaper) {
        val w = rememberWallpaper()
        val base = Color(ThemeColor.tripletToArgb(w.base))
        if (id == "none" || id !in ChatBackgroundIds) return this.background(base)
        var size by remember { mutableStateOf(androidx.compose.ui.unit.IntSize.Zero) }
        val bmp = rememberWallpaperBitmap(id, size.width, size.height, w)
        return this.onSizeChanged { size = it }.background(base).drawBehind { bmp?.let { drawImage(it) } }
    }
    if (id == "none" || id !in ChatBackgroundIds) return this
    val context = LocalContext.current.applicationContext
    val density = LocalDensity.current.density
    val scale = minOf(density, 3f)
    val tile by produceState<Bitmap?>(null, id, scale) {
        value = withContext(Dispatchers.Default) { PatternTiles.load(context, id, scale) }
    }
    val tint = CoveTheme.extendedColors.textPrimary.copy(alpha = alpha).toArgb()
    val paint = remember { Paint(Paint.FILTER_BITMAP_FLAG) }
    val bitmap = tile ?: return this
    val shader = remember(bitmap, density) {
        // Bitmap pixels -> dp-sized tile in device pixels.
        BitmapShader(bitmap, Shader.TileMode.REPEAT, Shader.TileMode.REPEAT)
            .apply { setLocalMatrix(Matrix().apply { setScale(density / scale, density / scale) }) }
    }
    return this.drawBehind {
        paint.shader = shader
        paint.colorFilter = PorterDuffColorFilter(tint, PorterDuff.Mode.SRC_IN)
        drawIntoCanvas { it.nativeCanvas.drawRect(0f, 0f, size.width, size.height, paint) }
    }
}

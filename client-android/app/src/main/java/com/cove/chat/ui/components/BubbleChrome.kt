package com.cove.chat.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.draw.drawBehind
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.Alignment
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithCache
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.RoundRect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Outline
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipRect
import androidx.compose.ui.graphics.drawscope.translate
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.theme.CoveExtendedColors

/**
 * How a media composable takes over its message bubble (mirrors the web `BubbleContext` kinds):
 *  - [Bleed]: the picture or video fills the bubble edge to edge (no padding, no tail) and overlays the time itself;
 *  - [Inline]: the component is the bubble's content (voice note, file, poll): no card, border or fill of its own;
 *  - [Bare]: the component is its own shape (sticker, big emoji, round video message): nothing is drawn around it.
 */
enum class BubbleClaim { Bleed, Inline, Bare }

/** What a message bubble offers the components drawn in it. Absent (null) in the flat Rows layout. */
@Immutable
class BubbleScope(
    /** The user's own message (own-message colours). */
    val own: Boolean,
    val claim: BubbleClaim?,
    /** Something (a name or a reply quote) sits above the media inside the bubble. */
    val hasHeader: Boolean,
    /** The time and ticks, for media that show them inside themselves (an overlay pill). */
    val time: @Composable () -> Unit,
    /** Whether the media should draw the time itself (no reactions row to carry it). */
    val overlayTime: Boolean = true,
)

/** The surrounding bubble, or null in the Rows layout. Media read it to drop their own chrome. */
val LocalBubble = compositionLocalOf<BubbleScope?> { null }

/** Colour of the time and ticks of the bubble they sit in; null outside a bubble. */
val LocalBubbleMeta = compositionLocalOf<Color?> { null }

/** True inside a bubble: a component must not draw its own border, card background or shadow there. */
@Composable
fun inBubble(): Boolean = LocalBubble.current != null

/** The theme colours with text and muted text swapped for the bubble's own, so a card's content reads on the bubble. */
@Composable
fun bubbleColors(c: CoveExtendedColors): CoveExtendedColors {
    val pal = bubblePalette()
    return if (pal.inBubble) c.copy(textPrimary = pal.text, textMuted = pal.muted) else c
}

/**
 * The chrome of an embedded card (invite, pack, theme file, bot): a bordered card outside a bubble; inside one it is
 * flattened to an accent bar before the content, so there is no bubble inside a bubble.
 */
@Composable
fun Modifier.embeddedCard(shape: androidx.compose.ui.graphics.Shape, c: CoveExtendedColors, pad: androidx.compose.ui.unit.Dp = 12.dp): Modifier {
    val pal = bubblePalette()
    return if (!pal.inBubble) this.border(1.dp, c.border, shape).background(c.card).padding(pad)
    else this.drawBehind {
        drawRoundRect(pal.accent, size = androidx.compose.ui.geometry.Size(3.dp.toPx(), size.height), cornerRadius = androidx.compose.ui.geometry.CornerRadius(1.5.dp.toPx()))
    }.padding(start = 11.dp, top = 2.dp, bottom = 2.dp)
}

/** The fill of a bubble: own or incoming. */
fun bubbleFill(c: CoveExtendedColors, own: Boolean): Color = if (own) c.messageOwn else c.messageIncoming

/** The text colour on a bubble. */
fun bubbleText(c: CoveExtendedColors, own: Boolean): Color = if (own) c.messageOwnForeground else c.messageIncomingForeground

/**
 * Time and ticks of a bubble: own ones are the own-message text colour at about 80% on light themes and in full on dark
 * ones (85% fails 4.5:1 there, see the web reaction-contrast test); incoming ones use the muted colour.
 */
fun bubbleMetaColor(c: CoveExtendedColors, own: Boolean): Color =
    if (!own) c.textMuted else if (c.dark) c.messageOwnForeground else c.messageOwnForeground.copy(alpha = 0.8f)

/** Telegram's tiny shadow, `0 1px 2px`: #72727240 light, #1010109c dark. */
fun bubbleShadow(c: CoveExtendedColors): Color = if (c.dark) Color(0x9C101010) else Color(0x40727272)

/** Corner radii of a bubble in dp (Telegram Web A: 15, and 6 where bubbles of one sender touch). */
object BubbleGeometry {
    val Radius: Dp = 15.dp
    val SmallRadius: Dp = 6.dp
    val PaddingH: Dp = 14.dp
    val PaddingV: Dp = 10.dp
    /** Gap between bubbles of one group, and between groups. */
    val GroupGap: Dp = 6.dp
    val BlockGap: Dp = 10.dp

    /** The bottom corner that carries the tail is an ellipse, horizontal x vertical (fitted to Telegram iOS). */
    const val TailRx = 15.61f
    const val TailRy = 17.82f

    /** True when the side bubbles of this sender line up on is the physical right edge. */
    fun lineupRight(own: Boolean, layoutDirection: LayoutDirection): Boolean = own == (layoutDirection == LayoutDirection.Ltr)

    /**
     * Corner radii in dp as `[topLeft, topRight, bottomRight, bottomLeft]` (physical corners): 15 everywhere, 6 on the
     * line-up side where the bubble touches its neighbour above (grouped) and below, and [TailRx] (horizontal; the
     * vertical radius is [TailRy], see [BubbleShape]) on the bottom corner of the line-up side where the tail is.
     */
    fun radii(own: Boolean, grouped: Boolean, tail: Boolean, layoutDirection: LayoutDirection): FloatArray {
        val r = Radius.value
        val s = SmallRadius.value
        val right = lineupRight(own, layoutDirection)
        val top = if (grouped) s else r
        val bottom = if (tail) TailRx else s
        return if (right) floatArrayOf(r, top, bottom, r) else floatArrayOf(top, r, r, bottom)
    }
}

/** The outline of a bubble body (without the tail); clips media to the bubble. */
@Immutable
data class BubbleShape(val own: Boolean, val grouped: Boolean, val tail: Boolean) : Shape {
    override fun createOutline(size: Size, layoutDirection: LayoutDirection, density: Density): Outline {
        val k = BubbleGeometry.radii(own, grouped, tail, layoutDirection)
        val right = BubbleGeometry.lineupRight(own, layoutDirection)
        val tailCorner = if (tail) (if (right) 2 else 3) else -1
        fun r(i: Int) = CornerRadius(k[i] * density.density, (if (i == tailCorner) BubbleGeometry.TailRy else k[i]) * density.density)
        return Outline.Rounded(RoundRect(0f, 0f, size.width, size.height, r(0), r(1), r(2), r(3)))
    }
}

/**
 * The tail of the last bubble of a sender's block, the same path as web `BubbleTail.tsx` (fitted numerically to Telegram iOS,
 * client-web/scripts/fit-tail.mjs). The bubble's side edge stays straight down to about 7.5dp above the bottom, curves out into
 * a small rounded tip that sits on the bottom line 5.8dp outside the edge, and the underside rises back into the bubble's own
 * elliptical bottom corner ([BubbleGeometry.TailRx] x [BubbleGeometry.TailRy]) where the two share a tangent.
 *
 * Drawn for the physical right side; the left side mirrors it. Box: 19 x 22dp, viewBox `-12 0 19 22`, so x = 0 is the bubble's
 * side edge (the box starts 12 inside it and ends 7 outside), y = 22 its bottom edge. Fill = bubble colour; the part that
 * reaches into the bubble is the same colour so no seam shows, and the shadow is clipped at the box's inner and top edges.
 */
object BubbleTailPaths {
    private const val SHAPE_D =
        "M-14.5 -8H0V14.47C0 16.01 2.34 21.95 5.76 21.97C7.77 21.98 1.62 21.93 0.27 21.74C-7.3 20.69 -5.47 18.17 -8.14 19.83A15.61 17.82 0 0 1 -14.5 21.96Z"
    val SHAPE: Path by lazy { PathParser().parsePathString(SHAPE_D).toPath() }
    const val HEIGHT = 22f
    const val WIDTH = 19f
    /** The box starts this far inside the bubble's side edge (viewBox x = -12). */
    const val INSET = 12f
    /** How far the box reaches past the bubble's side edge. */
    const val OUTSET = 7f
}

/**
 * Paints the bubble: Telegram's tiny shadow, the fill and (when [BubbleShape.tail]) the tail. The outline path is built
 * once per size by [drawWithCache], and nothing here allocates per frame; the shadow is two offset draws, never an
 * elevation (which would cost a render-thread blur per row).
 */
fun Modifier.bubbleSurface(shape: BubbleShape, fill: Color, shadow: Color): Modifier = drawWithCache {
    val path = Path().apply { addRoundRect((shape.createOutline(size, layoutDirection, this@drawWithCache) as Outline.Rounded).roundRect) }
    val d = density
    val right = BubbleGeometry.lineupRight(shape.own, layoutDirection)
    val tail = if (shape.tail) BubbleTailPaths.SHAPE else null
    val tailX = if (right) size.width else 0f
    val tailY = size.height - BubbleTailPaths.HEIGHT * d
    val tailSx = if (right) d else -d
    val haze = shadow.copy(alpha = shadow.alpha * 0.5f)
    val edge = Stroke(width = 1.5f * d)
    onDrawBehind {
        translate(0f, 1f * d) {
            drawPath(path, shadow)
            drawPath(path, haze, style = edge)
        }
        drawPath(path, fill)
        if (tail != null) withTransform({ translate(tailX, tailY); scale(tailSx, d, Offset.Zero) }) {
            // The box: clipped on its inner and top sides (where the path reaches into the bubble), open outwards and down.
            clipRect(-BubbleTailPaths.INSET, 0f, BubbleTailPaths.OUTSET + 6f, BubbleTailPaths.HEIGHT + 6f) {
                translate(0f, 1f) { drawPath(tail, haze) }
                drawPath(tail, fill)
            }
        }
    }
}

/** Deterministic hue (0..359) of a sender, so the same person keeps one name colour everywhere (web `senderHue`). */
fun senderHue(id: String): Int {
    var h = 0L
    for (ch in id) h = (h * 31 + ch.code) and 0xFFFFFFFFL
    return (h % 360).toInt()
}

/** Name colour: dark enough on light bubbles, light enough on dark ones (hsl(h 58% 33%) / hsl(h 70% 74%)). */
fun senderNameColor(id: String, dark: Boolean): Color {
    val h = senderHue(id).toFloat()
    return if (dark) Color.hsl(h, 0.70f, 0.74f) else Color.hsl(h, 0.58f, 0.33f)
}

/** Provides [scope] and the meta colour to the bubble content. */
@Composable
fun ProvideBubble(scope: BubbleScope, meta: Color, content: @Composable () -> Unit) {
    CompositionLocalProvider(LocalBubble provides scope, LocalBubbleMeta provides meta, content = content)
}

/** Padding of the bubble's content (none for edge-to-edge media and bare content). */
fun bubblePadding(claim: BubbleClaim?): PaddingValues =
    if (claim == BubbleClaim.Bleed || claim == BubbleClaim.Bare) PaddingValues(0.dp)
    else PaddingValues(horizontal = BubbleGeometry.PaddingH, vertical = BubbleGeometry.PaddingV)

@Composable
internal fun BubblePad(claim: BubbleClaim?, modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    Box(modifier.padding(bubblePadding(claim))) { content() }
}

/** The colours a media component draws with: the app's usual ones outside a bubble, the bubble's own inside one. */
@Immutable
class BubblePalette(val text: Color, val muted: Color, val accent: Color, val onAccent: Color, val inBubble: Boolean)

/**
 * Inside the user's own bubble the app's primary colour is almost the bubble colour, so progress and play buttons use the
 * bubble's text colour as their accent (with the bubble colour on it); in an incoming bubble they keep the primary.
 */
@Composable
fun bubblePalette(): BubblePalette {
    val c = com.cove.chat.ui.theme.CoveTheme.extendedColors
    val s = MaterialTheme.colorScheme
    val b = LocalBubble.current
    return when {
        b == null -> BubblePalette(c.textPrimary, c.textMuted, s.primary, s.onPrimary, false)
        b.own -> BubblePalette(c.messageOwnForeground, bubbleMetaColor(c, true), c.messageOwnForeground, c.messageOwn, true)
        else -> BubblePalette(c.messageIncomingForeground, c.textMuted, s.primary, s.onPrimary, true)
    }
}

/** The time on a picture that fills its bubble: a small dark pill at the bottom trailing corner (hidden when reactions carry it). */
@Composable
fun BoxScope.BubbleTimeOverlay() {
    val b = LocalBubble.current ?: return
    if (b.claim != BubbleClaim.Bleed || !b.overlayTime) return
    Box(
        Modifier.align(Alignment.BottomEnd).padding(6.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.5f))
            .padding(horizontal = 7.dp, vertical = 2.dp)
    ) { CompositionLocalProvider(LocalBubbleMeta provides Color.White) { b.time() } }
}

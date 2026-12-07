package com.cove.chat.ui.components

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.layout.layoutId
import androidx.compose.ui.text.TextLayoutResult
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp

/** Where a bubble puts its time and ticks. */
enum class MetaPlacement {
    /** At the end of the last text line when it fits, otherwise on a row of its own (text messages). */
    Flow,
    /** On a row of its own at the trailing end (messages without a text flow). */
    Row,
    /** Not placed here: the media draws the time itself (an overlay on a picture). */
    None,
}

/** The last line of the text, remembered from its layout so the meta can tuck into the free space after it. */
class LastLine {
    var layout: TextLayoutResult? = null
}

private enum class Slot { Header, Main, Chips, Meta }

/**
 * The inside of a bubble, in one layout pass: [header] (sender name, reply quote), the [main] content, the reaction
 * [chips] and the [meta] (time and ticks).
 *
 * The meta follows Telegram: with reactions it shares their row at the trailing end; for text it sits at the end of the
 * last line if it fits and otherwise on a line of its own; for other content it gets its own trailing row. The width is
 * the widest of the parts, so a short message makes a short bubble. One custom layout instead of nested rows keeps the
 * per-row measure cost low while scrolling.
 *
 * @param lastLine Filled by the text's `onTextLayout`; read when [placement] is [MetaPlacement.Flow].
 * @param gap The space kept between the end of the text (or the chips) and the meta.
 */
@Composable
fun BubbleBody(
    placement: MetaPlacement,
    lastLine: LastLine,
    modifier: Modifier = Modifier,
    header: (@Composable () -> Unit)? = null,
    chips: (@Composable () -> Unit)? = null,
    meta: @Composable () -> Unit,
    main: @Composable () -> Unit,
) {
    val hasChips = chips != null
    Layout(
        content = {
            if (header != null) header_(Slot.Header, header)
            main_(main)
            if (chips != null) header_(Slot.Chips, chips)
            if (placement != MetaPlacement.None || hasChips) header_(Slot.Meta, meta)
        },
        modifier = modifier
    ) { measurables, constraints ->
        fun find(s: Slot) = measurables.firstOrNull { it.layoutId == s }
        val loose = constraints.copy(minWidth = 0, minHeight = 0)
        val gap = 8.dp.roundToPx()
        val headerP = find(Slot.Header)?.measure(loose)
        val mainP = find(Slot.Main)!!.measure(loose)
        val metaM = find(Slot.Meta)
        val metaP = metaM?.measure(loose)
        val metaW = metaP?.width ?: 0
        val metaH = metaP?.height ?: 0
        // The chips leave room for the meta on their row.
        val chipsP = find(Slot.Chips)?.measure(loose.copy(maxWidth = (constraints.maxWidth - metaW - gap).coerceAtLeast(0)))
        val rtl = layoutDirection == LayoutDirection.Rtl
        // Text sits on the side its own first strong character says; the bubble side and the meta row stay mirrored with the UI.
        val textRtl = lastLine.layout?.takeIf { it.lineCount > 0 }?.let { it.getParagraphDirection(0) == androidx.compose.ui.text.style.ResolvedTextDirection.Rtl } ?: rtl

        var w = maxOf(headerP?.width ?: 0, mainP.width)
        if (chipsP != null) w = maxOf(w, chipsP.width + gap + metaW)
        var h = (headerP?.height ?: 0) + mainP.height
        var metaInFlow = false
        var extraRow = 0
        if (chipsP != null) {
            h += maxOf(chipsP.height, metaH)
        } else if (metaP != null) {
            if (placement == MetaPlacement.Flow) {
                // Tucked in after the last line when line + gap + meta still fit the bubble's widest allowed width; the
                // bubble grows to hold them (so a short message makes a short bubble with the time at its end).
                val ll = lastLine.layout
                if (ll != null && ll.lineCount > 0) {
                    val last = ll.lineCount - 1
                    val used = if (textRtl) mainP.width - ll.getLineLeft(last) else ll.getLineRight(last)
                    val needed = kotlin.math.ceil(used + gap + metaW).toInt()
                    if (needed <= constraints.maxWidth) { metaInFlow = true; w = maxOf(w, needed) }
                }
                if (!metaInFlow) { extraRow = metaH; w = maxOf(w, metaW) }
            } else { extraRow = metaH; w = maxOf(w, metaW) }
            h += extraRow
        }
        w = w.coerceIn(constraints.minWidth, maxOf(constraints.minWidth, constraints.maxWidth))
        h = h.coerceAtLeast(constraints.minHeight)
        layout(w, h) {
            var y = 0
            headerP?.place(if (textRtl) w - headerP.width else 0, y); y += headerP?.height ?: 0
            mainP.place(if (textRtl) w - mainP.width else 0, y)
            val mainBottom = y + mainP.height
            y = mainBottom
            if (chipsP != null) {
                val rowH = maxOf(chipsP.height, metaH)
                chipsP.place(if (rtl) w - chipsP.width else 0, y + (rowH - chipsP.height) / 2)
                metaP?.place(if (rtl) 0 else w - metaW, y + rowH - metaH)
            } else if (metaP != null) {
                if (metaInFlow) metaP.place(if (textRtl) 0 else w - metaW, mainBottom - metaH)
                else metaP.place(if (rtl) 0 else w - metaW, mainBottom)
            }
        }
    }
}

@Composable private fun header_(slot: Slot, content: @Composable () -> Unit) = androidx.compose.foundation.layout.Box(Modifier.layoutId(slot)) { content() }
@Composable private fun main_(content: @Composable () -> Unit) = androidx.compose.foundation.layout.Box(Modifier.layoutId(Slot.Main)) { content() }

/** Remembers a [LastLine] for one message. */
@Composable
fun rememberLastLine(key: Any?): LastLine = remember(key) { LastLine() }

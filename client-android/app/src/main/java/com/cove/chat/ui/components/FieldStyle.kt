package com.cove.chat.ui.components

import androidx.compose.ui.graphics.Color
import com.cove.chat.ui.theme.CoveExtendedColors

/**
 * The one field look (WCAG 1.4.11, mirrors the web's `field-contrast.test.ts`): a soft hairline at rest (the solid
 * `input` token at [REST_ALPHA]), the solid token while pressed, a [focusRing] of at least 3:1 against the field and the
 * surface when focused. Text fields, search fields, the composer, selects, segmented controls, switches and checkboxes
 * all take their edge from here.
 */
object FieldStyle {
    /** Resting edge alpha (web `--field-edge-alpha`). */
    const val REST_ALPHA = 0.45f

    fun rest(c: CoveExtendedColors): Color = c.input.copy(alpha = REST_ALPHA)
    fun solid(c: CoveExtendedColors): Color = c.input
    fun focusRing(c: CoveExtendedColors): Color = c.ring

    /** The edge for the field's current state; an error always shows the error colour. */
    fun edge(c: CoveExtendedColors, focused: Boolean, pressed: Boolean = false, error: Color? = null): Color =
        error ?: if (focused) focusRing(c) else if (pressed) solid(c) else rest(c)
}

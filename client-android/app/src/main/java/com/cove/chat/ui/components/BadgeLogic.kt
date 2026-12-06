package com.cove.chat.ui.components

/** Pure text rules of the count badges (no Android types, unit-tested). */
object BadgeLogic {
    /** Counts above this show as "99+". */
    const val MAX = 99

    fun text(count: Int): String = if (count > MAX) "$MAX+" else count.coerceAtLeast(0).toString()

    /** One character is drawn as a circle (width == height); longer text as a pill with equal horizontal padding. */
    fun isCircle(text: String): Boolean = text.length <= 1
}

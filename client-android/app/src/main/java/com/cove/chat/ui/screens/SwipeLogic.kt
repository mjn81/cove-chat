package com.cove.chat.ui.screens

import kotlin.math.abs

/** Pure maths of the swipe-to-reply / swipe-to-forward gesture on a message (no Android types, unit-tested). */
object SwipeLogic {
    enum class Action { None, Reply, Forward }

    /** Share of the threshold over which the indicator fades and scales in. */
    const val APPEAR_SPAN = 0.6f
    const val MIN_SCALE = 0.6f

    /** Share of a finger movement the row follows (a little resistance, like Telegram). */
    const val FRICTION = 0.8f

    /** The row offset after the finger moved by [delta]: follows with [FRICTION] and never leaves +-[maxDrag]. */
    fun next(current: Float, delta: Float, maxDrag: Float): Float = (current + delta * FRICTION).coerceIn(-maxDrag, maxDrag)

    /** How far the drag has come towards the threshold, 0..1. */
    fun progress(drag: Float, trigger: Float): Float = if (trigger <= 0f) 0f else (abs(drag) / trigger).coerceIn(0f, 1f)

    /** 0..1 appearance of the indicator: reaches 1 after the first [APPEAR_SPAN] of the pull. */
    fun appear(drag: Float, trigger: Float): Float = (progress(drag, trigger) / APPEAR_SPAN).coerceIn(0f, 1f)

    /** Alpha of the indicator. */
    fun alpha(drag: Float, trigger: Float): Float = appear(drag, trigger)

    /** Scale of the indicator: [MIN_SCALE] when it starts to show, 1 once fully shown. */
    fun scale(drag: Float, trigger: Float): Float = MIN_SCALE + (1f - MIN_SCALE) * appear(drag, trigger)

    /** True once letting go would trigger the action. */
    fun isPast(drag: Float, trigger: Float): Boolean = abs(drag) >= trigger

    /** The haptic tick fires only when the pull moves from below to past the threshold, once per crossing. */
    fun crossedUp(wasPast: Boolean, nowPast: Boolean): Boolean = !wasPast && nowPast

    /** [sign] is 1 for left-to-right layouts and -1 for right-to-left: towards the end edge replies, the other way forwards. */
    fun action(drag: Float, trigger: Float, sign: Float): Action {
        val v = drag * sign
        return when {
            v > trigger -> Action.Reply
            v < -trigger -> Action.Forward
            else -> Action.None
        }
    }

    /** True when the indicator on screen is the reply one (the drag goes towards the end edge). */
    fun isReplySide(drag: Float, sign: Float): Boolean = drag * sign > 0f
}

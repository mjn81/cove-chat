package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SwipeLogicTest {
    private val trigger = 100f

    @Test fun progressIsClampedAndSymmetric() {
        assertEquals(0f, SwipeLogic.progress(0f, trigger), 0.0001f)
        assertEquals(0.5f, SwipeLogic.progress(50f, trigger), 0.0001f)
        assertEquals(0.5f, SwipeLogic.progress(-50f, trigger), 0.0001f)
        assertEquals(1f, SwipeLogic.progress(300f, trigger), 0.0001f)
        assertEquals(0f, SwipeLogic.progress(10f, 0f), 0.0001f)
    }

    @Test fun indicatorFadesAndScalesInOverTheFirstPartOfTheDrag() {
        assertEquals(0f, SwipeLogic.alpha(0f, trigger), 0.0001f)
        assertEquals(SwipeLogic.MIN_SCALE, SwipeLogic.scale(0f, trigger), 0.0001f)
        val full = trigger * SwipeLogic.APPEAR_SPAN
        assertEquals(1f, SwipeLogic.alpha(full, trigger), 0.0001f)
        assertEquals(1f, SwipeLogic.scale(full, trigger), 0.0001f)
        assertEquals(1f, SwipeLogic.scale(trigger * 2, trigger), 0.0001f)
        val half = SwipeLogic.scale(full / 2, trigger)
        assertTrue(half > SwipeLogic.MIN_SCALE && half < 1f)
    }

    @Test fun thresholdAndHapticCrossing() {
        assertFalse(SwipeLogic.isPast(99f, trigger))
        assertTrue(SwipeLogic.isPast(100f, trigger))
        assertTrue(SwipeLogic.isPast(-120f, trigger))
        assertTrue(SwipeLogic.crossedUp(false, true))
        assertFalse(SwipeLogic.crossedUp(true, true)) // once per crossing
        assertFalse(SwipeLogic.crossedUp(true, false))
        assertTrue(SwipeLogic.crossedUp(false, true)) // crossing again after going back fires again
    }

    @Test fun actionFollowsDirectionAndRtl() {
        assertEquals(SwipeLogic.Action.Reply, SwipeLogic.action(150f, trigger, 1f))
        assertEquals(SwipeLogic.Action.Forward, SwipeLogic.action(-150f, trigger, 1f))
        assertEquals(SwipeLogic.Action.None, SwipeLogic.action(50f, trigger, 1f))
        // RTL mirrors it: dragging left replies.
        assertEquals(SwipeLogic.Action.Reply, SwipeLogic.action(-150f, trigger, -1f))
        assertEquals(SwipeLogic.Action.Forward, SwipeLogic.action(150f, trigger, -1f))
        assertTrue(SwipeLogic.isReplySide(10f, 1f))
        assertTrue(SwipeLogic.isReplySide(-10f, -1f))
        assertFalse(SwipeLogic.isReplySide(-10f, 1f))
    }
}

package com.cove.chat.ui.components

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BadgeLogicTest {
    @Test fun countsUpTo99AreShownAsIs() {
        assertEquals("1", BadgeLogic.text(1))
        assertEquals("99", BadgeLogic.text(99))
    }

    @Test fun above99ShowsPlus() {
        assertEquals("99+", BadgeLogic.text(100))
        assertEquals("99+", BadgeLogic.text(12345))
    }

    @Test fun negativeCountsShowZero() {
        assertEquals("0", BadgeLogic.text(-3))
    }

    @Test fun oneCharacterIsACircleMoreIsAPill() {
        assertTrue(BadgeLogic.isCircle(BadgeLogic.text(7)))
        assertTrue(BadgeLogic.isCircle("@"))
        assertFalse(BadgeLogic.isCircle(BadgeLogic.text(10)))
        assertFalse(BadgeLogic.isCircle(BadgeLogic.text(500)))
    }
}

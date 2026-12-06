package com.cove.chat.ui.components

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.YearMonth
import java.util.Locale

class CalendarLogicTest {
    private val sunday = DayOfWeek.SUNDAY
    private val saturday = DayOfWeek.SATURDAY

    @Test
    fun weekStartFollowsTheLocale() {
        assertEquals(DayOfWeek.SUNDAY, CalendarLogic.firstDayOfWeek(Locale.US))
        assertEquals(DayOfWeek.MONDAY, CalendarLogic.firstDayOfWeek(Locale.forLanguageTag("ru")))
        assertEquals(DayOfWeek.MONDAY, CalendarLogic.firstDayOfWeek(Locale.forLanguageTag("tr")))
        assertEquals(DayOfWeek.SATURDAY, CalendarLogic.firstDayOfWeek(Locale.forLanguageTag("fa")))
        assertEquals(DayOfWeek.SATURDAY, CalendarLogic.firstDayOfWeek(Locale.forLanguageTag("ar-EG")))
    }

    @Test
    fun monthGridIsSixFullWeeksStartingOnTheFirstDay() {
        val grid = CalendarLogic.monthGrid(YearMonth.of(2026, 10), sunday)
        assertEquals(6, grid.size)
        assertTrue(grid.all { it.size == 7 })
        assertEquals(DayOfWeek.SUNDAY, grid[0][0].dayOfWeek)
        assertTrue(grid.flatten().contains(LocalDate.of(2026, 10, 1)))
        assertTrue(grid.flatten().contains(LocalDate.of(2026, 10, 31)))
        assertEquals(DayOfWeek.SATURDAY, CalendarLogic.monthGrid(YearMonth.of(2026, 10), saturday)[0][0].dayOfWeek)
        assertEquals(listOf(DayOfWeek.SATURDAY, DayOfWeek.SUNDAY), CalendarLogic.weekdays(saturday).take(2))
    }

    @Test
    fun minAndMaxDisableDaysAndMonths() {
        val min = LocalDate.of(2026, 6, 10)
        val max = LocalDate.of(2026, 6, 20)
        assertTrue(CalendarLogic.isDisabled(LocalDate.of(2026, 6, 9), min, max))
        assertFalse(CalendarLogic.isDisabled(min, min, max))
        assertFalse(CalendarLogic.isDisabled(max, min, max))
        assertTrue(CalendarLogic.isDisabled(LocalDate.of(2026, 6, 21), min, max))
        assertFalse(CalendarLogic.isDisabled(LocalDate.of(1999, 1, 1), null, null))
        assertEquals(max, CalendarLogic.clamp(LocalDate.of(2026, 7, 1), min, max))
        assertTrue(CalendarLogic.monthOutOfRange(YearMonth.of(2026, 5), min, max))
        assertTrue(CalendarLogic.monthOutOfRange(YearMonth.of(2026, 7), min, max))
        assertFalse(CalendarLogic.monthOutOfRange(YearMonth.of(2026, 6), min, max))
    }

    @Test
    fun arrowsMoveByDayAndWeekAndSwapInRtl() {
        val d = LocalDate.of(2026, 10, 31)
        assertEquals(LocalDate.of(2026, 11, 1), CalendarLogic.move(d, CalendarKey.Right, sunday, rtl = false))
        assertEquals(LocalDate.of(2026, 10, 30), CalendarLogic.move(d, CalendarKey.Left, sunday, rtl = false))
        assertEquals(LocalDate.of(2026, 11, 1), CalendarLogic.move(d, CalendarKey.Left, sunday, rtl = true))
        assertEquals(LocalDate.of(2026, 11, 7), CalendarLogic.move(d, CalendarKey.Down, sunday, rtl = false))
        assertEquals(LocalDate.of(2026, 10, 24), CalendarLogic.move(d, CalendarKey.Up, sunday, rtl = false))
    }

    @Test
    fun pageKeysChangeMonthAndYearClampingTheDay() {
        val d = LocalDate.of(2026, 1, 31)
        assertEquals(LocalDate.of(2026, 2, 28), CalendarLogic.move(d, CalendarKey.PageDown, sunday, false))
        assertEquals(LocalDate.of(2025, 12, 31), CalendarLogic.move(d, CalendarKey.PageUp, sunday, false))
        assertEquals(LocalDate.of(2027, 1, 31), CalendarLogic.move(d, CalendarKey.YearDown, sunday, false))
        assertEquals(LocalDate.of(2025, 1, 31), CalendarLogic.move(d, CalendarKey.YearUp, sunday, false))
    }

    @Test
    fun homeAndEndGoToTheWeekEdges() {
        val wednesday = LocalDate.of(2026, 10, 28)
        assertEquals(LocalDate.of(2026, 10, 25), CalendarLogic.move(wednesday, CalendarKey.Home, sunday, false))
        assertEquals(LocalDate.of(2026, 10, 31), CalendarLogic.move(wednesday, CalendarKey.End, sunday, false))
        assertEquals(LocalDate.of(2026, 10, 24), CalendarLogic.move(wednesday, CalendarKey.Home, saturday, false))
        assertEquals(LocalDate.of(2026, 10, 30), CalendarLogic.move(wednesday, CalendarKey.End, saturday, false))
    }

    @Test
    fun moveStaysInsideTheRange() {
        val min = LocalDate.of(2026, 10, 10)
        val max = LocalDate.of(2026, 10, 25)
        assertEquals(max, CalendarLogic.move(LocalDate.of(2026, 10, 20), CalendarKey.PageDown, sunday, false, min, max))
        assertEquals(min, CalendarLogic.move(LocalDate.of(2026, 10, 12), CalendarKey.Up, sunday, false, min, max))
    }
}

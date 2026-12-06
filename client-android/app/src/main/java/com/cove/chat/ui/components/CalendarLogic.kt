package com.cove.chat.ui.components

import java.time.DayOfWeek
import java.time.LocalDate
import java.time.YearMonth
import java.time.temporal.WeekFields
import java.util.Locale

/** Keys the calendar grid reacts to (hardware keyboards, TV remotes, accessibility services). */
enum class CalendarKey { Left, Right, Up, Down, PageUp, PageDown, YearUp, YearDown, Home, End }

/** Pure rules of the shared custom calendar, free of Android types so they are unit-tested directly (CalendarLogicTest). */
object CalendarLogic {
    /** First day of the week for [locale] (Saturday for Persian and Arabic, Monday for Russian and Turkish). */
    fun firstDayOfWeek(locale: Locale): DayOfWeek = when (locale.language) {
        // A bare language tag has no region for the platform to pick the week start from.
        "fa", "ar" -> DayOfWeek.SATURDAY
        "ru", "tr" -> DayOfWeek.MONDAY
        else -> WeekFields.of(locale).firstDayOfWeek
    }

    /** Always six weeks of seven days starting on [firstDay] that cover [month]. */
    fun monthGrid(month: YearMonth, firstDay: DayOfWeek): List<List<LocalDate>> {
        val first = month.atDay(1)
        val lead = (first.dayOfWeek.value - firstDay.value + 7) % 7
        val start = first.minusDays(lead.toLong())
        return List(6) { w -> List(7) { d -> start.plusDays((w * 7 + d).toLong()) } }
    }

    /** The seven weekdays in display order. */
    fun weekdays(firstDay: DayOfWeek): List<DayOfWeek> = List(7) { firstDay.plus(it.toLong()) }

    fun isDisabled(day: LocalDate, min: LocalDate?, max: LocalDate?): Boolean =
        (min != null && day.isBefore(min)) || (max != null && day.isAfter(max))

    /** Pulls [day] into the `[min, max]` range (either bound optional). */
    fun clamp(day: LocalDate, min: LocalDate?, max: LocalDate?): LocalDate = when {
        min != null && day.isBefore(min) -> min
        max != null && day.isAfter(max) -> max
        else -> day
    }

    /** True when no day of [month] lies inside the range, so navigating there is pointless. */
    fun monthOutOfRange(month: YearMonth, min: LocalDate?, max: LocalDate?): Boolean =
        (min != null && month.atEndOfMonth().isBefore(min)) || (max != null && month.atDay(1).isAfter(max))

    /**
     * The day the active cell moves to for [key]. Left and right swap when [rtl]; Home and End go to the first and last day
     * of the week; the result is kept inside `[min, max]`.
     */
    fun move(active: LocalDate, key: CalendarKey, firstDay: DayOfWeek, rtl: Boolean, min: LocalDate? = null, max: LocalDate? = null): LocalDate {
        val step = if (rtl) -1L else 1L
        val next = when (key) {
            CalendarKey.Right -> active.plusDays(step)
            CalendarKey.Left -> active.minusDays(step)
            CalendarKey.Down -> active.plusDays(7)
            CalendarKey.Up -> active.minusDays(7)
            CalendarKey.PageDown -> active.plusMonths(1)
            CalendarKey.PageUp -> active.minusMonths(1)
            CalendarKey.YearDown -> active.plusYears(1)
            CalendarKey.YearUp -> active.minusYears(1)
            CalendarKey.Home -> active.minusDays(((active.dayOfWeek.value - firstDay.value + 7) % 7).toLong())
            CalendarKey.End -> active.plusDays((6 - (active.dayOfWeek.value - firstDay.value + 7) % 7).toLong())
        }
        return clamp(next, min, max)
    }
}

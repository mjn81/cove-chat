package com.cove.chat.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.focusable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.KeyboardArrowLeft
import androidx.compose.material.icons.automirrored.outlined.KeyboardArrowRight
import androidx.compose.material.icons.outlined.ExpandMore
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.isShiftPressed
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.semantics.CollectionInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.collectionInfo
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.disabled
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing
import java.text.NumberFormat
import java.time.LocalDate
import java.time.Month
import java.time.YearMonth
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.time.format.TextStyle
import java.util.Locale

private val CELL = 40.dp

/** The locale the calendar speaks: the app language, with the Gregorian calendar (the ISO chronology of java.time). */
private fun calendarLocale(): Locale = Locale.forLanguageTag(AppLanguage.code)

/**
 * The app's own month calendar, shared by every date field (invite expiry, poll close time, search date range).
 * Same behaviour as the web `Calendar`: previous / next month, a month and year jump, today outlined, the selected day
 * filled, optional [min] / [max] with disabled days, the locale's first weekday and localised names, and RTL layout.
 * Hardware keys: arrows move a day or week (left and right swap in RTL), PageUp / PageDown change month (Shift: year),
 * Home / End go to the week edges, Enter or Space picks the day.
 *
 * @param onSelect called when the user taps (or presses Enter on) an enabled day.
 */
@Composable
fun CoveCalendar(
    value: LocalDate?,
    onSelect: (LocalDate) -> Unit,
    modifier: Modifier = Modifier,
    min: LocalDate? = null,
    max: LocalDate? = null,
    today: LocalDate = LocalDate.now()
) {
    val c = CoveTheme.extendedColors
    val locale = calendarLocale()
    val rtl = LocalLayoutDirection.current == LayoutDirection.Rtl
    val firstDay = remember(locale) { CalendarLogic.firstDayOfWeek(locale) }
    val numbers = remember(locale) { NumberFormat.getIntegerInstance(locale).apply { isGroupingUsed = false } }

    var active by remember { mutableStateOf(CalendarLogic.clamp(value ?: today, min, max)) }
    var monthView by remember { mutableStateOf(false) }
    var pickerYear by remember { mutableStateOf(active.year) }
    var focused by remember { mutableStateOf(false) }
    val focus = remember { FocusRequester() }

    val month = YearMonth.from(active)
    val monthTitle = "${month.month.getDisplayName(TextStyle.FULL_STANDALONE, locale)} ${numbers.format(month.year)}"
    val fullDate = remember(locale) { DateTimeFormatter.ofLocalizedDate(FormatStyle.FULL).withLocale(locale) }

    fun step(key: CalendarKey): Boolean {
        active = CalendarLogic.move(active, key, firstDay, rtl, min, max)
        return true
    }

    Column(
        modifier
            .padding(Spacing.md)
            .focusRequester(focus)
            .onFocusChanged { focused = it.hasFocus }
            .focusable()
            .onPreviewKeyEvent { e ->
                if (e.type != KeyEventType.KeyDown || monthView) return@onPreviewKeyEvent false
                when (e.key) {
                    Key.DirectionLeft -> step(CalendarKey.Left)
                    Key.DirectionRight -> step(CalendarKey.Right)
                    Key.DirectionUp -> step(CalendarKey.Up)
                    Key.DirectionDown -> step(CalendarKey.Down)
                    Key.PageUp -> step(if (e.isShiftPressed) CalendarKey.YearUp else CalendarKey.PageUp)
                    Key.PageDown -> step(if (e.isShiftPressed) CalendarKey.YearDown else CalendarKey.PageDown)
                    Key.MoveHome -> step(CalendarKey.Home)
                    Key.MoveEnd -> step(CalendarKey.End)
                    Key.Enter, Key.NumPadEnter, Key.Spacebar -> {
                        if (CalendarLogic.isDisabled(active, min, max)) false else { onSelect(active); true }
                    }
                    else -> false
                }
            }
    ) {
        if (!monthView) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                NavButton(
                    enabled = !CalendarLogic.monthOutOfRange(month.minusMonths(1), min, max), desc = t("Previous month"),
                    onClick = { active = CalendarLogic.clamp(active.minusMonths(1), min, max) }
                ) { Icon(Icons.AutoMirrored.Outlined.KeyboardArrowLeft, null, tint = c.textPrimary) }
                Row(
                    Modifier.height(36.dp).clip(CoveShapes.md)
                        .clickable(onClickLabel = t("Choose month and year")) { pickerYear = active.year; monthView = true }
                        .padding(horizontal = Spacing.sm)
                        .semantics { heading() },
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text(monthTitle, color = c.textPrimary, fontWeight = FontWeight.Medium, style = CoveType.body)
                    Icon(Icons.Outlined.ExpandMore, null, tint = c.textMuted, modifier = Modifier.size(16.dp))
                }
                NavButton(
                    enabled = !CalendarLogic.monthOutOfRange(month.plusMonths(1), min, max), desc = t("Next month"),
                    onClick = { active = CalendarLogic.clamp(active.plusMonths(1), min, max) }
                ) { Icon(Icons.AutoMirrored.Outlined.KeyboardArrowRight, null, tint = c.textPrimary) }
            }
            Row(Modifier.fillMaxWidth().padding(top = Spacing.xs)) {
                CalendarLogic.weekdays(firstDay).forEach { d ->
                    Box(
                        Modifier.weight(1f).height(32.dp)
                            .semantics { contentDescription = d.getDisplayName(TextStyle.FULL, locale) },
                        contentAlignment = Alignment.Center
                    ) {
                        Text(d.getDisplayName(TextStyle.NARROW_STANDALONE, locale), color = c.textMuted, style = CoveType.caption)
                    }
                }
            }
            Column(Modifier.semantics { collectionInfo = CollectionInfo(rowCount = 6, columnCount = 7) }) {
                CalendarLogic.monthGrid(month, firstDay).forEach { week ->
                    Row(Modifier.fillMaxWidth()) {
                        week.forEach { day ->
                            val disabled = CalendarLogic.isDisabled(day, min, max)
                            val isSelected = day == value
                            val isToday = day == today
                            val outside = YearMonth.from(day) != month
                            val isActive = day == active
                            Box(Modifier.weight(1f), contentAlignment = Alignment.Center) {
                                Box(
                                    Modifier.size(CELL - 2.dp).clip(CoveShapes.md)
                                        .background(if (isSelected) MaterialTheme.colorScheme.primary else Color.Transparent)
                                        .then(
                                            when {
                                                isSelected -> Modifier
                                                isActive && focused -> Modifier.border(2.dp, MaterialTheme.colorScheme.primary, CoveShapes.md)
                                                isToday -> Modifier.border(1.dp, MaterialTheme.colorScheme.primary, CoveShapes.md)
                                                else -> Modifier
                                            }
                                        )
                                        .alpha(if (disabled) 0.4f else 1f)
                                        .selectable(selected = isSelected, enabled = !disabled, role = Role.Button) { active = day; onSelect(day) }
                                        .semantics {
                                            contentDescription = day.format(fullDate) + if (isToday) ", " + t("Today") else ""
                                            if (disabled) disabled()
                                        },
                                    contentAlignment = Alignment.Center
                                ) {
                                    Text(
                                        numbers.format(day.dayOfMonth),
                                        color = when {
                                            isSelected -> MaterialTheme.colorScheme.onPrimary
                                            isToday -> MaterialTheme.colorScheme.primary
                                            outside -> c.textMuted
                                            else -> c.textPrimary
                                        },
                                        fontWeight = if (isSelected || isToday) FontWeight.SemiBold else FontWeight.Normal,
                                        style = CoveType.body, textAlign = TextAlign.Center
                                    )
                                }
                            }
                        }
                    }
                }
            }
        } else {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                NavButton(enabled = true, desc = t("Previous year"), onClick = { pickerYear -= 1 }) {
                    Icon(Icons.AutoMirrored.Outlined.KeyboardArrowLeft, null, tint = c.textPrimary)
                }
                Text(numbers.format(pickerYear), color = c.textPrimary, fontWeight = FontWeight.Medium, style = CoveType.body, modifier = Modifier.semantics { heading() })
                NavButton(enabled = true, desc = t("Next year"), onClick = { pickerYear += 1 }) {
                    Icon(Icons.AutoMirrored.Outlined.KeyboardArrowRight, null, tint = c.textPrimary)
                }
            }
            Column(Modifier.padding(top = Spacing.xs).semantics { contentDescription = t("Choose month and year") }) {
                Month.values().toList().chunked(3).forEach { row ->
                    Row(Modifier.fillMaxWidth()) {
                        row.forEach { m ->
                            val ym = YearMonth.of(pickerYear, m)
                            val out = CalendarLogic.monthOutOfRange(ym, min, max)
                            val current = ym == month
                            Box(
                                Modifier.weight(1f).height(44.dp).padding(2.dp).clip(CoveShapes.md)
                                    .background(if (current) MaterialTheme.colorScheme.primary else Color.Transparent)
                                    .alpha(if (out) 0.4f else 1f)
                                    .selectable(selected = current, enabled = !out, role = Role.Button) {
                                        active = CalendarLogic.clamp(ym.atDay(minOf(active.dayOfMonth, ym.lengthOfMonth())), min, max)
                                        monthView = false
                                    },
                                contentAlignment = Alignment.Center
                            ) {
                                Text(
                                    m.getDisplayName(TextStyle.SHORT_STANDALONE, locale),
                                    color = if (current) MaterialTheme.colorScheme.onPrimary else c.textPrimary,
                                    style = CoveType.body, fontWeight = if (current) FontWeight.SemiBold else FontWeight.Normal
                                )
                            }
                        }
                    }
                }
            }
        }
    }
}


@Composable
private fun NavButton(enabled: Boolean, desc: String, onClick: () -> Unit, icon: @Composable () -> Unit) {
    Box(
        Modifier.size(36.dp).clip(CoveShapes.md).alpha(if (enabled) 1f else 0.4f)
            .clickable(enabled = enabled, role = Role.Button, onClickLabel = desc, onClick = onClick)
            .semantics { contentDescription = desc },
        contentAlignment = Alignment.Center
    ) { icon() }
}

/**
 * A date picked in a dialog: the shared [CoveCalendar] in a [CoveDialog]. Tapping a day calls [onPick]; [onClear] (for
 * optional fields) adds a Clear button while [value] is set. The caller closes the dialog in the callbacks.
 */
@Composable
fun CoveDatePickerDialog(
    title: String,
    value: LocalDate?,
    onDismiss: () -> Unit,
    onPick: (LocalDate) -> Unit,
    onClear: (() -> Unit)? = null,
    min: LocalDate? = null,
    max: LocalDate? = null
) {
    CoveDialog(
        onDismiss = onDismiss, title = title, size = DialogSize.Sm,
        footer = {
            if (onClear != null && value != null) CoveButton("Clear", onClear, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
        }
    ) {
        CoveCalendar(value, onPick, Modifier.fillMaxWidth(), min = min, max = max)
    }
}

/** Hour and minute columns (24-hour) in the app's style; the matching time picker of [CoveCalendar]. */
@Composable
fun CoveTimePicker(hour: Int, minute: Int, onChange: (hour: Int, minute: Int) -> Unit, modifier: Modifier = Modifier) {
    val locale = calendarLocale()
    val numbers = remember(locale) { NumberFormat.getIntegerInstance(locale).apply { isGroupingUsed = false; minimumIntegerDigits = 2 } }
    Row(modifier, horizontalArrangement = Arrangement.spacedBy(Spacing.md, Alignment.CenterHorizontally), verticalAlignment = Alignment.CenterVertically) {
        // Clock digits stay left-to-right in every language.
        TimeColumn(t("Hour"), 24, hour, numbers) { onChange(it, minute) }
        Text(":", style = CoveType.title, color = CoveTheme.extendedColors.textMuted)
        TimeColumn(t("Minute"), 60, minute, numbers) { onChange(hour, it) }
    }
}

@Composable
private fun TimeColumn(label: String, count: Int, selected: Int, numbers: NumberFormat, onPick: (Int) -> Unit) {
    val c = CoveTheme.extendedColors
    val rowHeight: Dp = 40.dp
    val state = rememberLazyListState(initialFirstVisibleItemIndex = (selected - 2).coerceAtLeast(0))
    LazyColumn(
        Modifier.size(width = 72.dp, height = rowHeight * 5).clip(CoveShapes.md).border(1.dp, c.border, CoveShapes.md)
            .selectableGroup().semantics { contentDescription = label },
        state = state
    ) {
        items((0 until count).toList()) { v ->
            val on = v == selected
            Box(
                Modifier.fillMaxWidth().height(rowHeight)
                    .background(if (on) MaterialTheme.colorScheme.primary else Color.Transparent)
                    .selectable(selected = on, role = Role.RadioButton) { onPick(v) },
                contentAlignment = Alignment.Center
            ) {
                Text(
                    numbers.format(v), style = CoveType.body, fontWeight = if (on) FontWeight.SemiBold else FontWeight.Normal,
                    color = if (on) MaterialTheme.colorScheme.onPrimary else c.textPrimary
                )
            }
        }
    }
}

/** A time picked in a dialog with [CoveTimePicker]; [onConfirm] gets the chosen hour and minute. */
@Composable
fun CoveTimePickerDialog(
    title: String,
    hour: Int,
    minute: Int,
    onDismiss: () -> Unit,
    onConfirm: (hour: Int, minute: Int) -> Unit
) {
    var h by remember { mutableStateOf(hour) }
    var m by remember { mutableStateOf(minute) }
    CoveDialog(
        onDismiss = onDismiss, title = title, size = DialogSize.Sm,
        footer = {
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            CoveButton("OK", { onConfirm(h, m) }, size = ButtonSize.Sm)
        }
    ) {
        CoveTimePicker(h, m, { nh, nm -> h = nh; m = nm }, Modifier.fillMaxWidth().padding(Spacing.lg))
    }
}

import * as React from 'react';
import { IconChevronDown, IconChevronLeft, IconChevronRight } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';
import { useLayoutDirection } from '@/lib/use-layout-direction';

import {
	addDays,
	addMonths,
	clampDay,
	compareDays,
	formatFullDate,
	formatMonthYear,
	formatNumber,
	isDayDisabled,
	isSameDay,
	monthGrid,
	monthLabels,
	startOfDay,
	weekStartFor,
	weekdayLabels,
} from '@/lib/calendar';
import { cn } from '@/lib/utils';

export interface CalendarProps {
	/** Selected day (its time of day is ignored). */
	value?: Date;
	/** Called when a day is chosen with the mouse, Enter or Space. */
	onSelect: (day: Date) => void;
	/** Days before this one are disabled. */
	min?: Date;
	/** Days after this one are disabled. */
	max?: Date;
	/** Month shown first when nothing is selected. Defaults to the current month. */
	defaultMonth?: Date;
	/** Focus the active day on mount. */
	autoFocus?: boolean;
	className?: string;
}

const NAV_BTN =
	'inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-40 cursor-pointer [&_svg]:size-4 rtl:[&_svg]:rotate-180';

/**
 * The app's own month calendar: a keyboard-navigable ARIA grid with a month/year jump view, optional min/max days,
 * a highlighted today and selection, localised names with the locale's first weekday, and RTL layout.
 *
 * Keys on a day: arrows move by a day or week (left and right swap in RTL), PageUp/PageDown change month (with Shift,
 * year), Home/End go to the start/end of the week, Enter or Space picks the day.
 *
 * @example
 * <Calendar value={day} onSelect={setDay} min={new Date()} />
 */
export function Calendar({ value, onSelect, min, max, defaultMonth, autoFocus, className }: CalendarProps) {
	const { t, i18n } = useTranslation();
	const locale = i18n.language || 'en';
	const rtl = useLayoutDirection() === 'rtl';
	const today = React.useMemo(() => startOfDay(new Date()), []);

	const [active, setActive] = React.useState(() => clampDay(value ?? defaultMonth ?? today, min, max));
	const [view, setView] = React.useState<'days' | 'months'>('days');
	const [pickerYear, setPickerYear] = React.useState(active.getFullYear());
	const gridRef = React.useRef<HTMLDivElement>(null);
	const wantFocus = React.useRef(!!autoFocus);

	const weekStart = weekStartFor(locale);
	const weeks = React.useMemo(() => monthGrid(active.getFullYear(), active.getMonth(), weekStart), [active, weekStart]);
	const weekdays = React.useMemo(() => weekdayLabels(locale, weekStart), [locale, weekStart]);
	const months = React.useMemo(() => monthLabels(locale), [locale]);

	React.useEffect(() => {
		if (!wantFocus.current || view !== 'days') return;
		wantFocus.current = false;
		gridRef.current?.querySelector<HTMLElement>('[tabindex="0"]')?.focus();
	}, [active, view]);

	const moveTo = (next: Date) => {
		wantFocus.current = true;
		setActive(clampDay(next, min, max));
	};

	const monthDisabled = (year: number, month: number) =>
		(!!min && compareDays(new Date(year, month + 1, 0), min) < 0) || (!!max && compareDays(new Date(year, month, 1), max) > 0);
	const prevDisabled = monthDisabled(active.getFullYear(), active.getMonth() - 1);
	const nextDisabled = monthDisabled(active.getFullYear(), active.getMonth() + 1);

	const onGridKeyDown = (e: React.KeyboardEvent) => {
		const horizontal = rtl ? -1 : 1;
		const offset = (weekStart + 6) % 7; // weekday index of the last day of a week
		let next: Date | undefined;
		switch (e.key) {
			case 'ArrowRight': next = addDays(active, horizontal); break;
			case 'ArrowLeft': next = addDays(active, -horizontal); break;
			case 'ArrowDown': next = addDays(active, 7); break;
			case 'ArrowUp': next = addDays(active, -7); break;
			case 'PageDown': next = addMonths(active, e.shiftKey ? 12 : 1); break;
			case 'PageUp': next = addMonths(active, e.shiftKey ? -12 : -1); break;
			case 'Home': next = addDays(active, -((active.getDay() - weekStart + 7) % 7)); break;
			case 'End': next = addDays(active, (offset - active.getDay() + 7) % 7); break;
			default: return;
		}
		e.preventDefault();
		moveTo(next);
	};

	const openMonthView = () => {
		setPickerYear(active.getFullYear());
		setView('months');
	};

	const pickMonth = (m: number) => {
		wantFocus.current = true;
		const lastDay = new Date(pickerYear, m + 1, 0).getDate();
		setActive(clampDay(new Date(pickerYear, m, Math.min(active.getDate(), lastDay)), min, max));
		setView('days');
	};

	return (
		<div
			data-slot="calendar"
			dir={rtl ? 'rtl' : 'ltr'}
			className={cn('w-[17.5rem] select-none p-3 text-sm text-foreground', className)}
			onKeyDown={(e) => {
				if (e.key === 'Escape' && view === 'months') {
					e.stopPropagation();
					wantFocus.current = true;
					setView('days');
				}
			}}
		>
			{view === 'days' ? (
				<>
					<div className="mb-2 flex items-center justify-between gap-1">
						<button type="button" className={NAV_BTN} aria-label={t('common.prev_month')} disabled={prevDisabled} onClick={() => setActive(clampDay(addMonths(active, -1), min, max))}>
							<IconChevronLeft aria-hidden="true" />
						</button>
						<button
							type="button"
							className="inline-flex h-8 items-center gap-1 rounded-md px-2 font-medium transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring cursor-pointer"
							aria-label={`${formatMonthYear(locale, active)}. ${t('common.choose_month_year')}`}
							aria-live="polite"
							onClick={openMonthView}
						>
							<span>{formatMonthYear(locale, active)}</span>
							<IconChevronDown className="size-3.5 text-muted-foreground" aria-hidden="true" />
						</button>
						<button type="button" className={NAV_BTN} aria-label={t('common.next_month')} disabled={nextDisabled} onClick={() => setActive(clampDay(addMonths(active, 1), min, max))}>
							<IconChevronRight aria-hidden="true" />
						</button>
					</div>
					<div ref={gridRef} role="grid" aria-label={formatMonthYear(locale, active)} onKeyDown={onGridKeyDown}>
						<div role="row" className="grid grid-cols-7">
							{weekdays.map((w) => (
								<div key={w.long} role="columnheader" aria-label={w.long} className="flex h-8 items-center justify-center text-xs text-muted-foreground">
									{w.narrow}
								</div>
							))}
						</div>
						{weeks.map((week, wi) => (
							<div key={wi} role="row" className="grid grid-cols-7">
								{week.map((day) => {
									const outside = day.getMonth() !== active.getMonth();
									const selected = isSameDay(day, value);
									const isToday = isSameDay(day, today);
									const disabled = isDayDisabled(day, min, max);
									const isActive = isSameDay(day, active);
									return (
										<button
											key={day.getTime()}
											type="button"
											role="gridcell"
											aria-selected={selected}
											aria-current={isToday ? 'date' : undefined}
											aria-disabled={disabled || undefined}
											aria-label={formatFullDate(locale, day)}
											tabIndex={isActive ? 0 : -1}
											data-today={isToday || undefined}
											data-outside={outside || undefined}
											disabled={disabled}
											onClick={() => onSelect(startOfDay(day))}
											onFocus={() => !isActive && setActive(day)}
											className={cn(
												'mx-auto flex h-9 w-9 items-center justify-center rounded-md text-sm transition-colors cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
												'hover:bg-accent hover:text-accent-foreground',
												outside && 'text-muted-foreground',
												isToday && !selected && 'border border-primary font-semibold text-link',
												selected && 'bg-primary font-semibold text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground',
												disabled && 'pointer-events-none opacity-40',
											)}
										>
											{formatNumber(locale, day.getDate())}
										</button>
									);
								})}
							</div>
						))}
					</div>
				</>
			) : (
				<>
					<div className="mb-2 flex items-center justify-between gap-1">
						<button type="button" className={NAV_BTN} aria-label={t('common.prev_year')} disabled={monthDisabled(pickerYear - 1, 11) && monthDisabled(pickerYear - 1, 0)} onClick={() => setPickerYear((y) => y - 1)}>
							<IconChevronLeft aria-hidden="true" />
						</button>
						<span className="font-medium" aria-live="polite">{formatNumber(locale, pickerYear)}</span>
						<button type="button" className={NAV_BTN} aria-label={t('common.next_year')} disabled={monthDisabled(pickerYear + 1, 0) && monthDisabled(pickerYear + 1, 11)} onClick={() => setPickerYear((y) => y + 1)}>
							<IconChevronRight aria-hidden="true" />
						</button>
					</div>
					<div role="group" aria-label={t('common.choose_month_year')} className="grid grid-cols-3 gap-1">
						{months.map((name, m) => {
							const current = pickerYear === active.getFullYear() && m === active.getMonth();
							return (
								<button
									key={m}
									type="button"
									disabled={monthDisabled(pickerYear, m)}
									aria-pressed={current}
									onClick={() => pickMonth(m)}
									className={cn(
										'h-10 rounded-md px-1 text-sm transition-colors cursor-pointer hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-40',
										current && 'bg-primary font-semibold text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground',
									)}
								>
									{name}
								</button>
							);
						})}
					</div>
				</>
			)}
		</div>
	);
}

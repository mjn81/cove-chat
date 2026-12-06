/*
 * Pure date helpers behind the custom calendar. Days are local-time `Date`s at 00:00; ISO strings are `YYYY-MM-DD`.
 * Labels always use the Gregorian calendar (Persian and Arabic keep Gregorian dates) but follow the UI language.
 */

/** 0 = Sunday ... 6 = Saturday. */
export type WeekDay = 0 | 1 | 2 | 3 | 4 | 5 | 6;

export function startOfDay(d: Date): Date {
	return new Date(d.getFullYear(), d.getMonth(), d.getDate());
}

export function addDays(d: Date, n: number): Date {
	return new Date(d.getFullYear(), d.getMonth(), d.getDate() + n);
}

/** Moves by whole months, clamping the day (31 Jan + 1 month = 28/29 Feb). */
export function addMonths(d: Date, n: number): Date {
	const first = new Date(d.getFullYear(), d.getMonth() + n, 1);
	const last = new Date(first.getFullYear(), first.getMonth() + 1, 0).getDate();
	return new Date(first.getFullYear(), first.getMonth(), Math.min(d.getDate(), last));
}

export function isSameDay(a: Date | undefined, b: Date | undefined): boolean {
	return !!a && !!b && a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

/** Negative, zero or positive like a comparator, ignoring the time of day. */
export function compareDays(a: Date, b: Date): number {
	return startOfDay(a).getTime() - startOfDay(b).getTime();
}

/** Pulls `d` into the `[min, max]` range (either bound optional). */
export function clampDay(d: Date, min?: Date, max?: Date): Date {
	if (min && compareDays(d, min) < 0) return startOfDay(min);
	if (max && compareDays(d, max) > 0) return startOfDay(max);
	return startOfDay(d);
}

export function isDayDisabled(d: Date, min?: Date, max?: Date): boolean {
	return (!!min && compareDays(d, min) < 0) || (!!max && compareDays(d, max) > 0);
}

export function toIsoDate(d: Date): string {
	const mm = String(d.getMonth() + 1).padStart(2, '0');
	const dd = String(d.getDate()).padStart(2, '0');
	return `${String(d.getFullYear()).padStart(4, '0')}-${mm}-${dd}`;
}

/** Parses `YYYY-MM-DD`; anything else (including impossible dates) gives `undefined`. */
export function parseIsoDate(s: string | undefined): Date | undefined {
	const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s ?? '');
	if (!m) return undefined;
	const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
	return toIsoDate(d) === s ? d : undefined;
}

/** Locale tag forced onto the Gregorian calendar. */
function gregorian(locale: string): string {
	const base = locale.split('-u-')[0] || 'en';
	return `${base}-u-ca-gregory`;
}

/** First day of the week for a locale, from `Intl` when the engine knows it, else a small table. */
export function weekStartFor(locale: string): WeekDay {
	try {
		const loc = new Intl.Locale(locale) as Intl.Locale & {
			getWeekInfo?: () => { firstDay: number };
			weekInfo?: { firstDay: number };
		};
		const info = loc.getWeekInfo?.() ?? loc.weekInfo;
		if (info) return (info.firstDay % 7) as WeekDay;
	} catch {
		/* fall through to the table */
	}
	const lang = locale.split('-')[0];
	if (lang === 'fa' || lang === 'ar') return 6;
	if (lang === 'ru' || lang === 'tr') return 1;
	return 0;
}

/** Always 6 weeks of 7 days, starting on `weekStart`, covering the month of (`year`, `month`). */
export function monthGrid(year: number, month: number, weekStart: WeekDay): Date[][] {
	const first = new Date(year, month, 1);
	const lead = (first.getDay() - weekStart + 7) % 7;
	const start = new Date(year, month, 1 - lead);
	return Array.from({ length: 6 }, (_, w) => Array.from({ length: 7 }, (_, d) => addDays(start, w * 7 + d)));
}

/** Weekday labels in display order, narrow for the header and long for screen readers. */
export function weekdayLabels(locale: string, weekStart: WeekDay): { narrow: string; long: string }[] {
	const tag = gregorian(locale);
	const narrow = new Intl.DateTimeFormat(tag, { weekday: 'narrow' });
	const long = new Intl.DateTimeFormat(tag, { weekday: 'long' });
	// 2023-01-01 was a Sunday.
	return Array.from({ length: 7 }, (_, i) => {
		const d = new Date(2023, 0, 1 + ((weekStart + i) % 7));
		return { narrow: narrow.format(d), long: long.format(d) };
	});
}

export function monthLabels(locale: string, style: 'long' | 'short' = 'long'): string[] {
	const f = new Intl.DateTimeFormat(gregorian(locale), { month: style });
	return Array.from({ length: 12 }, (_, m) => f.format(new Date(2023, m, 1)));
}

export function formatMonthYear(locale: string, d: Date): string {
	return new Intl.DateTimeFormat(gregorian(locale), { month: 'long', year: 'numeric' }).format(d);
}

export function formatFullDate(locale: string, d: Date): string {
	return new Intl.DateTimeFormat(gregorian(locale), { dateStyle: 'full' }).format(d);
}

export function formatMediumDate(locale: string, d: Date): string {
	return new Intl.DateTimeFormat(gregorian(locale), { dateStyle: 'medium' }).format(d);
}

export function formatMediumDateTime(locale: string, d: Date): string {
	return new Intl.DateTimeFormat(gregorian(locale), { dateStyle: 'medium', timeStyle: 'short' }).format(d);
}

export function formatNumber(locale: string, n: number): string {
	return new Intl.NumberFormat(gregorian(locale), { useGrouping: false }).format(n);
}

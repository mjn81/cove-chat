import { describe, expect, it } from 'vitest';

import { addMonths, clampDay, formatMonthYear, isDayDisabled, monthGrid, parseIsoDate, toIsoDate, weekStartFor, weekdayLabels } from './calendar';

describe('calendar helpers', () => {
	it('round-trips ISO dates and rejects impossible ones', () => {
		expect(toIsoDate(new Date(2026, 0, 5))).toBe('2026-01-05');
		expect(parseIsoDate('2026-02-28')).toEqual(new Date(2026, 1, 28));
		expect(parseIsoDate('2026-02-30')).toBeUndefined();
		expect(parseIsoDate('')).toBeUndefined();
	});

	it('clamps the day when adding months', () => {
		expect(addMonths(new Date(2026, 0, 31), 1)).toEqual(new Date(2026, 1, 28));
		expect(addMonths(new Date(2024, 0, 31), 1)).toEqual(new Date(2024, 1, 29));
		expect(addMonths(new Date(2026, 0, 15), -1)).toEqual(new Date(2025, 11, 15));
	});

	it('builds six full weeks starting on the requested weekday', () => {
		const sun = monthGrid(2026, 9, 0);
		expect(sun).toHaveLength(6);
		expect(sun[0][0].getDay()).toBe(0);
		expect(sun[0].some((d) => d.getDate() === 1 && d.getMonth() === 9)).toBe(true);
		const sat = monthGrid(2026, 9, 6);
		expect(sat[0][0].getDay()).toBe(6);
	});

	it('knows week starts and labels per locale, on the Gregorian calendar', () => {
		expect(weekStartFor('fa')).toBe(6);
		expect(weekStartFor('ru')).toBe(1);
		expect(weekdayLabels('en', 0)[0].long).toBe('Sunday');
		expect(weekdayLabels('en', 1)[0].long).toBe('Monday');
		expect(formatMonthYear('fa', new Date(2026, 9, 1))).toMatch(/2026|۲۰۲۶/);
	});

	it('applies min and max', () => {
		const min = new Date(2026, 5, 10);
		const max = new Date(2026, 5, 20);
		expect(isDayDisabled(new Date(2026, 5, 9, 23), min, max)).toBe(true);
		expect(isDayDisabled(new Date(2026, 5, 10, 0), min, max)).toBe(false);
		expect(isDayDisabled(new Date(2026, 5, 21), min, max)).toBe(true);
		expect(clampDay(new Date(2026, 6, 1), min, max)).toEqual(max);
	});
});

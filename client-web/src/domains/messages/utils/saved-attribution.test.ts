import { describe, expect, it } from 'vitest';
import { buildSavedAttribution, formatLocalDate } from './saved-attribution';

describe('buildSavedAttribution', () => {
	it('builds the exact header line for a named channel', () => {
		const sentAt = new Date(2026, 11, 5, 14, 30).toISOString();
		expect(buildSavedAttribution({ sourceLabel: '#general', sentAt, label: 'Saved from' })).toBe(
			'↪ Saved from #general · 2026-12-05',
		);
	});

	it('uses the person name as is for a direct message', () => {
		const sentAt = new Date(2026, 0, 2, 9, 0).toISOString();
		expect(buildSavedAttribution({ sourceLabel: 'alice', sentAt, label: 'Saved from' })).toBe(
			'↪ Saved from alice · 2026-01-02',
		);
	});

	it('zero-pads month and day in the local time zone', () => {
		expect(formatLocalDate(new Date(2026, 2, 7, 23, 59))).toBe('2026-03-07');
		expect(formatLocalDate(new Date(2026, 8, 1, 0, 0))).toBe('2026-09-01');
	});

	it('keeps a right-to-left label in logical order after the arrow', () => {
		const sentAt = new Date(2026, 5, 15, 12, 0).toISOString();
		const line = buildSavedAttribution({ sourceLabel: '#news', sentAt, label: 'تم الحفظ من' });
		expect(line).toBe('↪ تم الحفظ من #news · 2026-06-15');
	});
});

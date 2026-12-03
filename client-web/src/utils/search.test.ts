import { afterEach, describe, expect, it } from 'vitest';
import i18n from '@/i18n';
import { formatDayLabel } from './datetime';
import { formatPercent, upperForUi } from './locale';
import { foldForSearch } from './search';

describe('Turkish text handling', () => {
	afterEach(async () => {
		await i18n.changeLanguage('en');
	});

	it.each([
		['İstanbul', 'istanbul'],
		['IŞIK', 'ışık'],
		['Işık', 'IŞIK'],
	])('search matches %s with %s', (stored, typed) => {
		expect(foldForSearch(stored)).toContain(foldForSearch(typed));
	});

	it.each([
		['Çağrı', 'cagri'],
		['İŞLEM', 'islem'],
		['Öğrenci', 'ogrenci'],
		['ёлка', 'елка'],
		['كَتَبَ', 'كتب'],
		['كتب', 'كَتَبَ'],
	])('search ignores accents: %s with %s', (stored, typed) => {
		expect(foldForSearch(stored)).toContain(foldForSearch(typed));
	});

	it('leaves Persian text unchanged', () => {
		expect(foldForSearch('فارسی')).toBe('فارسی');
	});

	it('upper-cases, formats percentages and names days in Turkish', async () => {
		await i18n.changeLanguage('tr');
		expect(upperForUi('i')).toBe('İ');
		expect(formatPercent(50)).toBe('%50');
		expect(formatDayLabel(new Date(2020, 9, 21), { today: '', yesterday: '' })).toContain('Eki');
	});

	it('leaves English as it was', () => {
		expect(upperForUi('i')).toBe('I');
		expect(formatPercent(50)).toBe('50%');
	});
});

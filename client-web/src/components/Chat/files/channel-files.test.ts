import { afterEach, describe, expect, it } from 'vitest';
import i18n from '@/i18n';
import { fileKind, formatDuration, formatFileSize, groupByMonth, linkInitial, linkTitle, monthLabel } from './channel-files';

describe('formatDuration', () => {
	it('writes m:ss and h:mm:ss', () => {
		expect(formatDuration(0)).toBe('0:00');
		expect(formatDuration(75)).toBe('1:15');
		expect(formatDuration(3725)).toBe('1:02:05');
	});
});

describe('formatFileSize', () => {
	it('uses B, KB, MB and GB', () => {
		expect(formatFileSize(512)).toBe('512 B');
		expect(formatFileSize(2048)).toBe('2 KB');
		expect(formatFileSize(5 * (1 << 20))).toBe('5.0 MB');
		expect(formatFileSize(3 * (1 << 30))).toBe('3.0 GB');
	});
});

describe('fileKind', () => {
	it('maps MIME types and falls back to the extension', () => {
		expect(fileKind('application/pdf')).toBe('pdf');
		expect(fileKind('audio/webm')).toBe('audio');
		expect(fileKind('application/zip')).toBe('archive');
		expect(fileKind('application/octet-stream', 'report.xlsx')).toBe('sheet');
		expect(fileKind('application/octet-stream', 'notes.docx')).toBe('doc');
		expect(fileKind('text/plain')).toBe('text');
		expect(fileKind('application/octet-stream', 'blob')).toBe('other');
	});
});

describe('groupByMonth', () => {
	it('starts a new group whenever the calendar month changes, keeping the order', () => {
		const items = [
			{ id: 'a', at: '2026-12-20T12:00:00' },
			{ id: 'b', at: '2026-12-02T12:00:00' },
			{ id: 'c', at: '2026-11-28T12:00:00' },
		];
		const groups = groupByMonth(items, (i) => i.at);
		expect(groups.map((g) => [g.key, g.items.map((i) => i.id)])).toEqual([
			['2026-12', ['a', 'b']],
			['2026-11', ['c']],
		]);
	});
});

describe('link rows', () => {
	const row = (text: string) => ({
		url: 'https://www.example.com/a',
		domain: 'example.com',
		message: { text } as never,
	});

	it('titles a link with the message text around it, or the domain when it is only the link', () => {
		expect(linkTitle(row('look at this https://www.example.com/a'))).toBe('look at this');
		expect(linkTitle(row('https://www.example.com/a'))).toBe('example.com');
	});

	it('draws the first letter of the domain, ignoring www', () => {
		expect(linkInitial('www.example.com')).toBe('E');
		expect(linkInitial('')).toBe('?');
	});
});

describe('monthLabel', () => {
	const dec = new Date(2026, 11, 1);
	afterEach(async () => {
		await i18n.changeLanguage('en');
	});

	it('follows the app language, in the Gregorian calendar', async () => {
		expect(monthLabel(dec, 'en')).toBe('December 2026');
		for (const lang of ['fa', 'ar', 'ru', 'tr']) {
			await i18n.changeLanguage(lang);
			const label = monthLabel(dec);
			expect(label, lang).not.toMatch(/December/);
			expect(label, lang).toMatch(/2026|۲۰۲۶|٢٠٢٦/);
		}
		await i18n.changeLanguage('fa');
		expect(monthLabel(dec)).toContain('دسامبر');
	});
});

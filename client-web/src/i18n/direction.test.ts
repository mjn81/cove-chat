import { describe, expect, it, vi } from 'vitest';
import {
	isLayoutDirectionChoice,
	languageTextDirection,
	LAYOUT_DIRECTION_CHOICES,
	readStoredDirection,
	resolveDirection,
} from './direction';

describe('resolveDirection', () => {
	it('is exactly the user setting', () => {
		expect(resolveDirection('ltr')).toBe('ltr');
		expect(resolveDirection('rtl')).toBe('rtl');
	});

	it('falls back to ltr for anything else, including the removed "language" choice', () => {
		expect(resolveDirection('language')).toBe('ltr');
		expect(resolveDirection(undefined)).toBe('ltr');
		expect(resolveDirection(null)).toBe('ltr');
	});
});

describe('languageTextDirection (mismatch detection only)', () => {
	it('reports the script direction of each language', () => {
		for (const l of ['ar', 'he', 'ur', 'fa']) expect(languageTextDirection(l)).toBe('rtl');
		for (const l of ['en', 'ru', 'tr']) expect(languageTextDirection(l)).toBe('ltr');
	});

	it('handles region tags and a missing language', () => {
		expect(languageTextDirection('ar-EG')).toBe('rtl');
		expect(languageTextDirection('en-US')).toBe('ltr');
		expect(languageTextDirection(undefined)).toBe('ltr');
	});
});

describe('layout direction choices', () => {
	it('offers only left to right and right to left', () => {
		expect([...LAYOUT_DIRECTION_CHOICES]).toEqual(['ltr', 'rtl']);
		expect(isLayoutDirectionChoice('language')).toBe(false);
		expect(isLayoutDirectionChoice('rtl')).toBe(true);
		expect(isLayoutDirectionChoice(undefined)).toBe(false);
	});
});

describe('readStoredDirection (boot, before first paint)', () => {
	const storage = (value: string | null) => ({ getItem: vi.fn(() => value) });

	it('defaults to ltr with nothing stored', () => {
		expect(readStoredDirection(storage(null))).toBe('ltr');
	});

	it('reads the persisted layout direction', () => {
		expect(readStoredDirection(storage(JSON.stringify({ state: { layoutDirection: 'rtl' }, version: 3 })))).toBe('rtl');
		expect(readStoredDirection(storage(JSON.stringify({ state: { layoutDirection: 'ltr' }, version: 3 })))).toBe('ltr');
	});

	it('maps an old "language" value and corrupt storage to ltr', () => {
		expect(readStoredDirection(storage(JSON.stringify({ state: { layoutDirection: 'language' }, version: 2 })))).toBe('ltr');
		expect(readStoredDirection(storage('{not json'))).toBe('ltr');
	});

	it('the language never matters: index.ts sets <html dir> from the stored setting', async () => {
		localStorage.setItem('cove_lang', 'ar');
		localStorage.setItem('app-settings', JSON.stringify({ state: { layoutDirection: 'ltr' }, version: 3 }));
		vi.resetModules();
		await import('./index');
		expect(document.documentElement.dir).toBe('ltr');
		localStorage.setItem('cove_lang', 'en');
		localStorage.setItem('app-settings', JSON.stringify({ state: { layoutDirection: 'rtl' }, version: 3 }));
		vi.resetModules();
		await import('./index');
		expect(document.documentElement.dir).toBe('rtl');
		localStorage.clear();
	});
});

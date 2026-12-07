import { describe, expect, it } from 'vitest';
import { isLayoutDirectionChoice, languageDirection, resolveDirection } from './direction';

describe('resolveDirection', () => {
	it('follows the language on "language" (Farsi stays LTR by product decision)', () => {
		expect(resolveDirection('language', 'en')).toBe('ltr');
		expect(resolveDirection('language', 'fa')).toBe('ltr');
		expect(resolveDirection('language', 'ru')).toBe('ltr');
		expect(resolveDirection('language', 'tr')).toBe('ltr');
		expect(resolveDirection('language', 'ar')).toBe('rtl');
		expect(resolveDirection('language', 'he')).toBe('rtl');
		expect(resolveDirection('language', 'ur')).toBe('rtl');
	});

	it('handles region tags and a missing language', () => {
		expect(languageDirection('ar-EG')).toBe('rtl');
		expect(languageDirection('en-US')).toBe('ltr');
		expect(languageDirection(undefined)).toBe('ltr');
	});

	it('an explicit choice wins over the language', () => {
		expect(resolveDirection('rtl', 'en')).toBe('rtl');
		expect(resolveDirection('ltr', 'ar')).toBe('ltr');
		expect(resolveDirection('rtl', 'fa')).toBe('rtl');
	});

	it('validates stored choices', () => {
		expect(isLayoutDirectionChoice('language')).toBe(true);
		expect(isLayoutDirectionChoice('auto')).toBe(false);
		expect(isLayoutDirectionChoice(undefined)).toBe(false);
	});
});

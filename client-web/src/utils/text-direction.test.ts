import { describe, expect, it } from 'vitest';
import { firstStrongDirection, textDirection } from './text-direction';

describe('firstStrongDirection', () => {
	it('is ltr for English and other Latin text, rtl for Arabic, Persian and Hebrew', () => {
		expect(firstStrongDirection('Hello there')).toBe('ltr');
		expect(firstStrongDirection('Привет')).toBe('ltr');
		expect(firstStrongDirection('مرحبا بالجميع')).toBe('rtl');
		expect(firstStrongDirection('سلام دنیا')).toBe('rtl');
		expect(firstStrongDirection('שלום')).toBe('rtl');
	});

	it('is decided by the first strong letter, so a mixed message follows how it starts', () => {
		expect(firstStrongDirection('Meeting في الصباح')).toBe('ltr');
		expect(firstStrongDirection('في الصباح meeting')).toBe('rtl');
	});

	it('skips leading digits, punctuation and emoji', () => {
		expect(firstStrongDirection('123 ... مرحبا')).toBe('rtl');
		expect(firstStrongDirection('!! 👍 ok')).toBe('ltr');
		expect(firstStrongDirection('12345')).toBeNull();
		expect(firstStrongDirection('')).toBeNull();
	});

	it('ignores URLs, @usernames and code spans when deciding', () => {
		expect(firstStrongDirection('https://covechat.dev مرحبا')).toBe('rtl');
		expect(firstStrongDirection('@alice مرحبا')).toBe('rtl');
		expect(firstStrongDirection('`npm run dev` مرحبا')).toBe('rtl');
		expect(firstStrongDirection('@alice')).toBeNull();
	});
});

describe('textDirection', () => {
	it('falls back to auto (or the given fallback) when there is nothing strong', () => {
		expect(textDirection('مرحبا')).toBe('rtl');
		expect(textDirection('42')).toBe('auto');
		expect(textDirection('42', 'ltr')).toBe('ltr');
		expect(textDirection(undefined)).toBe('auto');
	});
});

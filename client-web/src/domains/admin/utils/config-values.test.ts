import { describe, expect, it } from 'vitest';

import { parseDomains, sameValue } from './config-values';

describe('parseDomains', () => {
	it('splits on commas and spaces and lower-cases', () => {
		expect(parseDomains(' Chat.Example.org, b.fed.test  c.fed.test,')).toEqual(['chat.example.org', 'b.fed.test', 'c.fed.test']);
		expect(parseDomains('')).toEqual([]);
	});
});

describe('sameValue', () => {
	it('compares lists by content', () => {
		expect(sameValue(['a'], ['a'])).toBe(true);
		expect(sameValue(['a'], ['a', 'b'])).toBe(false);
		expect(sameValue(3, 3)).toBe(true);
		expect(sameValue('a', ['a'])).toBe(false);
	});
});

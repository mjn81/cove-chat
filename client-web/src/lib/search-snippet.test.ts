import { describe, expect, it } from 'vitest';

import { snippetAround } from './search-snippet';

describe('snippetAround', () => {
	it('splits the text around the first match, ignoring case', () => {
		expect(snippetAround('Please send the Budget sheet', 'budget')).toEqual({ before: 'Please send the ', match: 'Budget', after: ' sheet' });
	});

	it('matches without accents and maps back onto the original letters', () => {
		const s = snippetAround('Çağrı başladı', 'cagri');
		expect(s.match).toBe('Çağrı');
		expect(s.after).toBe(' başladı');
	});

	it('clips a long lead with an ellipsis so the match stays visible', () => {
		const s = snippetAround('a'.repeat(60) + ' needle here', 'needle', 10);
		expect(s.before.startsWith('…')).toBe(true);
		expect(s.before.length).toBeLessThanOrEqual(11);
		expect(s.match).toBe('needle');
	});

	it('returns the plain text when nothing matches or there is no query', () => {
		expect(snippetAround('hello  world', 'zzz')).toEqual({ before: '', match: '', after: 'hello world' });
		expect(snippetAround('hello', '  ')).toEqual({ before: '', match: '', after: 'hello' });
	});
});

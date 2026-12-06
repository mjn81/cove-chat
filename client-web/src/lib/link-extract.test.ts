import { describe, expect, it } from 'vitest';
import { domainOf, extractLinks } from './link-extract';

const urls = (text: string) => extractLinks(text).map((l) => l.url);

describe('extractLinks', () => {
	it('finds http and https links with their domain', () => {
		expect(extractLinks('see https://Example.com/a?b=1#c and http://sub.test.org')).toEqual([
			{ url: 'https://Example.com/a?b=1#c', domain: 'example.com' },
			{ url: 'http://sub.test.org', domain: 'sub.test.org' },
		]);
	});

	it('strips trailing sentence punctuation', () => {
		expect(urls('Go to https://a.com/x.')).toEqual(['https://a.com/x']);
		expect(urls('Is it https://a.com/x?! Yes, https://b.com/y; or "https://c.com/z", maybe')).toEqual([
			'https://a.com/x',
			'https://b.com/y',
			'https://c.com/z',
		]);
		expect(urls('**https://a.com/x**')).toEqual(['https://a.com/x']);
	});

	it('handles parentheses: wrapping ones are dropped, balanced ones kept', () => {
		expect(urls('(see https://a.com/x)')).toEqual(['https://a.com/x']);
		expect(urls('https://en.wikipedia.org/wiki/Foo_(bar)')).toEqual(['https://en.wikipedia.org/wiki/Foo_(bar)']);
		expect(urls('(https://en.wikipedia.org/wiki/Foo_(bar))')).toEqual(['https://en.wikipedia.org/wiki/Foo_(bar)']);
	});

	it('reads the url of a markdown link, not its text', () => {
		expect(urls('[docs](https://a.com/docs) and [https://fake.com](https://real.com)')).toEqual([
			'https://a.com/docs',
			'https://real.com',
		]);
		expect(urls('[wiki](https://en.wikipedia.org/wiki/Foo_(bar)) done')).toEqual(['https://en.wikipedia.org/wiki/Foo_(bar)']);
	});

	it('ignores other schemes and bare words', () => {
		expect(urls('javascript:alert(1) mailto:a@b.com ftp://x.org/f file:///etc/passwd data:text/html,hi')).toEqual([]);
		expect(urls('[x](javascript:alert(1))')).toEqual([]);
		expect(urls('no links here, just example.com')).toEqual([]);
		expect(urls('https://')).toEqual([]);
	});

	it('accepts www. links and normalises them to https', () => {
		expect(extractLinks('visit www.example.com/page.')).toEqual([{ url: 'https://www.example.com/page', domain: 'example.com' }]);
	});

	it('collapses duplicates and keeps unicode, ports and credentials out of the domain', () => {
		expect(urls('https://a.com https://a.com [again](https://a.com)')).toEqual(['https://a.com']);
		expect(extractLinks('http://user:pw@host.example:8080/p')[0].domain).toBe('host.example');
		expect(extractLinks('https://пример.рф/путь')[0].domain).toBe('пример.рф');
	});

	it('stops at angle brackets and returns nothing for empty text', () => {
		expect(urls('<https://a.com/x>')).toEqual(['https://a.com/x']);
		expect(extractLinks('')).toEqual([]);
	});

	it('domainOf mirrors the extracted domain', () => {
		expect(domainOf('https://WWW.Example.com/x')).toBe('example.com');
		expect(domainOf('not a url')).toBe('not a url');
	});
});

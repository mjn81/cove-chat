import { describe, expect, it } from 'vitest';
import {
	NO_FILTERS,
	activeFilterCount,
	filterIndexed,
	filterLinkRows,
	hasActiveFilters,
	linkRows,
	type SearchFilters,
} from './history-filter';
import { domainOf } from './link-extract';
import type { IndexedMessage } from './history-index';

const local = (y: number, m: number, d: number, h = 12) => new Date(y, m - 1, d, h).toISOString();
const msg = (id: string, sender: string, sent_at: string, text: string, kinds: IndexedMessage['kinds'] = [], links: string[] = []): IndexedMessage => ({
	id,
	sender_id: sender,
	sent_at,
	type: 'text',
	text,
	links,
	kinds,
});

// Newest first.
const data: IndexedMessage[] = [
	msg('5', 'bob', local(2026, 3, 10), 'Cağrı raporu https://docs.example.com/a', ['link'], ['https://docs.example.com/a']),
	msg('4', 'alice', local(2026, 3, 9, 23), 'voice', ['voice']),
	msg('3', 'alice', local(2026, 3, 9, 0), 'photo.png', ['media']),
	msg('2', 'bob', local(2026, 3, 8), 'budget.pdf', ['file']),
	msg('1', 'alice', local(2026, 3, 1), 'Hello there', []),
];
const ids = (r: IndexedMessage[]) => r.map((m) => m.id);
const f = (p: Partial<SearchFilters>): SearchFilters => ({ ...NO_FILTERS, ...p });

describe('filterIndexed', () => {
	it('keeps everything, in order, with no filters', () => {
		expect(ids(filterIndexed(data, NO_FILTERS))).toEqual(['5', '4', '3', '2', '1']);
	});

	it('matches the text accent- and case-insensitively, including links', () => {
		expect(ids(filterIndexed(data, f({ query: 'CAGRI' })))).toEqual(['5']);
		expect(ids(filterIndexed(data, f({ query: 'docs.example' })))).toEqual(['5']);
		expect(ids(filterIndexed(data, f({ query: '  hello ' })))).toEqual(['1']);
	});

	it('filters by sender', () => {
		expect(ids(filterIndexed(data, f({ senderId: 'bob' })))).toEqual(['5', '2']);
	});

	it('filters by what the message has', () => {
		expect(ids(filterIndexed(data, f({ has: 'link' })))).toEqual(['5']);
		expect(ids(filterIndexed(data, f({ has: 'file' })))).toEqual(['2']);
		expect(ids(filterIndexed(data, f({ has: 'media' })))).toEqual(['3']);
		expect(ids(filterIndexed(data, f({ has: 'voice' })))).toEqual(['4']);
	});

	it('date range is inclusive of both whole days in local time', () => {
		expect(ids(filterIndexed(data, f({ from: '2026-03-09', to: '2026-03-09' })))).toEqual(['4', '3']);
		expect(ids(filterIndexed(data, f({ from: '2026-03-09' })))).toEqual(['5', '4', '3']);
		expect(ids(filterIndexed(data, f({ to: '2026-03-08' })))).toEqual(['2', '1']);
	});

	it('a reversed or invalid range', () => {
		expect(filterIndexed(data, f({ from: '2026-03-10', to: '2026-03-01' }))).toEqual([]);
		expect(ids(filterIndexed(data, f({ from: 'garbage', to: '2026-02-30' })))).toHaveLength(5);
	});

	it('combines every filter', () => {
		expect(ids(filterIndexed(data, f({ senderId: 'alice', from: '2026-03-02', has: 'media', query: 'photo' })))).toEqual(['3']);
		expect(filterIndexed(data, f({ senderId: 'bob', has: 'voice' }))).toEqual([]);
	});
});

describe('filter state helpers', () => {
	it('knows when anything is set and counts non-text filters', () => {
		expect(hasActiveFilters(NO_FILTERS)).toBe(false);
		expect(hasActiveFilters(f({ query: '  ' }))).toBe(false);
		expect(hasActiveFilters(f({ has: 'link' }))).toBe(true);
		expect(activeFilterCount(f({ query: 'x', senderId: 'a', has: 'file' }))).toBe(2);
	});
});

describe('links tab rows', () => {
	it('lists one row per link, newest first, and searches domain, url and text', () => {
		const entries = [
			msg('9', 'bob', local(2026, 3, 10), 'two links', ['link'], ['https://a.com/x', 'https://www.b.org']),
			msg('8', 'alice', local(2026, 3, 9), 'read this https://docs.example.com/guide', ['link'], ['https://docs.example.com/guide']),
		];
		const rows = linkRows(entries, domainOf);
		expect(rows.map((r) => [r.message.id, r.domain])).toEqual([
			['9', 'a.com'],
			['9', 'b.org'],
			['8', 'docs.example.com'],
		]);
		expect(filterLinkRows(rows, 'B.ORG').map((r) => r.url)).toEqual(['https://www.b.org']);
		expect(filterLinkRows(rows, 'read this').map((r) => r.message.id)).toEqual(['8']);
		expect(filterLinkRows(rows, '')).toHaveLength(3);
	});
});

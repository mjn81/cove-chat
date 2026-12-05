import { describe, expect, it } from 'vitest';
import { mergeLatestPage } from './catch-up';

const m = (id: string, extra: object = {}) => ({ id, ...extra });
const ids = (pages: { id: string }[][]) => pages.map((p) => p.map((x) => x.id));
const cache = (...pages: { id: string; pending?: string }[][]) => ({ pages, pageParams: pages.map(() => undefined) });

describe('mergeLatestPage', () => {
	it('adds missed messages and keeps older ones and unsent placeholders', () => {
		const old = cache([m('local', { pending: 'failed' }), m('3'), m('2')], [m('1')]);
		const merged = mergeLatestPage(old, [m('5'), m('4'), m('3')]);
		expect(ids(merged!.pages)).toEqual([['local', '5', '4', '3', '2'], ['1']]);
	});

	it('takes the server version: edits replaced, deletions removed', () => {
		const old = cache([m('4', { text: 'before' }), m('3'), m('2')]);
		const merged = mergeLatestPage(old, [m('4', { text: 'after' }), m('2')]);
		expect(ids(merged!.pages)).toEqual([['4', '2']]);
		expect(merged!.pages[0][0]).toMatchObject({ text: 'after' });
	});

	it('keeps a message that arrived while the page was being fetched', () => {
		const merged = mergeLatestPage(cache([m('9'), m('2')]), [m('3'), m('2')]);
		expect(ids(merged!.pages)).toEqual([['9', '3', '2']]);
	});

	it('asks for a fresh load when more was missed than one page', () => {
		expect(mergeLatestPage(cache([m('2'), m('1')]), [m('9'), m('8')])).toBeNull();
	});

	it('changes nothing for an empty page and fills an empty cache', () => {
		const old = cache([m('1')]);
		expect(mergeLatestPage(old, [])).toBe(old);
		expect(ids(mergeLatestPage(cache([]), [m('1')])!.pages)).toEqual([['1']]);
	});
});

import { describe, expect, it } from 'vitest';

import { shareMessagePages } from './useMessages';

type Page = Record<string, unknown>[];
const data = (...pages: Page[]) => ({ pages, pageParams: pages.map(() => undefined) });

describe('shareMessagePages', () => {
	it('keeps the object of every message that did not change when one is added at the front', () => {
		const a = { id: 'a', text: 'one', reactions: [] };
		const b = { id: 'b', text: 'two', reactions: [] };
		const old = data([b, a]);
		// A refetch returns fresh copies of everything, with one new message in front.
		const next = data([{ id: 'c', text: 'three', reactions: [] }, { ...b, reactions: [] }, { ...a, reactions: [] }]);
		const out = shareMessagePages(old, next) as ReturnType<typeof data>;
		expect(out.pages[0][1]).toBe(b);
		expect(out.pages[0][2]).toBe(a);
		expect(out.pages[0][0]).toBe(next.pages[0][0]);
	});

	it('takes the new object of a message that did change', () => {
		const a = { id: 'a', text: 'one' };
		const edited = { id: 'a', text: 'edited' };
		const out = shareMessagePages(data([a]), data([edited])) as ReturnType<typeof data>;
		expect(out.pages[0][0]).toEqual(edited);
	});

	it('returns the new data untouched when there is nothing to compare with', () => {
		const next = data([{ id: 'a' }]);
		expect(shareMessagePages(undefined, next)).toBe(next);
	});
});

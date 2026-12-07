import { afterEach, describe, expect, it, vi } from 'vitest';

import { SEARCH_HIGHLIGHT, clearTextHighlight, highlightTextIn } from './dom-highlight';
import { matchOffsets } from './search-snippet';

describe('matchOffsets', () => {
	it('finds every match, ignoring case and accents, as offsets into the original text', () => {
		expect(matchOffsets('The cat, the Çağrı', 'the')).toEqual([[0, 3], [9, 12]]);
		expect(matchOffsets('Çağrı başladı', 'cagri')).toEqual([[0, 5]]);
		expect(matchOffsets('anything', '  ')).toEqual([]);
	});
});

describe('highlightTextIn', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	function stubHighlights() {
		const store = new Map<string, unknown[]>();
		class FakeHighlight {
			ranges: Range[];
			constructor(...ranges: Range[]) {
				this.ranges = ranges;
			}
		}
		vi.stubGlobal('Highlight', FakeHighlight);
		vi.stubGlobal('CSS', { highlights: { set: (k: string, v: FakeHighlight) => store.set(k, v.ranges), delete: (k: string) => store.delete(k) } });
		return store;
	}

	it('highlights the matched words inside the message text and clears them', () => {
		const store = stubHighlights();
		document.body.innerHTML = '<div id="row">Is <b>the</b> budget ready? Not the sheet.</div>';
		const row = document.getElementById('row') as HTMLElement;
		expect(highlightTextIn(row, 'the')).toBe(2);
		const ranges = store.get(SEARCH_HIGHLIGHT) as Range[];
		expect(ranges.map((r) => r.toString())).toEqual(['the', 'the']);
		clearTextHighlight();
		expect(store.has(SEARCH_HIGHLIGHT)).toBe(false);
	});

	it('does nothing where the highlight API is missing', () => {
		document.body.innerHTML = '<div id="row">the</div>';
		expect(highlightTextIn(document.getElementById('row') as HTMLElement, 'the')).toBe(0);
	});
});

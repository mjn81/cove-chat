import { matchOffsets } from './search-snippet';

/** Name of the CSS highlight (see `::highlight(search-match)` in index.css). */
export const SEARCH_HIGHLIGHT = 'search-match';

interface HighlightRegistry {
	set: (name: string, highlight: unknown) => void;
	delete: (name: string) => void;
}

const registry = (): HighlightRegistry | null => {
	const css = (globalThis as { CSS?: { highlights?: HighlightRegistry } }).CSS;
	return css?.highlights && typeof (globalThis as { Highlight?: unknown }).Highlight === 'function' ? css.highlights : null;
};

/**
 * Highlights every match of `query` inside `root`'s text with the CSS Custom Highlight API, so the rendered message
 * keeps its markup. Does nothing where the API is missing. Returns how many ranges were highlighted.
 */
export function highlightTextIn(root: Element, query: string): number {
	const reg = registry();
	if (!reg) return 0;
	const ranges: Range[] = [];
	const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
	for (let node = walker.nextNode(); node; node = walker.nextNode()) {
		const text = node.textContent ?? '';
		for (const [start, end] of matchOffsets(text, query)) {
			const range = document.createRange();
			range.setStart(node, start);
			range.setEnd(node, end);
			ranges.push(range);
		}
	}
	if (ranges.length === 0) {
		reg.delete(SEARCH_HIGHLIGHT);
		return 0;
	}
	const Ctor = (globalThis as unknown as { Highlight: new (...r: Range[]) => unknown }).Highlight;
	reg.set(SEARCH_HIGHLIGHT, new Ctor(...ranges));
	return ranges.length;
}

/** Removes the search highlight. */
export function clearTextHighlight(): void {
	registry()?.delete(SEARCH_HIGHLIGHT);
}

import { foldForSearch } from '@/utils/search';

/** A result snippet split around the first match: show `match` highlighted between `before` and `after`. */
export interface Snippet {
	before: string;
	match: string;
	after: string;
}

/** Folds `text` char by char for matching, remembering the original offset of every folded char. */
function foldWithOrigins(text: string): { folded: string; origin: number[] } {
	let folded = '';
	const origin: number[] = [];
	let offset = 0;
	for (const ch of Array.from(text)) {
		const f = foldForSearch(ch);
		for (let i = 0; i < f.length; i++) origin.push(offset);
		folded += f;
		offset += ch.length;
	}
	return { folded, origin };
}

/**
 * Every match of `query` in `text` as `[start, end)` offsets into the original string, matched the way the search
 * matches (ignoring case, accents and Arabic harakat). Empty without a query.
 */
export function matchOffsets(text: string, query: string): Array<[number, number]> {
	const q = foldForSearch(query.trim());
	if (!q) return [];
	const { folded, origin } = foldWithOrigins(text);
	const found: Array<[number, number]> = [];
	for (let at = folded.indexOf(q); at >= 0; at = folded.indexOf(q, at + q.length)) {
		const start = origin[at];
		let end = origin[at + q.length - 1];
		end += (Array.from(text.slice(end))[0] ?? '').length;
		while (end < text.length && /\p{M}/u.test(text[end])) end += 1;
		found.push([start, end]);
	}
	return found;
}

/**
 * Cuts a one-line snippet of `text` around the first match of `query` (matched the way the search matches:
 * ignoring case, accents and Arabic harakat), keeping about `lead` characters before it so the match stays visible
 * when the row is clipped. Without a query or a match the snippet is the start of the text with an empty match.
 */
export function snippetAround(text: string, query: string, lead = 24): Snippet {
	const flat = text.replace(/\s+/g, ' ').trim();
	const q = foldForSearch(query.trim());
	if (!q) return { before: '', match: '', after: flat };

	// Fold char by char, remembering where each folded char came from, so the match maps back onto the original.
	let folded = '';
	const origin: number[] = [];
	const chars = Array.from(flat);
	let offset = 0;
	for (const ch of chars) {
		const f = foldForSearch(ch);
		for (let i = 0; i < f.length; i++) origin.push(offset);
		folded += f;
		offset += ch.length;
	}
	const at = folded.indexOf(q);
	if (at < 0) return { before: '', match: '', after: flat };

	const start = origin[at];
	const lastFolded = at + q.length - 1;
	let end = origin[lastFolded];
	// The matched original char is included whole (a letter and its combining marks stay together).
	end += (Array.from(flat.slice(end))[0] ?? '').length;
	while (end < flat.length && /\p{M}/u.test(flat[end])) end += 1;

	const from = Math.max(0, start - lead);
	const clipped = from > 0;
	return {
		before: (clipped ? '…' : '') + flat.slice(from, start),
		match: flat.slice(start, end),
		after: flat.slice(end),
	};
}

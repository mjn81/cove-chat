import { foldForSearch } from '@/utils/search';
import type { HasKind, IndexedMessage } from './history-index';

/** The in-chat search filters. All parts combine: a message must match every one that is set. */
export interface SearchFilters {
	query: string;
	/** User id, or '' for anyone. */
	senderId: string;
	/** First day to include, `YYYY-MM-DD` in the user's local time, or ''. */
	from: string;
	/** Last day to include (the whole day), `YYYY-MM-DD` in local time, or ''. */
	to: string;
	/** Only messages that have this, or '' for any. */
	has: '' | HasKind;
}

export const NO_FILTERS: SearchFilters = { query: '', senderId: '', from: '', to: '', has: '' };

/** Whether anything is set, i.e. whether the results list should replace the plain chat view. */
export function hasActiveFilters(f: SearchFilters): boolean {
	return Boolean(f.query.trim() || f.senderId || f.from || f.to || f.has);
}

/** Number of filters set besides the text query (for a badge on the filter button). */
export function activeFilterCount(f: SearchFilters): number {
	return [f.senderId, f.from, f.to, f.has].filter(Boolean).length;
}

/** Start of a local calendar day in ms, or null when `day` is not a valid `YYYY-MM-DD`. */
function dayStart(day: string): number | null {
	const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
	if (!m) return null;
	const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
	return Number.isNaN(d.getTime()) || d.getMonth() !== Number(m[2]) - 1 ? null : d.getTime();
}

/**
 * Applies the filters to an index, keeping its order (newest first). The text query is accent- and case-insensitive
 * and matches the message text and its links. A date range with `from` after `to` matches nothing.
 */
export function filterIndexed(entries: IndexedMessage[], f: SearchFilters): IndexedMessage[] {
	const q = foldForSearch(f.query.trim());
	const from = f.from ? dayStart(f.from) : null;
	const toDay = f.to ? dayStart(f.to) : null;
	// The end is exclusive: midnight after the chosen day, computed on the calendar so DST days are 23 or 25 hours.
	const end = toDay === null ? null : new Date(toDay);
	const to = end === null ? null : new Date(end.getFullYear(), end.getMonth(), end.getDate() + 1).getTime();
	return entries.filter((e) => {
		if (f.senderId && e.sender_id !== f.senderId) return false;
		if (f.has && !e.kinds.includes(f.has)) return false;
		if (from !== null || to !== null) {
			const t = new Date(e.sent_at).getTime();
			if (Number.isNaN(t) || (from !== null && t < from) || (to !== null && t >= to)) return false;
		}
		if (q && !foldForSearch(`${e.text} ${e.links.join(' ')}`).includes(q)) return false;
		return true;
	});
}

/** One link of one message, for the Links tab. */
export interface LinkRow {
	message: IndexedMessage;
	url: string;
	domain: string;
}

/** Every link of every message, newest message first (links of one message keep their order). */
export function linkRows(entries: IndexedMessage[], domainOf: (url: string) => string): LinkRow[] {
	return entries.flatMap((m) => m.links.map((url) => ({ message: m, url, domain: domainOf(url) })));
}

/** The Links tab's search: matches the domain, the url and the message text. */
export function filterLinkRows(rows: LinkRow[], query: string): LinkRow[] {
	const q = foldForSearch(query.trim());
	if (!q) return rows;
	return rows.filter((r) => foldForSearch(`${r.domain} ${r.url} ${r.message.text}`).includes(q));
}

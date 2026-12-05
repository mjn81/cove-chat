// After the socket was down, messages may have been sent, edited or deleted without this client hearing of it. The
// newest page from the server is laid over what is cached.

type Cached = { id: string; pending?: unknown };
type Pages<T> = { pages: T[][]; pageParams: unknown[] };

/**
 * Merges the newest page (newest first) into the cached pages. Returns null when the two share no message, so more
 * was missed than one page holds and the history has to be loaded afresh. Unsent placeholders are kept.
 */
export function mergeLatestPage<T extends Cached>(old: Pages<T>, latest: T[]): Pages<T> | null {
	if (latest.length === 0) return old;
	const cached = old.pages.flat().filter((m) => !m.pending);
	const fetched = new Set(latest.map((m) => m.id));
	if (cached.length > 0 && !cached.some((m) => fetched.has(m.id))) return null;

	// Message ids sort by time. Within the span of the fetched page the server is right; older messages stay.
	// Messages that arrived live while the page was being fetched are newer than all of it.
	const oldest = latest[latest.length - 1].id;
	const newest = latest[0].id;
	const [first = [], ...rest] = old.pages;
	const unsent = first.filter((m) => m.pending);
	const newer = first.filter((m) => !m.pending && m.id > newest);
	const older = first.filter((m) => !m.pending && m.id < oldest);
	return {
		...old,
		pages: [
			[...unsent, ...newer, ...latest, ...older],
			...rest.map((page) => page.filter((m) => !fetched.has(m.id))),
		],
	};
}

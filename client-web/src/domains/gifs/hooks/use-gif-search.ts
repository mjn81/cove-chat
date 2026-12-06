import { useEffect, useMemo, useState } from 'react';
import { useInfiniteQuery } from '@tanstack/react-query';

import { apiGifs, gifKeys, type GifResult } from '../api/gifs.api';

/** Pause after the last keystroke before a search goes out. */
export const GIF_SEARCH_DEBOUNCE_MS = 350;

/** Returns `value` once it has stopped changing for `delay` ms. */
export function useDebounced<T>(value: T, delay: number): T {
	const [debounced, setDebounced] = useState(value);
	useEffect(() => {
		const id = setTimeout(() => setDebounced(value), delay);
		return () => clearTimeout(id);
	}, [value, delay]);
	return debounced;
}

/**
 * Trending GIFs (empty text) or search results as an endless list: `fetchNextPage` loads the next cursor page.
 * The text is debounced, so typing does not send one request per key.
 *
 * @param text - What the user typed.
 * @param enabled - False while the panel is not on the GIF tab (nothing is requested).
 */
export function useGifSearch(text: string, enabled: boolean) {
	const query = useDebounced(text.trim(), GIF_SEARCH_DEBOUNCE_MS);
	const effective = text.trim() === '' ? '' : query;
	const result = useInfiniteQuery({
		queryKey: gifKeys.list(effective),
		queryFn: ({ pageParam }) => apiGifs(effective, pageParam),
		initialPageParam: undefined as string | undefined,
		getNextPageParam: (last) => last.next || undefined,
		enabled,
		staleTime: 2 * 60_000,
		gcTime: 5 * 60_000,
		retry: false,
	});
	const items = useMemo(() => {
		const seen = new Set<string>();
		const out: GifResult[] = [];
		for (const page of result.data?.pages ?? []) {
			for (const g of page.results) {
				if (!seen.has(g.id)) {
					seen.add(g.id);
					out.push(g);
				}
			}
		}
		return out;
	}, [result.data]);
	// The list on screen belongs to an older query while the typed text is still debouncing.
	const settling = text.trim() !== '' && query !== text.trim();
	return { items, settling, query: effective, ...result };
}

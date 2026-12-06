import { apiClient, apiGetBinary, request } from '@/api/client';

/** One GIF in a listing. Bytes come from {@link gifMediaPath}; the provider's own URLs are never exposed. */
export interface GifResult {
	id: string;
	title?: string;
	width: number;
	height: number;
}

/** One page of trending or search results; `next` is the cursor for the following page (absent on the last). */
export interface GifPage {
	results: GifResult[];
	next?: string;
}

export const gifKeys = {
	list: (query: string) => ['gifs', 'list', query] as const,
};

/** Page size the picker asks for. */
export const GIF_PAGE_SIZE = 24;

/**
 * Trending GIFs (empty query) or search results, through this server's proxy.
 *
 * @param query - Search words; empty for trending.
 * @param pos - Cursor from the previous page's `next`.
 * @throws The request error (404 when the feature is off, 429 when rate limited, 502 when the provider fails).
 */
export function apiGifs(query: string, pos?: string): Promise<GifPage> {
	const q = query.trim();
	return request<GifPage>(
		apiClient.get(q ? '/api/gifs/search' : '/api/gifs/trending', { params: { ...(q ? { q } : {}), ...(pos ? { pos } : {}), limit: GIF_PAGE_SIZE } }),
	);
}

/** API path of a GIF's bytes: `preview` for the picker grid, `full` for sending. */
export function gifMediaPath(id: string, kind: 'preview' | 'full'): string {
	return `/api/gifs/${encodeURIComponent(id)}/media?kind=${kind}`;
}

/** Downloads the GIF to send, through the proxy. */
export function apiGifFull(id: string): Promise<ArrayBuffer> {
	return apiGetBinary(gifMediaPath(id, 'full'));
}

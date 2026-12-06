import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { encodePreview, firstLink } from '@/lib/link-preview';
import { buildPreviewPayload, fetchPage, type FetchedPage } from '../utils/link-preview-fetch';

/** How long typing must pause before the link is fetched, and how long a send waits for a fetch still running. */
export const PREVIEW_DEBOUNCE_MS = 600;
export const PREVIEW_SEND_WAIT_MS = 1500;

/**
 * Cache of fetched pages, so retyping a link does not refetch it. It holds definitive answers only: a page, or "nothing
 * to show" (not HTML, blocked, empty). A transient failure (rate limit, network, 5xx) is never stored, and entries
 * expire after PREVIEW_CACHE_TTL_MS so a changed page is eventually fetched again.
 */
export const PREVIEW_CACHE_TTL_MS = 10 * 60 * 1000;
const CACHE_MAX = 50;
const cacheStore = new Map<string, { page: FetchedPage | null; at: number }>();

const pageCache = {
	has(url: string): boolean {
		return this.get(url) !== undefined;
	},
	/** The cached page, `null` for a cached "nothing to show", `undefined` when unknown or expired. */
	get(url: string): FetchedPage | null | undefined {
		const e = cacheStore.get(url);
		if (!e) return undefined;
		if (Date.now() - e.at > PREVIEW_CACHE_TTL_MS) {
			cacheStore.delete(url);
			return undefined;
		}
		return e.page;
	},
	set(url: string, page: FetchedPage | null): void {
		if (cacheStore.size >= CACHE_MAX) cacheStore.clear();
		cacheStore.set(url, { page, at: Date.now() });
	},
};

/** Clears the cache (tests). */
export function clearLinkPreviewCache(): void {
	cacheStore.clear();
}

const MAX_PARALLEL_READER_FETCHES = 2;
const readerInflight = new Map<string, Promise<FetchedPage | null>>();
const readerWaiting: Array<() => void> = [];
let readerActive = 0;

async function readerSlot<T>(job: () => Promise<T>): Promise<T> {
	if (readerActive >= MAX_PARALLEL_READER_FETCHES) await new Promise<void>((res) => readerWaiting.push(res));
	readerActive++;
	try {
		return await job();
	} finally {
		readerActive--;
		readerWaiting.shift()?.();
	}
}

/**
 * Page data for a link of a message that arrived WITHOUT a preview (history, or a sender that could not build one).
 * ONLY ever goes through the server's `POST /api/link-preview`, never directly from this device (not even in the
 * desktop app): a direct fetch of a received link would let its sender learn the reader's IP address and read time.
 * Reading the shared cache never causes a request; merges identical concurrent requests and runs at most two fetches
 * at a time, so a screenful of old messages does not burst through the server's per-account rate limit.
 *
 * @returns The page, or `null` when there is definitively nothing to show or the fetch failed transiently.
 */
export function fetchPageForReader(url: string): Promise<FetchedPage | null> {
	const cached = pageCache.get(url);
	if (cached !== undefined) return Promise.resolve(cached);
	const running = readerInflight.get(url);
	if (running) return running;
	const p = readerSlot(() => fetchPage(url, true, true)).then(
		(res) => {
			pageCache.set(url, res);
			return res;
		},
		() => null,
	);
	readerInflight.set(url, p);
	void p.finally(() => readerInflight.delete(url));
	return p;
}

export interface LinkPreviewChip {
	/** The previewed link, or null when there is nothing to preview. */
	url: string | null;
	status: 'idle' | 'loading' | 'ready';
	page: FetchedPage | null;
	/** Drops the preview of the current link for the message being written. */
	dismiss: () => void;
	/** Call after a message was sent: forgets the dismissal and the chip. */
	reset: () => void;
	/**
	 * Builds the encrypted `preview` field for the message about to be sent, or `undefined` for none (no link, setting
	 * off, dismissed, fetch failed or not ready within PREVIEW_SEND_WAIT_MS). Never throws.
	 */
	buildForSend: (text: string, channelKey: Uint8Array) => Promise<string | undefined>;
}

/**
 * Drives the composer's link preview chip: finds the first link of the draft, fetches its page after a pause in
 * typing, and builds the encrypted payload at send time. The fetch happens on this device (desktop) or through the
 * server when the admin enabled it; with neither there is never a chip.
 *
 * @param channelId - Channel the draft belongs to (the thumbnail is uploaded to it).
 * @param text - The current draft.
 * @param active - False when previews are off (setting, no way to fetch, Whisper room, editing).
 * @param serverFetch - Whether the browser may use `POST /api/link-preview`.
 */
export function useLinkPreview(channelId: string, text: string, active: boolean, serverFetch: boolean): LinkPreviewChip {
	const url = useMemo(() => (active ? firstLink(text) : null), [active, text]);
	const [result, setResult] = useState<{ url: string; page: FetchedPage | null } | null>(null);
	const [dismissed, setDismissed] = useState<string | null>(null);
	const inflight = useRef<Promise<FetchedPage | null> | null>(null);
	const current = useRef<string | null>(null);

	// What is known about the current link: the fetch that just finished, or an earlier one from the session cache.
	const known = url ? (result?.url === url ? result : pageCache.has(url) ? { url, page: pageCache.get(url) ?? null } : null) : null;
	const page = known?.page ?? null;
	const status: LinkPreviewChip['status'] = !url ? 'idle' : known ? (known.page ? 'ready' : 'idle') : 'loading';

	useEffect(() => {
		current.current = url;
		if (!url) inflight.current = null;
		if (!url || pageCache.has(url)) return;
		let cancelled = false;
		const timer = setTimeout(() => {
			const p = fetchPage(url, serverFetch).then(
				(res) => {
					pageCache.set(url, res);
					return res;
				},
				() => null, // transient failure: no chip now, but not remembered, so the next try fetches again
			);
			inflight.current = p;
			void p.then((res) => {
				if (!cancelled && current.current === url) setResult({ url, page: res });
			});
		}, PREVIEW_DEBOUNCE_MS);
		return () => {
			cancelled = true;
			clearTimeout(timer);
		};
	}, [url, serverFetch]);

	const dismiss = useCallback(() => setDismissed(url), [url]);
	const reset = useCallback(() => {
		setDismissed(null);
		setResult(null);
	}, []);

	const buildForSend = useCallback(
		async (draft: string, channelKey: Uint8Array): Promise<string | undefined> => {
			try {
				const link = active ? firstLink(draft) : null;
				if (!link || link === dismissed) return undefined;
				let data: FetchedPage | null | undefined = pageCache.get(link);
				if (data === undefined && inflight.current) {
					data = await Promise.race([
						inflight.current,
						new Promise<undefined>((res) => setTimeout(() => res(undefined), PREVIEW_SEND_WAIT_MS)),
					]);
				}
				if (!data) return undefined;
				const preview = await buildPreviewPayload(link, data, channelKey, channelId);
				return preview ? await encodePreview(preview, channelKey) : undefined;
			} catch {
				return undefined; // a preview problem must never stop the message
			}
		},
		[active, dismissed, channelId],
	);

	return { url: dismissed === url ? null : url, status: dismissed === url ? 'idle' : status, page, dismiss, reset, buildForSend };
}

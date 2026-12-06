import { useEffect, useState } from 'react';

import { apiGetBinary } from '@/api/client';
import { gifMediaPath } from '../api/gifs.api';

/**
 * Memory-only blob-URL cache for picker previews. Deliberately not the IndexedDB asset cache: what someone browsed
 * in the GIF picker should not outlive the tab. Oldest entries are revoked once the cap is reached.
 */
const MAX_ENTRIES = 120;
const urls = new Map<string, string>();
const inFlight = new Map<string, Promise<string | null>>();

function sniffMime(bytes: Uint8Array): string {
	if (bytes[0] === 0x47 && bytes[1] === 0x49 && bytes[2] === 0x46) return 'image/gif';
	if (bytes[0] === 0x52 && bytes[1] === 0x49 && bytes[2] === 0x46 && bytes[3] === 0x46) return 'image/webp';
	return 'application/octet-stream';
}

/** Loads a GIF preview through the server proxy as an object URL, or null when it failed. */
export function loadGifPreview(id: string): Promise<string | null> {
	const hit = urls.get(id);
	if (hit) return Promise.resolve(hit);
	const pending = inFlight.get(id);
	if (pending) return pending;
	const p = apiGetBinary(gifMediaPath(id, 'preview'))
		.then((buf) => {
			const bytes = new Uint8Array(buf);
			if (bytes.byteLength === 0) return null;
			const url = URL.createObjectURL(new Blob([bytes as BlobPart], { type: sniffMime(bytes) }));
			if (urls.size >= MAX_ENTRIES) {
				const oldest = urls.keys().next().value;
				if (oldest !== undefined) {
					URL.revokeObjectURL(urls.get(oldest)!);
					urls.delete(oldest);
				}
			}
			urls.set(id, url);
			return url;
		})
		.catch(() => null)
		.finally(() => inFlight.delete(id));
	inFlight.set(id, p);
	return p;
}

/** The preview's object URL once loaded; null while loading or when it failed. */
export function useGifPreview(id: string): string | null {
	const [loaded, setLoaded] = useState<{ id: string; url: string | null } | null>(null);
	useEffect(() => {
		if (urls.has(id)) return;
		let alive = true;
		void loadGifPreview(id).then((url) => alive && setLoaded({ id, url }));
		return () => {
			alive = false;
		};
	}, [id]);
	return urls.get(id) ?? (loaded?.id === id ? loaded.url : null);
}

/** Frees every cached preview (used by tests and when the feature is switched off). */
export function clearGifPreviews(): void {
	for (const u of urls.values()) URL.revokeObjectURL(u);
	urls.clear();
}

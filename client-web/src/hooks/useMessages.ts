import { replaceEqualDeep, useInfiniteQuery } from '@tanstack/react-query';
import { apiListMessages } from '@/api/client';
import { decryptMessage } from '@/ws';
import { db, type CachedMessage } from '@/lib/db';
import { MAX_PAGE_LIMIT, pageItems } from '@/lib/paging';
import { nextMessageCursor, rememberMessageCursor } from '@/domains/messages/utils/message-cursors';
import { hasTextBody } from '@/domains/messages/utils/message-types';

const PAGINATION_LIMIT = MAX_PAGE_LIMIT;

/** One page of a channel's history, newest first, decrypted and cached. */
export async function fetchMessagePage(channelId: string, pageParam?: string) {
	const page = await apiListMessages(channelId, PAGINATION_LIMIT, pageParam);
	const msgs = pageItems(page);
	const decrypted: CachedMessage[] = await Promise.all(
		msgs.map(async (m) => ({
			...m,
			text: hasTextBody(m.type) ? await decryptMessage(m) : undefined,
		})),
	);
	
	if (decrypted.length > 0) {
		// Written in the background: the page is returned (and drawn) without waiting for the encrypted cache write.
		void db.cacheMessages(decrypted).catch(() => {});
	}
	
	// The cursor is opaque and cannot live in the plain-array page the WebSocket handlers edit in place, so it
	// is remembered against this page's oldest message (see message-cursors.ts).
	rememberMessageCursor(channelId, decrypted, page.next_cursor);
	return decrypted; // backend returns newest-first
}

/**
 * Keeps the object of every message that did not change. React Query's own sharing compares arrays by position, so one
 * message added at the front shifts every index and every later message comes out as a new object, which makes every
 * row re-render. Matching by id keeps them.
 */
export function shareMessagePages(old: unknown, next: unknown): unknown {
	const prev = old as { pages?: Record<string, unknown>[][] } | undefined;
	const data = next as { pages?: Record<string, unknown>[][] } | undefined;
	if (!prev?.pages || !data?.pages) return next;
	const byId = new Map<unknown, Record<string, unknown>>();
	for (const page of prev.pages) for (const m of page) byId.set(m.id, m);
	let changed = false;
	const pages = data.pages.map((page) => {
		let pageChanged = false;
		const items = page.map((m) => {
			const before = byId.get(m.id);
			const shared = before ? replaceEqualDeep(before, m) : m;
			if (shared !== m) pageChanged = true;
			return shared;
		});
		if (!pageChanged) return page;
		changed = true;
		return items;
	});
	return changed ? { ...data, pages } : next;
}

export function useMessages(channelId: string) {
	return useInfiniteQuery({
		structuralSharing: shareMessagePages as never,
		queryKey: ['messages', channelId],
		queryFn: ({ pageParam }) => fetchMessagePage(channelId, pageParam as string | undefined),
		initialPageParam: undefined as string | undefined,
		// Undefined once the server stopped handing out a cursor (the start of the conversation was reached).
		getNextPageParam: (lastPage) => nextMessageCursor(channelId, lastPage),
		staleTime: 0,
		refetchOnWindowFocus: true,
		// The app already gets live updates over the WebSocket and drives its
		// own reconnect logic off wsState (src/store/ws.manager.ts) — react-
		// query's own browser-'online'-triggered refetch is redundant and,
		// worse, replaces the cached page wholesale with the server's
		// response, silently deleting any client-only optimistic "sending"/
		// "failed" placeholders (src/utils/pendingMessages.ts) in the
		// process.
		refetchOnReconnect: false,
	});
}

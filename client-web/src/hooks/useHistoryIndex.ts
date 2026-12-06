import { useCallback, useEffect, useState } from 'react';
import { useAuthStore } from '@/store/store';
import { historyScanDeps, scanHistory } from '@/lib/history-index-store';
import type { IndexedMessage } from '@/lib/history-index';

export interface HistoryIndexView {
	/** Newest first; fills in while the scan runs. */
	entries: IndexedMessage[];
	scanning: boolean;
	/** The start of the chat has been scanned. */
	complete: boolean;
	failed: boolean;
	/** Scans again, continuing further back when an earlier run stopped at the page cap. */
	scanMore: () => void;
}

interface Snapshot {
	/** `user:channel:run` of the scan that produced it. */
	key: string;
	entries: IndexedMessage[];
	complete: boolean;
	failed: boolean;
	done: boolean;
}

const NO_ENTRIES: IndexedMessage[] = [];

/**
 * The on-device index of one chat's history for the Links tab and the search filters. Starts a scan when `enabled`
 * turns true (cached entries show at once, only new messages are fetched) and stops it when the chat changes or the
 * component goes away.
 */
export function useHistoryIndex(channelId: string, enabled: boolean): HistoryIndexView {
	const userId = useAuthStore((s) => s.user?.id ?? '');
	const [run, setRun] = useState(0);
	const [snap, setSnap] = useState<Snapshot | null>(null);
	const prefix = `${userId}:${channelId}:`;
	const key = `${prefix}${run}`;

	useEffect(() => {
		if (!enabled || !userId) return;
		let live = true;
		const publish = (s: { entries: IndexedMessage[]; complete: boolean }, done: boolean, failed = false) =>
			live && setSnap({ key, entries: s.entries, complete: s.complete, failed, done });
		scanHistory({
			...historyScanDeps(userId, channelId),
			cancelled: () => !live,
			onProgress: (s) => publish(s, false),
		})
			.then((s) => publish(s, true))
			.catch(() => publish({ entries: NO_ENTRIES, complete: false }, true, true));
		return () => {
			live = false;
		};
	}, [channelId, userId, enabled, key]);

	// A snapshot of another chat (or account) is never shown; one of an earlier run of this chat is, until the next arrives.
	const current = snap?.key.startsWith(prefix) ? snap : null;
	const scanning = enabled && Boolean(userId) && !(current?.done && current.key === key);
	const scanMore = useCallback(() => setRun((n) => n + 1), []);
	return {
		entries: current?.entries ?? NO_ENTRIES,
		scanning,
		complete: current?.complete ?? false,
		failed: Boolean(current?.failed && current.key === key),
		scanMore,
	};
}

import { useCallback, useMemo, useState } from 'react';

import { useHistoryIndex } from '@/hooks/useHistoryIndex';
import { filterIndexed, hasActiveFilters, type SearchFilters } from '@/lib/history-filter';
import type { IndexedMessage } from '@/lib/history-index';

export interface ChatSearch {
	/** Something is typed or picked, so there are results to show. */
	active: boolean;
	/** Matches, newest first. */
	results: IndexedMessage[];
	scanning: boolean;
	complete: boolean;
	failed: boolean;
	scanMore: () => void;
	/** Index in `results` of the match the user is on (0 until they step). */
	position: number;
	/** Message id of the match the user stepped or clicked to (kept highlighted in the chat), or null before that. */
	currentId: string | null;
	/**
	 * Moves to the next older match (`1`) or the next newer one (`-1`), wrapping at the ends, and returns its message id
	 * (null when there is nothing to move to).
	 */
	step: (direction: 1 | -1) => string | null;
	/** Marks a result picked from the list as the current one. */
	select: (messageId: string) => void;
}

const filtersKey = (f: SearchFilters) => JSON.stringify([f.query.trim(), f.senderId, f.from, f.to, f.has]);

/**
 * In-chat search state: the device-side history index filtered by `filters`, plus the match the user is stepping
 * through. The position goes back to the newest match whenever the filters change.
 */
export function useChatSearch(channelId: string, filters: SearchFilters, enabled: boolean): ChatSearch {
	const history = useHistoryIndex(channelId, enabled);
	const active = enabled && hasActiveFilters(filters);
	const results = useMemo(() => (active ? filterIndexed(history.entries, filters) : []), [active, history.entries, filters]);

	// The position belongs to the filters it was set under; a different key means "back to the newest".
	const key = filtersKey(filters);
	const [at, setAt] = useState<{ key: string; index: number; visited: boolean }>({ key, index: 0, visited: false });
	const position = at.key === key ? Math.min(at.index, Math.max(0, results.length - 1)) : 0;

	const step = useCallback(
		(direction: 1 | -1) => {
			if (results.length === 0) return null;
			// The first step lands on the match shown as current ("1 of N") instead of skipping past it.
			const visited = at.key === key && at.visited;
			const next = visited ? (position + direction + results.length) % results.length : position;
			setAt({ key, index: next, visited: true });
			return results[next].id;
		},
		[results, position, key, at],
	);
	const select = useCallback(
		(messageId: string) => {
			const index = results.findIndex((m) => m.id === messageId);
			if (index >= 0) setAt({ key, index, visited: true });
		},
		[results, key],
	);

	return { active, results, scanning: history.scanning, complete: history.complete, failed: history.failed, scanMore: history.scanMore, position, currentId: at.key === key && at.visited ? (results[position]?.id ?? null) : null, step, select };
}

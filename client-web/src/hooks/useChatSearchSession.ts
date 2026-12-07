import { useCallback, useState } from 'react';

import { NO_FILTERS, type SearchFilters } from '@/lib/history-filter';

export interface ChatSearchSession {
	open: boolean;
	filters: SearchFilters;
	/** The results list covers the chat (false while the user is looking at a match in the chat). */
	listShown: boolean;
	/** Changes every time search is opened, so an already open field takes the focus again. */
	focusTick: number;
	/** Opens the search (any route: header button, Ctrl+F, the profile's "search in chat") and focuses the field. */
	openSearch: () => void;
	/** Closes the search and clears its text, filters and results, like Telegram. */
	closeSearch: () => void;
	changeFilters: (next: SearchFilters) => void;
	hideList: () => void;
}

/**
 * The open/closed state of one chat's search: its text and filters, whether the results list is showing and the
 * focus signal. It belongs to one chat: switching to another chat starts closed and empty.
 */
export function useChatSearchSession(channelId: string): ChatSearchSession {
	const [open, setOpen] = useState(false);
	const [filters, setFilters] = useState<SearchFilters>(NO_FILTERS);
	const [listShown, setListShown] = useState(true);
	const [focusTick, setFocusTick] = useState(0);
	const [forChannel, setForChannel] = useState(channelId);

	if (forChannel !== channelId) {
		setForChannel(channelId);
		setOpen(false);
		setFilters(NO_FILTERS);
		setListShown(true);
	}

	const openSearch = useCallback(() => {
		setOpen(true);
		setFocusTick((n) => n + 1);
	}, []);
	const closeSearch = useCallback(() => {
		setOpen(false);
		setFilters(NO_FILTERS);
		setListShown(true);
	}, []);
	const changeFilters = useCallback((next: SearchFilters) => {
		setFilters(next);
		// Typing or filtering shows the list again; stepping or picking a result hides it to show the chat.
		setListShown(true);
	}, []);
	const hideList = useCallback(() => setListShown(false), []);

	return { open, filters, listShown, focusTick, openSearch, closeSearch, changeFilters, hideList };
}

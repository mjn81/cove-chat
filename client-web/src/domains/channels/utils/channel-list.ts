import type { Channel } from '@/types/api';
import { isDirectMessage } from '@/utils/channel';
import { foldForSearch } from '@/utils/search';

/** Sidebar tab filter: everything, direct messages only, or channels only. */
export type ChannelListTab = 'all' | 'dms' | 'channels';

/**
 * Sort comparator: newest activity first, falling back to creation time for
 * conversations that have no messages yet. Timestamps are RFC3339 so string
 * comparison orders them correctly.
 */
export function compareByRecency(a: Channel, b: Channel): number {
	const ta = a.last_message_at || a.created_at || '';
	const tb = b.last_message_at || b.created_at || '';
	return tb.localeCompare(ta);
}

interface SelectVisibleChannelsArgs {
	channels: Channel[];
	tab: ChannelListTab;
	/** Raw search text; matched case-insensitively against the display name. */
	query: string;
	/** Resolves what the user sees as the conversation name (DMs show the peer). */
	displayName: (channel: Channel) => string;
	/**
	 * Which list: the main one (archived chats left out; the default) or the archived one. While searching, the main
	 * list also matches archived chats so they can still be found.
	 */
	view?: 'main' | 'archived';
}

/** Pinned chats first in their chosen order, then everything else by recency. */
export function comparePinnedThenRecent(a: Channel, b: Channel): number {
	const pa = a.pinned ? 1 : 0;
	const pb = b.pinned ? 1 : 0;
	if (pa !== pb) return pb - pa;
	if (pa === 1) return (a.pin_order ?? 0) - (b.pin_order ?? 0) || a.id.localeCompare(b.id);
	return compareByRecency(a, b);
}

/**
 * Filters the sidebar list by tab and search text and sorts it by recency.
 * Returns a new array; the input is never mutated.
 */
export function selectVisibleChannels({
	channels,
	tab,
	query,
	displayName,
	view = 'main',
}: SelectVisibleChannelsArgs): Channel[] {
	const needle = foldForSearch(query);
	return channels
		.filter((ch) => (view === 'archived' ? !!ch.archived : needle !== '' || !ch.archived))
		.filter((ch) => foldForSearch(displayName(ch)).includes(needle))
		.filter((ch) => (tab === 'all' ? true : tab === 'dms' ? isDirectMessage(ch) : !isDirectMessage(ch)))
		.sort(comparePinnedThenRecent);
}

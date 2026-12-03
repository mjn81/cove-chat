import type { Channel, ExploreChannel, User } from '@/types/api';
import { isDirectMessage } from '@/utils/channel';
import { foldForSearch } from '@/utils/search';

/** Tabs of the global conversation search (Ctrl/Cmd+K). */
export type SearchFilter = 'all' | 'dms' | 'channels' | 'explore' | 'bots';

/** A selectable row: one of the user's conversations, a public channel they could join, or a person to start a DM with. */
export type SearchItem =
	| { type: 'channel'; channel: Channel }
	| { type: 'explore'; channel: ExploreChannel }
	| { type: 'user'; user: User };

interface BuildArgs {
	channels: Channel[];
	/** Public channels returned by the server for the current query. */
	exploreChannels: ExploreChannel[];
	/** Users returned by the server for the current query. */
	users: User[];
	/** The signed-in user, so they are not offered as someone to message. */
	currentUserId: string;
	filter: SearchFilter;
	/** Raw search text. */
	query: string;
	/** What the user sees as the conversation name (DMs show the peer). */
	displayName: (channel: Channel) => string;
}

/** Result of {@link buildSearchItems}. */
export interface SearchSections {
	dms: Channel[];
	groupChannels: Channel[];
	/** Public channels the user has not joined yet. */
	publicChannels: ExploreChannel[];
	/** People without a DM yet; picking one creates it. Only on "All" and "Direct messages" and only once something is typed. */
	people: User[];
	/** All rows in the order they are displayed, for arrow-key navigation. */
	items: SearchItem[];
}

/**
 * Splits the search results into DMs, joined channels and joinable public
 * channels according to the active tab and query, and flattens them into the
 * display order used for keyboard navigation.
 *
 * Joined conversations match by display name or description; public channels
 * only appear on the Explore tab, or on "All" once something has been typed.
 */
export function buildSearchItems({
	channels,
	exploreChannels,
	users,
	currentUserId,
	filter,
	query,
	displayName,
}: BuildArgs): SearchSections {
	const q = foldForSearch(query).trim();

	const matching = channels.filter((ch) => {
		const isDM = isDirectMessage(ch);
		if (filter === 'dms' && !isDM) return false;
		if (filter === 'channels' && isDM) return false;
		if (!q) return true;
		return (
			foldForSearch(displayName(ch)).includes(q) || foldForSearch(ch.description ?? '').includes(q)
		);
	});
	const dms = matching.filter(isDirectMessage);
	const groupChannels = matching.filter((ch) => !isDirectMessage(ch));

	const joined = new Set(channels.map((c) => c.id));
	const publicChannels =
		filter === 'dms' ? [] : exploreChannels.filter((ch) => !joined.has(ch.id));

	const asChannels = (list: Channel[]): SearchItem[] => list.map((channel) => ({ type: 'channel', channel }));
	const asExplore = (list: ExploreChannel[]): SearchItem[] => list.map((channel) => ({ type: 'explore', channel }));

	// Everyone the user already has a DM with is in `dms`; the rest are people to message for the first time.
	const dmPeers = new Set(channels.filter(isDirectMessage).flatMap((c) => c.members));
	const people =
		q && (filter === 'all' || filter === 'dms')
			? users.filter((u) => u.id !== currentUserId && !dmPeers.has(u.id))
			: [];
	const asUsers = (list: User[]): SearchItem[] => list.map((user) => ({ type: 'user', user }));

	let items: SearchItem[];
	// The bots tab has its own list (public bots from the server), so it has no keyboard-selectable rows here.
	if (filter === 'bots') items = [];
	else if (filter === 'explore') items = asExplore(publicChannels);
	else if (filter === 'dms') items = [...asChannels(dms), ...asUsers(people)];
	else if (filter === 'channels') items = asChannels(groupChannels);
	else
		items = [
			...asChannels(dms),
			...asUsers(people),
			...asChannels(groupChannels),
			...(q ? asExplore(publicChannels) : []),
		];

	return { dms, groupChannels, publicChannels, people, items };
}

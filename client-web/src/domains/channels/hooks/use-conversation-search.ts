import { useCallback, useMemo, useState } from 'react';
import { toast } from 'sonner';

import { apiJoinChannel } from '@/api/client';
import { apiFederationLookup } from '@/domains/federation/api/federation.api';
import { formatFederatedAddress, type FederatedAddress } from '@/domains/federation/utils/federation';
import { useServerCapabilities } from '@/domains/system/api/use-server-capabilities';
import { useExploreChannels } from '@/hooks/useChannels';
import { useUserSearch } from '@/hooks/useUsers';
import { useDebounce } from '@/hooks/use-debounce';
import { useAuthStore, useChannelStore, getChannelDisplayName } from '@/store/store';
import { isDirectMessage } from '@/utils/channel';
import { wrapIndex } from '@/utils/collection';
import { logger } from '@/utils/logger';
import type { Channel, ExploreChannel, User } from '@/types/api';
import { useDiscoverBots } from '@/domains/bots/hooks/use-bots';
import { buildSearchItems, type SearchFilter } from '../utils/conversation-search';

/**
 * State for the global conversation search: query, tab, keyboard selection,
 * public-channel discovery and joining. Mount it inside the dialog body so
 * everything resets each time the dialog opens.
 *
 * @param onDone - Closes the dialog after a conversation was opened or joined.
 * @param onOpenProfile - Opens an account's profile; a bot found by name opens its profile (with Message) instead of a chat.
 */
export function useConversationSearch(onDone: () => void, onOpenProfile?: (userId: string) => void) {
	const userId = useAuthStore((s) => s.user?.id ?? '');
	const username = useAuthStore((s) => s.user?.username);
	const channels = useChannelStore((s) => s.channels);
	const setActiveChannel = useChannelStore((s) => s.setActiveChannel);

	const [search, setSearchState] = useState('');
	const [filter, setFilterState] = useState<SearchFilter>('all');
	const [selectedIndex, setSelectedIndex] = useState(0);
	const [joiningId, setJoiningId] = useState<string | null>(null);
	const [startingDmId, setStartingDmId] = useState<string | null>(null);
	const [lookingUp, setLookingUp] = useState(false);
	const { supports } = useServerCapabilities();
	const federation = supports('federation');

	const debounced = useDebounce(search.trim(), 300);
	const { data: exploreChannels = [], isFetching: isExploring } = useExploreChannels(debounced);
	const { data: users = [], isFetching: isSearchingUsers } = useUserSearch(debounced, username);
	// The Bots tab lists public bots; the list lives here so arrow keys and Enter work on its rows like on the others.
	const { data: botData, isFetching: isFetchingBots } = useDiscoverBots(debounced, filter === 'bots');
	const botItems = useMemo(() => botData?.items ?? [], [botData]);

	const sections = useMemo(
		() =>
			buildSearchItems({
				channels,
				exploreChannels,
				users,
				currentUserId: userId,
				filter,
				query: search,
				displayName: (ch) => getChannelDisplayName(ch, userId),
				federation,
			}),
		[channels, exploreChannels, users, filter, search, userId, federation],
	);

	/** Totals shown on the tabs (independent of the query). */
	const counts = useMemo(() => {
		const dmCount = channels.filter(isDirectMessage).length;
		return { all: channels.length, dms: dmCount, channels: channels.length - dmCount };
	}, [channels]);

	// Changing the query or tab restarts keyboard selection from the top.
	const setSearch = useCallback((value: string) => {
		setSearchState(value);
		setSelectedIndex(0);
	}, []);
	const setFilter = useCallback((value: SearchFilter) => {
		setFilterState(value);
		setSelectedIndex(0);
	}, []);

	const openChannel = useCallback(
		(ch: Channel) => {
			setActiveChannel(ch);
			onDone();
		},
		[setActiveChannel, onDone],
	);

	/** Starts (or reopens) the DM with someone found by name; the backend returns the existing DM when there is one. */
	const startDm = useCallback(
		async (target: User) => {
			if (startingDmId) return;
			if (target.is_bot && onOpenProfile) {
				onOpenProfile(target.id);
				onDone();
				return;
			}
			try {
				setStartingDmId(target.id);
				const ch = await useChannelStore.getState().createChannel('', [userId, target.id], true);
				setActiveChannel(ch);
				onDone();
			} catch (err) {
				logger.error('Failed to start DM', { error: String(err) });
				if (target.is_remote) toast.error(err instanceof Error ? err.message : String(err));
			} finally {
				setStartingDmId(null);
			}
		},
		[startingDmId, userId, setActiveChannel, onDone, onOpenProfile],
	);

	/** Looks the typed address up on its server and opens the direct message with that person. */
	const messageAddress = useCallback(
		async ({ name, domain }: FederatedAddress) => {
			if (lookingUp) return;
			setLookingUp(true);
			try {
				const found = await apiFederationLookup(formatFederatedAddress(name, domain));
				await startDm(found);
			} catch (err) {
				toast.error(err instanceof Error ? err.message : String(err));
			} finally {
				setLookingUp(false);
			}
		},
		[lookingUp, startDm],
	);

	const joinChannel = useCallback(
		async (ch: ExploreChannel) => {
			if (joiningId) return;
			try {
				setJoiningId(ch.id);
				await apiJoinChannel(ch.invite_link || ch.id);
				await useChannelStore.getState().refreshChannels();
				const joined = useChannelStore.getState().channels.find((c) => c.id === ch.id);
				if (joined) useChannelStore.getState().setActiveChannel(joined);
				onDone();
			} catch (err) {
				logger.error('Failed to join channel', { error: String(err) });
			} finally {
				setJoiningId(null);
			}
		},
		[joiningId, onDone],
	);

	/** A bot row of the Bots tab was chosen: show its profile (with Message and its commands) and close the dialog. */
	const openBotProfile = useCallback(
		(botId: string) => {
			if (!onOpenProfile) return;
			onOpenProfile(botId);
			onDone();
		},
		[onOpenProfile, onDone],
	);

	/** A DM with a bot was started from Explore: show it and close the dialog. */
	const onBotOpened = useCallback(
		(channelId: string) => {
			const ch = useChannelStore.getState().channels.find((c) => c.id === channelId);
			if (ch) useChannelStore.getState().setActiveChannel(ch);
			onDone();
		},
		[onDone],
	);

	/** Arrow keys move the selection, Enter opens/joins the highlighted row. */
	const handleKeyDown = useCallback(
		(e: React.KeyboardEvent) => {
			const inBots = filter === 'bots';
			const count = inBots ? botItems.length : sections.items.length;
			if (e.key === 'ArrowDown') {
				e.preventDefault();
				setSelectedIndex((i) => wrapIndex(i, 1, count));
			} else if (e.key === 'ArrowUp') {
				e.preventDefault();
				setSelectedIndex((i) => wrapIndex(i, -1, count));
			} else if (e.key === 'Enter') {
				e.preventDefault();
				if (inBots) {
					const bot = botItems[selectedIndex];
					if (bot) openBotProfile(bot.id);
					return;
				}
				const current = sections.items[selectedIndex];
				if (!current) return;
				if (current.type === 'channel') openChannel(current.channel);
				else if (current.type === 'user') startDm(current.user);
				else if (current.type === 'address') messageAddress(current.address);
				else joinChannel(current.channel);
			}
		},
		[filter, botItems, sections.items, selectedIndex, openChannel, joinChannel, startDm, messageAddress, openBotProfile],
	);

	return {
		search,
		setSearch,
		filter,
		setFilter,
		selectedIndex,
		setSelectedIndex,
		sections,
		counts,
		isExploring,
		isSearchingUsers,
		joiningId,
		startingDmId,
		openChannel,
		joinChannel,
		startDm,
		messageAddress,
		lookingUp,
		handleKeyDown,
		onBotOpened,
		botItems,
		isFetchingBots,
		openBotProfile,
	};
}

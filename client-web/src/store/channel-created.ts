import { apiGetChannel } from '@/api/client';
import type { Channel } from '@/types/api';
import { useChannelStore } from './channels.slice';

/**
 * The server created a chat for this account (today: the Saved Messages chat on first use, possibly from another
 * device). Adds it to the list exactly once: a chat the user just created here, or that ensureSavedChannel is
 * inserting, is already known and is left alone. A payload without the member list is completed from the server.
 * The chat's key arrives separately as a channel_key event.
 */
export async function handleChannelCreated(payload: unknown): Promise<void> {
	const p = payload as Partial<Channel> | null | undefined;
	if (!p?.id) return;
	const { channels, addChannel, refreshChannels } = useChannelStore.getState();
	if (channels.some((c) => c.id === p.id)) return;
	if (Array.isArray(p.members)) {
		addChannel(p as Channel);
		return;
	}
	try {
		addChannel(await apiGetChannel(p.id));
	} catch {
		void refreshChannels();
	}
}

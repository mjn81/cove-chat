import { useEffect } from 'react';
import { apiGetChannelMembers } from '@/api/client';
import { useAuthStore } from '@/store/store';
import { useSeenStore } from '@/store/seenStore';
import { useAppStore } from '@/store/app.slice';
import type { Channel } from '@/types/api';
import { seenEnabled, type SeenReads } from '../utils/seen';

/**
 * Loads when each member last read a direct message or small group, once the chat is open (and again after the
 * socket reconnects, because read_update events are not replayed). Live changes arrive through `read_update`.
 * Does nothing where "Seen" does not exist, and forgets everything when the user turns read receipts off.
 */
export function useSeenReads(channel: Channel): void {
	const myId = useAuthStore((s) => s.user?.id);
	const sendReceipts = useAuthStore((s) => s.user?.send_read_receipts);
	const wsState = useAppStore((s) => s.wsState);
	const enabled = seenEnabled(channel, sendReceipts);
	const channelId = channel.id;

	useEffect(() => {
		if (sendReceipts === false) useSeenStore.getState().reset();
	}, [sendReceipts]);

	useEffect(() => {
		if (!enabled || !myId || wsState !== 'connected') return;
		let cancelled = false;
		apiGetChannelMembers(channelId)
			.then((members) => {
				if (cancelled) return;
				const reads: SeenReads = {};
				for (const m of members) if (m.id !== myId && m.last_read_at) reads[m.id] = m.last_read_at;
				useSeenStore.getState().load(channelId, reads);
			})
			.catch(() => {});
		return () => {
			cancelled = true;
		};
	}, [enabled, myId, channelId, wsState]);
}

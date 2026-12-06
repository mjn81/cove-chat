import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { apiReorderPins, apiUpdateChannelPrefs } from '@/api/client';
import { useChannelStore } from '@/store/store';
import {
	canPin,
	movePinned,
	muteUntil,
	MAX_PINNED_CHATS,
	type MuteDuration,
} from '../utils/chat-prefs';

/**
 * Actions behind the chat list context menu: mute, pin, move a pinned chat, archive. Each one calls the server (which
 * keeps the account's other devices in sync through a `channel_prefs` event) and applies the answer to the list; the
 * pin cap is checked here first so the message shows without a round trip.
 */
export function useChatPrefsActions() {
	const { t } = useTranslation();
	const setChannelPrefs = useChannelStore((s) => s.setChannelPrefs);
	const setPinOrder = useChannelStore((s) => s.setPinOrder);

	const fail = useCallback(
		(err: unknown) => {
			toast.error(err instanceof Error && err.message ? err.message : t('sidebar.prefs_failed'));
		},
		[t],
	);

	const mute = useCallback(
		async (id: string, duration: MuteDuration | null) => {
			try {
				setChannelPrefs(
					await apiUpdateChannelPrefs(id, { muted_until: duration ? muteUntil(duration) : null }),
				);
			} catch (err) {
				fail(err);
			}
		},
		[setChannelPrefs, fail],
	);

	const pin = useCallback(
		async (id: string, pinned: boolean) => {
			if (pinned && !canPin(useChannelStore.getState().channels, id)) {
				toast.error(t('sidebar.pin_limit', { count: MAX_PINNED_CHATS }));
				return;
			}
			try {
				setChannelPrefs(await apiUpdateChannelPrefs(id, { pinned }));
			} catch (err) {
				fail(err);
			}
		},
		[setChannelPrefs, fail, t],
	);

	const move = useCallback(
		async (id: string, step: -1 | 1) => {
			const next = movePinned(useChannelStore.getState().channels, id, step);
			if (!next) return;
			setPinOrder(next); // optimistic; the answer (and other devices' events) confirm it
			try {
				await apiReorderPins(next);
			} catch (err) {
				fail(err);
				void useChannelStore.getState().refreshChannels();
			}
		},
		[setPinOrder, fail],
	);

	const archive = useCallback(
		async (id: string, archived: boolean) => {
			try {
				setChannelPrefs(await apiUpdateChannelPrefs(id, { archived }));
			} catch (err) {
				fail(err);
			}
		},
		[setChannelPrefs, fail],
	);

	return { mute, pin, move, archive };
}

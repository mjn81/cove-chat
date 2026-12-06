import { useCallback, useMemo } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { APIError, apiDeleteScheduled, apiEditScheduled, apiScheduleMessage, apiSendScheduledNow } from '@/api/client';
import { formatMediumDateTime } from '@/lib/calendar';
import { mentionMetaFor } from '@/domains/messages/utils/mention-meta';
import { useAuthStore } from '@/store/store';
import { useChannelStore } from '@/store/channels.slice';
import { bytesToBase64, decryptText, encryptBody, getChannelKey } from '@/ws';
import type { Channel } from '@/types/api';
import { useScheduledStore } from '../store/scheduled.store';
import { itemsForChannel, scheduledErrorKey, type ScheduledItem } from '../utils/scheduled';

/** The pending scheduled messages of one chat, soonest first. */
export function useChannelScheduled(channelId: string): ScheduledItem[] {
	const items = useScheduledStore((s) => s.items);
	return useMemo(() => itemsForChannel(items, channelId), [items, channelId]);
}

/** The mention fields that go with a body. Always complete, so a PATCH replaces the old ones. */
function mentionFor(channel: Channel | undefined, userId: string, text: string) {
	const meta = channel ? mentionMetaFor(channel, userId, text) : undefined;
	return {
		mentions: meta?.mentions ?? [],
		mention_everyone: meta?.mention_everyone ?? false,
		mention_here: meta?.mention_here ?? false,
	};
}

/** Encrypts a body with the chat key the same way a message sent at once is; never falls back to plaintext. */
async function encryptForServer(channelId: string, text: string) {
	if (!getChannelKey(channelId)) throw new Error('no channel key');
	const { ciphertext, nonce } = await encryptBody(channelId, text);
	return { ciphertext: bytesToBase64(ciphertext), nonce: bytesToBase64(nonce) };
}

/** Decrypts a pending item's text; a placeholder-worthy failure is reported as null. */
export async function decryptScheduled(item: ScheduledItem): Promise<string | null> {
	const text = await decryptText(item.channel_id, item.ciphertext, item.nonce);
	return text === '[encrypted]' || text === '[decryption failed]' ? null : text;
}

/** Schedule, edit, send now and delete, with every refusal reported as a toast. Each resolves true when it worked. */
export function useScheduledActions() {
	const { t, i18n } = useTranslation();
	const userId = useAuthStore((s) => s.user?.id || '');

	const fail = useCallback(
		(err: unknown) => {
			const code = err instanceof APIError ? err.code : undefined;
			toast.error(t(scheduledErrorKey(code, err instanceof APIError ? err.data : undefined)));
		},
		[t],
	);

	const schedule = useCallback(
		async (channelId: string, text: string, sendAt: Date, opts: { replyToId?: string; preview?: string } = {}) => {
			try {
				const channel = useChannelStore.getState().channels.find((c) => c.id === channelId);
				const body = await encryptForServer(channelId, text);
				const item = await apiScheduleMessage(channelId, {
					type: 'text',
					...body,
					compression: 'none',
					reply_to_id: opts.replyToId,
					...mentionFor(channel, userId, text),
					...(opts.preview ? { preview: opts.preview } : {}),
					send_at: sendAt.toISOString(),
				});
				useScheduledStore.getState().put(item);
				toast.success(t('scheduled.toast_scheduled', { time: formatMediumDateTime(i18n.language, sendAt) }));
				return true;
			} catch (err) {
				fail(err);
				return false;
			}
		},
		[userId, t, i18n.language, fail],
	);

	/** Saves a new text (null: keep the old one) and/or time. The edited body has no link preview any more. */
	const edit = useCallback(
		async (item: ScheduledItem, change: { text: string | null; sendAt: Date | null }) => {
			try {
				const channel = useChannelStore.getState().channels.find((c) => c.id === item.channel_id);
				const body =
					change.text === null
						? {}
						: {
								...(await encryptForServer(item.channel_id, change.text)),
								compression: 'none',
								...mentionFor(channel, userId, change.text),
							};
				const updated = await apiEditScheduled(item.id, { ...body, ...(change.sendAt ? { send_at: change.sendAt.toISOString() } : {}) });
				useScheduledStore.getState().put(updated);
				toast.success(t('scheduled.toast_updated'));
				return true;
			} catch (err) {
				fail(err);
				return false;
			}
		},
		[userId, t, fail],
	);

	const sendNow = useCallback(
		async (item: ScheduledItem) => {
			try {
				await apiSendScheduledNow(item.id);
				useScheduledStore.getState().remove(item.id);
				toast.success(t('scheduled.toast_sent'));
				return true;
			} catch (err) {
				// A dropped message is gone from the server; the list follows.
				if (err instanceof APIError && (err.code === 'scheduled_dropped' || err.status === 404)) useScheduledStore.getState().remove(item.id);
				fail(err);
				return false;
			}
		},
		[t, fail],
	);

	const remove = useCallback(
		async (item: ScheduledItem) => {
			try {
				await apiDeleteScheduled(item.id);
				useScheduledStore.getState().remove(item.id);
				toast.success(t('scheduled.toast_deleted'));
				return true;
			} catch (err) {
				if (err instanceof APIError && err.status === 404) useScheduledStore.getState().remove(item.id);
				fail(err);
				return false;
			}
		},
		[t, fail],
	);

	return { schedule, edit, sendNow, remove };
}

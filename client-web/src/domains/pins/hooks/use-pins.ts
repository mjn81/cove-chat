import { useQuery } from '@tanstack/react-query';
import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { APIError, apiListPins, apiSetPin } from '@/api/client';
import { decryptMessage } from '@/ws';
import { hasTextBody } from '@/domains/messages/utils/message-types';
import type { Channel } from '@/types/api';
import { canPinIn, pinErrorKey, pinsAvailable, type DecryptedPin } from '../utils/pins';

/** The react-query key of a chat's pinned messages. */
export const pinsKey = (channelId: string) => ['pins', channelId] as const;

/** Loads a chat's pins (newest pinned first) with their bodies decrypted. */
export async function fetchPins(channelId: string): Promise<DecryptedPin[]> {
	const pins = await apiListPins(channelId);
	return Promise.all(
		pins.map(async (p) => ({
			...p,
			message: { ...p.message, text: hasTextBody(p.message.type) ? await decryptMessage(p.message) : undefined },
		})),
	);
}

/**
 * The pinned messages of a chat. The list is kept fresh by the `pins_update` and `message_delete` events (see
 * ws.manager.ts), which invalidate this query.
 */
export function usePins(channel: Channel) {
	const enabled = pinsAvailable(channel);
	return useQuery({
		queryKey: pinsKey(channel.id),
		queryFn: () => fetchPins(channel.id),
		enabled,
		staleTime: 30_000,
	});
}

/** Whether one message is pinned; the row re-renders only when this answer changes. */
export function useIsPinned(channel: Channel, messageId: string): boolean {
	const { data } = useQuery({
		queryKey: pinsKey(channel.id),
		queryFn: () => fetchPins(channel.id),
		enabled: pinsAvailable(channel),
		staleTime: 30_000,
		select: (pins) => pins.some((p) => p.message_id === messageId),
	});
	return data ?? false;
}

/** Pin and unpin for the current user, with the refusal reported as a toast; `allowed` hides the action. */
export function usePinActions(channel: Channel) {
	const { t } = useTranslation();
	const allowed = canPinIn(channel);
	const setPin = useCallback(
		async (messageId: string, pin: boolean) => {
			try {
				await apiSetPin(channel.id, messageId, pin);
			} catch (err) {
				toast.error(t(pinErrorKey(err instanceof APIError ? err.code : undefined)));
			}
		},
		[channel.id, t],
	);
	return { allowed, setPin };
}

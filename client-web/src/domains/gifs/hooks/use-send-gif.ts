import { useCallback } from 'react';

import { encryptAndUploadFile } from '@/domains/files/utils/upload-encrypted-file';
import { useAppStore } from '@/store/store';
import { playNotificationSound } from '@/utils/notifications';
import { logger } from '@/utils/logger';
import { wsSendMessage } from '@/ws';
import { apiGifFull, type GifResult } from '../api/gifs.api';

/** File name for a GIF: a short ASCII slug of its title. */
export function gifFileName(gif: Pick<GifResult, 'id' | 'title'>): string {
	const slug = (gif.title ?? '')
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '')
		.slice(0, 40);
	return `${slug || gif.id}.gif`;
}

/**
 * Sends a picked GIF as a normal end-to-end encrypted file message: the server downloads the GIF from the provider
 * (the client never contacts it), this device encrypts it with the channel key and uploads the ciphertext through the
 * usual file path, and the message carries `gif: true` so receivers show it as a looping animation.
 *
 * @param channelId - Chat the GIF goes to.
 * @param channelKey - The chat's key.
 * @returns `send(gif, replyToId?)`, resolving to false when the socket is down or any step failed.
 */
export function useSendGif(channelId: string, channelKey: Uint8Array) {
	return useCallback(
		async (gif: Pick<GifResult, 'id' | 'title'>, replyToId?: string): Promise<boolean> => {
			if (useAppStore.getState().wsState !== 'connected') return false;
			try {
				const bytes = await apiGifFull(gif.id);
				const name = gifFileName(gif);
				const file = new File([bytes], name, { type: 'image/gif' });
				const uploaded = await encryptAndUploadFile({ file, channelKey, channelId });
				const ok = await wsSendMessage(channelId, uploaded.metadata({ name, gif: true }), 'file', 'zstd', replyToId);
				if (ok) playNotificationSound('file-upload');
				return ok;
			} catch (err) {
				logger.error('Failed to send GIF', { error: String(err) });
				return false;
			}
		},
		[channelId, channelKey],
	);
}

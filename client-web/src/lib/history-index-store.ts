import { apiListMessages } from '@/api/client';
import { decryptMessage } from '@/ws';
import { db } from './db';
import {
	SCAN_PAGE_SIZE,
	emptyState,
	indexMessage,
	scanHistory,
	withEntry,
	withoutMessage,
	type HistoryIndexState,
	type ScanDeps,
} from './history-index';
import type { Message } from '@/types/api';

/**
 * On-device persistence of the per-chat history index. It goes through the encrypted file cache (AES-GCM under the
 * cache key, see cacheCrypto.ts), like the channel list, so link and message text are not readable from the profile
 * folder. A different account on the same device has its own entry.
 */

const cacheId = (userId: string, channelId: string) => `history-index:${userId}:${channelId}`;

export async function loadHistoryIndex(userId: string, channelId: string): Promise<HistoryIndexState | null> {
	try {
		const row = await db.getCachedFile(cacheId(userId, channelId));
		if (!row?.data?.byteLength) return null;
		const parsed = JSON.parse(new TextDecoder().decode(row.data)) as HistoryIndexState;
		return parsed?.v === 1 && Array.isArray(parsed.entries) ? parsed : null;
	} catch {
		return null;
	}
}

export async function saveHistoryIndex(userId: string, channelId: string, state: HistoryIndexState): Promise<void> {
	try {
		const bytes = new TextEncoder().encode(JSON.stringify(state));
		await db.cacheFile(cacheId(userId, channelId), bytes, 'application/json', bytes.byteLength);
	} catch {
		/* the index is only an accelerator */
	}
}

/** The real dependencies of {@link scanHistory} for one chat: the message history API, channel-key decryption, the cache. */
export function historyScanDeps(userId: string, channelId: string): ScanDeps {
	return {
		fetchPage: (cursor) => apiListMessages(channelId, SCAN_PAGE_SIZE, cursor),
		decrypt: decryptMessage,
		load: () => loadHistoryIndex(userId, channelId),
		save: (state) => saveHistoryIndex(userId, channelId, state),
	};
}

/** Drops a deleted message from the stored index, so its links stop being listed. Best effort. */
export async function forgetIndexedMessage(userId: string, channelId: string, messageId: string): Promise<void> {
	const state = await loadHistoryIndex(userId, channelId);
	if (state) await saveHistoryIndex(userId, channelId, withoutMessage(state, messageId));
}

/** Updates the stored index for an edited message (`plain` is its new decrypted body). Best effort. */
export async function updateIndexedMessage(userId: string, msg: Message, plain: string): Promise<void> {
	const state = await loadHistoryIndex(userId, msg.channel_id);
	const entry = indexMessage(msg, plain);
	if (state && entry) await saveHistoryIndex(userId, msg.channel_id, withEntry(state, entry));
}

export { emptyState, scanHistory };

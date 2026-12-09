import type { Channel } from '@/types/api';
import { isSystemChannel } from '@/utils/channel';

/** Why the user cannot write in a chat: the key under `composerNotice` in the locale files. */
export type ComposerRestriction = 'system' | 'blocked' | 'readOnly' | 'adminsOnly' | 'noPermission';

/**
 * Whether the composer must give way to a one-line notice. The bar keeps its place and height, so the layout does not jump.
 *
 * @param channel The open chat.
 * @param peerBlocked The current user blocked the other person of this direct chat.
 */
export function composerRestriction(channel: Channel, peerBlocked: boolean): ComposerRestriction | null {
	if (isSystemChannel(channel)) return 'system';
	if (peerBlocked) return 'blocked';
	return null;
}

import type { Channel } from '@/types/api';
import i18n from 'i18next';

/** Whether the channel is the user's private Saved Messages chat. */
export function isSavedChannel(channel: Pick<Channel, 'kind'> | null | undefined): boolean {
	return channel?.kind === 'saved';
}

/**
 * Determines if a channel is a Direct Message based on membership count and name.
 */
export function isDirectMessage(channel: Channel): boolean {
	return (
		!isSavedChannel(channel) &&
		channel.members.length === 2 &&
		(!channel.name || channel.name.trim() === '')
	);
}

export function getChannelDisplayName(
	ch: Channel,
	currentUserId: string,
): string {
	if (isSavedChannel(ch)) return i18n.t('savedMessages.title');
	if (isDirectMessage(ch)) {
		const otherId = ch.members.find((m: string) => m !== currentUserId);
		if (otherId && ch.member_names && ch.member_names[otherId]) {
			return ch.member_names[otherId];
		}
		return otherId || 'Unknown';
	}
	return ch.name || `Group (${ch.members.length})`;
}

/**
 * Whether the channel is a chat with a built-in system account (the server's Cove account). Such chats are
 * read-only: nobody can reply, call or add members.
 */
export function isSystemChannel(channel: Channel): boolean {
	return Object.values(channel.member_system ?? {}).some(Boolean);
}

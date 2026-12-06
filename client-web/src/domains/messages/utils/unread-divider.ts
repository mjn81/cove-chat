import type { Message } from '@/types/api';

/** The chat's read marker as it was when the chat was opened. It stays fixed while the chat stays open. */
export interface UnreadAnchor {
	channelId: string;
	/** The caller's last_read_at when the chat was opened. */
	lastReadAt: string;
	/** How many messages were unread when it was opened. */
	count: number;
}

export interface FirstUnread {
	/** The oldest message the user had not read, or null when none is loaded. */
	id: string | null;
	/**
	 * Whether `id` is final. False while the loaded history still ends in unread messages and older pages exist: the
	 * first unread message may be further back, so more pages must be loaded before the divider is placed.
	 */
	settled: boolean;
}

/**
 * Finds the first unread message: the oldest message from someone else that was sent after `lastReadAt`.
 * Own messages never count as unread (matching the server's unread count), but do not end the search either.
 *
 * @param messages - Newest first.
 * @param lastReadAt - The read marker (ISO time).
 * @param myId - The signed-in user.
 * @param hasNextPage - Whether older history can still be loaded.
 */
export function findFirstUnread(
	messages: Pick<Message, 'id' | 'sender_id' | 'sent_at'>[],
	lastReadAt: string,
	myId: string,
	hasNextPage: boolean,
): FirstUnread {
	const readMs = Date.parse(lastReadAt);
	if (!Number.isFinite(readMs)) return { id: null, settled: true };
	let id: string | null = null;
	for (const m of messages) {
		const sentMs = Date.parse(m.sent_at);
		if (sentMs <= readMs) return { id, settled: true };
		if (m.sender_id !== myId) id = m.id;
	}
	return { id, settled: !hasNextPage };
}

/** The later of two ISO times (either may be missing); undefined when both are. */
export function laterIso(a: string | undefined, b: string | undefined): string | undefined {
	if (!a) return b;
	if (!b) return a;
	return Date.parse(b) > Date.parse(a) ? b : a;
}

/** Whether to show an unread divider at all: the chat had unread messages when it was opened. */
export function hasUnread(anchor: UnreadAnchor | null | undefined, channelId: string): anchor is UnreadAnchor {
	return !!anchor && anchor.channelId === channelId && anchor.count > 0 && !!anchor.lastReadAt;
}

/** The anchor to remember when a chat is opened, or null when it had nothing unread (or no read marker is known). */
export function makeAnchor(
	channel: { id: string; unread_count?: number; last_read_at?: string } | undefined,
): UnreadAnchor | null {
	if (!channel || !channel.last_read_at || (channel.unread_count ?? 0) <= 0) return null;
	return { channelId: channel.id, lastReadAt: channel.last_read_at, count: channel.unread_count ?? 0 };
}

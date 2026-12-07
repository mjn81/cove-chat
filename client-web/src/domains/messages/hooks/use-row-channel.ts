import { useState } from 'react';

import type { Channel } from '@/types/api';

/**
 * Fields of a channel that change with every message or read (the sidebar's preview and counters). Message rows never
 * read them, so a change in one of them must not make the rows think their channel changed.
 */
const VOLATILE_KEYS: ReadonlySet<string> = new Set([
	'last_message_at',
	'last_message_ciphertext',
	'last_message_nonce',
	'last_message_type',
	'last_message_sender_id',
	'last_message_id',
	'last_message_preview',
	'unread_count',
	'unread_mentions',
	'last_read_at',
	'slow_mode_retry_ms',
	'muted_until',
	'pinned',
	'pin_order',
	'archived',
	'member_statuses',
]);

/** True when `a` and `b` differ only in {@link VOLATILE_KEYS}. */
export function sameForRows(a: Channel, b: Channel): boolean {
	if (a === b) return true;
	const x = a as unknown as Record<string, unknown>;
	const y = b as unknown as Record<string, unknown>;
	for (const key of new Set([...Object.keys(x), ...Object.keys(y)])) {
		if (!VOLATILE_KEYS.has(key) && x[key] !== y[key]) return false;
	}
	return true;
}

/**
 * The channel as message rows should see it: the same object for as long as nothing the rows read has changed.
 * A new message updates the chat's last-message fields and so gives the channel a new identity; passing that straight to
 * `memo(MessageItem)` re-rendered every visible row on every send. Rows get this stable object instead.
 */
export function useRowChannel(channel: Channel): Channel {
	const [stable, setStable] = useState(channel);
	if (sameForRows(stable, channel)) return stable;
	setStable(channel);
	return channel;
}

import type { Channel } from '@/types/api';

/** The most chats one account can pin (the server enforces the same cap). */
export const MAX_PINNED_CHATS = 10;

/** `muted_until` of a chat muted "always". */
export const MUTE_FOREVER = '9999-12-31T23:59:59Z';

export type MuteDuration = '1h' | '8h' | '1d' | 'always';

/** The mute choices in menu order. */
export const MUTE_DURATIONS: MuteDuration[] = ['1h', '8h', '1d', 'always'];

const HOUR_MS = 3_600_000;

/** The `muted_until` value (RFC 3339) to send for a mute choice made at `now`. */
export function muteUntil(duration: MuteDuration, now: number = Date.now()): string {
	switch (duration) {
		case '1h':
			return new Date(now + HOUR_MS).toISOString();
		case '8h':
			return new Date(now + 8 * HOUR_MS).toISOString();
		case '1d':
			return new Date(now + 24 * HOUR_MS).toISOString();
		case 'always':
			return MUTE_FOREVER;
	}
}

/** Whether a chat is muted at `now`; a mute that has run out counts as unmuted. */
export function isMuted(ch: Pick<Channel, 'muted_until'>, now: number = Date.now()): boolean {
	if (!ch.muted_until) return false;
	const t = Date.parse(ch.muted_until);
	return Number.isFinite(t) && t > now;
}

/** Whether the chat is muted with no end ("always"). */
export function isMutedForever(ch: Pick<Channel, 'muted_until'>): boolean {
	return !!ch.muted_until && Date.parse(ch.muted_until) >= Date.parse(MUTE_FOREVER);
}

/**
 * Whether a new message in the chat may raise a notification popup or a sound. This is the single place the mute
 * rule lives: a message that mentions the user by name passes `mentionsUser` and notifies even in a muted chat (see
 * `shouldNotifyMention` for @everyone / @here).
 */
export function shouldNotifyForChannel(
	ch: Pick<Channel, 'muted_until'> | undefined,
	mentionsUser = false,
	now: number = Date.now(),
): boolean {
	if (!ch) return true;
	if (mentionsUser) return true;
	return !isMuted(ch, now);
}

/** Pinned chats in the order they are shown (position 1 first; ties fall back to the id so the order is stable). */
export function pinnedChats(channels: Channel[]): Channel[] {
	return channels
		.filter((c) => c.pinned && !c.archived)
		.sort((a, b) => (a.pin_order ?? 0) - (b.pin_order ?? 0) || a.id.localeCompare(b.id));
}

/** Whether another chat can be pinned (a chat that is already pinned can always be "pinned" again). */
export function canPin(channels: Channel[], id: string): boolean {
	const target = channels.find((c) => c.id === id);
	if (!target || target.archived) return false;
	return target.pinned === true || pinnedChats(channels).length < MAX_PINNED_CHATS;
}

/**
 * The pinned ids in their new order after moving `id` one step up (-1) or down (+1), or null when it cannot move
 * (not pinned, already at that end).
 */
export function movePinned(channels: Channel[], id: string, step: -1 | 1): string[] | null {
	const ids = pinnedChats(channels).map((c) => c.id);
	const from = ids.indexOf(id);
	const to = from + step;
	if (from < 0 || to < 0 || to >= ids.length) return null;
	[ids[from], ids[to]] = [ids[to], ids[from]];
	return ids;
}

/** Writes positions 1..n for the given pinned ids onto the channel list (unlisted pinned chats follow, in order). */
export function applyPinOrder(channels: Channel[], ids: string[]): Channel[] {
	const rest = pinnedChats(channels)
		.map((c) => c.id)
		.filter((id) => !ids.includes(id));
	const order = new Map([...ids, ...rest].map((id, i) => [id, i + 1]));
	return channels.map((c) => (order.has(c.id) && c.pinned ? { ...c, pin_order: order.get(c.id) } : c));
}

/** Archived chats, newest activity first. */
export function archivedChats(channels: Channel[]): Channel[] {
	return channels.filter((c) => c.archived);
}

/** Unread messages across archived chats that are not muted (what the "Archived" entry shows as a badge). */
export function archivedUnread(channels: Channel[], now: number = Date.now()): number {
	return archivedChats(channels).reduce(
		(sum, c) => sum + (isMuted(c, now) ? 0 : (c.unread_count ?? 0)),
		0,
	);
}

/** Prefs fields as the server sends them in a `channel_prefs` event. */
export interface ChannelPrefs {
	channel_id: string;
	muted_until: string | null;
	pinned: boolean;
	pin_order: number;
	archived: boolean;
	/** Unread mention count; present on events from a server that supports mentions. */
	unread_mentions?: number;
}

/** Applies one prefs event to a channel list; other chats are left untouched (same object identity). */
export function applyChannelPrefs(channels: Channel[], p: ChannelPrefs): Channel[] {
	return channels.map((c) =>
		c.id === p.channel_id
			? { ...c, muted_until: p.muted_until, pinned: p.pinned, pin_order: p.pin_order, archived: p.archived, ...(p.unread_mentions !== undefined ? { unread_mentions: p.unread_mentions } : {}) }
			: c,
	);
}

import type { Message } from '@/types/api';
import { formatDayLabel, type DayLabels } from '@/utils/datetime';
import type { PinEvent } from '@/domains/pins/utils/pins';

type FeedMessage = Message & { text?: string };

/** One row of the message feed (newest first): a message, a day divider, or the start-of-history header. */
export type FeedItem =
	| { type: 'date'; label: string; id: string }
	| { type: 'header'; id: string }
	/** The "N new messages" divider; it sits directly above the first unread message. */
	| { type: 'unread'; count: number; id: string }
	| { type: 'event'; event: PinEvent; id: string }
	| { type: 'msg'; msg: FeedMessage; grouped: boolean; /** The newest message of its sender block (it carries the avatar and the bubble tail). */ last: boolean; id: string };

/** Row id of the "N new messages" divider. */
export const UNREAD_DIVIDER_ID = 'unread-divider';

/** Messages from one sender closer together than this share a header. */
const GROUP_WINDOW_MS = 300_000;

/**
 * Turns a newest-first message list into the feed's rows: each message (flagged when it continues the previous
 * sender's block), a day divider where the day changes, and the welcome header once no older history is left.
 *
 * Timestamps are parsed once per message and the day heading is formatted once per calendar day. Formatting it for
 * every message (twice, to compare with the neighbour) made `toLocaleDateString` the dominant cost of rebuilding a
 * long feed on every incoming message.
 *
 * @param messages - Newest first; index `i + 1` is the next older message.
 * @param hasNextPage - Whether older history can still be loaded.
 * @param labels - Translated "today" / "yesterday".
 * @param headerWhenEmpty - Show the header even with no messages (the empty Saved Messages chat's introduction).
 * @param events - "X pinned a message" lines (newest first), placed among the messages by time; one older than every
 *   loaded message is left out while older history can still be loaded (it belongs further up).
 */
export function buildFeedItems(
	messages: FeedMessage[],
	hasNextPage: boolean,
	labels: DayLabels,
	headerWhenEmpty = false,
	unreadDivider?: { beforeId: string; count: number } | null,
	events: PinEvent[] = [],
): FeedItem[] {
	const labelByDay = new Map<string, string>();
	const times = new Array<number>(messages.length);
	const dayLabels = new Array<string>(messages.length);
	for (let i = 0; i < messages.length; i++) {
		const d = new Date(messages[i].sent_at);
		times[i] = d.getTime();
		const key = `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
		let label = labelByDay.get(key);
		if (label === undefined) {
			label = formatDayLabel(d, labels);
			labelByDay.set(key, label);
		}
		dayLabels[i] = label;
	}

	const items: FeedItem[] = [];
	let newerContinues = false;
	for (let i = 0; i < messages.length; i++) {
		const msg = messages[i];
		const older = messages[i + 1];
		const startsUnread = unreadDivider?.beforeId === msg.id;
		// The divider interrupts a sender's block, so the first unread message shows its header again.
		const grouped =
			!startsUnread &&
			!!older &&
			!msg.reply_to_id &&
			older.sender_id === msg.sender_id &&
			Math.abs(times[i] - times[i + 1]) < GROUP_WINDOW_MS;
		items.push({ type: 'msg', msg, grouped, last: !newerContinues, id: msg.id });
		newerContinues = grouped;
		// Newest-first order: the divider follows its message here, which puts it above the message on screen, and
		// below the day heading when the first unread message also starts a day.
		if (startsUnread) items.push({ type: 'unread', count: unreadDivider.count, id: UNREAD_DIVIDER_ID });
		const olderLabel = older ? dayLabels[i + 1] : '';
		if (dayLabels[i] !== olderLabel) items.push({ type: 'date', label: dayLabels[i], id: `date-${dayLabels[i]}` });
	}
	if (events.length > 0) insertEvents(items, events, hasNextPage);
	if (!hasNextPage && (items.length > 0 || headerWhenEmpty)) items.push({ type: 'header', id: 'welcome-header' });
	return items;
}

/** Puts each event line just above (newer than) the newest message that is older than it; items are newest first. */
function insertEvents(items: FeedItem[], events: PinEvent[], hasNextPage: boolean): void {
	const oldest = items.reduce<string | null>((acc, i) => (i.type === 'msg' ? i.msg.sent_at : acc), null);
	// Newest event first: an older event with the same neighbour then lands after it, below in the array.
	for (const event of [...events].sort((a, b) => Date.parse(b.sent_at) - Date.parse(a.sent_at))) {
		const when = Date.parse(event.sent_at);
		let at = items.findIndex((i) => i.type === 'msg' && Date.parse(i.msg.sent_at) < when);
		if (at < 0) {
			if (hasNextPage && oldest !== null) continue;
			at = items.length;
		}
		items.splice(at, 0, { type: 'event', event, id: event.id });
	}
}

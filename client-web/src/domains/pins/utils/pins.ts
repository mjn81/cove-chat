import type { Channel, Message } from '@/types/api';
import { isDirectMessage, isSavedChannel, isSystemChannel } from '@/utils/channel';
import { isAdmin } from '@/utils/role';
import { otherServers } from '@/domains/federation/utils/federation';
import { parsePoll } from '@/domains/polls/utils/polls';

/** Mirrors the server's models.MaxPinsPerChat. */
export const MAX_PINS_PER_CHAT = 50;

/** One pinned message as the server lists it (`GET /api/channels/{id}/pins`, newest pinned first). */
export interface PinnedMessage {
	message_id: string;
	pinned_by: string;
	pinned_at: string;
	message: Message;
}

/** A pinned message with its body decrypted (when it has a text body). */
export type DecryptedPin = Omit<PinnedMessage, 'message'> & { message: Message & { text?: string } };

/** Payload of the `pins_update` WebSocket event. */
export interface PinsUpdate {
	channel_id: string;
	message_id: string;
	pinned: boolean;
	pinned_by: string;
	pinned_at: string;
}

/**
 * Whether the user may pin and unpin in the chat: in a direct message and in Saved Messages everyone, in a channel
 * admins and the owner, and members only when the channel's "members can pin" setting is on. A channel shared with
 * another server has no pins at all (the server refuses them with `pin_unsupported`).
 */
export function canPinIn(channel: Channel): boolean {
	if (otherServers(channel).length > 0) return false;
	// Nobody can write to the system account's chat, so nobody can pin there (the server refuses it as well).
	if (isSystemChannel(channel)) return false;
	if (isSavedChannel(channel) || isDirectMessage(channel)) return true;
	return isAdmin(channel.user_role) || Boolean(channel.members_can_pin);
}

/** Whether the chat can have pins at all (it is not shared with another server): decides if the pinned bar and the action show. */
export function pinsAvailable(channel: Channel): boolean {
	return otherServers(channel).length === 0;
}

/**
 * Applies one `pins_update` to a pin list that is newest-pinned first. A pin that is already listed is replaced, an
 * unpin removes it. The new pin goes on top (it is the newest).
 *
 * @returns a new list, or the same one when nothing changed.
 */
export function applyPinUpdate<T extends { message_id: string }>(list: T[], u: Pick<PinsUpdate, 'message_id' | 'pinned'>, make: () => T | null): T[] {
	const at = list.findIndex((p) => p.message_id === u.message_id);
	if (!u.pinned) return at < 0 ? list : list.filter((_, i) => i !== at);
	if (at >= 0) return list;
	const pin = make();
	return pin ? [pin, ...list] : list;
}

/** Drops the pin of a message that was deleted. */
export function removePinOf<T extends { message_id: string }>(list: T[], messageId: string): T[] {
	return list.some((p) => p.message_id === messageId) ? list.filter((p) => p.message_id !== messageId) : list;
}

/**
 * Which pin the bar shows. The bar starts on the newest pin (index 0); tapping it jumps to that message and moves on
 * to the next older one, wrapping around after the oldest.
 *
 * @param current - The index shown now.
 * @param count - How many pins there are.
 * @returns the index to show after the tap (0 when there are none).
 */
export function nextPinIndex(current: number, count: number): number {
	if (count <= 0) return 0;
	return (current + 1) % count;
}

/** Keeps a remembered index inside the list after pins came or went. */
export function clampPinIndex(index: number, count: number): number {
	if (count <= 0) return 0;
	return Math.min(Math.max(index, 0), count - 1);
}

/** The "Pinned 2/5" counter: the position is 1-based. */
export function pinPosition(index: number, count: number): { current: number; total: number } {
	return { current: count <= 0 ? 0 : clampPinIndex(index, count) + 1, total: count };
}

const SNIPPET_LENGTH = 90;

/**
 * One line of a pinned message for the bar and the list: a text message's text with line breaks collapsed and cut at 90
 * characters; `null` for everything else (a photo, a file, a sticker, a voice note), which the caller names by its kind.
 */
export function pinSnippet(msg: { type: string; text?: string }): string | null {
	if (msg.type !== 'text' && msg.type !== 'poll') return null;
	// A poll reads as its question; the poll kind name stays the fallback for a body that cannot be read.
	const source = msg.type === 'poll' ? parsePoll(msg.text)?.q : msg.text;
	const flat = (source ?? '').replace(/\s+/g, ' ').trim();
	if (!flat) return null;
	if (msg.type === 'poll') return `📊 ${flat.length > SNIPPET_LENGTH ? `${flat.slice(0, SNIPPET_LENGTH - 1).trimEnd()}…` : flat}`;
	return flat.length > SNIPPET_LENGTH ? `${flat.slice(0, SNIPPET_LENGTH - 1).trimEnd()}…` : flat;
}

/** The translation key explaining a refused pin request (an error `code` of the API envelope). */
export function pinErrorKey(code: string | undefined): string {
	switch (code) {
		case 'pin_limit_reached':
			return 'chat.pins.limit';
		case 'pin_unsupported':
			return 'chat.pins.unsupported';
		case 'forbidden':
			return 'chat.pins.forbidden';
		default:
			return 'chat.pins.failed';
	}
}

/** A "X pinned a message" line of the feed. */
export interface PinEvent {
	id: string;
	/** When the pin happened (ISO), which places the line among the messages. */
	sent_at: string;
	actorId: string;
	/** The pinned message, for tapping the line to jump to it. */
	messageId: string;
}

/** The event lines of the current pins (newest first), driven by the pin list: one per pin, at the time it was pinned. */
export function pinEvents(pins: Pick<PinnedMessage, 'message_id' | 'pinned_by' | 'pinned_at'>[]): PinEvent[] {
	return pins
		.map((p) => ({ id: `pin-${p.message_id}`, sent_at: p.pinned_at, actorId: p.pinned_by, messageId: p.message_id }))
		.sort((a, b) => Date.parse(b.sent_at) - Date.parse(a.sent_at));
}

/**
 * "X is typing" logic that has no UI or socket in it, so it can be tested on its own.
 *
 * - Sending: while the composer changes, at most one `typing` per channel every 3 s; one `typing_stop` after it is
 *   cleared, sent or left (only when a `typing` was sent).
 * - Receiving: an entry lives 6 s after the last event, or until that person's message arrives or they send a stop.
 */

export const TYPING_SEND_INTERVAL_MS = 3000;
export const TYPING_EXPIRY_MS = 6000;

/** channel id -> user id -> time of the last typing event (ms). */
export type TypingState = Record<string, Record<string, number>>;

export interface TypingThrottle {
	/** True when a `typing` event should go out for the channel now (and records it). */
	shouldSend(channelId: string): boolean;
	/** True when a `typing_stop` should go out for the channel (a `typing` was sent since the last stop). */
	stop(channelId: string): boolean;
	/** Channels that currently count as typing. */
	active(): string[];
}

export function createTypingThrottle(now: () => number = Date.now): TypingThrottle {
	const lastSent = new Map<string, number>();
	return {
		shouldSend(channelId) {
			const t = now();
			const last = lastSent.get(channelId);
			if (last !== undefined && t - last < TYPING_SEND_INTERVAL_MS) return false;
			lastSent.set(channelId, t);
			return true;
		},
		stop(channelId) {
			return lastSent.delete(channelId);
		},
		active() {
			return [...lastSent.keys()];
		},
	};
}

/** Whether a composer change should announce typing: there is text and it is not a slash command. */
export function isTypingDraft(text: string): boolean {
	return text.trim() !== '' && !text.startsWith('/');
}

export function noteTyping(state: TypingState, channelId: string, userId: string, at: number): TypingState {
	return { ...state, [channelId]: { ...state[channelId], [userId]: at } };
}

export function clearTyping(state: TypingState, channelId: string, userId: string): TypingState {
	const channel = state[channelId];
	if (!channel || !(userId in channel)) return state;
	const rest = Object.fromEntries(Object.entries(channel).filter(([id]) => id !== userId));
	const next = { ...state };
	if (Object.keys(rest).length === 0) delete next[channelId];
	else next[channelId] = rest;
	return next;
}

/** Drops entries older than the expiry. Returns the same object when nothing expired. */
export function pruneTyping(state: TypingState, now: number): TypingState {
	let changed = false;
	const next: TypingState = {};
	for (const [channelId, users] of Object.entries(state)) {
		const live = Object.fromEntries(Object.entries(users).filter(([, at]) => now - at < TYPING_EXPIRY_MS));
		if (Object.keys(live).length !== Object.keys(users).length) changed = true;
		if (Object.keys(live).length > 0) next[channelId] = live;
	}
	return changed ? next : state;
}

/** Ids of the people typing in a channel (not the signed-in user), the one who typed first listed first. */
export function activeTypers(state: TypingState, channelId: string, now: number, selfId?: string): string[] {
	const users = state[channelId];
	if (!users) return [];
	return Object.entries(users)
		.filter(([id, at]) => id !== selfId && now - at < TYPING_EXPIRY_MS)
		.sort((a, b) => a[1] - b[1])
		.map(([id]) => id);
}

// Loose on purpose: i18next 27's TFunction has strict overloads, so both `t` and test stubs must fit.
type Translate = (...args: any[]) => any;

/** "Alice is typing", "Alice and Bob are typing", "3 people are typing". `names` are display names, in order. */
export function typingText(t: Translate, names: string[], total: number): string {
	if (total <= 0) return '';
	if (total === 1 && names[0]) return t('typing.one', { name: names[0] });
	if (total === 2 && names[0] && names[1]) return t('typing.two', { first: names[0], second: names[1] });
	return t('typing.people', { count: total });
}

import type { Message, ReactionSummary } from '@/types/api';

/** Mirrors the server's limits (models.MaxReactionsPerMessage / ReactionUserIDsShown). A user has one reaction per message. */
export const MAX_REACTIONS_PER_MESSAGE = 20;
export const REACTION_USER_IDS_SHOWN = 10;

/** The six emoji of the quick bar. */
export const QUICK_REACTIONS = ['👍', '❤️', '😂', '😮', '😢', '🙏'] as const;

/** Payload of the `reaction_update` WebSocket event. */
export interface ReactionUpdate {
	channel_id: string;
	message_id: string;
	emoji: string;
	user_id: string;
	added: boolean;
	/** Reactors with this emoji after the change; 0 means the emoji is gone. */
	count: number;
}

/** Payload of the `reaction_error` event: why the server refused a reaction. */
export interface ReactionError {
	channel_id: string;
	message_id: string;
	emoji: string;
	code: string;
}

/**
 * Applies one `reaction_update` to a message's reactions. Emoji keep the order they were first used in; the count comes
 * from the server (the id list is only the first few reactors); an emoji nobody uses any more is dropped.
 *
 * @returns a new list, or the same one when nothing changed.
 */
export function applyReactionUpdate(
	list: ReactionSummary[] | undefined,
	u: Pick<ReactionUpdate, 'emoji' | 'user_id' | 'added' | 'count'>,
	myId: string | undefined,
): ReactionSummary[] | undefined {
	const current = list ?? [];
	const at = current.findIndex((r) => r.emoji === u.emoji);
	if (u.count <= 0) {
		if (at < 0) return list;
		const rest = current.filter((_, i) => i !== at);
		return rest.length ? rest : undefined;
	}
	const prev: ReactionSummary = at >= 0 ? current[at] : { emoji: u.emoji, count: 0, me: false, user_ids: [] };
	const isMe = !!myId && u.user_id === myId;
	let ids = prev.user_ids.filter((id) => id !== u.user_id);
	if (u.added && ids.length < REACTION_USER_IDS_SHOWN) ids = [...ids, u.user_id];
	const next: ReactionSummary = { emoji: u.emoji, count: u.count, me: isMe ? u.added : prev.me, user_ids: ids };
	if (at >= 0) return current.map((r, i) => (i === at ? next : r));
	return [...current, next];
}

/** Whether tapping the emoji's chip (or its quick-bar button) removes the user's reaction or adds one. */
export function reactionToggle(list: ReactionSummary[] | undefined, emoji: string): 'add' | 'remove' {
	return list?.some((r) => r.emoji === emoji && r.me) ? 'remove' : 'add';
}

/** Why adding the emoji would be refused by the server's limit, so the client can say so without a round trip. */
export function reactionBlock(list: ReactionSummary[] | undefined, emoji: string): 'reaction_limit' | null {
	const current = list ?? [];
	if (current.some((r) => r.emoji === emoji && r.me)) return null;
	// Replacing my own reaction frees its emoji when I was its only reactor.
	const mine = current.find((r) => r.me);
	const slots = current.length - (mine && mine.count <= 1 ? 1 : 0);
	if (!current.some((r) => r.emoji === emoji) && slots >= MAX_REACTIONS_PER_MESSAGE) return 'reaction_limit';
	return null;
}

/** The emoji I currently reacted with (a user has one reaction per message). */
export function myReaction(list: ReactionSummary[] | undefined): string | undefined {
	return list?.find((r) => r.me)?.emoji;
}

interface MessagePages {
	pages?: Message[][];
}

/**
 * Applies a `reaction_update` to a chat's cached pages.
 *
 * @returns the same object when the message is not among them, so nothing re-renders.
 */
export function applyReactionToPages<T extends MessagePages>(
	data: T | undefined,
	u: ReactionUpdate,
	myId: string | undefined,
): T | undefined {
	if (!data?.pages?.some((page) => page.some((m) => m.id === u.message_id))) return data;
	return {
		...data,
		pages: data.pages.map((page) =>
			page.map((m) => (m.id === u.message_id ? { ...m, reactions: applyReactionUpdate(m.reactions, u, myId) } : m)),
		),
	};
}

/**
 * The names of the people behind a chip: the known reactors resolved through `names` (an id with no name is skipped),
 * and how many more reacted than are listed.
 */
export function reactorNames(r: ReactionSummary, names: Record<string, string> | undefined): { names: string[]; more: number } {
	const known = r.user_ids.map((id) => names?.[id]).filter((n): n is string => !!n);
	return { names: known, more: Math.max(0, r.count - known.length) };
}

/** The translation key that explains a reaction_error code to the user. */
export function reactionErrorKey(code: string | undefined): string {
	switch (code) {
		case 'reaction_limit':
			return 'chat.reactions.limit_message';
		case 'reaction_unsupported':
			return 'chat.reactions.unsupported';
		default:
			return 'chat.reactions.failed';
	}
}

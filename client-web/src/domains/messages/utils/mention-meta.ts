import type { Channel } from '@/types/api';
import { tokenizeMessage } from '@/utils/linkify';
import type { MentionMember } from './mention';

/** The most member ids one message can mention (the server enforces the same cap). */
export const MAX_MENTIONS = 50;

/** The largest chat where any member may use @everyone / @here; in a bigger one only admins and the owner may. */
export const MENTION_ALL_MAX_MEMBERS = 10;

/** Picker entries for the two group mentions; they are not members, so they carry these reserved ids. */
export const MENTION_EVERYONE_ID = '@everyone';
export const MENTION_HERE_ID = '@here';

/** Whether a member with this role may use @everyone / @here in a chat with `memberCount` members (the server decides too). */
export function canMentionAll(role: number | undefined, memberCount: number): boolean {
	return memberCount <= MENTION_ALL_MAX_MEMBERS || (role ?? 0) >= 10;
}

/** The mention metadata sent next to an encrypted message: who it mentions, in plaintext, so the server can notify them. */
export interface MentionMeta {
	mentions: string[];
	mention_everyone: boolean;
	mention_here: boolean;
}

/**
 * Derives the mention metadata from the composer text: every `@username` that names a channel member (case-insensitive,
 * not yourself, once each, at most {@link MAX_MENTIONS}), plus `@everyone` / `@here` when `allowAll` says the sender may.
 */
export function extractMentions(
	text: string,
	members: MentionMember[],
	selfId: string | undefined,
	allowAll: boolean,
): MentionMeta {
	const byName = new Map<string, string>();
	for (const m of members) if (m.id !== selfId) byName.set(m.username.toLowerCase(), m.id);
	const meta: MentionMeta = { mentions: [], mention_everyone: false, mention_here: false };
	for (const tok of tokenizeMessage(text)) {
		if (tok.type !== 'mention') continue;
		const name = tok.value.slice(1).toLowerCase();
		if (allowAll && name === 'everyone') meta.mention_everyone = true;
		else if (allowAll && name === 'here') meta.mention_here = true;
		else {
			const id = byName.get(name);
			if (id && !meta.mentions.includes(id) && meta.mentions.length < MAX_MENTIONS) meta.mentions.push(id);
		}
	}
	return meta;
}

/** {@link extractMentions} for a channel, using its member list from the channel row. */
export function mentionMetaFor(
	channel: Pick<Channel, 'member_names' | 'members' | 'user_role'>,
	selfId: string | undefined,
	text: string,
): MentionMeta {
	const members = Object.entries(channel.member_names ?? {}).map(([id, username]) => ({ id, username }));
	const count = channel.members?.length ?? members.length;
	return extractMentions(text, members, selfId, canMentionAll(channel.user_role, count));
}

/** How a message mentions a user: by name, through @everyone / @here, or not at all. */
export type MentionKind = 'direct' | 'all' | 'none';

/** Whether `msg` mentions `userId` (never for their own messages); a direct mention wins over @everyone / @here. */
export function mentionKindFor(
	msg: { sender_id: string; mentions?: string[]; mention_everyone?: boolean; mention_here?: boolean },
	userId: string | undefined,
): MentionKind {
	if (!userId || msg.sender_id === userId) return 'none';
	if (msg.mentions?.includes(userId)) return 'direct';
	if (msg.mention_everyone || msg.mention_here) return 'all';
	return 'none';
}

/**
 * Whether a message that mentions the user as `kind` raises a notification. A direct mention always does, even in a
 * muted chat; @everyone / @here respect the mute unless the user enabled "notify for @everyone in muted chats".
 * `muted` is whether the chat is muted right now.
 */
export function shouldNotifyMention(kind: MentionKind, muted: boolean, notifyEveryoneInMuted: boolean): boolean {
	if (kind === 'direct') return true;
	if (kind === 'all') return notifyEveryoneInMuted || !muted;
	return !muted;
}

/** Orders the unread mention ids for "jump to next mention": oldest first (ids sort by time), without duplicates. */
export function sortMentionIds(ids: string[]): string[] {
	return [...new Set(ids)].sort();
}

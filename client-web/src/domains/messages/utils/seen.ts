import type { Channel, Message } from '@/types/api';
import { isSavedChannel } from '@/utils/channel';
import { otherServers } from '@/domains/federation/utils/federation';

/** Chats with more active members than this have no "Seen" receipts (the server enforces the same limit). */
export const MAX_SEEN_MEMBERS = 20;

/** How many names "Seen by" lists before it falls back to a count. */
export const MAX_SEEN_NAMES = 3;

/** Per chat, per member: when that member last read it (ISO time). */
export type SeenReads = Record<string, string>;

export interface SeenReader {
	userId: string;
	/** When the member read the chat, in ms. */
	at: number;
}

export interface SeenInfo {
	/** Members who have read this message, earliest reader first. Empty means "sent, not seen yet". */
	seenBy: SeenReader[];
	/** True on the newest message that has been seen: it carries the "Seen by …" line. */
	summary: boolean;
}

/**
 * Whether "Seen" receipts exist for this chat on this device: direct messages and small groups on this server, and
 * only while the user shares their own read receipts (turning them off hides everyone else's too).
 */
export function seenEnabled(
	channel: Pick<Channel, 'kind' | 'members' | 'federated_domain' | 'federated_domains'> | null | undefined,
	sendReadReceipts: boolean | undefined,
): boolean {
	if (!channel || sendReadReceipts === false || isSavedChannel(channel)) return false;
	if (otherServers(channel).length > 0) return false;
	const n = channel.members?.length ?? 0;
	return n >= 2 && n <= MAX_SEEN_MEMBERS;
}

/**
 * The "sent / seen" state of the user's own messages.
 *
 * @param messages - Newest first.
 * @param myId - The signed-in user; only their messages get an entry, the others never do.
 * @param reads - When each member last read the chat; the user's own entry, if present, is ignored.
 * @returns A map from message id to its state. Pending and failed messages are left out.
 */
export function computeSeen(
	messages: Pick<Message, 'id' | 'sender_id' | 'sent_at' | 'pending'>[],
	myId: string,
	reads: SeenReads,
): Map<string, SeenInfo> {
	const readers = Object.entries(reads)
		.filter(([userId]) => userId !== myId)
		.map(([userId, iso]) => ({ userId, at: Date.parse(iso) }))
		.filter((r) => Number.isFinite(r.at))
		.sort((a, b) => a.at - b.at);
	const out = new Map<string, SeenInfo>();
	let summaryGiven = false;
	for (const m of messages) {
		if (m.sender_id !== myId || m.pending) continue;
		const sentAt = Date.parse(m.sent_at);
		const seenBy = Number.isFinite(sentAt) ? readers.filter((r) => r.at >= sentAt) : [];
		const summary = !summaryGiven && seenBy.length > 0;
		if (summary) summaryGiven = true;
		out.set(m.id, { seenBy, summary });
	}
	return out;
}

/**
 * Keeps the previous entry of every message whose state did not change, so a row that gets `seen` as a prop is not
 * re-rendered just because the whole map was recomputed after an unrelated new message.
 */
export function stabilizeSeen(prev: Map<string, SeenInfo> | null, next: Map<string, SeenInfo>): Map<string, SeenInfo> {
	if (!prev) return next;
	for (const [id, info] of next) {
		const old = prev.get(id);
		if (
			old &&
			old.summary === info.summary &&
			old.seenBy.length === info.seenBy.length &&
			old.seenBy.every((r, i) => r.userId === info.seenBy[i].userId && r.at === info.seenBy[i].at)
		) {
			next.set(id, old);
		}
	}
	return next;
}

/** Applies a member's read time: it only ever moves forward, so a late or repeated event cannot un-see a message. */
export function noteRead(reads: SeenReads | undefined, userId: string, iso: string): SeenReads {
	const prev = reads?.[userId];
	if (prev && Date.parse(prev) >= Date.parse(iso)) return reads ?? {};
	return { ...reads, [userId]: iso };
}

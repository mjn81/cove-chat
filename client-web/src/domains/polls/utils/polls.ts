import type { Message, PollSettings, PollState } from '@/types/api';

/** Mirrors the server's limits (models.MinPollOptions / MaxPollOptions / MaxPollDuration). */
export const MIN_POLL_OPTIONS = 2;
export const MAX_POLL_OPTIONS = 10;
export const MAX_POLL_DURATION_MS = 365 * 24 * 60 * 60 * 1000;
/** Input limits of the create form (the server does not read the text, so these are the client's own). */
export const MAX_QUESTION_LENGTH = 300;
export const MAX_OPTION_LENGTH = 100;

/** The decrypted body of a `poll` message: the question and the option texts. */
export interface PollBody {
	q: string;
	o: string[];
}

/** Payload of the `poll_update` event: the tally for everyone; voter fields only for a non-anonymous poll. */
export interface PollUpdate {
	channel_id: string;
	message_id: string;
	counts: number[];
	total_voters: number;
	closed: boolean;
	voter_id?: string;
	voter_options?: number[];
}

/** Payload of the `poll_me` event: the receiving user's own selection. */
export interface PollMe {
	channel_id: string;
	message_id: string;
	my_votes: number[];
}

/** Builds the body of a `poll` message (the text that gets encrypted). */
export function encodePoll(question: string, options: string[]): string {
	return JSON.stringify({ q: question, o: options } satisfies PollBody);
}

/** Reads the decrypted text of a `poll` message; null when it is not a valid poll body. */
export function parsePoll(text: string | undefined): PollBody | null {
	if (!text) return null;
	let data: unknown;
	try {
		data = JSON.parse(text);
	} catch {
		return null;
	}
	if (typeof data !== 'object' || data === null || Array.isArray(data)) return null;
	const { q, o } = data as Record<string, unknown>;
	if (typeof q !== 'string' || !Array.isArray(o) || o.some((x) => typeof x !== 'string')) return null;
	return { q, o: o as string[] };
}

export interface PollDraft {
	question: string;
	options: string[];
	multiple: boolean;
	anonymous: boolean;
	closesAt?: Date;
}

export type PollDraftError = 'question' | 'options' | 'close_time';

/**
 * Validates the create form and builds what is sent: blank options are dropped, repeated ones too (compared trimmed).
 *
 * @returns the encrypted body text and the plaintext settings, or the first problem.
 */
export function buildPoll(draft: PollDraft, now: Date = new Date()): { ok: true; body: string; settings: PollSettings } | { ok: false; error: PollDraftError } {
	const question = draft.question.trim();
	if (!question) return { ok: false, error: 'question' };
	const seen = new Set<string>();
	const options: string[] = [];
	for (const raw of draft.options) {
		const o = raw.trim();
		if (o && !seen.has(o)) {
			seen.add(o);
			options.push(o);
		}
	}
	if (options.length < MIN_POLL_OPTIONS || options.length > MAX_POLL_OPTIONS) return { ok: false, error: 'options' };
	let closes_at: string | undefined;
	if (draft.closesAt) {
		const t = draft.closesAt.getTime();
		if (!(t > now.getTime()) || t > now.getTime() + MAX_POLL_DURATION_MS) return { ok: false, error: 'close_time' };
		closes_at = draft.closesAt.toISOString();
	}
	return {
		ok: true,
		body: encodePoll(question, options),
		settings: { options: options.length, multiple: draft.multiple, anonymous: draft.anonymous, ...(closes_at ? { closes_at } : {}) },
	};
}

/** The tally of a message, with zeros when the server sent none (a poll nobody voted in). */
export function pollStateOf(msg: Pick<Message, 'poll' | 'poll_state'>): PollState {
	const n = msg.poll?.options ?? 0;
	return (
		msg.poll_state ?? {
			counts: Array.from({ length: n }, () => 0),
			total_voters: 0,
			closed: false,
			my_votes: [],
			...(msg.poll && !msg.poll.anonymous ? { voters: Array.from({ length: n }, () => [] as string[]) } : {}),
		}
	);
}

/** Whether the poll takes no more votes: closed by hand, or its close time has passed. */
export function isPollClosed(msg: Pick<Message, 'poll' | 'poll_state'>, now: Date = new Date()): boolean {
	if (msg.poll_state?.closed) return true;
	const at = msg.poll?.closes_at;
	return !!at && new Date(at).getTime() <= now.getTime();
}

/** Width of an option's bar in whole percent of the voters (0 when nobody voted). */
export function pollPercent(count: number, totalVoters: number): number {
	if (totalVoters <= 0 || count <= 0) return 0;
	return Math.min(100, Math.round((count / totalVoters) * 100));
}

/**
 * The selection a tap on option `index` asks for. A single-choice poll replaces the vote (tapping the chosen option
 * again retracts it); a multiple-choice poll toggles the option. The result is sent as the whole new selection.
 */
export function nextSelection(current: number[], index: number, multiple: boolean): number[] {
	const has = current.includes(index);
	if (!multiple) return has ? [] : [index];
	return (has ? current.filter((i) => i !== index) : [...current, index]).sort((a, b) => a - b);
}

/** Moves a voter to a new selection in per-option voter lists (capped at 100 per option like the server's). */
function moveVoter(voters: string[][], voter: string, options: number[], cap = 100): string[][] {
	return voters.map((list, i) => {
		const without = list.filter((id) => id !== voter);
		if (options.includes(i) && without.length < cap) return [...without, voter];
		return without;
	});
}

/**
 * Applies a `poll_update` to a message. The server's counts win; for a non-anonymous poll the voter lists follow the
 * announced voter. The signed-in user's own votes are never touched here (they come from `poll_me`).
 */
export function applyPollUpdate(msg: Message, u: PollUpdate): Message {
	const prev = pollStateOf(msg);
	let voters = prev.voters;
	if (voters && u.voter_id && u.voter_options) voters = moveVoter(voters, u.voter_id, u.voter_options);
	const next: PollState = { ...prev, counts: u.counts, total_voters: u.total_voters, closed: u.closed || prev.closed, ...(voters ? { voters } : {}) };
	return { ...msg, poll_state: next };
}

/** Applies a `poll_me` (the user's own selection) to a message. */
export function applyPollMe(msg: Message, me: PollMe): Message {
	return { ...msg, poll_state: { ...pollStateOf(msg), my_votes: [...me.my_votes] } };
}

/** Marks a poll closed (the server said so with poll_closed). */
export function markPollClosed(msg: Message): Message {
	return { ...msg, poll_state: { ...pollStateOf(msg), closed: true } };
}

/**
 * Optimistic local effect of my own vote: my selection, the counts and (non-anonymous) my place in the voter lists.
 * The server's poll_update / poll_me replace it.
 */
export function applyLocalVote(msg: Message, myId: string | undefined, selection: number[]): Message {
	const prev = pollStateOf(msg);
	const counts = prev.counts.map((c, i) => c - (prev.my_votes.includes(i) ? 1 : 0) + (selection.includes(i) ? 1 : 0));
	const total = prev.total_voters - (prev.my_votes.length ? 1 : 0) + (selection.length ? 1 : 0);
	const voters = prev.voters && myId ? moveVoter(prev.voters, myId, selection) : prev.voters;
	return { ...msg, poll_state: { ...prev, counts, total_voters: Math.max(0, total), my_votes: selection, ...(voters ? { voters } : {}) } };
}

interface MessagePages {
	pages?: Message[][];
}

/** Applies a function to one message of a chat's cached pages; the same object when the message is not among them. */
export function mapPollMessage<T extends MessagePages>(data: T | undefined, messageId: string, fn: (m: Message) => Message): T | undefined {
	if (!data?.pages?.some((page) => page.some((m) => m.id === messageId))) return data;
	return { ...data, pages: data.pages.map((page) => page.map((m) => (m.id === messageId ? fn(m) : m))) };
}

/** Whether the user may close the poll early: its creator, or a channel admin or owner (role 10 and up). */
export function canClosePoll(msg: Pick<Message, 'sender_id'>, myId: string | undefined, myRole: number | undefined): boolean {
	return !!myId && (msg.sender_id === myId || (myRole ?? 0) >= 10);
}

/** The translation key that explains a poll_error / message_error code to the user. */
export function pollErrorKey(code: string | undefined): string {
	switch (code) {
		case 'poll_closed':
			return 'poll.errors.poll_closed';
		case 'forbidden':
			return 'poll.errors.forbidden';
		case 'not_found':
			return 'poll.errors.not_found';
		case 'poll_unsupported':
			return 'poll.errors.poll_unsupported';
		case 'poll_invalid':
			return 'poll.errors.poll_invalid';
		default:
			return 'poll.errors.failed';
	}
}

/** Sidebar / reply text for a poll: "📊 Poll: question" (the label is translated by the caller). */
export function pollPreview(label: string, text: string | undefined): string {
	const q = parsePoll(text)?.q.replace(/\s+/g, ' ').trim();
	return q ? `📊 ${label}: ${q}` : `📊 ${label}`;
}

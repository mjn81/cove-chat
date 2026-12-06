import type { Channel, Message } from '@/types/api';

/** What a member can pick as the reason of a report (the server accepts exactly these). */
export const REPORT_REASONS = ['spam', 'harassment', 'illegal', 'other'] as const;
export type ReportReason = (typeof REPORT_REASONS)[number];

export const MAX_NOTE_LENGTH = 500;
/** How many messages around the reported one are shared when the reporter agrees (each side). */
export const CONTEXT_EACH_SIDE = 3;
/** The server accepts at most this many context messages in all. */
export const MAX_CONTEXT = 5;
export const MAX_TEXT_LENGTH = 4000;

export interface EvidenceLine {
	text: string;
	sender_id?: string;
	message_id?: string;
	sent_at?: string;
}

/** The decrypted text a reporter chose to share with the moderators. */
export interface ReportEvidence {
	message?: EvidenceLine;
	context?: EvidenceLine[];
}

export interface ReportPerson {
	id: string;
	username: string;
}

/** One report as the moderators' queue lists it (the body of the `reports` API and of `report_update`). */
export interface ReportItem {
	id: string;
	kind: 'message' | 'user';
	reporter: ReportPerson;
	target: ReportPerson;
	channel_id?: string;
	channel_name?: string;
	message_id?: string;
	reason: ReportReason;
	note?: string;
	evidence?: ReportEvidence;
	status: 'open' | 'resolved' | 'dismissed';
	action?: 'dismissed' | 'resolved' | 'message_deleted' | 'warned';
	created_at: string;
	resolved_by?: ReportPerson;
	resolved_at?: string;
}

export interface ReportPage {
	items: ReportItem[];
	next_cursor?: string;
	open_count: number;
}

export type ReportAction = 'dismiss' | 'resolve' | 'delete_message' | 'warn';
export type ReportStatusFilter = 'open' | 'closed';

type DecryptedMessage = Message & { text?: string };

function cap(text: string): string {
	return text.length > MAX_TEXT_LENGTH ? text.slice(0, MAX_TEXT_LENGTH) : text;
}

function lineOf(m: DecryptedMessage): EvidenceLine | null {
	if (m.type !== 'text') return null;
	const text = (m.text ?? '').trim();
	if (!text) return null;
	return { text: cap(text), sender_id: m.sender_id, message_id: m.id, sent_at: m.sent_at };
}

/**
 * The text a reporter shares: the reported message and the readable text messages around it (up to 3 on each side,
 * 5 in all, the nearest ones when there are more), oldest first. Only what this device already decrypted is used. When the
 * reported message itself is not readable text there is nothing to share, so the result is undefined.
 */
export function buildEvidence(messages: DecryptedMessage[], reportedId: string): ReportEvidence | undefined {
	const ordered = [...messages].sort((a, b) => (a.sent_at === b.sent_at ? a.id.localeCompare(b.id) : a.sent_at < b.sent_at ? -1 : 1));
	const at = ordered.findIndex((m) => m.id === reportedId);
	if (at < 0) return undefined;
	const message = lineOf(ordered[at]);
	if (!message) return undefined;
	const near: { line: EvidenceLine; distance: number; index: number }[] = [];
	for (let d = 1; d <= CONTEXT_EACH_SIDE; d++) {
		for (const index of [at - d, at + d]) {
			const m = ordered[index];
			const line = m ? lineOf(m) : null;
			if (line) near.push({ line, distance: d, index });
		}
	}
	// Nearest first (ties favour the newer message), then back into chronological order.
	const chosen = near
		.sort((a, b) => a.distance - b.distance || b.index - a.index)
		.slice(0, MAX_CONTEXT)
		.sort((a, b) => a.index - b.index)
		.map((n) => n.line);
	return { message, ...(chosen.length > 0 ? { context: chosen } : {}) };
}

/** Whether "Report" is offered on a message: not your own, not the Cove account's, not an unsent one. */
export function canReportMessage(msg: Message, myId: string | undefined, channel: Channel): boolean {
	if (!myId || msg.sender_id === myId || msg.pending) return false;
	if (channel.member_system?.[msg.sender_id]) return false;
	return true;
}

/** Whether "Report user" is offered for a profile. */
export function canReportUser(userId: string, myId: string | undefined, isSystem: boolean): boolean {
	return !!myId && userId !== myId && !isSystem;
}

/** The translation key of the toast for a failed report (an error `code` of the API envelope). */
export function reportErrorKey(code: string | undefined): string {
	switch (code) {
		case 'report_duplicate':
			return 'apiErrors.report_duplicate';
		case 'report_rate_limited':
			return 'apiErrors.report_rate_limited';
		case 'report_closed':
			return 'apiErrors.report_closed';
		case 'validation_failed':
			return 'apiErrors.report_invalid';
		default:
			return 'apiErrors.report_failed';
	}
}

/** What a closed report was closed with, as the translation key of its label. */
export function actionLabelKey(action: ReportItem['action']): string {
	return `reports.queue.actions.${action ?? 'resolved'}`;
}

/** Which actions the queue offers for a report: deleting needs a message report; warning needs a person who can be written to. */
export function availableActions(r: ReportItem, canKick: boolean): { deleteMessage: boolean; warn: boolean; kick: boolean; jump: boolean } {
	const message = r.kind === 'message';
	return {
		deleteMessage: message,
		warn: true,
		kick: canKick && !!r.channel_id,
		jump: message && !!r.channel_id && !!r.message_id,
	};
}

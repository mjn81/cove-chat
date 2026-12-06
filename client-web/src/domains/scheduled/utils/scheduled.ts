import type { Channel } from '@/types/api';
import { isSystemChannel } from '@/utils/channel';
import { otherServers } from '@/domains/federation/utils/federation';

/** Mirrors the server's models.MaxScheduledPerUser. */
export const MAX_SCHEDULED_PER_USER = 100;

/** The soonest a message may be scheduled from now. The server needs 60 s; the margin covers the time spent in the dialog. */
export const MIN_LEAD_MS = 90_000;

/** The furthest ahead a message may be scheduled (models.MaxScheduleAhead). */
export const MAX_AHEAD_MS = 365 * 24 * 60 * 60 * 1000;

/** One pending scheduled message as the server lists it (`GET /api/me/scheduled`). Binary fields are base64. */
export interface ScheduledItem {
	id: string;
	channel_id: string;
	type: string;
	ciphertext: string;
	nonce: string;
	compression: string;
	reply_to_id?: string;
	mentions?: string[];
	mention_everyone?: boolean;
	mention_here?: boolean;
	preview?: string;
	send_at: string;
	created_at: string;
	updated_at: string;
}

/** Payload of the `scheduled_update` WebSocket event (sent to the author's devices only). */
export interface ScheduledUpdate {
	action: 'created' | 'updated' | 'deleted' | 'sent' | 'dropped';
	id: string;
	channel_id: string;
	item?: ScheduledItem;
	message_id?: string;
	reason?: string;
}

/** The ready-made times offered in the schedule dialog. */
export type QuickChoiceId = 'hour' | 'tonight' | 'tomorrow';

export interface QuickChoice {
	id: QuickChoiceId;
	at: Date;
}

/** Hour of the "Tonight" choice. */
export const TONIGHT_HOUR = 20;
/** Hour of the "Tomorrow" choice. */
export const TOMORROW_HOUR = 9;

/**
 * The quick choices at a moment: "In 1 hour" (whole minutes), "Tonight 20:00" (left out once it is too close or
 * past) and "Tomorrow 09:00". Local time of the device.
 */
export function quickChoices(now: Date): QuickChoice[] {
	const hour = new Date(now.getTime() + 60 * 60 * 1000);
	hour.setSeconds(0, 0);
	const out: QuickChoice[] = [{ id: 'hour', at: hour }];

	const tonight = new Date(now);
	tonight.setHours(TONIGHT_HOUR, 0, 0, 0);
	if (tonight.getTime() - now.getTime() >= MIN_LEAD_MS) out.push({ id: 'tonight', at: tonight });

	const tomorrow = new Date(now);
	tomorrow.setDate(tomorrow.getDate() + 1);
	tomorrow.setHours(TOMORROW_HOUR, 0, 0, 0);
	out.push({ id: 'tomorrow', at: tomorrow });
	return out;
}

export type ScheduleTimeError = 'too_soon' | 'too_far';

/** Checks a chosen time against the window the server allows; null when it is fine. */
export function validateSendAt(at: Date | undefined, now: Date): ScheduleTimeError | null {
	if (!at || Number.isNaN(at.getTime())) return 'too_soon';
	const delta = at.getTime() - now.getTime();
	if (delta < MIN_LEAD_MS) return 'too_soon';
	if (delta > MAX_AHEAD_MS) return 'too_far';
	return null;
}

/** Soonest first; equal times keep the order they were created in. */
export function sortScheduled<T extends Pick<ScheduledItem, 'send_at' | 'created_at'>>(list: T[]): T[] {
	return [...list].sort((a, b) => Date.parse(a.send_at) - Date.parse(b.send_at) || Date.parse(a.created_at) - Date.parse(b.created_at));
}

/** The pending items of one chat, soonest first. */
export function itemsForChannel(list: ScheduledItem[], channelId: string): ScheduledItem[] {
	return sortScheduled(list.filter((i) => i.channel_id === channelId));
}

/** How many items each chat has pending. */
export function countByChannel(list: ScheduledItem[]): Record<string, number> {
	const out: Record<string, number> = {};
	for (const i of list) out[i.channel_id] = (out[i.channel_id] ?? 0) + 1;
	return out;
}

/** Inserts or replaces an item (by id), keeping the list sorted. */
export function upsertScheduled(list: ScheduledItem[], item: ScheduledItem): ScheduledItem[] {
	return sortScheduled([...list.filter((i) => i.id !== item.id), item]);
}

/**
 * Applies one `scheduled_update` to the pending list. created/updated put the carried item in, deleted/sent/dropped
 * remove the id.
 *
 * @returns a new list, or the same one when nothing changed.
 */
export function applyScheduledEvent(list: ScheduledItem[], ev: Pick<ScheduledUpdate, 'action' | 'id' | 'item'>): ScheduledItem[] {
	switch (ev.action) {
		case 'created':
		case 'updated':
			return ev.item ? upsertScheduled(list, ev.item) : list;
		case 'deleted':
		case 'sent':
		case 'dropped':
			return list.some((i) => i.id === ev.id) ? list.filter((i) => i.id !== ev.id) : list;
		default:
			return list;
	}
}

const DROP_REASONS = ['not_member', 'channel_deleted', 'key_changed', 'federated', 'not_allowed', 'failed'] as const;

/** The translation key telling why a scheduled message was dropped. */
export function dropReasonKey(reason: string | undefined): string {
	return `scheduled.dropped.${(DROP_REASONS as readonly string[]).includes(reason ?? '') ? reason : 'failed'}`;
}

/** The `reason` of a `scheduled_dropped` error body (`details.reason`), if any. */
export function dropReasonOf(data: unknown): string | undefined {
	if (typeof data !== 'object' || data === null) return undefined;
	const details = (data as { details?: unknown }).details;
	if (typeof details !== 'object' || details === null) return undefined;
	const reason = (details as { reason?: unknown }).reason;
	return typeof reason === 'string' ? reason : undefined;
}

/** The translation key explaining a refused scheduling request (an error `code` of the API envelope). */
export function scheduledErrorKey(code: string | undefined, data?: unknown): string {
	switch (code) {
		case 'scheduled_time_invalid':
			return 'apiErrors.scheduled_time_invalid';
		case 'scheduled_limit_reached':
			return 'apiErrors.scheduled_limit_reached';
		case 'scheduled_unsupported':
			return 'apiErrors.scheduled_unsupported';
		case 'scheduled_busy':
			return 'apiErrors.scheduled_busy';
		case 'scheduled_dropped':
			return dropReasonKey(dropReasonOf(data));
		case 'not_found':
			return 'apiErrors.scheduled_not_found';
		default:
			return 'apiErrors.scheduled_failed';
	}
}

/**
 * Whether messages can be scheduled in the chat at all: not when it is shared with another server (the server
 * refuses with `scheduled_unsupported`) and not in the read-only chat with the system account.
 */
export function scheduleAvailable(channel: Channel): boolean {
	return otherServers(channel).length === 0 && !isSystemChannel(channel);
}

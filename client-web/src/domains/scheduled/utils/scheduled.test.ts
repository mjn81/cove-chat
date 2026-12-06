import { describe, expect, it } from 'vitest';
import type { Channel } from '@/types/api';
import {
	MAX_AHEAD_MS,
	MIN_LEAD_MS,
	applyScheduledEvent,
	countByChannel,
	dropReasonKey,
	dropReasonOf,
	itemsForChannel,
	quickChoices,
	scheduleAvailable,
	scheduledErrorKey,
	sortScheduled,
	validateSendAt,
	type ScheduledItem,
} from './scheduled';

const item = (id: string, channel: string, sendAt: string, over: Partial<ScheduledItem> = {}): ScheduledItem => ({
	id,
	channel_id: channel,
	type: 'text',
	ciphertext: 'c',
	nonce: 'n',
	compression: 'none',
	send_at: sendAt,
	created_at: '2030-01-01T00:00:00Z',
	updated_at: '2030-01-01T00:00:00Z',
	...over,
});

/** A local date-time (the choices are computed in the device's time zone). */
const local = (y: number, mo: number, d: number, h: number, mi = 0, s = 0) => new Date(y, mo - 1, d, h, mi, s, 0);
const ids = (list: { id: string }[]) => list.map((i) => i.id);

describe('quickChoices', () => {
	it('offers in one hour, tonight and tomorrow in the morning', () => {
		const now = local(2030, 5, 10, 9, 30, 20);
		const c = quickChoices(now);
		expect(c.map((x) => x.id)).toEqual(['hour', 'tonight', 'tomorrow']);
		expect(c[0].at).toEqual(local(2030, 5, 10, 10, 30));
		expect(c[1].at).toEqual(local(2030, 5, 10, 20, 0));
		expect(c[2].at).toEqual(local(2030, 5, 11, 9, 0));
	});

	it('keeps "tonight" while it is at least 90 seconds away', () => {
		expect(quickChoices(local(2030, 5, 10, 19, 58, 30)).some((c) => c.id === 'tonight')).toBe(true);
		expect(quickChoices(local(2030, 5, 10, 19, 58, 30)).find((c) => c.id === 'tonight')?.at).toEqual(local(2030, 5, 10, 20, 0));
	});

	it('hides "tonight" once 20:00 is closer than the minimum lead or past', () => {
		expect(quickChoices(local(2030, 5, 10, 19, 58, 31)).some((c) => c.id === 'tonight')).toBe(false);
		expect(quickChoices(local(2030, 5, 10, 19, 59)).some((c) => c.id === 'tonight')).toBe(false);
		expect(quickChoices(local(2030, 5, 10, 20, 0)).some((c) => c.id === 'tonight')).toBe(false);
		expect(quickChoices(local(2030, 5, 10, 23, 59)).map((c) => c.id)).toEqual(['hour', 'tomorrow']);
	});

	it('rolls "tomorrow" over month and year ends and always passes validation', () => {
		const now = local(2030, 12, 31, 23, 50);
		const tomorrow = quickChoices(now).find((c) => c.id === 'tomorrow')!;
		expect(tomorrow.at).toEqual(local(2031, 1, 1, 9, 0));
		for (const c of quickChoices(now)) expect(validateSendAt(c.at, now)).toBeNull();
	});

	it('drops the seconds of "in 1 hour"', () => {
		const at = quickChoices(local(2030, 5, 10, 9, 30, 59))[0].at;
		expect(at.getSeconds()).toBe(0);
		expect(at.getMilliseconds()).toBe(0);
	});
});

describe('validateSendAt', () => {
	const now = new Date('2030-05-10T10:00:00Z');
	const plus = (ms: number) => new Date(now.getTime() + ms);

	it('refuses a time that is too close, past or missing', () => {
		expect(validateSendAt(plus(MIN_LEAD_MS - 1), now)).toBe('too_soon');
		expect(validateSendAt(plus(-5000), now)).toBe('too_soon');
		expect(validateSendAt(undefined, now)).toBe('too_soon');
		expect(validateSendAt(new Date('nope'), now)).toBe('too_soon');
	});

	it('accepts the edges of the window', () => {
		expect(validateSendAt(plus(MIN_LEAD_MS), now)).toBeNull();
		expect(validateSendAt(plus(MAX_AHEAD_MS), now)).toBeNull();
	});

	it('refuses more than 365 days ahead', () => {
		expect(validateSendAt(plus(MAX_AHEAD_MS + 1), now)).toBe('too_far');
	});

	it('keeps a margin over the server minimum of 60 seconds', () => {
		expect(MIN_LEAD_MS).toBeGreaterThanOrEqual(90_000);
	});
});

describe('sorting and grouping', () => {
	const a = item('a', 'c1', '2030-05-12T10:00:00Z');
	const b = item('b', 'c2', '2030-05-11T10:00:00Z');
	const c = item('c', 'c1', '2030-05-11T10:00:00Z', { created_at: '2030-01-02T00:00:00Z' });

	it('sorts soonest first and by creation time on a tie, without mutating', () => {
		const list = [a, c, b];
		expect(ids(sortScheduled(list))).toEqual(['b', 'c', 'a']);
		expect(ids(list)).toEqual(['a', 'c', 'b']);
	});

	it('lists one chat soonest first', () => {
		expect(ids(itemsForChannel([a, b, c], 'c1'))).toEqual(['c', 'a']);
		expect(itemsForChannel([a, b, c], 'none')).toEqual([]);
	});

	it('counts per chat', () => {
		expect(countByChannel([a, b, c])).toEqual({ c1: 2, c2: 1 });
		expect(countByChannel([])).toEqual({});
	});
});

describe('applyScheduledEvent', () => {
	const a = item('a', 'c1', '2030-05-12T10:00:00Z');
	const b = item('b', 'c1', '2030-05-13T10:00:00Z');

	it('adds a created item in order and replaces an updated one', () => {
		const earlier = item('n', 'c1', '2030-05-11T10:00:00Z');
		expect(ids(applyScheduledEvent([a, b], { action: 'created', id: 'n', item: earlier }))).toEqual(['n', 'a', 'b']);
		const moved = item('a', 'c1', '2030-05-20T10:00:00Z');
		expect(ids(applyScheduledEvent([a, b], { action: 'updated', id: 'a', item: moved }))).toEqual(['b', 'a']);
	});

	it('does not duplicate an item that a create event repeats', () => {
		expect(applyScheduledEvent([a, b], { action: 'created', id: 'a', item: a })).toHaveLength(2);
	});

	it('removes on deleted, sent and dropped', () => {
		for (const action of ['deleted', 'sent', 'dropped'] as const) {
			expect(ids(applyScheduledEvent([a, b], { action, id: 'a' }))).toEqual(['b']);
		}
	});

	it('returns the same list when nothing changes', () => {
		const list = [a, b];
		expect(applyScheduledEvent(list, { action: 'deleted', id: 'zzz' })).toBe(list);
		expect(applyScheduledEvent(list, { action: 'created', id: 'x' })).toBe(list);
	});
});

describe('messages for refusals and drops', () => {
	it('maps every drop reason to its own key and an unknown one to "failed"', () => {
		for (const r of ['not_member', 'channel_deleted', 'key_changed', 'federated', 'not_allowed', 'failed']) {
			expect(dropReasonKey(r)).toBe(`scheduled.dropped.${r}`);
		}
		expect(dropReasonKey('weird')).toBe('scheduled.dropped.failed');
		expect(dropReasonKey(undefined)).toBe('scheduled.dropped.failed');
	});

	it('reads details.reason from an error body', () => {
		expect(dropReasonOf({ error: 'x', code: 'scheduled_dropped', details: { reason: 'key_changed' } })).toBe('key_changed');
		expect(dropReasonOf({ details: {} })).toBeUndefined();
		expect(dropReasonOf(null)).toBeUndefined();
	});

	it('maps the error codes to translation keys', () => {
		expect(scheduledErrorKey('scheduled_time_invalid')).toBe('apiErrors.scheduled_time_invalid');
		expect(scheduledErrorKey('scheduled_limit_reached')).toBe('apiErrors.scheduled_limit_reached');
		expect(scheduledErrorKey('scheduled_unsupported')).toBe('apiErrors.scheduled_unsupported');
		expect(scheduledErrorKey('scheduled_busy')).toBe('apiErrors.scheduled_busy');
		expect(scheduledErrorKey('not_found')).toBe('apiErrors.scheduled_not_found');
		expect(scheduledErrorKey(undefined)).toBe('apiErrors.scheduled_failed');
		expect(scheduledErrorKey('scheduled_dropped', { details: { reason: 'not_member' } })).toBe('scheduled.dropped.not_member');
	});
});

describe('scheduleAvailable', () => {
	const chat = (over: Partial<Channel> = {}): Channel => ({ id: 'c', name: 'team', members: ['a', 'b', 'c'], user_role: 0, ...over }) as Channel;

	it('is on in an ordinary chat, a direct message and Saved Messages', () => {
		expect(scheduleAvailable(chat())).toBe(true);
		expect(scheduleAvailable(chat({ name: '', members: ['a', 'b'] }))).toBe(true);
		expect(scheduleAvailable(chat({ kind: 'saved', name: '', members: ['a'] }))).toBe(true);
	});

	it('is off in a chat shared with another server and in the system chat', () => {
		expect(scheduleAvailable(chat({ federated_domains: ['other.example'] }))).toBe(false);
		expect(scheduleAvailable(chat({ name: '', members: ['a', 'b'], federated_domain: 'other.example' }))).toBe(false);
		expect(scheduleAvailable(chat({ name: '', members: ['a', 'sys'], member_system: { sys: true } }))).toBe(false);
	});
});

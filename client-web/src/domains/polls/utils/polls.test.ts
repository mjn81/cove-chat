import { describe, expect, it } from 'vitest';

import type { Message } from '@/types/api';
import {
	applyLocalVote,
	applyPollMe,
	applyPollUpdate,
	buildPoll,
	canClosePoll,
	encodePoll,
	isPollClosed,
	mapPollMessage,
	markPollClosed,
	nextSelection,
	parsePoll,
	pollErrorKey,
	pollPercent,
	pollPreview,
	pollStateOf,
} from './polls';

const base = { id: 'm1', channel_id: 'c1', sender_id: 'alice', type: 'poll', ciphertext: '', nonce: '', compression: 'none', sent_at: '' } as const;
const named = (extra: Partial<Message> = {}): Message => ({ ...base, poll: { options: 3, multiple: false, anonymous: false }, ...extra });
const anon = (extra: Partial<Message> = {}): Message => ({ ...base, poll: { options: 3, multiple: true, anonymous: true }, ...extra });

describe('poll body', () => {
	it('round-trips and rejects anything else', () => {
		expect(parsePoll(encodePoll('Lunch?', ['Pizza', 'Sushi']))).toEqual({ q: 'Lunch?', o: ['Pizza', 'Sushi'] });
		for (const bad of [undefined, '', 'text', '[]', '{"q":1,"o":[]}', '{"q":"x","o":[1]}', '{"q":"x"}']) expect(parsePoll(bad)).toBeNull();
	});
});

describe('buildPoll', () => {
	const now = new Date('2030-01-01T00:00:00Z');
	const draft = { question: ' Lunch? ', options: [' Pizza', 'Sushi ', '', 'Pizza'], multiple: true, anonymous: false };

	it('trims, drops blank and repeated options and states the option count', () => {
		const r = buildPoll(draft, now);
		expect(r.ok && parsePoll(r.body)).toEqual({ q: 'Lunch?', o: ['Pizza', 'Sushi'] });
		expect(r.ok && r.settings).toEqual({ options: 2, multiple: true, anonymous: false });
	});

	it('refuses a missing question, fewer than 2 options and more than 10', () => {
		expect(buildPoll({ ...draft, question: '  ' }, now)).toEqual({ ok: false, error: 'question' });
		expect(buildPoll({ ...draft, options: ['a', ' '] }, now)).toEqual({ ok: false, error: 'options' });
		expect(buildPoll({ ...draft, options: Array.from({ length: 11 }, (_, i) => `o${i}`) }, now)).toEqual({ ok: false, error: 'options' });
		expect(buildPoll({ ...draft, options: Array.from({ length: 10 }, (_, i) => `o${i}`) }, now).ok).toBe(true);
	});

	it('takes a close time only in the future and within a year', () => {
		const at = (ms: number) => new Date(now.getTime() + ms);
		expect(buildPoll({ ...draft, closesAt: at(-1000) }, now)).toEqual({ ok: false, error: 'close_time' });
		expect(buildPoll({ ...draft, closesAt: at(400 * 86400000) }, now)).toEqual({ ok: false, error: 'close_time' });
		const r = buildPoll({ ...draft, closesAt: at(3600000) }, now);
		expect(r.ok && r.settings.closes_at).toBe('2030-01-01T01:00:00.000Z');
	});
});

describe('voting', () => {
	it('single choice replaces and a second tap retracts', () => {
		expect(nextSelection([], 1, false)).toEqual([1]);
		expect(nextSelection([1], 2, false)).toEqual([2]);
		expect(nextSelection([2], 2, false)).toEqual([]);
	});
	it('multiple choice toggles and keeps the indexes sorted', () => {
		expect(nextSelection([2], 0, true)).toEqual([0, 2]);
		expect(nextSelection([0, 2], 0, true)).toEqual([2]);
	});
	it('an optimistic vote moves my count and place in the voter lists', () => {
		const m = applyLocalVote(named(), 'me', [1]);
		expect(pollStateOf(m)).toMatchObject({ counts: [0, 1, 0], total_voters: 1, my_votes: [1], voters: [[], ['me'], []] });
		const moved = applyLocalVote(m, 'me', [2]);
		expect(pollStateOf(moved)).toMatchObject({ counts: [0, 0, 1], total_voters: 1, voters: [[], [], ['me']] });
		expect(pollStateOf(applyLocalVote(moved, 'me', []))).toMatchObject({ counts: [0, 0, 0], total_voters: 0, my_votes: [] });
	});
});

describe('events', () => {
	it('a named poll_update follows the announced voter and leaves my votes alone', () => {
		let m = applyPollMe(named(), { channel_id: 'c1', message_id: 'm1', my_votes: [0] });
		m = applyPollUpdate(m, { channel_id: 'c1', message_id: 'm1', counts: [1, 1, 0], total_voters: 2, closed: false, voter_id: 'bob', voter_options: [1] });
		expect(pollStateOf(m)).toMatchObject({ counts: [1, 1, 0], total_voters: 2, my_votes: [0], voters: [[], ['bob'], []] });
		m = applyPollUpdate(m, { channel_id: 'c1', message_id: 'm1', counts: [1, 0, 0], total_voters: 1, closed: false, voter_id: 'bob', voter_options: [] });
		expect(pollStateOf(m).voters).toEqual([[], [], []]);
	});
	it('an anonymous poll never grows a voter list', () => {
		const m = applyPollUpdate(anon(), { channel_id: 'c1', message_id: 'm1', counts: [1, 0, 0], total_voters: 1, closed: false });
		expect(pollStateOf(m).voters).toBeUndefined();
		expect(pollStateOf(m).counts).toEqual([1, 0, 0]);
	});
	it('closing is sticky and shows in isPollClosed', () => {
		const m = applyPollUpdate(named(), { channel_id: 'c1', message_id: 'm1', counts: [0, 0, 0], total_voters: 0, closed: true });
		expect(isPollClosed(m)).toBe(true);
		expect(isPollClosed(markPollClosed(named()))).toBe(true);
		expect(isPollClosed(named())).toBe(false);
	});
	it('a close time that has passed closes the poll on the client too', () => {
		const m = named({ poll: { options: 3, multiple: false, anonymous: false, closes_at: '2030-01-01T00:00:00Z' } });
		expect(isPollClosed(m, new Date('2029-12-31T23:59:59Z'))).toBe(false);
		expect(isPollClosed(m, new Date('2030-01-01T00:00:00Z'))).toBe(true);
	});
	it('mapPollMessage touches only the one message of the pages', () => {
		const other = named({ id: 'm2' });
		const data = { pages: [[named(), other]] };
		const out = mapPollMessage(data, 'm1', markPollClosed)!;
		expect(out.pages[0][0].poll_state?.closed).toBe(true);
		expect(out.pages[0][1]).toBe(other);
		expect(mapPollMessage(data, 'nope', markPollClosed)).toBe(data);
	});
});

describe('helpers', () => {
	it('percent', () => {
		expect(pollPercent(0, 0)).toBe(0);
		expect(pollPercent(1, 3)).toBe(33);
		expect(pollPercent(2, 3)).toBe(67);
		expect(pollPercent(3, 3)).toBe(100);
	});
	it('only the creator or an admin may close', () => {
		expect(canClosePoll({ sender_id: 'a' }, 'a', 0)).toBe(true);
		expect(canClosePoll({ sender_id: 'a' }, 'b', 0)).toBe(false);
		expect(canClosePoll({ sender_id: 'a' }, 'b', 10)).toBe(true);
		expect(canClosePoll({ sender_id: 'a' }, undefined, 20)).toBe(false);
	});
	it('error keys and the sidebar preview', () => {
		expect(pollErrorKey('poll_closed')).toBe('poll.errors.poll_closed');
		expect(pollErrorKey('x')).toBe('poll.errors.failed');
		expect(pollPreview('Poll', encodePoll('Lunch\n today?', ['a', 'b']))).toBe('📊 Poll: Lunch today?');
		expect(pollPreview('Poll', 'garbage')).toBe('📊 Poll');
	});
});

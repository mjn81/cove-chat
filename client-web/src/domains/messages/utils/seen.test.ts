import { describe, expect, it } from 'vitest';
import { computeSeen, noteRead, seenEnabled, MAX_SEEN_MEMBERS } from './seen';
import { useSeenStore } from '@/store/seenStore';

const T0 = Date.UTC(2026, 0, 10, 12, 0, 0);
const at = (min: number) => new Date(T0 + min * 60_000).toISOString();
const m = (id: string, sender: string, min: number, pending?: 'sending' | 'failed') =>
	({ id, sender_id: sender, sent_at: at(min), pending }) as const;

describe('seenEnabled', () => {
	const chat = (n: number, over: object = {}) => ({ members: Array.from({ length: n }, (_, i) => `u${i}`), ...over });

	it('is on for a direct message and for a group up to the limit', () => {
		expect(seenEnabled(chat(2), undefined)).toBe(true);
		expect(seenEnabled(chat(MAX_SEEN_MEMBERS), true)).toBe(true);
	});

	it('is off above the limit, alone, in Saved Messages and in chats shared with other servers', () => {
		expect(seenEnabled(chat(MAX_SEEN_MEMBERS + 1), true)).toBe(false);
		expect(seenEnabled(chat(1), true)).toBe(false);
		expect(seenEnabled(chat(2, { kind: 'saved' }), true)).toBe(false);
		expect(seenEnabled(chat(2, { federated_domain: 'b.example' }), true)).toBe(false);
		expect(seenEnabled(chat(3, { federated_domains: ['b.example'] }), true)).toBe(false);
		expect(seenEnabled(null, true)).toBe(false);
	});

	it('is off for someone who turned read receipts off (they see nobody else either)', () => {
		expect(seenEnabled(chat(2), false)).toBe(false);
	});
});

describe('computeSeen', () => {
	// Newest first.
	const messages = [m('m4', 'alice', 40), m('m3', 'bob', 30), m('m2', 'alice', 20), m('m1', 'alice', 10)];

	it('gives only the own messages an entry', () => {
		const out = computeSeen(messages, 'alice', {});
		expect([...out.keys()].sort()).toEqual(['m1', 'm2', 'm4']);
	});

	it('is "sent" until a member has read past the message', () => {
		const out = computeSeen(messages, 'alice', { bob: at(15) });
		expect(out.get('m1')?.seenBy.map((r) => r.userId)).toEqual(['bob']);
		expect(out.get('m2')?.seenBy).toEqual([]);
		expect(out.get('m4')?.seenBy).toEqual([]);
		expect([...out.values()].some((i) => i.summary)).toBe(true);
	});

	it('counts a read at exactly the send time as seen', () => {
		expect(computeSeen(messages, 'alice', { bob: at(20) }).get('m2')?.seenBy).toHaveLength(1);
	});

	it('puts the "Seen by" line on the newest seen message only, with the earliest reader first', () => {
		const out = computeSeen(messages, 'alice', { bob: at(45), carol: at(25) });
		expect(out.get('m4')?.summary).toBe(true);
		expect(out.get('m4')?.seenBy.map((r) => r.userId)).toEqual(['bob']);
		expect(out.get('m2')?.summary).toBe(false);
		expect(out.get('m2')?.seenBy.map((r) => r.userId)).toEqual(['carol', 'bob']);
	});

	it('ignores the own entry in the read map and pending or failed messages', () => {
		const pending = [m('p', 'alice', 50, 'sending'), ...messages];
		const out = computeSeen(pending, 'alice', { alice: at(99), bob: at(45) });
		expect(out.has('p')).toBe(false);
		expect(out.get('m4')?.seenBy.map((r) => r.userId)).toEqual(['bob']);
	});

	it('ignores unparseable times', () => {
		expect(computeSeen(messages, 'alice', { bob: 'garbage' }).get('m1')?.seenBy).toEqual([]);
	});
});

describe('noteRead and the store', () => {
	it('only moves a read time forward', () => {
		const a = noteRead(undefined, 'bob', at(10));
		expect(noteRead(a, 'bob', at(5))).toBe(a);
		expect(noteRead(a, 'bob', at(20))).toEqual({ bob: at(20) });
		expect(noteRead(a, 'carol', at(1))).toEqual({ bob: at(10), carol: at(1) });
	});

	it('keeps a newer live event when the member list arrives afterwards', () => {
		const s = useSeenStore.getState();
		s.reset();
		s.note('c', 'bob', at(30));
		s.load('c', { bob: at(10), carol: at(5) });
		expect(useSeenStore.getState().reads.c).toEqual({ bob: at(30), carol: at(5) });
		s.reset();
		expect(useSeenStore.getState().reads).toEqual({});
	});
});

import { describe, expect, it } from 'vitest';
import { buildFeedItems } from './feed-items';
import { findFirstUnread, hasUnread, laterIso, makeAnchor } from './unread-divider';
import type { Message } from '@/types/api';

const labels = { today: 'Today', yesterday: 'Yesterday' };
const T0 = Date.UTC(2026, 0, 10, 12, 0, 0);
const at = (min: number) => new Date(T0 + min * 60_000).toISOString();

function msg(id: string, sender: string, min: number): Message {
	return { id, channel_id: 'c', sender_id: sender, type: 'text', ciphertext: '', nonce: '', compression: '', sent_at: at(min) };
}

// Newest first: m5 (bob) ... m1 (bob); alice (me) wrote m3.
const list = [msg('m5', 'bob', 50), msg('m4', 'bob', 40), msg('m3', 'alice', 30), msg('m2', 'bob', 20), msg('m1', 'bob', 10)];

describe('findFirstUnread', () => {
	it('is the oldest message from someone else after the read marker', () => {
		expect(findFirstUnread(list, at(25), 'alice', false)).toEqual({ id: 'm4', settled: true });
		expect(findFirstUnread(list, at(15), 'alice', true)).toEqual({ id: 'm2', settled: true });
	});

	it('never counts the own messages, even when they are the only newer ones', () => {
		const mine = [msg('m3', 'alice', 30), msg('m2', 'bob', 20)];
		expect(findFirstUnread(mine, at(25), 'alice', false)).toEqual({ id: null, settled: true });
	});

	it('skips own messages in the middle of the unread stretch without ending the search', () => {
		expect(findFirstUnread(list, at(5), 'alice', false)).toEqual({ id: 'm1', settled: true });
	});

	it('is not settled while the loaded history is all unread and older pages exist', () => {
		expect(findFirstUnread(list, at(0), 'alice', true)).toEqual({ id: 'm1', settled: false });
		expect(findFirstUnread(list, at(0), 'alice', false)).toEqual({ id: 'm1', settled: true });
	});

	it('finds nothing when everything was read, or the marker is unusable', () => {
		expect(findFirstUnread(list, at(60), 'alice', true)).toEqual({ id: null, settled: true });
		expect(findFirstUnread(list, 'not a date', 'alice', true)).toEqual({ id: null, settled: true });
	});
});

describe('anchors', () => {
	it('is made only for a chat that had unread messages and a read marker', () => {
		expect(makeAnchor({ id: 'c', unread_count: 3, last_read_at: at(1) })).toEqual({ channelId: 'c', lastReadAt: at(1), count: 3 });
		expect(makeAnchor({ id: 'c', unread_count: 0, last_read_at: at(1) })).toBeNull();
		expect(makeAnchor({ id: 'c', unread_count: 3 })).toBeNull();
		expect(makeAnchor(undefined)).toBeNull();
	});

	it('applies to its own chat only', () => {
		const a = { channelId: 'c', lastReadAt: at(1), count: 2 };
		expect(hasUnread(a, 'c')).toBe(true);
		expect(hasUnread(a, 'other')).toBe(false);
		expect(hasUnread(null, 'c')).toBe(false);
	});

	it('laterIso keeps the later time and tolerates a missing one', () => {
		expect(laterIso(at(1), at(2))).toBe(at(2));
		expect(laterIso(at(3), at(2))).toBe(at(3));
		expect(laterIso(undefined, at(2))).toBe(at(2));
		expect(laterIso(at(1), undefined)).toBe(at(1));
		expect(laterIso(undefined, undefined)).toBeUndefined();
	});
});

describe('divider placement in the feed', () => {
	it('sits directly above the first unread message (after it in the newest-first list)', () => {
		const items = buildFeedItems(list, false, labels, false, { beforeId: 'm4', count: 2 });
		const ids = items.map((i) => i.id);
		expect(ids.indexOf('unread-divider')).toBe(ids.indexOf('m4') + 1);
		expect(items.find((i) => i.type === 'unread')).toMatchObject({ count: 2 });
	});

	it('goes between the message and the day heading when the first unread starts a day', () => {
		const nextDay = [msg('b2', 'bob', 24 * 60 + 5), msg('b1', 'bob', 24 * 60)];
		const older = [msg('a1', 'bob', 0)];
		const items = buildFeedItems([...nextDay, ...older], false, labels, false, { beforeId: 'b1', count: 2 });
		const ids = items.map((i) => i.type);
		const i = items.findIndex((x) => x.id === 'b1');
		expect(ids.slice(i, i + 3)).toEqual(['msg', 'unread', 'date']);
	});

	it('breaks a sender block: the first unread message shows its header again', () => {
		const items = buildFeedItems(list, false, labels, false, { beforeId: 'm1', count: 4 });
		expect(items.find((i) => i.type === 'msg' && i.id === 'm1')).toMatchObject({ grouped: false });
		const without = buildFeedItems([msg('x2', 'bob', 2), msg('x1', 'bob', 1)], false, labels, false);
		expect(without.find((i) => i.id === 'x2')).toMatchObject({ grouped: true });
		const withDivider = buildFeedItems([msg('x2', 'bob', 2), msg('x1', 'bob', 1)], false, labels, false, { beforeId: 'x2', count: 1 });
		expect(withDivider.find((i) => i.id === 'x2')).toMatchObject({ grouped: false });
	});

	it('is absent without a divider, or when its message is not loaded', () => {
		expect(buildFeedItems(list, false, labels).some((i) => i.type === 'unread')).toBe(false);
		expect(buildFeedItems(list, false, labels, false, { beforeId: 'nope', count: 1 }).some((i) => i.type === 'unread')).toBe(false);
	});
});

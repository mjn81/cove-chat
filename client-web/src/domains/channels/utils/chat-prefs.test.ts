import { describe, expect, it } from 'vitest';

import type { Channel } from '@/types/api';
import {
	MAX_PINNED_CHATS,
	MUTE_FOREVER,
	applyChannelPrefs,
	applyPinOrder,
	archivedUnread,
	canPin,
	isMuted,
	isMutedForever,
	movePinned,
	muteUntil,
	pinnedChats,
	shouldNotifyForChannel,
} from './chat-prefs';
import { selectVisibleChannels } from './channel-list';

const NOW = Date.parse('2026-06-01T12:00:00Z');
const make = (id: string, over: Partial<Channel> = {}): Channel =>
	({ id, name: id, members: ['a', 'b', 'c'], created_at: '2026-01-01T00:00:00Z', ...over }) as Channel;
const pins = (...ids: string[]) => ids.map((id, i) => make(id, { pinned: true, pin_order: i + 1 }));

describe('mute', () => {
	it('computes the end of each mute choice', () => {
		expect(muteUntil('1h', NOW)).toBe('2026-06-01T13:00:00.000Z');
		expect(muteUntil('8h', NOW)).toBe('2026-06-01T20:00:00.000Z');
		expect(muteUntil('1d', NOW)).toBe('2026-06-02T12:00:00.000Z');
		expect(muteUntil('always', NOW)).toBe(MUTE_FOREVER);
	});

	it('treats an expired or missing mute as unmuted', () => {
		expect(isMuted(make('x'), NOW)).toBe(false);
		expect(isMuted(make('x', { muted_until: null }), NOW)).toBe(false);
		expect(isMuted(make('x', { muted_until: '2026-06-01T11:59:59Z' }), NOW)).toBe(false);
		expect(isMuted(make('x', { muted_until: 'garbage' }), NOW)).toBe(false);
		expect(isMuted(make('x', { muted_until: '2026-06-01T12:00:01Z' }), NOW)).toBe(true);
		expect(isMuted(make('x', { muted_until: MUTE_FOREVER }), NOW)).toBe(true);
		expect(isMutedForever(make('x', { muted_until: MUTE_FOREVER }))).toBe(true);
		expect(isMutedForever(make('x', { muted_until: muteUntil('1d', NOW) }))).toBe(false);
	});

	it('does not notify for a muted chat unless a mention bypasses the mute', () => {
		const muted = make('x', { muted_until: MUTE_FOREVER });
		expect(shouldNotifyForChannel(muted, false, NOW)).toBe(false);
		expect(shouldNotifyForChannel(muted, true, NOW)).toBe(true);
		expect(shouldNotifyForChannel(make('y'), false, NOW)).toBe(true);
		expect(shouldNotifyForChannel(undefined, false, NOW)).toBe(true);
		expect(shouldNotifyForChannel(make('z', { muted_until: '2026-06-01T11:00:00Z' }), false, NOW)).toBe(true);
	});
});

describe('pins', () => {
	it('lists pinned chats in their chosen order', () => {
		const list = [make('c'), ...pins('a', 'b').reverse()];
		expect(pinnedChats(list).map((c) => c.id)).toEqual(['a', 'b']);
	});

	it('caps pins at ten but lets a pinned chat stay pinned', () => {
		const ten = Array.from({ length: MAX_PINNED_CHATS }, (_, i) => `p${i}`);
		const list = [...pins(...ten), make('extra')];
		expect(canPin(list, 'extra')).toBe(false);
		expect(canPin(list, 'p3')).toBe(true);
		expect(canPin([...pins(...ten.slice(1)), make('extra')], 'extra')).toBe(true);
		expect(canPin(list, 'missing')).toBe(false);
		expect(canPin([make('arch', { archived: true })], 'arch')).toBe(false);
	});

	it('moves a pinned chat one step and refuses at the ends', () => {
		const list = [...pins('a', 'b', 'c'), make('d')];
		expect(movePinned(list, 'b', -1)).toEqual(['b', 'a', 'c']);
		expect(movePinned(list, 'b', 1)).toEqual(['a', 'c', 'b']);
		expect(movePinned(list, 'a', -1)).toBeNull();
		expect(movePinned(list, 'c', 1)).toBeNull();
		expect(movePinned(list, 'd', 1)).toBeNull();
	});

	it('rewrites positions from an order', () => {
		const list = applyPinOrder([...pins('a', 'b', 'c'), make('d')], ['c', 'a']);
		expect(list.filter((c) => c.pinned).map((c) => [c.id, c.pin_order])).toEqual([
			['a', 2],
			['b', 3],
			['c', 1],
		]);
		expect(list.find((c) => c.id === 'd')?.pin_order).toBeUndefined();
	});
});

describe('list views', () => {
	const displayName = (c: Channel) => c.name;
	const list = [
		make('old', { last_message_at: '2026-01-01T00:00:00Z' }),
		make('new', { last_message_at: '2026-05-01T00:00:00Z' }),
		make('pin2', { pinned: true, pin_order: 2, last_message_at: '2026-01-02T00:00:00Z' }),
		make('pin1', { pinned: true, pin_order: 1, last_message_at: '2026-01-03T00:00:00Z' }),
		make('arch', { archived: true, last_message_at: '2026-06-01T00:00:00Z', unread_count: 3 }),
		make('archmuted', { archived: true, muted_until: MUTE_FOREVER, unread_count: 5 }),
	];
	const ids = (view?: 'main' | 'archived', query = '') =>
		selectVisibleChannels({ channels: list, tab: 'all', query, displayName, view }).map((c) => c.id);

	it('puts pinned chats first in pin order, then the rest by recency, without archived ones', () => {
		expect(ids()).toEqual(['pin1', 'pin2', 'new', 'old']);
	});

	it('lists archived chats in their own view', () => {
		expect(ids('archived')).toEqual(['arch', 'archmuted']);
	});

	it('still finds archived chats when searching the main list', () => {
		expect(ids('main', 'arch')).toEqual(['arch', 'archmuted']);
	});

	it('counts unread of archived chats that are not muted', () => {
		expect(archivedUnread(list, NOW)).toBe(3);
	});
});

describe('applyChannelPrefs', () => {
	it('changes only the named chat', () => {
		const list = [make('a'), make('b')];
		const next = applyChannelPrefs(list, {
			channel_id: 'b',
			muted_until: MUTE_FOREVER,
			pinned: true,
			pin_order: 1,
			archived: false,
		});
		expect(next[0]).toBe(list[0]);
		expect(next[1]).toMatchObject({ muted_until: MUTE_FOREVER, pinned: true, pin_order: 1, archived: false });
	});

	it('syncs the unread mention count, and keeps it when the event does not carry one', () => {
		const list = [make('a', { unread_mentions: 2 })];
		const base = { channel_id: 'a', muted_until: null, pinned: false, pin_order: 0, archived: false };
		expect(applyChannelPrefs(list, { ...base, unread_mentions: 0 })[0].unread_mentions).toBe(0);
		expect(applyChannelPrefs(list, { ...base, unread_mentions: 5 })[0].unread_mentions).toBe(5);
		expect(applyChannelPrefs(list, base)[0].unread_mentions).toBe(2);
	});

	it('a mention notifies in a muted chat through the reserved hook', () => {
		const muted = make('a', { muted_until: MUTE_FOREVER });
		expect(shouldNotifyForChannel(muted, false, NOW)).toBe(false);
		expect(shouldNotifyForChannel(muted, true, NOW)).toBe(true);
	});
});

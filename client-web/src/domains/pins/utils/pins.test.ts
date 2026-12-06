import { describe, expect, it } from 'vitest';
import type { Channel } from '@/types/api';
import {
	applyPinUpdate,
	canPinIn,
	clampPinIndex,
	nextPinIndex,
	pinErrorKey,
	pinEvents,
	pinPosition,
	pinSnippet,
	removePinOf,
} from './pins';

const group = (over: Partial<Channel> = {}): Channel =>
	({ id: 'c', name: 'team', members: ['a', 'b', 'c'], user_role: 0, ...over }) as Channel;

describe('canPinIn', () => {
	it('lets only admins pin in a channel until members are allowed to', () => {
		expect(canPinIn(group({ user_role: 0 }))).toBe(false);
		expect(canPinIn(group({ user_role: 10 }))).toBe(true);
		expect(canPinIn(group({ user_role: 20 }))).toBe(true);
		expect(canPinIn(group({ user_role: 0, members_can_pin: true }))).toBe(true);
	});

	it('lets both people pin in a direct message and the owner in Saved Messages', () => {
		expect(canPinIn(group({ name: '', members: ['a', 'b'], user_role: 0 }))).toBe(true);
		expect(canPinIn(group({ kind: 'saved', name: '', members: ['a'], user_role: 0 }))).toBe(true);
	});

	it('never allows pins in the chat with the system account (read-only for everyone)', () => {
		expect(canPinIn(group({ name: '', members: ['a', 'sys'], user_role: 0, member_system: { sys: true } }))).toBe(false);
	});

	it('never allows pins in a chat shared with another server, whatever the role', () => {
		expect(canPinIn(group({ user_role: 20, members_can_pin: true, federated_domains: ['other.example'] }))).toBe(false);
		expect(canPinIn(group({ name: '', members: ['a', 'b'], federated_domain: 'other.example' }))).toBe(false);
	});
});

describe('pinned bar cycling', () => {
	it('moves to the next older pin and wraps after the oldest', () => {
		expect(nextPinIndex(0, 3)).toBe(1);
		expect(nextPinIndex(1, 3)).toBe(2);
		expect(nextPinIndex(2, 3)).toBe(0);
		expect(nextPinIndex(0, 1)).toBe(0);
		expect(nextPinIndex(5, 0)).toBe(0);
	});

	it('keeps the shown pin inside the list when pins go away', () => {
		expect(clampPinIndex(4, 3)).toBe(2);
		expect(clampPinIndex(-1, 3)).toBe(0);
		expect(clampPinIndex(2, 0)).toBe(0);
	});

	it('numbers the position from 1 for the "Pinned 2/5" counter', () => {
		expect(pinPosition(0, 5)).toEqual({ current: 1, total: 5 });
		expect(pinPosition(4, 5)).toEqual({ current: 5, total: 5 });
		expect(pinPosition(9, 5)).toEqual({ current: 5, total: 5 });
		expect(pinPosition(0, 0)).toEqual({ current: 0, total: 0 });
	});
});

describe('pin list updates', () => {
	const pin = (id: string) => ({ message_id: id });

	it('puts a new pin on top, ignores one already listed and removes an unpinned one', () => {
		const list = [pin('b'), pin('a')];
		expect(applyPinUpdate(list, { message_id: 'c', pinned: true }, () => pin('c')).map((p) => p.message_id)).toEqual(['c', 'b', 'a']);
		expect(applyPinUpdate(list, { message_id: 'a', pinned: true }, () => pin('a'))).toBe(list);
		expect(applyPinUpdate(list, { message_id: 'b', pinned: false }, () => null).map((p) => p.message_id)).toEqual(['a']);
		expect(applyPinUpdate(list, { message_id: 'z', pinned: false }, () => null)).toBe(list);
		expect(applyPinUpdate(list, { message_id: 'n', pinned: true }, () => null)).toBe(list);
	});

	it('drops the pin of a deleted message', () => {
		const list = [pin('b'), pin('a')];
		expect(removePinOf(list, 'a').map((p) => p.message_id)).toEqual(['b']);
		expect(removePinOf(list, 'x')).toBe(list);
	});
});

describe('pinSnippet', () => {
	it('flattens line breaks and cuts long text', () => {
		expect(pinSnippet({ type: 'text', text: 'one\n\n two   three' })).toBe('one two three');
		const long = pinSnippet({ type: 'text', text: 'x'.repeat(200) }) ?? '';
		expect(long.length).toBe(90);
		expect(long.endsWith('…')).toBe(true);
	});

	it('reads a poll as its question, and falls back to the kind name when the body is unreadable', () => {
		expect(pinSnippet({ type: 'poll', text: '{"q":"Lunch\\nspot?","o":["a","b"]}' })).toBe('📊 Lunch spot?');
		expect(pinSnippet({ type: 'poll', text: 'not json' })).toBeNull();
		expect(pinSnippet({ type: 'poll' })).toBeNull();
	});

	it('has no text for media and empty messages, so the caller names the kind', () => {
		expect(pinSnippet({ type: 'file', text: '{"name":"a.png"}' })).toBeNull();
		expect(pinSnippet({ type: 'text', text: '  ' })).toBeNull();
		expect(pinSnippet({ type: 'text' })).toBeNull();
	});
});

describe('pinErrorKey and pinEvents', () => {
	it('maps the server error codes to messages', () => {
		expect(pinErrorKey('pin_limit_reached')).toBe('chat.pins.limit');
		expect(pinErrorKey('pin_unsupported')).toBe('chat.pins.unsupported');
		expect(pinErrorKey('forbidden')).toBe('chat.pins.forbidden');
		expect(pinErrorKey(undefined)).toBe('chat.pins.failed');
	});

	it('makes one event line per pin, newest first, including fractional seconds', () => {
		const events = pinEvents([
			{ message_id: 'old', pinned_by: 'a', pinned_at: '2026-01-01T10:00:00Z' },
			{ message_id: 'new', pinned_by: 'b', pinned_at: '2026-01-01T10:00:00.5Z' },
		]);
		expect(events.map((e) => [e.messageId, e.actorId])).toEqual([
			['new', 'b'],
			['old', 'a'],
		]);
	});
});

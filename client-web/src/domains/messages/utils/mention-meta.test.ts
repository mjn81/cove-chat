import { describe, expect, it } from 'vitest';

import {
	MAX_MENTIONS,
	canMentionAll,
	extractMentions,
	mentionKindFor,
	mentionMetaFor,
	shouldNotifyMention,
	sortMentionIds,
} from './mention-meta';

const members = [
	{ id: 'u1', username: 'alice' },
	{ id: 'u2', username: 'Bob' },
	{ id: 'me', username: 'me' },
	{ id: 'u4', username: 'سارا' },
];

describe('extractMentions', () => {
	it('maps @username tokens to member ids, case-insensitively and once each', () => {
		const m = extractMentions('hi @ALICE and @bob, @alice again', members, 'me', false);
		expect(m.mentions).toEqual(['u1', 'u2']);
		expect(m.mention_everyone).toBe(false);
		expect(m.mention_here).toBe(false);
	});

	it('ignores yourself, unknown names and e-mail addresses', () => {
		const m = extractMentions('@me @nobody write to alice@example.com', members, 'me', false);
		expect(m.mentions).toEqual([]);
	});

	it('matches usernames in any script', () => {
		expect(extractMentions('سلام @سارا', members, 'me', false).mentions).toEqual(['u4']);
	});

	it('sets everyone / here only when allowed', () => {
		const text = '@everyone and @here';
		expect(extractMentions(text, members, 'me', true)).toMatchObject({ mention_everyone: true, mention_here: true });
		const denied = extractMentions(text, members, 'me', false);
		expect(denied).toMatchObject({ mention_everyone: false, mention_here: false, mentions: [] });
	});

	it('caps the id list', () => {
		const many = Array.from({ length: MAX_MENTIONS + 10 }, (_, i) => ({ id: `id${i}`, username: `user${i}` }));
		const text = many.map((m) => `@${m.username}`).join(' ');
		expect(extractMentions(text, many, 'me', false).mentions).toHaveLength(MAX_MENTIONS);
	});
});

describe('canMentionAll', () => {
	it('lets anyone in a small chat and only admins in a big one', () => {
		expect(canMentionAll(0, 2)).toBe(true);
		expect(canMentionAll(0, 10)).toBe(true);
		expect(canMentionAll(0, 11)).toBe(false);
		expect(canMentionAll(10, 11)).toBe(true);
		expect(canMentionAll(20, 500)).toBe(true);
		expect(canMentionAll(undefined, 11)).toBe(false);
	});
});

describe('mentionMetaFor', () => {
	it('uses the channel member names and the sender role', () => {
		const names = { u1: 'alice', me: 'me', ...Object.fromEntries(Array.from({ length: 12 }, (_, i) => [`x${i}`, `x${i}`])) };
		const ch = { member_names: names, members: Object.keys(names), user_role: 0 };
		expect(mentionMetaFor(ch, 'me', '@alice @everyone')).toEqual({ mentions: ['u1'], mention_everyone: false, mention_here: false });
		expect(mentionMetaFor({ ...ch, user_role: 10 }, 'me', '@everyone').mention_everyone).toBe(true);
	});
});

describe('mentionKindFor', () => {
	it('is direct for a named user, all for everyone / here, and never for the sender', () => {
		expect(mentionKindFor({ sender_id: 'a', mentions: ['me'] }, 'me')).toBe('direct');
		expect(mentionKindFor({ sender_id: 'a', mention_everyone: true }, 'me')).toBe('all');
		expect(mentionKindFor({ sender_id: 'a', mention_here: true, mentions: ['me'] }, 'me')).toBe('direct');
		expect(mentionKindFor({ sender_id: 'me', mentions: ['me'] }, 'me')).toBe('none');
		expect(mentionKindFor({ sender_id: 'a' }, 'me')).toBe('none');
		expect(mentionKindFor({ sender_id: 'a', mentions: ['me'] }, undefined)).toBe('none');
	});
});

describe('shouldNotifyMention', () => {
	it('a direct mention notifies even when muted', () => {
		expect(shouldNotifyMention('direct', true, false)).toBe(true);
	});
	it('@everyone respects the mute unless the setting is on', () => {
		expect(shouldNotifyMention('all', true, false)).toBe(false);
		expect(shouldNotifyMention('all', true, true)).toBe(true);
		expect(shouldNotifyMention('all', false, false)).toBe(true);
	});
	it('a plain message follows the mute', () => {
		expect(shouldNotifyMention('none', true, true)).toBe(false);
		expect(shouldNotifyMention('none', false, false)).toBe(true);
	});
});

describe('sortMentionIds', () => {
	it('orders oldest first and drops duplicates', () => {
		expect(sortMentionIds(['b', 'a', 'b', 'c'])).toEqual(['a', 'b', 'c']);
	});
});

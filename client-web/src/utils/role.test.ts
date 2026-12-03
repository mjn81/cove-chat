import { describe, expect, it } from 'vitest';
import i18n from '@/i18n';
import { ChannelRole, getRoleKey } from './role';

describe('getRoleKey', () => {
	it.each([
		[ChannelRole.OWNER, 'Owner'],
		[ChannelRole.ADMIN, 'Admin'],
		[ChannelRole.MEMBER, 'Member'],
	])('names role %i instead of showing the number', (role, expected) => {
		expect(i18n.getFixedT('en')(getRoleKey(role))).toBe(expected);
	});
});

describe('English member counts', () => {
	it.each(['sidebar.members_count', 'chat.members', 'chat.forward.members', 'channel.invite.preview.members'])(
		'%s is singular for one',
		(key) => {
			const t = i18n.getFixedT('en');
			expect(t(key, { count: 1 })).toBe('1 member');
			expect(t(key, { count: 2 })).toBe('2 members');
		},
	);
});

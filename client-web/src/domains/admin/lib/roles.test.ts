import { describe, expect, it } from 'vitest';
import { assignableRoles, canInstallBots, canManageRole, isOwnerRole, isStaff, knownRole } from './roles';

describe('server roles', () => {
	it('treats owner, admin and moderator as staff', () => {
		for (const r of ['owner', 'admin', 'moderator']) expect(isStaff(r)).toBe(true);
	});

	it('gives members and unknown values no rights', () => {
		for (const r of [undefined, null, '', 'superuser', 'Admin']) {
			expect(isStaff(r)).toBe(false);
			expect(canInstallBots(r)).toBe(false);
			expect(isOwnerRole(r)).toBe(false);
			expect(knownRole(r)).toBeUndefined();
		}
	});

	it('lets only owner and admin install bots', () => {
		expect(canInstallBots('owner')).toBe(true);
		expect(canInstallBots('admin')).toBe(true);
		expect(canInstallBots('moderator')).toBe(false);
	});

	it('knows the owner', () => {
		expect(isOwnerRole('owner')).toBe(true);
		expect(isOwnerRole('admin')).toBe(false);
	});

	it('lets the owner set admin or moderator on anyone but the owner', () => {
		expect(canManageRole('owner', undefined, 'admin')).toBe(true);
		expect(canManageRole('owner', 'admin', 'moderator')).toBe(true);
		expect(canManageRole('owner', 'moderator', undefined)).toBe(true);
		expect(canManageRole('owner', 'owner', 'admin')).toBe(false);
		expect(assignableRoles('owner')).toEqual(['admin', 'moderator']);
	});

	it('lets an admin manage moderators only', () => {
		expect(canManageRole('admin', undefined, 'moderator')).toBe(true);
		expect(canManageRole('admin', 'moderator', undefined)).toBe(true);
		expect(canManageRole('admin', undefined, 'admin')).toBe(false);
		expect(canManageRole('admin', 'admin', undefined)).toBe(false);
		expect(canManageRole('admin', 'admin', 'moderator')).toBe(false);
		expect(canManageRole('admin', 'owner', undefined)).toBe(false);
		expect(assignableRoles('admin')).toEqual(['moderator']);
	});

	it('gives moderators and members no team management', () => {
		expect(canManageRole('moderator', undefined, 'moderator')).toBe(false);
		expect(canManageRole(undefined, undefined, 'moderator')).toBe(false);
		expect(assignableRoles('moderator')).toEqual([]);
	});
});

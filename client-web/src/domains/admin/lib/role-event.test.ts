import { beforeEach, describe, expect, it } from 'vitest';

import { useAuthStore } from '@/store/store';
import type { AuthUser } from '@/types/api';
import { applyServerRoleChanged } from './role-event';

const role = () => useAuthStore.getState().user?.server_role;

describe('applyServerRoleChanged', () => {
	beforeEach(() => {
		useAuthStore.setState({ user: { id: 'me', username: 'me', server_role: 'admin' } as AuthUser });
	});

	it('changes my own role', () => {
		expect(applyServerRoleChanged({ user_id: 'me', server_role: 'moderator' })).toBe(true);
		expect(role()).toBe('moderator');
	});

	it('removes the role when the server sends an empty one', () => {
		applyServerRoleChanged({ user_id: 'me', server_role: '' });
		expect(role()).toBeUndefined();
	});

	it('treats an unknown role as none', () => {
		applyServerRoleChanged({ user_id: 'me', server_role: 'superuser' });
		expect(role()).toBeUndefined();
	});

	it('ignores events about other people and bad payloads', () => {
		expect(applyServerRoleChanged({ user_id: 'other', server_role: 'owner' })).toBe(false);
		expect(applyServerRoleChanged(null)).toBe(false);
		expect(role()).toBe('admin');
	});
});

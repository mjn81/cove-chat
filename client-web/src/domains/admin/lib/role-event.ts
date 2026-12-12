import { useAuthStore } from '@/store/store';
import { knownRole } from './roles';

/**
 * Applies a `server_role_changed` event: when it is about the signed-in account, its staff role changes in the auth
 * store ('' or an unknown value means no role). Returns true when the store changed.
 */
export function applyServerRoleChanged(payload: unknown): boolean {
	const { user_id, server_role } = (payload ?? {}) as { user_id?: string; server_role?: string };
	const me = useAuthStore.getState().user;
	if (!me || !user_id || user_id !== me.id) return false;
	useAuthStore.setState({ user: { ...me, server_role: knownRole(server_role) } });
	return true;
}

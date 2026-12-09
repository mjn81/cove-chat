import type { Location } from 'react-router-dom';

/**
 * Where to go once signed in. RequireAuth sends a signed-out visitor to /login and remembers the page in
 * `location.state.from`; an invite link (/join/<code>) is the one such page worth returning to, because the invite is
 * the whole reason for the visit. Everything else lands on the app root.
 */
export function postAuthTarget(state: unknown): string {
	const from = (state as { from?: Partial<Location> } | null | undefined)?.from;
	const path = typeof from?.pathname === 'string' ? from.pathname : '';
	return /^\/join\/[^/]+\/?$/.test(path) ? path : '/';
}

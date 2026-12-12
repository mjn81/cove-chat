/**
 * Server staff roles, high to low: owner, admin, moderator, member (no role).
 *
 * This only decides what the UI shows; the server re-checks the role on every request. Anything that is not a known
 * role (a newer server, a missing value) counts as no staff rights.
 */
export type ServerRole = 'owner' | 'admin' | 'moderator';

/** A role as the server sends it: empty or unknown for members. */
type MaybeRole = string | null | undefined;

/** The three staff roles, highest first. */
export const STAFF_ROLES: readonly ServerRole[] = ['owner', 'admin', 'moderator'];

/** Returns the role if it is a known staff role, else undefined. */
export function knownRole(role: MaybeRole): ServerRole | undefined {
	return STAFF_ROLES.find((r) => r === role);
}

/** Owner, admin or moderator: may open the admin panel (moderation, reports, invites, packs, audit, read-only lists). */
export const isStaff = (role: MaybeRole): boolean => knownRole(role) !== undefined;

/** Only the server owner. */
export const isOwnerRole = (role: MaybeRole): boolean => role === 'owner';

/** Owner or admin: may install, update, configure and remove bots (marketplace and uploaded) and change bot settings. */
export const canInstallBots = (role: MaybeRole): boolean => role === 'owner' || role === 'admin';

/** May the viewer set or remove this role on a person who currently has `target`? Owner is fixed; admins only manage moderators. */
export function canManageRole(viewer: MaybeRole, target: MaybeRole, next?: ServerRole): boolean {
	const t = knownRole(target);
	if (t === 'owner' || next === 'owner') return false;
	if (viewer === 'owner') return true;
	if (viewer === 'admin') return (t === undefined || t === 'moderator') && (next === undefined || next === 'moderator');
	return false;
}

/** The roles the viewer may give (besides removing the role). */
export function assignableRoles(viewer: MaybeRole): ServerRole[] {
	if (viewer === 'owner') return ['admin', 'moderator'];
	if (viewer === 'admin') return ['moderator'];
	return [];
}

/** The settings group of bot settings; moderators cannot change it. */
export const BOT_SETTINGS_PREFIX = 'bots.';

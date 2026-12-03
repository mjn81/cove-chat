export const ChannelRole = {
	MEMBER: 0,
	ADMIN: 10,
	OWNER: 20,
} as const;

export type ChannelRoleValue = typeof ChannelRole[keyof typeof ChannelRole];

/**
 * Checks if a role level is at least Admin (10).
 */
export function isAdmin(role: number): boolean {
	return role >= ChannelRole.ADMIN;
}

/**
 * Checks if a role level is Owner (20).
 */
export function isOwner(role: number): boolean {
	return role >= ChannelRole.OWNER;
}

/**
 * Translation key naming a role level.
 */
export function getRoleKey(role: number) {
	if (isOwner(role)) return 'channel.info.role_owner';
	if (isAdmin(role)) return 'channel.info.role_admin';
	return 'channel.info.role_member';
}

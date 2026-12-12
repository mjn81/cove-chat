package com.cove.chat.data.model

/**
 * Server staff roles, high to low: owner, admin, moderator, member (empty). Pure UI gating; the server checks the
 * role again on every request. A role this app does not know counts as a plain member (no staff rights).
 */
object ServerRoles {
    const val OWNER = "owner"
    const val ADMIN = "admin"
    const val MODERATOR = "moderator"
    const val MEMBER = ""

    /** The known role of [role], or [MEMBER] for null, blank and unknown values. */
    fun normalize(role: String?): String = when (role) {
        OWNER, ADMIN, MODERATOR -> role
        else -> MEMBER
    }

    /** Owner, admin and moderator see the server admin panel. */
    fun isStaff(role: String?): Boolean = normalize(role) != MEMBER

    /** Only owner and admin install, update, configure and remove bots. */
    fun canInstallBots(role: String?): Boolean = normalize(role).let { it == OWNER || it == ADMIN }

    /**
     * Whether [actor] may turn [target] (their current role) into [newRole] (`admin`, `moderator`, or empty to remove
     * them from the team). The owner role itself only moves through ownership transfer, never through this.
     * Owner: any change to an admin, moderator or member. Admin: only member -> moderator and moderator -> member.
     * Moderators and members: never.
     */
    fun canChangeRole(actor: String?, target: String?, newRole: String?): Boolean {
        val from = normalize(target)
        val to = normalize(newRole)
        if (target.orEmpty() != from || newRole.orEmpty() != to) return false // unknown values are refused
        if (from == OWNER || to == OWNER || from == to) return false
        return when (normalize(actor)) {
            OWNER -> true
            ADMIN -> (from == MEMBER && to == MODERATOR) || (from == MODERATOR && to == MEMBER)
            else -> false
        }
    }

    /** Whether [actor] may add someone as a team member at all (the add-by-username form). */
    fun canManageTeam(actor: String?): Boolean = normalize(actor).let { it == OWNER || it == ADMIN }
}

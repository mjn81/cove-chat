package com.cove.chat.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ServerRolesTest {
    @Test fun staffRolesAreOwnerAdminModerator() {
        assertTrue(ServerRoles.isStaff("owner"))
        assertTrue(ServerRoles.isStaff("admin"))
        assertTrue(ServerRoles.isStaff("moderator"))
    }

    @Test fun membersAndUnknownValuesHaveNoStaffRights() {
        for (r in listOf(null, "", " ", "member", "superadmin", "Admin", "OWNER", "root")) {
            assertFalse("isStaff($r)", ServerRoles.isStaff(r))
            assertFalse("canInstallBots($r)", ServerRoles.canInstallBots(r))
            assertFalse("canManageTeam($r)", ServerRoles.canManageTeam(r))
            assertEquals("", ServerRoles.normalize(r))
        }
    }

    @Test fun onlyOwnerAndAdminInstallBots() {
        assertTrue(ServerRoles.canInstallBots("owner"))
        assertTrue(ServerRoles.canInstallBots("admin"))
        assertFalse(ServerRoles.canInstallBots("moderator"))
    }

    @Test fun ownerChangesAdminsAndModerators() {
        assertTrue(ServerRoles.canChangeRole("owner", "", "admin"))
        assertTrue(ServerRoles.canChangeRole("owner", "", "moderator"))
        assertTrue(ServerRoles.canChangeRole("owner", "admin", "moderator"))
        assertTrue(ServerRoles.canChangeRole("owner", "moderator", "admin"))
        assertTrue(ServerRoles.canChangeRole("owner", "admin", ""))
        assertTrue(ServerRoles.canChangeRole("owner", "moderator", ""))
    }

    @Test fun nobodyChangesTheOwnerOrGrantsOwnerHere() {
        for (actor in listOf("owner", "admin", "moderator", "")) {
            assertFalse(ServerRoles.canChangeRole(actor, "owner", "admin"))
            assertFalse(ServerRoles.canChangeRole(actor, "owner", ""))
            assertFalse(ServerRoles.canChangeRole(actor, "admin", "owner"))
            assertFalse(ServerRoles.canChangeRole(actor, "", "owner"))
        }
    }

    @Test fun adminOnlyHandlesModerators() {
        assertTrue(ServerRoles.canChangeRole("admin", "", "moderator"))
        assertTrue(ServerRoles.canChangeRole("admin", "moderator", ""))
        assertFalse(ServerRoles.canChangeRole("admin", "", "admin"))
        assertFalse(ServerRoles.canChangeRole("admin", "moderator", "admin"))
        assertFalse(ServerRoles.canChangeRole("admin", "admin", ""))
        assertFalse(ServerRoles.canChangeRole("admin", "admin", "moderator"))
    }

    @Test fun moderatorsAndMembersCannotChangeRoles() {
        for (actor in listOf("moderator", "", null, "wizard")) {
            assertFalse(ServerRoles.canChangeRole(actor, "", "moderator"))
            assertFalse(ServerRoles.canChangeRole(actor, "moderator", ""))
            assertFalse(ServerRoles.canChangeRole(actor, "admin", ""))
        }
    }

    @Test fun unchangedAndUnknownRolesAreRefused() {
        assertFalse(ServerRoles.canChangeRole("owner", "admin", "admin"))
        assertFalse(ServerRoles.canChangeRole("owner", "", ""))
        assertFalse(ServerRoles.canChangeRole("owner", "wizard", "admin"))
        assertFalse(ServerRoles.canChangeRole("owner", "", "wizard"))
    }
}

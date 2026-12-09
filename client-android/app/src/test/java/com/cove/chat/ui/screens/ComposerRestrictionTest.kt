package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Port of the web `composer-restriction.test.ts`: a system chat wins over a block, ordinary chats are unrestricted. */
class ComposerRestrictionTest {
    @Test fun systemChatIsReadOnly() = assertEquals(ComposerRestriction.System, ComposerRestriction.of(true, false))
    @Test fun systemWinsOverBlocked() = assertEquals(ComposerRestriction.System, ComposerRestriction.of(true, true))
    @Test fun blockedPeerIsReadOnly() = assertEquals(ComposerRestriction.Blocked, ComposerRestriction.of(false, true))
    @Test fun otherwiseNull() = assertNull(ComposerRestriction.of(false, false))
}

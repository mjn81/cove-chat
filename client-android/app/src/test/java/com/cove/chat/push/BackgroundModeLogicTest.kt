package com.cove.chat.push

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BackgroundModeLogicTest {
    private fun inputs(
        signedIn: Boolean = true,
        enabled: Boolean = true,
        choice: String = BackgroundChoice.AUTO,
        serverPush: Boolean = true,
        distributorReady: Boolean = true,
        endpointRejected: Boolean = false,
        registered: Boolean = false,
    ) = BackgroundInputs(signedIn, enabled, choice, serverPush, distributorReady, endpointRejected, registered)

    private fun plan(i: BackgroundInputs) = BackgroundModeLogic.plan(i)

    @Test fun signedOutRunsNothing() {
        val p = plan(inputs(signedIn = false, registered = true))
        assertFalse(p.runService); assertFalse(p.usePush)
    }

    @Test fun switchOffRunsNothing() {
        val p = plan(inputs(enabled = false))
        assertFalse(p.runService); assertFalse(p.usePush)
    }

    @Test fun automaticPrefersPushAndKeepsTheServiceUntilRegistered() {
        val before = plan(inputs())
        assertTrue(before.usePush); assertTrue(before.runService); assertFalse(before.pushOnly)
        val after = plan(inputs(registered = true))
        assertTrue(after.usePush); assertFalse(after.runService); assertTrue(after.pushOnly)
    }

    @Test fun persistentChoiceNeverUsesPush() {
        val p = plan(inputs(choice = BackgroundChoice.PERSISTENT, registered = true))
        assertTrue(p.runService); assertFalse(p.usePush)
    }

    @Test fun fallsBackWithoutServerSupport() {
        val p = plan(inputs(serverPush = false, registered = true))
        assertTrue(p.runService); assertFalse(p.usePush)
    }

    @Test fun fallsBackWithoutADistributor() {
        val p = plan(inputs(distributorReady = false))
        assertTrue(p.runService); assertFalse(p.usePush)
    }

    @Test fun fallsBackWhenTheServerRefusedTheEndpoint() {
        val p = plan(inputs(endpointRejected = true, registered = true))
        assertTrue(p.runService); assertFalse(p.usePush)
    }

    @Test fun explicitUnifiedPushStillFallsBackWhenItCannotWork() {
        val p = plan(inputs(choice = BackgroundChoice.UNIFIED_PUSH, distributorReady = false))
        assertTrue(p.runService); assertFalse(p.usePush)
        assertTrue(plan(inputs(choice = BackgroundChoice.UNIFIED_PUSH, registered = true)).pushOnly)
    }

    @Test fun unknownChoiceReadsAsAutomatic() {
        assertEquals(BackgroundChoice.AUTO, BackgroundChoice.normalize("bogus"))
        assertEquals(BackgroundChoice.AUTO, BackgroundChoice.normalize(null))
        assertEquals(BackgroundChoice.PERSISTENT, BackgroundChoice.normalize("persistent"))
        assertTrue(plan(inputs(choice = "bogus", registered = true)).pushOnly)
    }
}

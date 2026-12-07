package com.cove.chat.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SearchNavLogicTest {
    @Test fun upGoesOlderAndDownGoesNewerAndBothStopAtTheEnds() {
        assertEquals(1, SearchNavLogic.older(0, 12))
        assertEquals(11, SearchNavLogic.older(11, 12))
        assertEquals(4, SearchNavLogic.newer(5, 12))
        assertEquals(0, SearchNavLogic.newer(0, 12))
    }

    @Test fun emptyResultsStayAtZero() {
        assertEquals(0, SearchNavLogic.older(0, 0))
        assertEquals(0, SearchNavLogic.newer(3, 0))
        assertFalse(SearchNavLogic.canGoOlder(0, 0))
        assertFalse(SearchNavLogic.canGoNewer(0, 0))
    }

    @Test fun arrowsAreDisabledAtTheEnds() {
        assertTrue(SearchNavLogic.canGoOlder(0, 3))
        assertFalse(SearchNavLogic.canGoNewer(0, 3))
        assertTrue(SearchNavLogic.canGoNewer(2, 3))
        assertFalse(SearchNavLogic.canGoOlder(2, 3))
        // A position past the end (results shrank after a new query) counts as the oldest hit.
        assertFalse(SearchNavLogic.canGoOlder(9, 3))
    }

    @Test fun labelIsOneBased() {
        assertEquals("1 of 12", SearchNavLogic.label(0, 12))
        assertEquals("3 of 12", SearchNavLogic.label(2, 12))
        assertEquals("12 of 12", SearchNavLogic.label(50, 12))
    }

    @Test fun statusPicksTheRightState() {
        assertEquals(SearchNavLogic.Status.Idle, SearchNavLogic.Status.valueOf(SearchNavLogic.status(false, 0, true).name))
        assertEquals(SearchNavLogic.Status.Searching, SearchNavLogic.status(true, 0, true))
        assertEquals(SearchNavLogic.Status.Empty, SearchNavLogic.status(true, 0, false))
        // Hits show at once while the scan is still going.
        assertEquals(SearchNavLogic.Status.Results, SearchNavLogic.status(true, 4, true))
    }

    @Test fun positionFollowsTheMessageNotTheIndex() {
        assertEquals(2, SearchNavLogic.indexOfOrZero(listOf("a", "b", "c"), "c"))
        assertEquals(0, SearchNavLogic.indexOfOrZero(listOf("a", "b", "c"), "gone"))
        assertEquals(0, SearchNavLogic.indexOfOrZero(listOf("a"), null))
    }
}

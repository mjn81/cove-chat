package com.cove.chat.data.model

import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.adm
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ReportQueueLogicTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private val json = Json { ignoreUnknownKeys = true; isLenient = true }

    @Test fun parsesAQueuePage() {
        val page = json.decodeFromString<ReportPage>(
            """{"items":[{"id":"r1","kind":"message","reporter":{"id":"u1","username":"ann"},"target":{"id":"u2","username":"bob"},
            "channel_id":"c1","channel_name":"team","message_id":"m1","reason":"spam","status":"open",
            "evidence":{"message":{"text":"buy now"},"context":[{"text":"hi"}]},"created_at":"2026-12-06T10:00:00Z","extra":1}],
            "next_cursor":"abc","open_count":3}"""
        )
        assertEquals(3, page.openCount)
        assertEquals("abc", page.nextCursor)
        val r = page.items.single()
        assertEquals("bob", r.target.username)
        assertEquals("buy now", r.evidence?.message?.text)
        assertTrue(ReportQueueLogic.canDeleteMessage(r))
    }

    @Test fun userReportsCannotDeleteAMessage() {
        assertFalse(ReportQueueLogic.canDeleteMessage(ReportItem(id = "r", kind = "user")))
    }

    @Test fun closedReportLabelFallsBackToResolved() {
        assertEquals("reports.queue.actions.warned", ReportQueueLogic.actionLabelPath("warned"))
        assertEquals("reports.queue.actions.resolved", ReportQueueLogic.actionLabelPath(null))
    }

    @Test fun warnNoteIsTrimmedCutAndOptional() {
        assertNull(ReportQueueLogic.warnNote("   "))
        assertEquals("be kind", ReportQueueLogic.warnNote("  be kind "))
        assertEquals(ReportQueueLogic.WARN_NOTE_MAX, ReportQueueLogic.warnNote("x".repeat(500))?.length)
    }

    @Test fun queueCopyIsTranslated() {
        assertEquals("Open", adm("reports.queue.open"))
        assertEquals("Reported by ann", adm("reports.queue.reported_by", "name" to "ann"))
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            AppLanguage.code = lang
            assertTrue("$lang tab label", adm("admin.tabs.reports") != "Reports")
            assertTrue("$lang resolve", adm("reports.queue.resolve") != "Mark resolved")
        }
    }
}

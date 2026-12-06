package com.cove.chat.data.model

import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Translations
import kotlinx.serialization.json.Json
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ReportLogicTest {
    @After fun resetLanguage() {
        AppLanguage.code = "en"
    }

    private val json = Json { ignoreUnknownKeys = true; isLenient = true; encodeDefaults = false }

    private fun channel(system: Map<String, Boolean> = emptyMap(), federatedDomains: List<String> = emptyList()) =
        Channel(id = "c1", name = "team", members = listOf("me", "a", "b"), memberSystem = system, federatedDomains = federatedDomains)

    private fun msg(id: String, sender: String = "a", type: String = "text") =
        Message(id = id, channelId = "c1", senderId = sender, type = type, ciphertext = "", nonce = "", sentAt = "2026-12-06T10:00:0${id.last()}Z")

    /** Messages m1..mN, newest first like the API; the "text" of mK is "text K". */
    private fun history(n: Int) = (n downTo 1).map { msg("m$it") }
    private val textOf: (Message) -> String? = { m -> if (m.type == "text") "text ${m.id.drop(1)}" else null }

    @Test fun reasonsAreTheServersFourInOrder() {
        assertEquals(listOf("spam", "harassment", "illegal", "other"), ReportLogic.REASONS.map { it.code })
        assertEquals(listOf("Spam", "Harassment", "Illegal content", "Other"), ReportLogic.REASONS.map { it.label })
        assertEquals("spam", ReportLogic.DEFAULT_REASON)
        assertTrue(ReportLogic.isValidReason("illegal"))
        assertFalse(ReportLogic.isValidReason("rude"))
    }

    @Test fun reportEntryIsHiddenOnOwnAndSystemMessages() {
        assertTrue(ReportLogic.canReportMessage(msg("m1", sender = "a"), "me", channel()))
        assertFalse(ReportLogic.canReportMessage(msg("m1", sender = "me"), "me", channel()))
        assertFalse(ReportLogic.canReportMessage(msg("m1", sender = "cove"), "me", channel(system = mapOf("cove" to true))))
        assertTrue(ReportLogic.canReportMessage(msg("m1", sender = "a"), "me", null))
    }

    @Test fun reportUserIsHiddenForYourselfAndTheSystemAccount() {
        assertTrue(ReportLogic.canReportUser("a", "me", isSystem = false))
        assertFalse(ReportLogic.canReportUser("me", "me", isSystem = false))
        assertFalse(ReportLogic.canReportUser("cove", "me", isSystem = true))
    }

    @Test fun sharedChatsGetTheStaysOnThisServerNote() {
        assertFalse(ReportLogic.showFederatedNote(channel()))
        assertFalse(ReportLogic.showFederatedNote(null))
        assertTrue(ReportLogic.showFederatedNote(channel(federatedDomains = listOf("other.example"))))
    }

    @Test fun evidenceTakesThreeOnEachSideOldestFirstAndCapsAtFive() {
        // m10 (newest) .. m1; report m5: before m2..m4, after m6..m8 = 6 candidates, the farthest (m2) is dropped.
        val e = ReportLogic.buildEvidence(history(10), "m5", textOf)!!
        assertEquals("text 5", e.message!!.text)
        assertEquals("m5", e.message!!.messageId)
        assertEquals(listOf("m3", "m4", "m6", "m7", "m8"), e.context!!.map { it.messageId })
        assertEquals(listOf("text 3", "text 4", "text 6", "text 7", "text 8"), e.context!!.map { it.text })
        assertEquals("a", e.context!!.first().senderId)
    }

    @Test fun evidenceSkipsNonTextAndUnreadableMessages() {
        val list = listOf(msg("m5"), msg("m4", type = "file"), msg("m3"), msg("m2"), msg("m1"))
        val e = ReportLogic.buildEvidence(list, "m3", { m -> if (m.id == "m2" || m.id == "m1") null else textOf(m) })!!
        assertEquals(listOf("m5"), e.context!!.map { it.messageId })
        // Only the message itself and nothing else readable: no context at all.
        val alone = ReportLogic.buildEvidence(listOf(msg("m2", type = "file"), msg("m1")), "m1", textOf)!!
        assertNull(alone.context)
    }

    @Test fun evidenceAtTheEdgesAndWithNothingToShare() {
        val newest = ReportLogic.buildEvidence(history(5), "m5", textOf)!!
        assertEquals(listOf("m2", "m3", "m4"), newest.context!!.map { it.messageId })
        val oldest = ReportLogic.buildEvidence(history(5), "m1", textOf)!!
        assertEquals(listOf("m2", "m3", "m4"), oldest.context!!.map { it.messageId })
        assertNull(ReportLogic.buildEvidence(history(5), "missing", textOf))
        assertNull(ReportLogic.buildEvidence(listOf(msg("m1", type = "file")), "m1", textOf))
        assertNull(ReportLogic.buildEvidence(listOf(msg("m1")), "m1", { "   " }))
    }

    @Test fun textsAreTrimmedAndCappedAtFourThousandCharacters() {
        val long = "x".repeat(5000)
        val e = ReportLogic.buildEvidence(listOf(msg("m2"), msg("m1")), "m1", { m -> if (m.id == "m1") "  $long  " else "  hi  " })!!
        assertEquals(ReportLogic.TEXT_MAX, e.message!!.text.length)
        assertEquals("hi", e.context!!.single().text)
        // An emoji at the cut is not split in half.
        val emoji = "😀".repeat(4001)
        val cut = ReportLogic.clean(emoji, 4000)
        assertEquals(4000, cut.codePointCount(0, cut.length))
    }

    @Test fun noteIsTrimmedCappedAndOptional() {
        assertNull(ReportLogic.cleanNote("   "))
        assertEquals("rude", ReportLogic.cleanNote("  rude "))
        assertEquals(500, ReportLogic.cleanNote("a".repeat(600))!!.length)
    }

    @Test fun messageBodyMatchesTheServerShape() {
        val ev = ReportLogic.buildEvidence(history(3), "m2", textOf)
        val body = json.encodeToString(ReportRequest.serializer(), ReportLogic.messageRequest("c1", "m2", "spam", "", ev))
        val obj = json.parseToJsonElement(body) as kotlinx.serialization.json.JsonObject
        assertEquals("message", (obj["kind"] as kotlinx.serialization.json.JsonPrimitive).content)
        assertEquals("c1", (obj["channel_id"] as kotlinx.serialization.json.JsonPrimitive).content)
        assertEquals("m2", (obj["message_id"] as kotlinx.serialization.json.JsonPrimitive).content)
        assertEquals("spam", (obj["reason"] as kotlinx.serialization.json.JsonPrimitive).content)
        assertFalse(obj.containsKey("note"))
        assertFalse(obj.containsKey("user_id"))
        val evidence = obj["evidence"] as kotlinx.serialization.json.JsonObject
        assertNotNull(evidence["message"])
        assertEquals(2, (evidence["context"] as kotlinx.serialization.json.JsonArray).size)
        assertTrue(body.contains("\"sent_at\""))
    }

    @Test fun messageBodyWithoutSharingHasNoEvidence() {
        val body = json.encodeToString(ReportRequest.serializer(), ReportLogic.messageRequest("c1", "m2", "other", " why ", null))
        assertFalse(body.contains("evidence"))
        assertTrue(body.contains("\"note\":\"why\""))
    }

    @Test fun userBodyNamesThePersonAndOptionallyTheChat() {
        val body = json.encodeToString(ReportRequest.serializer(), ReportLogic.userRequest("u1", "c1", "harassment", ""))
        assertEquals("""{"kind":"user","channel_id":"c1","user_id":"u1","reason":"harassment"}""", body)
        val noChat = json.encodeToString(ReportRequest.serializer(), ReportLogic.userRequest("u1", null, "illegal", "x"))
        assertEquals("""{"kind":"user","user_id":"u1","reason":"illegal","note":"x"}""", noChat)
    }

    @Test fun answerParses() {
        val r = json.decodeFromString<ReportResult>("""{"status":"ok","id":"r1"}""")
        assertEquals("r1", r.id)
    }

    @Test fun errorsMapToToasts() {
        assertEquals("You already reported this.", ReportLogic.errorText(409, "report_duplicate", "x"))
        assertEquals("You already reported this.", ReportLogic.errorText(409, null, null))
        assertEquals("You are sending too many reports. Try again later.", ReportLogic.errorText(429, "report_rate_limited", "x"))
        assertEquals("You can't report yourself.", ReportLogic.errorText(400, "validation_failed", "You can't report yourself."))
        assertEquals("Message not found.", ReportLogic.errorText(404, null, "Message not found."))
        assertEquals("Couldn't send the report.", ReportLogic.errorText(500, null, ""))
        assertEquals("Couldn't send the report.", ReportLogic.errorText(0, null, null))
    }

    @Test fun everyLanguageTranslatesTheReportStrings() {
        val keys = listOf(
            "Report", "Report user", "Report message", "Why are you reporting this?", "Spam", "Harassment", "Illegal content", "Other",
            "Add a note (optional)", "Include the message text and the messages around it", "Send report", "Report sent",
            "Reports stay on this server; the other server will not see them.", "You already reported this.",
            "You are sending too many reports. Try again later.", "Couldn't send the report."
        )
        for (lang in listOf("fa", "ar", "ru", "tr")) {
            val table = Translations.table(lang)!!
            keys.forEach { assertTrue("$lang is missing $it", table.containsKey(it)) }
            assertTrue("$lang lacks the evidence helper text", table.keys.any { it.startsWith("The server cannot read end-to-end encrypted messages.") })
        }
    }

    @Test fun serverErrorKeysAreKnownToTheClient() {
        val keys = listOf("report_invalid", "report_self", "report_duplicate", "report_rate_limited", "report_failed", "invalid_slow_mode", "slow_mode_federated", "slow_mode_group_only")
        for (k in keys) assertTrue("ApiErrors lacks $k", com.cove.chat.data.remote.ApiErrors.en.containsKey(k))
        AppLanguage.code = "tr"
        assertEquals("Bunu zaten bildirdiniz.", com.cove.chat.data.remote.ApiErrors.localize("apiErrors.report_duplicate", AppLanguage::translate))
    }
}

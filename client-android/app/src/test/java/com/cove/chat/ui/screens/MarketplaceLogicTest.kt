package com.cove.chat.ui.screens

import com.cove.chat.data.model.MarketField
import com.cove.chat.data.model.MarketItem
import com.cove.chat.data.model.MarketOption
import com.cove.chat.data.model.MarketTranslation
import kotlinx.serialization.json.JsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class MarketplaceLogicTest {
    private val fields = listOf(
        MarketField("message", "text", "Message", defaultValue = JsonPrimitive("Hi")),
        MarketField("time", "string", "Time", defaultValue = JsonPrimitive("09:30"), required = true),
        MarketField("max", "number", "Max", defaultValue = JsonPrimitive(3)),
        MarketField("on", "bool", "On", defaultValue = JsonPrimitive(true)),
        MarketField("days", "select", "Days", options = listOf(MarketOption("mon", "Monday")))
    )

    private fun item(id: String, name: String, short: String, category: String, tr: Map<String, MarketTranslation> = emptyMap()) =
        MarketItem(id = id, name = name, username = name.lowercase(), short = short, long = "Long", author = "Cove", category = category, translations = tr)

    @Test fun usesTranslationPerPartAndFallsBackToEnglish() {
        val i = item("a", "Dice", "Roll dice", "fun", mapOf("fa" to MarketTranslation(name = "تاس")))
        assertEquals("تاس", MarketplaceLogic.text(i, "fa").name)
        assertEquals("Roll dice", MarketplaceLogic.text(i, "fa").short)
        assertEquals("Dice", MarketplaceLogic.text(i, "ru").name)
        assertEquals("تاس", MarketplaceLogic.text(i, "fa-IR").name)
    }

    @Test fun translatesLabelsAndOptions() {
        val tr = MarketTranslation(config = mapOf("time" to "Zeit", "days.mon" to "Montag", "time.help" to "Hilfe"))
        assertEquals("Zeit", MarketplaceLogic.fieldLabel(fields[1], tr))
        assertEquals("Message", MarketplaceLogic.fieldLabel(fields[0], tr))
        assertEquals("Hilfe", MarketplaceLogic.fieldHelp(fields[1], tr))
        assertEquals("Montag", MarketplaceLogic.optionLabel(fields[4], "mon", tr))
        assertEquals("Monday", MarketplaceLogic.optionLabel(fields[4], "mon", null))
    }

    @Test fun filtersBySearchAndCategory() {
        val list = listOf(item("a", "Dice", "Roll dice", "fun"), item("b", "News", "Headlines", "news"))
        assertEquals(2, MarketplaceLogic.filter(list, "", "all", "en").size)
        assertEquals(listOf("b"), MarketplaceLogic.filter(list, "head", "all", "en").map { it.id })
        assertEquals(listOf("a"), MarketplaceLogic.filter(list, "", "fun", "en").map { it.id })
        assertEquals(0, MarketplaceLogic.filter(list, "zzz", "all", "en").size)
    }

    @Test fun startsFromDefaultsOrSavedConfig() {
        assertEquals(mapOf("message" to "Hi", "time" to "09:30", "max" to "3", "on" to "true", "days" to ""), MarketplaceLogic.initialDraft(fields))
        val saved = MarketplaceLogic.initialDraft(fields, mapOf("time" to JsonPrimitive("10:00"), "on" to JsonPrimitive(false)))
        assertEquals("10:00", saved["time"])
        assertEquals("false", saved["on"])
        assertEquals("Hi", saved["message"])
    }

    @Test fun buildsTheRequestConfig() {
        val draft = mapOf("message" to "", "time" to "10:15", "max" to "", "on" to "false", "days" to "mon")
        assertEquals(setOf("time", "on", "days"), MarketplaceLogic.buildConfig(fields, draft, configuring = false).keys)
        val configure = MarketplaceLogic.buildConfig(fields, draft + ("max" to "5"), configuring = true)
        assertEquals(JsonPrimitive(""), configure["message"])
        assertEquals(JsonPrimitive(5L), configure["max"])
        assertEquals(JsonPrimitive(false), configure["on"])
    }

    @Test fun findsMissingRequiredField() {
        assertEquals("time", MarketplaceLogic.missingRequired(fields, mapOf("time" to " "))?.key)
        assertNull(MarketplaceLogic.missingRequired(fields, mapOf("time" to "09:00")))
    }
}

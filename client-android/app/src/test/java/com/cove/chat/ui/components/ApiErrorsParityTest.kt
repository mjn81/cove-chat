package com.cove.chat.ui.components

import com.cove.chat.data.remote.ApiErrors
import java.io.File
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Test

/** Every error key the web client can translate must be known here too, or the user sees "Something went wrong." */
class ApiErrorsParityTest {
    private fun webLocale(lang: String): File = generateSequence(File("").absoluteFile) { it.parentFile }
        .map { File(it, "client-web/src/i18n/locales/$lang.json") }
        .first { it.isFile }

    private fun apiErrors(lang: String): JsonObject =
        Json.parseToJsonElement(webLocale(lang).readText()).jsonObject.getValue("apiErrors").jsonObject

    @Test fun everyWebErrorKeyIsKnown() {
        val keys = apiErrors("en").keys
        assertEquals(emptyList<String>(), keys.filter { it !in ApiErrors.en })
    }

    /** ApiErrors.kt is generated from the web locales, so its wording must be the web wording, not a paraphrase. */
    /** The web writes the filled-in detail as {{detail}}, this file as {detail}. */
    private fun text(lang: String): Map<String, String> =
        apiErrors(lang).mapValues { it.value.jsonPrimitive.content.replace("{{detail}}", "{detail}") }

    @Test fun englishWordingMatchesTheWebLocale() {
        val web = text("en")
        assertEquals(emptyList<String>(), web.filter { (k, v) -> ApiErrors.en[k] != v }.keys.toList())
    }

    @Test fun translationsMatchTheWebLocales() {
        val en = text("en")
        // The translated maps are keyed by English text, so two keys with the same English text share one translation;
        // those can legitimately differ in the web locale and are left out.
        val unique = en.filter { (_, t) -> en.values.count { it == t } == 1 }
        val maps = mapOf("fa" to ApiErrors.fa, "ar" to ApiErrors.ar, "ru" to ApiErrors.ru, "tr" to ApiErrors.tr)
        for ((lang, map) in maps) {
            val web = text(lang)
            // Only the keys the Kotlin map carries a translation for are compared (a missing one falls back to English).
            val wrong = unique.filter { (k, t) -> map[t] != null && map[t] != web[k] }.keys.toList()
            assertEquals("$lang differs from client-web", emptyList<String>(), wrong)
        }
    }
}

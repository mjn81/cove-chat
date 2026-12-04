package com.cove.chat.ui.components

import com.cove.chat.data.remote.ApiErrors
import java.io.File
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import org.junit.Assert.assertEquals
import org.junit.Test

/** Every error key the web client can translate must be known here too, or the user sees "Something went wrong." */
class ApiErrorsParityTest {
    private fun webLocale(): File = generateSequence(File("").absoluteFile) { it.parentFile }
        .map { File(it, "client-web/src/i18n/locales/en.json") }
        .first { it.isFile }

    @Test fun everyWebErrorKeyIsKnown() {
        val keys = Json.parseToJsonElement(webLocale().readText()).jsonObject.getValue("apiErrors").jsonObject.keys
        assertEquals(emptyList<String>(), keys.filter { it !in ApiErrors.en })
    }
}

package com.cove.chat.themes

import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class TurkishThemeTest {
    /** The same names as the web client's built-in themes. */
    @Test fun builtInThemesHaveTurkishNames() {
        assertEquals(
            listOf(
                "Cove", "Telegram", "Menekşe Gece", "Ufuk Çizgisi", "Kızıl", "Nord", "Catppuccin", "Dracula", "Solarized",
                "Gruvbox", "AMOLED Siyah", "Kağıt",
            ),
            BuiltinThemes.ALL.map { it.name.forLanguage("tr") },
        )
    }

    @Test fun turkishNameIsExported() {
        val name = CoveThemeParser.toJson(BuiltinThemes.byId("paper")!!)["name"]!!.jsonObject
        assertEquals(BuiltinThemes.byId("paper")!!.name.tr, name["tr"]!!.jsonPrimitive.content)
    }

    @Test fun turkishNameIsOptionalAndSurvivesARoundTrip() {
        val mine = BuiltinThemes.byId("nord")!!.copy(id = "mine", name = LocalizedName("Mine", tr = "Benim"))
        val parsed = CoveThemeParser.parse(CoveThemeParser.build(mine)) as ThemeParseResult.Ok
        assertEquals("Benim", parsed.theme.name.forLanguage("tr"))
        assertTrue(parsed.warnings.toString(), parsed.warnings.isEmpty())
        assertNull(LocalizedName("Mine").tr)
        assertEquals("Mine", LocalizedName("Mine").forLanguage("tr"))
    }

    @Test fun everyIssueHasTurkishText() {
        assertEquals(emptySet<String>(), ThemeIssueText.codes("en") - ThemeIssueText.codes("tr"))
        val text = ThemeIssueText.message(ThemeIssue("missing_token", "ring"), "tr")
        assertTrue(text, "eksik" in text && "ring" in text)
    }
}

package com.cove.chat.themes

import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * WCAG 2.2 SC 1.4.11 / 1.4.3 for the controls (port of the web `field-contrast.test.ts`): the solid `input` edge reaches 3:1
 * against every surface and fill a field can sit on, the focus ring 3:1 against both, placeholders 4.5:1 on the fill,
 * disabled text 3:1, and the soft resting hairline (45% of `input`) stays visible.
 */
class FieldContrastTest {
    private val restAlpha = 0.45

    private fun sets(): List<Triple<String, Map<String, String>, String>> {
        val out = mutableListOf<Triple<String, Map<String, String>, String>>()
        for (id in listOf("cove", "telegram")) for (mode in ThemeMode.values()) {
            val resolved = BuiltinThemes.resolve(BuiltinThemes.byId(id)!!, mode)
            val base = ChatWallpapers.authored(id, mode)!!.base
            out += Triple("$id/$mode", resolved.tokens, base)
        }
        return out
    }

    private fun surfaces(t: Map<String, String>, base: String) = mapOf(
        "background" to t.getValue("background"), "card" to t.getValue("card"), "popover" to t.getValue("popover"),
        "secondary" to t.getValue("secondary"), "muted" to t.getValue("muted"), "chat base" to base
    )

    private fun fills(t: Map<String, String>) = mapOf(
        "background" to t.getValue("background"), "secondary" to t.getValue("secondary"), "card" to t.getValue("card"), "muted" to t.getValue("muted")
    )

    @Test fun solidEdgeReaches3To1OnEverySurfaceAndFill() {
        for ((name, t, base) in sets()) {
            for ((sn, s) in surfaces(t, base) + fills(t).mapKeys { "${it.key} fill" }) {
                val r = ThemeColor.contrast(t.getValue("input"), s)
                assertTrue("$name input on $sn: $r", r >= ThemeTokens.FIELD_BORDER_CONTRAST - 0.05)
            }
        }
    }

    @Test fun focusRingReaches3To1AgainstFieldAndSurface() {
        for ((name, t, base) in sets()) {
            for ((sn, s) in surfaces(t, base) + fills(t).mapKeys { "${it.key} fill" }) {
                val r = ThemeColor.contrast(t.getValue("ring"), s)
                assertTrue("$name ring on $sn: $r", r >= 3.0)
            }
        }
    }

    @Test fun placeholderReaches4Point5OnTheFill() {
        for ((name, t, _) in sets()) for ((fn, f) in fills(t)) {
            val r = ThemeColor.contrast(t.getValue("muted-foreground"), f)
            assertTrue("$name placeholder on $fn: $r", r >= 4.5)
        }
    }

    @Test fun disabledTextStaysLegible() {
        for ((name, t, _) in sets()) for ((fn, f) in fills(t)) {
            val px = ThemeColor.over(t.getValue("foreground"), f, 0.5)
            val r = ThemeColor.contrast(px, f)
            assertTrue("$name disabled on $fn: $r", r >= 3.0)
        }
    }

    @Test fun restingHairlineStaysVisible() {
        for ((name, t, base) in sets()) for ((sn, s) in surfaces(t, base)) {
            val r = ThemeColor.contrast(ThemeColor.over(t.getValue("input"), s, restAlpha), s)
            assertTrue("$name hairline on $sn: $r", r >= 1.4)
        }
    }

    @Test fun checkedSwitchAndCheckboxReach3To1() {
        for ((name, t, _) in sets()) for (s in listOf("background", "card", "popover")) {
            val r = ThemeColor.contrast(t.getValue("primary"), t.getValue(s))
            assertTrue("$name primary on $s: $r", r >= 3.0)
        }
    }

    @Test fun everyBuiltinThemeGetsAnInputEdgeThatShowsOnItsSurfaces() {
        for (t in BuiltinThemes.ALL) for (mode in ThemeMode.values()) {
            val tokens = BuiltinThemes.resolve(t, mode).tokens
            for (s in listOf("card", "popover", "secondary", "background")) {
                val r = ThemeColor.contrast(tokens.getValue("input"), tokens.getValue(s))
                assertTrue("${t.id}/$mode input on $s: $r", r >= 2.9)
            }
        }
    }

    @Test fun aCustomThemeWithoutInputGetsOneDerivedFromItsOwnSurfaces() {
        val cove = BuiltinThemes.COVE_LIGHT.toMutableMap().also { it.remove("input"); it["border"] = "200 10% 85%"; it["background"] = "200 20% 97%" }
        val done = ThemeTokens.complete(cove, BuiltinThemes.COVE_DARK)
        assertTrue(ThemeColor.contrast(done.getValue("input"), done.getValue("background")) >= 3.0)
    }
}

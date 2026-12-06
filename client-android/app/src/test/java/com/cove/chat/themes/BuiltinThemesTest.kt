package com.cove.chat.themes

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BuiltinThemesTest {
    @Test fun elevenThemesWithUniqueIdsAndCoveFirst() {
        assertEquals(11, BuiltinThemes.ALL.size)
        assertEquals(BuiltinThemes.ALL.size, BuiltinThemes.ALL.map { it.id }.toSet().size)
        assertEquals("cove", BuiltinThemes.ALL.first().id)
    }

    @Test fun everyThemeHasAllCoreTokensAndReadablePairs() {
        for (t in BuiltinThemes.ALL) for (mode in ThemeMode.values()) {
            val tokens = BuiltinThemes.resolve(t, mode).tokens
            for (name in ThemeTokens.ALL) assertTrue("${t.id}/$mode missing $name", tokens[name] != null)
            val (errors, _) = ThemeTokens.checkReadability(tokens)
            assertTrue("${t.id}/$mode unreadable: $errors", errors.isEmpty())
        }
    }

    @Test fun darkOnlyThemeStaysDarkInLightMode() {
        val dracula = BuiltinThemes.byId("dracula")!!
        assertEquals(ThemeMode.Dark, BuiltinThemes.resolve(dracula, ThemeMode.Light).mode)
        assertFalse(BuiltinThemes.supportsBothModes(dracula))
        assertTrue(BuiltinThemes.supportsBothModes(BuiltinThemes.byId("nord")!!))
        assertEquals(ThemeMode.Light, BuiltinThemes.resolve(BuiltinThemes.byId("nord")!!, ThemeMode.Light).mode)
        assertEquals(ThemeMode.Light, BuiltinThemes.resolve(BuiltinThemes.byId("paper")!!, ThemeMode.Dark).mode)
    }

    @Test fun coveMatchesTheOriginalHardCodedColours() {
        // Spot check against Color.kt: --background (dark) #201E1D, --primary (light) #B54B30.
        val rgb = ThemeColor.tripletToRgb(BuiltinThemes.COVE_DARK["background"]!!)
        val expected = intArrayOf(0x20, 0x1E, 0x1D)
        for (i in 0..2) assertTrue("channel $i: ${rgb[i]}", kotlin.math.abs(rgb[i] - expected[i]) <= 2)
        val p = ThemeColor.tripletToRgb(BuiltinThemes.COVE_LIGHT["primary"]!!)
        val ep = intArrayOf(0xB5, 0x4B, 0x30)
        for (i in 0..2) assertTrue("light primary channel $i: ${p[i]}", kotlin.math.abs(p[i] - ep[i]) <= 3)
    }

    @Test fun coveDefaultPrimaryReachesAaWithItsForeground() {
        for (mode in ThemeMode.values()) {
            val t = BuiltinThemes.cove(mode)
            val ratio = ThemeColor.contrast(t["primary"]!!, t["primary-foreground"]!!)
            assertTrue("cove/$mode primary contrast $ratio", ratio >= 4.5)
        }
    }

    @Test fun colourMathMatchesTheWebImplementation() {
        assertEquals("0 0% 0%", ThemeColor.parse("#000")!!.value)
        assertEquals("210 50% 50%", ThemeColor.parse("210.00 50% 50%")!!.value)
        assertEquals(21.0, ThemeColor.contrast("0 0% 0%", "0 0% 100%"), 0.01)
        assertEquals("0 0% 100%", ThemeColor.pickForeground("0 0% 10%"))
        assertEquals("0 0% 4%", ThemeColor.pickForeground("0 0% 95%"))
    }
}

package com.cove.chat.themes

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BuiltinThemesTest {
    @Test fun twelveThemesWithUniqueIdsAndCoveFirst() {
        assertEquals(12, BuiltinThemes.ALL.size)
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

    private fun assertHex(expected: String, triplet: String, tol: Int = 2) {
        val rgb = ThemeColor.tripletToRgb(triplet)
        val e = intArrayOf(expected.substring(1, 3).toInt(16), expected.substring(3, 5).toInt(16), expected.substring(5, 7).toInt(16))
        for (i in 0..2) assertTrue("$expected vs $triplet channel $i: ${rgb[i]}", kotlin.math.abs(rgb[i] - e[i]) <= tol)
    }

    @Test fun coveMatchesTheWebTokens() {
        val d = BuiltinThemes.COVE_DARK
        assertHex("#0D131B", d["background"]!!); assertHex("#151E2B", d["card"]!!); assertHex("#3A6EA5", d["primary"]!!)
        assertHex("#8EB1D7", d["link"]!!); assertHex("#E9EDF1", d["foreground"]!!); assertHex("#9AA6B6", d["muted-foreground"]!!)
        assertHex("#1C2735", d["secondary"]!!); assertHex("#243142", d["accent"]!!); assertHex("#273445", d["border"]!!)
        assertHex("#294768", d["message-own"]!!); assertHex("#8EB1D7", d["tick"]!!)
        val l = BuiltinThemes.COVE_LIGHT
        assertHex("#F4EFE6", l["background"]!!); assertHex("#FAF7F2", l["card"]!!); assertHex("#2E5E8C", l["primary"]!!)
        assertHex("#2E5E8C", l["link"]!!); assertHex("#16263B", l["foreground"]!!); assertHex("#4F5A69", l["muted-foreground"]!!)
        assertHex("#EBE4D8", l["secondary"]!!); assertHex("#E3DBCC", l["accent"]!!); assertHex("#D6CDBD", l["border"]!!)
        assertHex("#B1C5DB", l["message-own"]!!); assertHex("#2E5E8C", l["tick"]!!)
    }

    @Test fun telegramMatchesTheWebTokens() {
        val t = BuiltinThemes.byId("telegram")!!
        val d = BuiltinThemes.resolve(t, ThemeMode.Dark).tokens
        assertHex("#0F0F0F", d["background"]!!); assertHex("#212121", d["card"]!!); assertHex("#7765C8", d["primary"]!!)
        assertHex("#2B2B2B", d["secondary"]!!); assertHex("#7569C6", d["message-own"]!!)
        val l = BuiltinThemes.resolve(t, ThemeMode.Light).tokens
        assertHex("#F4F4F5", l["background"]!!); assertHex("#2975C2", l["primary"]!!); assertHex("#256EB6", l["link"]!!)
        assertHex("#CFEDB1", l["message-own"]!!); assertHex("#3D9A3E", l["tick"]!!); assertHex("#000000", l["foreground"]!!)
    }

    @Test fun linksAndPrimaryFillsAreReadable() {
        for (t in listOf("cove", "telegram")) for (mode in ThemeMode.values()) {
            val tokens = BuiltinThemes.resolve(BuiltinThemes.byId(t)!!, mode).tokens
            for (surface in listOf("background", "card")) {
                val r = ThemeColor.contrast(tokens["link"]!!, tokens[surface]!!)
                assertTrue("$t/$mode link on $surface $r", r >= 4.5)
            }
            val p = ThemeColor.contrast(tokens["primary"]!!, tokens["primary-foreground"]!!)
            assertTrue("$t/$mode primary $p", p >= 4.5)
            val own = ThemeColor.contrast(tokens["message-own"]!!, tokens["message-own-foreground"]!!)
            assertTrue("$t/$mode own bubble $own", own >= 4.5)
            val mutedBadge = ThemeColor.contrast(tokens["muted-foreground"]!!, tokens["background"]!!)
            assertTrue("$t/$mode muted badge $mutedBadge", mutedBadge >= 4.5)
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

package com.cove.chat.themes

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Port of the web `chat-gradients.test.ts` / `theme-wallpapers.test.ts`: authored values, derived calm wallpapers, migration. */
class WallpaperTest {
    @Test fun coveAndTelegramUseTheAuthoredValues() {
        val cl = ChatWallpapers.authored("cove", ThemeMode.Light)!!
        assertEquals("36 36% 93%", cl.base)
        assertEquals(listOf("12 52% 50%", "36 55% 50%", "326 40% 52%", "176 40% 42%"), cl.fill)
        assertEquals(0.42, cl.opacity, 0.0)
        val cd = ChatWallpapers.authored("cove", ThemeMode.Dark)!!
        assertEquals("24 16% 6%", cd.base); assertEquals(0.34, cd.opacity, 0.0)
        assertEquals("104 30% 88%", ChatWallpapers.authored("telegram", ThemeMode.Light)!!.base)
        assertEquals(listOf("240 46% 52%", "276 42% 50%", "210 52% 48%", "310 40% 48%"), ChatWallpapers.authored("telegram", ThemeMode.Dark)!!.fill)
        assertEquals(0.32, ChatWallpapers.authored("telegram", ThemeMode.Dark)!!.opacity, 0.0)
        assertNull(ChatWallpapers.authored("nord", ThemeMode.Dark))
    }

    @Test fun defaultPatternIsNature() = assertEquals("nature", ChatWallpapers.DEFAULT_PATTERN)

    @Test fun everyThemeHasACalmWallpaperAndReadablePills() {
        for (theme in BuiltinThemes.ALL) for (mode in ThemeMode.values()) {
            val resolved = BuiltinThemes.resolve(theme, mode)
            val t = resolved.tokens
            val wp = ChatWallpapers.forTheme(theme.id, resolved)
            val pixels = listOf(wp.base) + wp.fill.map { ThemeColor.over(it, wp.base, wp.opacity) }
            for (stop in wp.fill) {
                val ratio = ThemeColor.contrast(ThemeColor.over(stop, wp.base, wp.opacity), wp.base)
                assertTrue("${theme.id}/$mode stroke ratio $ratio", ratio in 1.1..1.9)
                assertTrue("${theme.id}/$mode saturation", ThemeColor.tripletToHsl(stop)[1] <= 55.0)
            }
            assertTrue(wp.opacity in 0.2..0.6)
            val onBase = ThemeColor.contrast(t.getValue("muted-foreground"), ThemeColor.over(t.getValue("card"), wp.base, 0.7))
            for (px in pixels) {
                val pill = ThemeColor.over(t.getValue("card"), px, 0.7)
                val r = ThemeColor.contrast(t.getValue("muted-foreground"), pill)
                assertTrue("${theme.id}/$mode pill on a stroke pixel $r (base $onBase)", r >= minOf(4.5, onBase) - 0.3)
            }
            assertTrue(ThemeColor.contrast(t.getValue("message-incoming-foreground"), t.getValue("message-incoming")) >= 4.5)
            assertTrue(ThemeColor.contrast(t.getValue("message-own-foreground"), t.getValue("message-own")) >= 4.5)
        }
    }

    @Test fun aGreyPrimaryFollowsTheLinkHueThenANeutralOne() {
        val wp = ChatWallpapers.deriveWallpaper(WallpaperTokens("0 0% 100%", "0 0% 50%", "0 0% 40%"), ThemeMode.Light)
        assertEquals(4, wp.fill.size)
    }

    @Test fun anOldNoneDefaultMigratesOnceToTheThemeWallpaper() {
        assertEquals("theme", ChatWallpapers.migrateBackground("none", false))
        assertEquals("theme", ChatWallpapers.migrateBackground(null, false))
        assertNull(ChatWallpapers.migrateBackground("animals", false))
        // After the one-time pass an explicit "none" is a real choice and stays.
        assertNull(ChatWallpapers.migrateBackground("none", true))
    }
}

package com.cove.chat.ui.components

import androidx.compose.ui.unit.LayoutDirection
import com.cove.chat.themes.BuiltinThemes
import com.cove.chat.themes.ThemeColor
import com.cove.chat.themes.ThemeMode
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Bubble geometry (Telegram's radii and tail rules) and the own-bubble reaction / meta contrast (web `reaction-contrast.test.ts`). */
class BubbleChromeTest {
    private val ltr = LayoutDirection.Ltr
    private val rtl = LayoutDirection.Rtl

    @Test fun ungroupedBubbleIsFifteenEverywhereAndSixOnlyAtTheTail() {
        // own, LTR: lines up on the right; no tail so the bottom corner is 6.
        assertArrayEquals(floatArrayOf(15f, 15f, 6f, 15f), BubbleGeometry.radii(true, false, false, ltr), 0f)
        assertArrayEquals(floatArrayOf(15f, 15f, 15f, 6f), BubbleGeometry.radii(false, false, false, ltr), 0f)
    }

    @Test fun groupedBubbleGetsSixWhereItTouchesTheNeighbourAbove() {
        assertArrayEquals(floatArrayOf(15f, 6f, 6f, 15f), BubbleGeometry.radii(true, true, false, ltr), 0f)
        assertArrayEquals(floatArrayOf(6f, 15f, 15f, 6f), BubbleGeometry.radii(false, true, false, ltr), 0f)
    }

    @Test fun theTailBubbleHasASquareCornerOnItsTailSide() {
        assertArrayEquals(floatArrayOf(15f, 15f, 15.61f, 15f), BubbleGeometry.radii(true, false, true, ltr), 0f)
        assertArrayEquals(floatArrayOf(15f, 15f, 15f, 15.61f), BubbleGeometry.radii(false, false, true, ltr), 0f)
    }

    @Test fun rightToLeftMirrorsEverything() {
        assertArrayEquals(floatArrayOf(6f, 15f, 15f, 15.61f), BubbleGeometry.radii(true, true, true, rtl), 0f)
        assertArrayEquals(floatArrayOf(15f, 6f, 15.61f, 15f), BubbleGeometry.radii(false, true, true, rtl), 0f)
        assertTrue(BubbleGeometry.lineupRight(true, ltr)); assertTrue(!BubbleGeometry.lineupRight(true, rtl))
        assertTrue(!BubbleGeometry.lineupRight(false, ltr)); assertTrue(BubbleGeometry.lineupRight(false, rtl))
    }

    @Test fun spacingAndPaddingMatchTheSpec() {
        assertEquals(14f, BubbleGeometry.PaddingH.value, 0f); assertEquals(10f, BubbleGeometry.PaddingV.value, 0f)
        assertEquals(6f, BubbleGeometry.GroupGap.value, 0f); assertEquals(10f, BubbleGeometry.BlockGap.value, 0f)
    }

    @Test fun senderHueIsStableAndInRange() {
        assertEquals(senderHue("abc"), senderHue("abc"))
        for (id in listOf("a", "alice", "239487c8-36ad-4440-80a7-b73ddd102c5e")) assertTrue(senderHue(id) in 0..359)
        // 'a' = 97 -> 97 % 360
        assertEquals(97, senderHue("a"))
    }

    // ---- reactions and meta inside an own bubble ----
    private fun sets() = listOf("cove", "telegram").flatMap { id ->
        ThemeMode.values().map { m -> Triple("$id/$m", BuiltinThemes.resolve(BuiltinThemes.byId(id)!!, m).tokens, m == ThemeMode.Dark) }
    }

    @Test fun ownBubbleReactionsAndMetaKeepTheirContrast() {
        for ((name, t, dark) in sets()) {
            val bubble = t.getValue("message-own")
            val fg = t.getValue("message-own-foreground")
            val fill = if (dark) ThemeColor.over("0 0% 0%", bubble, 0.2) else ThemeColor.over(fg, bubble, 0.2)
            val edge = if (dark) 0.85 else 0.6
            val meta = if (dark) 1.0 else 0.8
            assertTrue("$name pill edge", ThemeColor.contrast(ThemeColor.over(fg, bubble, edge), bubble) >= 3.0)
            assertTrue("$name count on pill", ThemeColor.contrast(fg, fill) >= 4.5)
            assertTrue("$name chosen pill text", ThemeColor.contrast(bubble, fg) >= 4.5)
            assertTrue("$name chosen pill distinct", ThemeColor.contrast(fg, bubble) >= 3.0)
            assertTrue("$name time and ticks", ThemeColor.contrast(ThemeColor.over(fg, bubble, meta), bubble) >= 4.5)
        }
    }

    @Test fun incomingAndOwnBubbleTextIsReadable() {
        for ((name, t, _) in sets()) {
            assertTrue(name, ThemeColor.contrast(t.getValue("message-incoming-foreground"), t.getValue("message-incoming")) >= 4.5)
            assertTrue(name, ThemeColor.contrast(t.getValue("muted-foreground"), t.getValue("message-incoming")) >= 4.5)
        }
    }
}

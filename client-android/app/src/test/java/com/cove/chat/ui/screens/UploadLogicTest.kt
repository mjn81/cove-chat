package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class UploadLogicTest {
    @Test fun sizesAndRates() {
        assertEquals("8.4", UploadLogic.mb(8_808_038))
        assertEquals("1.6 MB", UploadLogic.sizeLabel(1_677_722))
        assertEquals("12 KB", UploadLogic.sizeLabel(12_288))
        assertEquals("900 B", UploadLogic.sizeLabel(900))
        assertEquals("2.4", UploadLogic.speedLabel(2.4 * 1048576))
    }

    @Test fun timeLeftNeverNegative() {
        assertEquals(3, UploadLogic.secondsLeft(1_000_000, 8_000_000, 2_400_000.0))
        assertEquals(0, UploadLogic.secondsLeft(8, 8, 100.0))
        assertEquals(0, UploadLogic.secondsLeft(0, 8, 0.0))
    }

    @Test fun fractionIsClamped() {
        assertEquals(0f, UploadLogic.fraction(5, 0), 0f)
        assertEquals(1f, UploadLogic.fraction(20, 10), 0f)
        assertEquals(50, UploadLogic.percent(0.5f))
    }

    @Test fun amberOnlyNearTheEnd() {
        assertFalse(UploadLogic.isAmber(0.5f))
        assertTrue(UploadLogic.isAmber(0.72f))
        assertFalse(UploadLogic.isAmber(1f))
    }

    @Test fun documentBadgesAndKinds() {
        assertEquals("PDF", UploadLogic.badge("Q3-report.pdf"))
        assertEquals("FILE", UploadLogic.badge("README"))
        assertEquals("XLSX", UploadLogic.badge("a.b.XLSX"))
        assertEquals(UploadLogic.Kind.Pdf, UploadLogic.kind("x.pdf"))
        assertEquals(UploadLogic.Kind.Sheet, UploadLogic.kind("x.XLSX"))
        assertEquals(UploadLogic.Kind.Other, UploadLogic.kind("x.unknown"))
    }

    @Test fun percentToneIsMutedThenWarningThenSuccess() {
        assertEquals(UploadLogic.PercentTone.Muted, UploadLogic.percentTone(0.4f))
        assertEquals(UploadLogic.PercentTone.Warning, UploadLogic.percentTone(0.7f))
        assertEquals(UploadLogic.PercentTone.Success, UploadLogic.percentTone(1f))
    }

    @Test fun theFrontMovesInWholePercents() {
        assertEquals(0, UploadLogic.frontStep(0f))
        assertEquals(UploadLogic.FRONT_STEPS, UploadLogic.frontStep(1f))
        assertEquals(UploadLogic.frontStep(0.501f), UploadLogic.frontStep(0.504f))
    }
}

class RepixelTest {
    private val ink = 0xFF111111.toInt()
    private val paper = 0xFFFFFFFF.toInt()

    private fun solid(w: Int, h: Int, c: Int) = Pixels(w, h, IntArray(w * h) { c })

    /** Left half black, right half white. */
    private fun halves(w: Int, h: Int) = Pixels(w, h, IntArray(w * h) { if (it % w < w / 2) 0xFF000000.toInt() else 0xFFFFFFFF.toInt() })

    @Test fun stageFrontSweepsTopDown() {
        assertEquals(0f, Repixel.stageAt(0f, 0f), 0f)
        assertEquals(0f, Repixel.stageAt(0f, 1f), 0f)
        assertEquals(4f, Repixel.stageAt(1f, 1f), 1e-4f)
        // The top is ahead of the bottom at every progress in between.
        for (i in 1 until 10) {
            val p = i / 10f
            assertTrue(Repixel.stageAt(p, 0f) >= Repixel.stageAt(p, 0.5f))
            assertTrue(Repixel.stageAt(p, 0.5f) >= Repixel.stageAt(p, 1f))
        }
        assertEquals(Repixel.stageAt(1f, 0f), 4f, 0f)
    }

    @Test fun bayerCoversTheWholeRangeOnce() {
        val values = (0 until 64).map { Repixel.bayer(it % 8, it / 8) }
        assertEquals(64, values.toSet().size)
        assertTrue(values.all { it > 0f && it < 1f })
        assertEquals(32, values.count { it < 0.5f })
    }

    @Test fun diffusionKeepsTheAverageInk() {
        val cols = 40; val rows = 40
        for (level in listOf(0.1f, 0.25f, 0.5f, 0.8f)) {
            val inked = Repixel.diffuse(FloatArray(cols * rows) { level }, cols, rows)
            val share = inked.count { it }.toFloat() / inked.size
            assertEquals("level $level", level, share, 0.03f)
        }
        assertEquals(0, Repixel.diffuse(FloatArray(9), 3, 3).count { it })
        assertEquals(9, Repixel.diffuse(FloatArray(9) { 1f }, 3, 3).count { it })
    }

    @Test fun toneStretchesTheTonalRange() {
        // A pale picture (all between 200 and 240): the stretch still gives full ink to its darkest part.
        val w = 100; val h = 100
        val pale = Pixels(w, h, IntArray(w * h) { val g = 200 + 40 * (it % w) / w; (0xFF shl 24) or (g shl 16) or (g shl 8) or g })
        val tone = Repixel.toneOf(pale, ink, paper)
        val darkest = tone.amount(201f, 201f, 201f)
        val lightest = tone.amount(239f, 239f, 239f)
        assertTrue(darkest > 0.8f)
        assertTrue(lightest < 0.1f)
    }

    @Test fun inkFollowsTheDarkAreasOnALightCardAndTheBrightOnesOnADarkCard() {
        val src = halves(64, 32)
        val lightCard = Repixel.buildFirst(src, ink, paper, 1f)
        assertEquals(ink, lightCard.data[0])             // black half is inked
        assertEquals(paper, lightCard.data[63])          // white half is paper
        val darkInk = 0xFFF4F0EC.toInt(); val darkPaper = 0xFF221F1C.toInt()
        val darkCard = Repixel.buildFirst(src, darkInk, darkPaper, 1f)
        assertEquals(darkPaper, darkCard.data[0])        // black half stays paper
        assertEquals(darkInk, darkCard.data[63])         // bright half is inked
    }

    @Test fun firstLookIsOnlyInkAndPaperInFourPixelCells() {
        val w = 64; val h = 40
        val src = Pixels(w, h, IntArray(w * h) { val g = (it % w) * 4; (0xFF shl 24) or (g shl 16) or (g shl 8) or g })
        val bit = Repixel.buildFirst(src, ink, paper, 1f)
        assertTrue(bit.data.all { it == ink || it == paper })
        // Every 4x4 cell is one colour.
        for (cy in 0 until h / 4) for (cx in 0 until w / 4) {
            val c = bit.data[cy * 4 * w + cx * 4]
            for (y in 0 until 4) for (x in 0 until 4) assertEquals(c, bit.data[(cy * 4 + y) * w + cx * 4 + x])
        }
        // Cells scale with the density.
        val big = Repixel.buildFirst(Pixels(128, 80, IntArray(128 * 80) { 0xFF808080.toInt() }), ink, paper, 2f)
        assertEquals(big.data[0], big.data[7 * 128 + 7])
    }

    @Test fun buildStagesGivesFiveLooksEndingWithThePicture() {
        val src = halves(64, 32)
        val stages = Repixel.buildStages(src, ink, paper, 1f)
        assertEquals(Repixel.STAGE_COUNT, stages.size)
        assertTrue(stages.last() === src)
        assertTrue(stages.all { it.width == 64 && it.height == 32 })
        // The colour looks are the picture's colours (the gap leans to paper only slightly).
        assertEquals(0xFF000000.toInt(), stages[2].data[0])
        assertNotEquals(0xFFFFFFFF.toInt(), stages[3].data[0])
    }

    @Test fun gapPixelsLeanTowardPaperByAtMostAFewPercent() {
        val src = solid(16, 16, 0xFF000000.toInt())
        val blocks = Repixel.buildStages(src, ink, paper, 1f)[2]
        // 4 px blocks, 1 px gap on the right and bottom edges: 10% of the way to paper (255) = 26.
        assertEquals(0xFF000000.toInt(), blocks.data[0])
        val gap = blocks.data[3] and 0xFF
        assertEquals(26, gap)
        assertEquals(26, blocks.data[3 * 16] and 0xFF)
    }

    @Test fun composeFrameShowsEachEndAndNeverLeavesSeams() {
        val w = 48; val h = 48
        val src = solid(w, h, 0xFF336699.toInt())
        val stages = Repixel.buildStages(src, ink, paper, 1f)
        val out = IntArray(w * h)
        Repixel.composeFrame(stages, out, w, h, 0f, 1f)
        assertTrue(out.contentEquals(stages[0].data))
        Repixel.composeFrame(stages, out, w, h, 1f, 1f)
        assertTrue(out.contentEquals(src.data))
        // Mid-way every pixel comes from one of the looks (no blend colours, no unset pixels).
        Repixel.composeFrame(stages, out, w, h, 0.5f, 1f)
        for (i in out.indices) assertTrue(stages.any { it.data[i] == out[i] })
        // The top is further developed than the bottom.
        val topDone = (0 until w).count { out[it] == src.data[it] }
        val bottomDone = (0 until w).count { out[(h - 1) * w + it] == src.data[(h - 1) * w + it] }
        assertTrue(topDone >= bottomDone)
    }
}

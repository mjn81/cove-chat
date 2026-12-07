package com.cove.chat.ui.components

import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDirection
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** Message text direction is always taken from the content; alignment is Start, resolved per paragraph. */
class MessageDirectionTest {
    @Test fun messageTextUsesContentDirectionAndStartAlignment() {
        assertEquals(TextDirection.Content, MessageTextDirection)
        assertEquals(TextAlign.Start, MessageTextAlign)
    }

    @Test fun latinIsLtrAndArabicOrPersianIsRtlRegardlessOfTheUi() {
        assertFalse(firstStrongIsRtl("None at all. The Saved Messages feature is really handy."))
        assertTrue(firstStrongIsRtl("مرحبا بالجميع"))
        assertTrue(firstStrongIsRtl("سلام دوست من"))
    }

    @Test fun neutralsAreSkippedUntilTheFirstStrongCharacter() {
        assertTrue(firstStrongIsRtl("123 ... مرحبا hello"))
        assertFalse(firstStrongIsRtl("12 hello مرحبا"))
        assertFalse(firstStrongIsRtl(""))
    }
}

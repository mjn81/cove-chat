package com.cove.chat.data.model

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class FilePreviewTextTest {
    private fun meta(json: String) = parseFileMeta(json)

    @Test fun gifSaysGif() {
        val m = meta("""{"file_id":"f","name":"cat.webp","mime":"image/webp","nonce":"n","gif":true}""")
        assertEquals("GIF", filePreviewText(m))
    }

    @Test fun photoDocumentAndUnreadable() {
        assertEquals("Sent a photo", filePreviewText(meta("""{"file_id":"f","mime":"image/png","nonce":"n"}""")))
        assertEquals("Sent a file: a.pdf", filePreviewText(meta("""{"file_id":"f","name":"a.pdf","mime":"application/pdf","nonce":"n"}""")))
        assertEquals("Sent a file", filePreviewText(null))
        assertNull(meta("not json"))
    }
}

package com.cove.chat.ui.screens

import org.junit.Assert.assertEquals
import org.junit.Test

/** A picked photo or video whose provider reports nothing must still be an image / video, never a file card. */
class MediaMimeTest {
    @Test fun imagesAreRecognisedByExtension() {
        assertEquals("image/png", resolveMime(null, "studio-shoot-04.png"))
        assertEquals("image/jpeg", resolveMime("application/octet-stream", "IMG_1.JPG"))
        assertEquals("image/heic", resolveMime("", "x.heic"))
        assertEquals("image/gif", resolveMime(null, "a.gif"))
    }

    @Test fun videosAreRecognisedByExtension() {
        assertEquals("video/mp4", resolveMime(null, "clip.mp4"))
        assertEquals("video/quicktime", resolveMime("application/octet-stream", "clip.mov"))
    }

    @Test fun aReportedTypeWinsAndUnknownStaysGeneric() {
        assertEquals("image/webp", resolveMime("image/webp", "weird.bin"))
        assertEquals("application/octet-stream", resolveMime(null, "notes.xyz"))
    }
}

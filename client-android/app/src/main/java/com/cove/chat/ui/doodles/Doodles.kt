package com.cove.chat.ui.doodles

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.widthIn
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.graphics.vector.group
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.dp
import com.cove.chat.ui.theme.CoveTheme

/**
 * The Tidewater empty-state illustrations (the web client's `components/doodles`), as ImageVectors. Ink is the muted
 * text colour, the accent is the theme's `accent-brand` (coral), and paper is the surface the illustration sits on: its
 * knock-out shapes take that colour, so it MUST match the surface behind (the chat area, a card, a sheet).
 */
enum class Doodle(internal val geometry: () -> DoodleGeometry) {
    NotFound({ DoodleData.NotFound }),
    EmptyConversations({ DoodleData.EmptyConversations }),
    NoSearchResults({ DoodleData.NoSearchResults }),
    Offline({ DoodleData.Offline }),
    Connect({ DoodleData.Connect }),
    ChatStart({ DoodleData.ChatStart }),
    DmStart({ DoodleData.DmStart }),
    EncryptedDevices({ DoodleData.EncryptedDevices }),
    NoFiles({ DoodleData.NoFiles }),
    NoFriends({ DoodleData.NoFriends }),
    EmptyPins({ DoodleData.EmptyPins });

    /** The illustration drawn with these colours; build it once per colour set (see [rememberDoodle]). */
    fun imageVector(ink: Color, accent: Color, paper: Color): ImageVector {
        val g = geometry()
        val b = ImageVector.Builder(
            name = "Doodle.$name", defaultWidth = 176.dp, defaultHeight = (176f * g.height / g.width).dp,
            viewportWidth = g.width, viewportHeight = g.height,
        )
        b.group(translationX = -g.minX, translationY = -g.minY) {
            for ((role, d) in g.paths) {
                val color = when (role) { "A" -> accent; "P" -> paper; else -> ink }
                addPath(pathData = PathParser().parsePathString(d).toNodes(), fill = SolidColor(color))
            }
        }
        return b.build()
    }
}

@Composable
fun rememberDoodle(doodle: Doodle, paper: Color): ImageVector {
    val c = CoveTheme.extendedColors
    return remember(doodle, c.textMuted, c.accentBrand, paper) { doodle.imageVector(c.textMuted, c.accentBrand, paper) }
}

/**
 * An illustration at [maxWidth] (the web: 160-176 dp in a list, 288 on the server screen), keeping its aspect ratio.
 * [paper] is the colour of the surface behind it (default the chat area).
 */
@Composable
fun DoodleImage(
    doodle: Doodle,
    modifier: Modifier = Modifier,
    paper: Color = CoveTheme.extendedColors.chatCanvas,
    maxWidth: androidx.compose.ui.unit.Dp = 176.dp,
) {
    val vector = rememberDoodle(doodle, paper)
    Image(
        imageVector = vector, contentDescription = null, contentScale = ContentScale.Fit,
        modifier = modifier.widthIn(max = maxWidth).fillMaxWidth().aspectRatio(vector.viewportWidth / vector.viewportHeight),
    )
}

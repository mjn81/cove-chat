package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme

/**
 * The grouped inset list used by the shared files panel and the profile: one rounded container in the surface colour,
 * rows separated by hairlines (see [InsetDivider]), no borders and no cards inside it.
 */
@Composable
internal fun InsetGroup(modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    Column(modifier.fillMaxWidth().clip(CoveShapes.lg).background(CoveTheme.extendedColors.card)) { content() }
}

/** The hairline between two rows of an [InsetGroup], starting after the row's leading tile. */
@Composable
internal fun InsetDivider(startIndent: Dp = 16.dp) {
    Box(Modifier.fillMaxWidth().padding(start = startIndent).height(Dp.Hairline).background(CoveTheme.extendedColors.border))
}

/** A small muted section label that sits outside (above) a group. [upper] writes it in capitals of the app language. */
@Composable
internal fun SectionLabel(text: String, modifier: Modifier = Modifier, upper: Boolean = false) {
    val shown = com.cove.chat.ui.components.t(text)
    Text(
        if (upper) AppLanguage.uppercase(shown) else shown,
        modifier = modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 16.dp, bottom = 6.dp),
        color = CoveTheme.extendedColors.textMuted, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, letterSpacing = 0.4.sp
    )
}

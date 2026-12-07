package com.cove.chat.ui.screens

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing

/** The account page uses one spacing step between blocks and a smaller one inside them. */
internal object AccountSpacing {
    val block = Spacing.md
    val inner = Spacing.xs
}

/** A small caption above a group; the label sits outside the group, never inside it. */
@Composable
internal fun GroupLabel(text: String, modifier: Modifier = Modifier) {
    Text(
        AppLanguage.uppercase(AppLanguage.translate(text)),
        color = CoveTheme.extendedColors.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold,
        modifier = modifier.padding(start = Spacing.xs, bottom = AccountSpacing.inner)
    )
}

/** One level of grouping: rows on a single surface, separated by hairlines. No nested cards. */
@Composable
internal fun FieldGroup(modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    val c = CoveTheme.extendedColors
    Column(
        modifier.fillMaxWidth().clip(CoveShapes.md).background(c.card).border(1.dp, c.border, CoveShapes.md)
    ) { content() }
}

@Composable
internal fun GroupDivider() {
    Box(Modifier.fillMaxWidth().height(1.dp).background(CoveTheme.extendedColors.border))
}

/** A borderless single-line row for use inside a [FieldGroup]. */
@Composable
internal fun GroupTextRow(
    value: String,
    onValueChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    placeholder: String = "",
    password: Boolean = false
) {
    val c = CoveTheme.extendedColors
    BasicTextField(
        value = value, onValueChange = onValueChange, singleLine = true,
        textStyle = TextStyle(color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, textDirection = TextDirection.Content),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        visualTransformation = if (password) PasswordVisualTransformation() else VisualTransformation.None,
        keyboardOptions = if (password) KeyboardOptions(keyboardType = androidx.compose.ui.text.input.KeyboardType.Password) else KeyboardOptions.Default,
        modifier = modifier.fillMaxWidth(),
        decorationBox = { inner ->
            Box(Modifier.fillMaxWidth().heightIn(min = 44.dp).padding(horizontal = Spacing.md), contentAlignment = Alignment.CenterStart) {
                if (value.isEmpty()) Text(placeholder, color = c.textMuted, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                inner()
            }
        }
    )
}

/** A text field that grows with its content; the counter lives inside its trailing bottom corner. */
@Composable
internal fun GrowingCountedField(value: String, onValueChange: (String) -> Unit, max: Int, placeholder: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    BasicTextField(
        value = value, onValueChange = { onValueChange(it.take(max)) },
        textStyle = TextStyle(color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, textDirection = TextDirection.Content),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        modifier = modifier.fillMaxWidth(),
        decorationBox = { inner ->
            Box(Modifier.fillMaxWidth().heightIn(min = 72.dp)) {
                Box(Modifier.fillMaxWidth().padding(start = Spacing.md, end = Spacing.md, top = Spacing.md, bottom = Spacing.xl)) {
                    if (value.isEmpty()) Text(placeholder, color = c.textMuted, fontSize = CoveType.body.fontSize, lineHeight = 20.sp)
                    inner()
                }
                // Pinned inside the trailing bottom corner; the reserved bottom padding keeps it clear of the text.
                Text(
                    com.cove.chat.ui.components.ltr("${value.length} / $max"), color = if (value.length >= max) MaterialTheme.colorScheme.error else c.textMuted,
                    fontSize = CoveType.caption.fontSize,
                    modifier = Modifier.align(Alignment.BottomEnd).padding(end = Spacing.md, bottom = Spacing.sm)
                )
            }
        }
    )
}

/** Labelled segments, one tap to choose. Each segment keeps its full label (two lines at most). */
@Composable
internal fun SegmentedChoice(options: List<Pair<String, String>>, selected: String, modifier: Modifier = Modifier, onSelect: (String) -> Unit) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    Row(
        modifier.fillMaxWidth().clip(CoveShapes.md).background(c.card).border(1.dp, c.border, CoveShapes.md).padding(Spacing.xxs),
        horizontalArrangement = Arrangement.spacedBy(Spacing.xxs)
    ) {
        options.forEach { (id, label) ->
            val on = id == selected
            Box(
                Modifier.weight(1f).heightIn(min = 44.dp).clip(CoveShapes.sm)
                    .background(if (on) primary.copy(alpha = 0.18f) else Color.Transparent)
                    .clickable { onSelect(id) }.padding(horizontal = Spacing.xxs),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    label, color = if (on) c.textPrimary else c.textMuted, fontSize = 12.sp, lineHeight = 14.sp,
                    fontWeight = if (on) FontWeight.Bold else FontWeight.Medium, textAlign = TextAlign.Center, maxLines = 2
                )
            }
        }
    }
}

/**
 * The page header: a short banner, the avatar overlapping its bottom edge with the name and @username beside it, then the
 * extra profile photos as a compact thumbnail row. [swatches] are the banner colours.
 */
@Composable
internal fun AccountHeader(
    userId: String, name: String, avatarId: String?, bannerColor: Color,
    swatches: List<String>, selectedSwatch: String, onSwatch: (String) -> Unit,
    gallery: List<String>, busy: Boolean, canAdd: Boolean,
    onAvatar: () -> Unit, onPhoto: (String) -> Unit, onAdd: () -> Unit,
    parse: (String) -> Color
) {
    val c = CoveTheme.extendedColors
    Column(Modifier.fillMaxWidth()) {
        Box(Modifier.fillMaxWidth().height(AvatarOverlap.total)) {
            Box(Modifier.fillMaxWidth().height(AvatarOverlap.banner).clip(CoveShapes.md).background(bannerColor)) {
                Row(
                    Modifier.align(Alignment.TopEnd).padding(Spacing.sm),
                    horizontalArrangement = Arrangement.spacedBy(Spacing.sm)
                ) {
                    swatches.forEach { hex ->
                        Box(
                            Modifier.size(20.dp).clip(CircleShape).background(parse(hex))
                                .border(2.dp, if (hex.equals(selectedSwatch, true)) Color.White else Color.Black.copy(alpha = 0.18f), CircleShape)
                                .clickable { onSwatch(hex) }
                        )
                    }
                }
            }
            Row(
                Modifier.align(Alignment.BottomStart).fillMaxWidth().height(AvatarOverlap.rowHeight).padding(horizontal = Spacing.md),
                verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(Spacing.md)
            ) {
                Box(
                    Modifier.size(AvatarOverlap.avatar + 6.dp).clip(CircleShape).background(MaterialTheme.colorScheme.background).clickable(enabled = gallery.isNotEmpty(), onClick = onAvatar),
                    contentAlignment = Alignment.Center
                ) { UserAvatar(userId, size = AvatarOverlap.avatar, avatarId = avatarId) }
                // Starts just below the banner edge so the text never straddles it.
                Column(Modifier.weight(1f).padding(top = AvatarOverlap.nameTop)) {
                    Text(name, color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(com.cove.chat.ui.components.ltr("@$name"), color = c.textMuted, fontSize = CoveType.label.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
        Row(
            Modifier.fillMaxWidth().padding(top = AccountSpacing.block).horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalAlignment = Alignment.CenterVertically
        ) {
            gallery.forEachIndexed { i, photoId ->
                Box(
                    Modifier.size(36.dp).clip(CircleShape)
                        .border(2.dp, if (i == 0) MaterialTheme.colorScheme.primary else Color.Transparent, CircleShape)
                        .clickable(enabled = !busy) { onPhoto(photoId) },
                    contentAlignment = Alignment.Center
                ) { UserAvatar(userId, size = 32.dp, avatarId = photoId) }
            }
            if (canAdd) {
                Box(
                    Modifier.size(36.dp).clip(CircleShape).border(1.dp, c.border, CircleShape).clickable(enabled = !busy, onClick = onAdd),
                    contentAlignment = Alignment.Center
                ) {
                    if (busy) CircularProgressIndicator(strokeWidth = 2.dp, modifier = Modifier.size(16.dp))
                    else Icon(Icons.Outlined.Add, com.cove.chat.ui.components.t("Add photo"), tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                }
            }
        }
    }
}

internal object AvatarOverlap {
    val avatar = 64.dp
    val banner = 84.dp
    /** The avatar overlaps the banner's bottom edge by half its height (the ring adds 3dp on each side). */
    private val overlap = avatar / 2
    val rowHeight = avatar / 2 + 4.dp + 50.dp
    val total = banner - overlap + rowHeight
    /** Distance from the top of the avatar row to just under the banner edge. */
    val nameTop = overlap + 4.dp
}

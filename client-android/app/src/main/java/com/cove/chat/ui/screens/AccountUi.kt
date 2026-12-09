@file:OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class)

package com.cove.chat.ui.screens

import androidx.compose.foundation.background
import com.cove.chat.ui.icons.CoveStyledIcons
import androidx.compose.foundation.border
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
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
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.UserAvatar
import androidx.compose.foundation.layout.offset
import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Spacing

/** The account page uses one spacing step between blocks and a smaller one inside them. */
internal object AccountSpacing {
    val block = Spacing.lg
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

/** One level of grouping: rows on a single surface, separated by hairlines. No border, no nested cards. */
@Composable
internal fun FieldGroup(modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    Column(modifier.fillMaxWidth().clip(CoveShapes.md).background(CoveTheme.extendedColors.card)) { content() }
}

@Composable
internal fun GroupDivider() {
    Box(Modifier.fillMaxWidth().padding(horizontal = Spacing.md).height(1.dp).background(CoveTheme.extendedColors.border.copy(alpha = 0.6f)))
}

/** The physical alignment of an input inside a row: toward the end of the layout (the row's label is at the start). */
@Composable
private fun inputEndAlign(): TextAlign = if (LocalLayoutDirection.current == LayoutDirection.Rtl) TextAlign.Left else TextAlign.Right

/** A settings row: the label at the start, an inline borderless input at the end ("Username ........ demo"). */
@Composable
internal fun GroupInputRow(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    modifier: Modifier = Modifier,
    placeholder: String = "",
    password: Boolean = false
) {
    val c = CoveTheme.extendedColors
    var focused by androidx.compose.runtime.remember { androidx.compose.runtime.mutableStateOf(false) }
    val style = TextStyle(color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, textDirection = TextDirection.Content, textAlign = inputEndAlign())
    Row(
        modifier.fillMaxWidth().heightIn(min = 48.dp).padding(horizontal = Spacing.md, vertical = Spacing.xs),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.md)
    ) {
        Text(label, color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, fontWeight = FontWeight.Medium, maxLines = 1)
        BasicTextField(
            value = value, onValueChange = onValueChange, singleLine = true, textStyle = style,
            cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
            visualTransformation = if (password) PasswordVisualTransformation() else VisualTransformation.None,
            keyboardOptions = if (password) KeyboardOptions(keyboardType = androidx.compose.ui.text.input.KeyboardType.Password) else KeyboardOptions.Default,
            modifier = Modifier.weight(1f).onFocusChanged { focused = it.isFocused },
            decorationBox = { inner ->
                Box(Modifier.fillMaxWidth().border(if (focused) 2.dp else 1.dp, com.cove.chat.ui.components.FieldStyle.edge(c, focused), RoundedCornerShape(8.dp)).padding(horizontal = 10.dp, vertical = 8.dp), contentAlignment = Alignment.CenterEnd) {
                    if (value.isEmpty()) Text(placeholder, color = c.textMuted, style = style, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.fillMaxWidth())
                    inner()
                }
            }
        )
    }
}

/** A text field that grows with its content; the counter lives inside its trailing bottom corner. */
@Composable
internal fun GrowingCountedField(value: String, onValueChange: (String) -> Unit, max: Int, placeholder: String, modifier: Modifier = Modifier) {
    val c = CoveTheme.extendedColors
    var focused by androidx.compose.runtime.remember { androidx.compose.runtime.mutableStateOf(false) }
    BasicTextField(
        value = value, onValueChange = { onValueChange(it.take(max)) },
        textStyle = TextStyle(color = c.textPrimary, fontSize = CoveType.body.fontSize, lineHeight = 20.sp, textDirection = TextDirection.Content),
        cursorBrush = SolidColor(MaterialTheme.colorScheme.primary),
        modifier = modifier.fillMaxWidth().onFocusChanged { focused = it.isFocused },
        decorationBox = { inner ->
            Box(Modifier.fillMaxWidth().heightIn(min = 72.dp).border(if (focused) 2.dp else 1.dp, com.cove.chat.ui.components.FieldStyle.edge(c, focused), RoundedCornerShape(12.dp))) {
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

@Composable
private fun statusIcon(id: String): ImageVector = when (id) {
    "auto" -> CoveStyledIcons.Sparkles
    "online" -> CoveStyledIcons.Dot
    "away" -> CoveStyledIcons.Moon
    "dnd" -> CoveStyledIcons.MinusCircle
    else -> CoveStyledIcons.EyeOff
}

/**
 * Presence as five labelled cells, the icon above its name (like the web picker). Each label is centred on at most two
 * lines, so "Do Not Disturb" breaks cleanly into "Do Not" / "Disturb".
 */
@Composable
internal fun StatusPicker(options: List<Pair<String, String>>, selected: String, modifier: Modifier = Modifier, onSelect: (String) -> Unit) {
    val c = CoveTheme.extendedColors
    val scheme = MaterialTheme.colorScheme
    Row(
        modifier.fillMaxWidth().height(androidx.compose.foundation.layout.IntrinsicSize.Min).clip(CoveShapes.md).background(scheme.secondary.copy(alpha = 0.5f)).padding(Spacing.xxs),
        horizontalArrangement = Arrangement.spacedBy(Spacing.xxs)
    ) {
        options.forEach { (id, label) ->
            val on = id == selected
            val tint = when (id) {
                "auto" -> c.link
                "online" -> c.success
                "away" -> c.warning
                "dnd" -> scheme.error
                else -> c.textMuted
            }
            Column(
                Modifier.weight(1f).fillMaxHeight().clip(CoveShapes.sm)
                    .then(if (on) Modifier.background(scheme.primary.copy(alpha = 0.2f)).border(1.dp, scheme.primary, CoveShapes.sm) else Modifier)
                    .clickable { onSelect(id) }.padding(horizontal = 2.dp, vertical = Spacing.sm),
                horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(Spacing.xs, Alignment.CenterVertically)
            ) {
                Icon(statusIcon(id), null, tint = tint, modifier = Modifier.size(16.dp))
                Text(
                    label, color = if (on) c.textPrimary else c.textMuted, fontSize = 11.sp, lineHeight = 13.sp,
                    fontWeight = if (on) FontWeight.SemiBold else FontWeight.Medium, textAlign = TextAlign.Center, maxLines = 2, modifier = Modifier.fillMaxWidth()
                )
            }
        }
    }
}

/** "Unsaved changes" with Reset and Save: the single save strip, shown only while something differs from the server. */
@Composable
internal fun UnsavedStrip(saving: Boolean, onReset: () -> Unit, onSave: () -> Unit) {
    val c = CoveTheme.extendedColors
    Row(
        Modifier.fillMaxWidth().clip(CoveShapes.md).background(c.accent.copy(alpha = 0.4f)).padding(horizontal = Spacing.md, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.sm)
    ) {
        Text("Unsaved changes", color = c.textPrimary, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
        CoveButton("Reset", onClick = onReset, variant = ButtonVariant.Ghost, size = ButtonSize.Sm, enabled = !saving)
        CoveButton("Save changes", onClick = onSave, size = ButtonSize.Sm, loading = saving)
    }
}

/**
 * The page header, one card (web `account-tab.tsx`): the banner is its top with a small "Banner colour" chip in the corner,
 * the 80dp avatar overlaps the banner's bottom edge with a 3dp cut-out ring in the card colour and a small camera badge at
 * its bottom-end corner, and the name and "@username · server" sit beside it under the banner edge. Below the card, only with
 * two or more photos, a compact thumbnail row. Tapping the avatar changes the photo; the small badge on its top corner views
 * it and the one on its start corner removes it.
 */
@Composable
internal fun AccountHeader(
    userId: String, name: String, avatarId: String?, bannerColor: Color,
    gallery: List<String>, busy: Boolean, canAdd: Boolean,
    onBanner: () -> Unit, onAvatar: () -> Unit, onView: () -> Unit, onRemove: () -> Unit,
    onPhoto: (String) -> Unit, onAdd: () -> Unit,
    domain: String? = null
) {
    val c = CoveTheme.extendedColors
    val scheme = MaterialTheme.colorScheme
    val card = c.card
    Column(Modifier.fillMaxWidth()) {
        Box(
            Modifier.fillMaxWidth().height(AvatarOverlap.total).clip(CoveShapes.lg).background(card)
                .border(1.dp, c.border.copy(alpha = 0.6f), CoveShapes.lg)
        ) {
            Box(Modifier.fillMaxWidth().height(AvatarOverlap.banner).background(bannerColor).clickable(onClick = onBanner)) {
                Row(
                    Modifier.align(Alignment.TopEnd).padding(Spacing.sm).clip(CoveShapes.sm).background(Color.Black.copy(alpha = 0.4f))
                        .padding(horizontal = Spacing.sm, vertical = 3.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(Spacing.xs)
                ) {
                    Icon(CoveStyledIcons.Palette, null, tint = Color.White, modifier = Modifier.size(12.dp))
                    Text("Banner colour", color = Color.White, fontSize = 11.sp, fontWeight = FontWeight.SemiBold, maxLines = 1)
                }
            }
            Row(
                Modifier.align(Alignment.BottomStart).fillMaxWidth().height(AvatarOverlap.rowHeight).padding(horizontal = Spacing.lg),
                verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(Spacing.lg)
            ) {
                Box(Modifier.size(AvatarOverlap.ring)) {
                    // The ring is the card colour, so the avatar reads as cut out of the banner.
                    Box(
                        Modifier.size(AvatarOverlap.ring).clip(CircleShape).background(card).padding(AvatarOverlap.ringWidth).clip(CircleShape)
                            .clickable(enabled = !busy, onClick = onAvatar),
                        contentAlignment = Alignment.Center
                    ) {
                        UserAvatar(userId, size = AvatarOverlap.avatar, avatarId = avatarId)
                        if (busy) {
                            Box(Modifier.size(AvatarOverlap.avatar).clip(CircleShape).background(Color.Black.copy(alpha = 0.6f)), contentAlignment = Alignment.Center) {
                                CircularProgressIndicator(strokeWidth = 2.dp, color = Color.White, modifier = Modifier.size(22.dp))
                            }
                        }
                    }
                    // Camera badge: nothing is drawn over the picture itself.
                    if (!busy) Box(
                        Modifier.align(Alignment.BottomEnd).offset(x = 2.dp, y = 2.dp).size(AvatarOverlap.badge).clip(CircleShape).background(card)
                            .padding(AvatarOverlap.ringWidth).clip(CircleShape).background(scheme.secondary),
                        contentAlignment = Alignment.Center
                    ) { Icon(CoveStyledIcons.Camera, com.cove.chat.ui.components.t("Change photo"), tint = scheme.onSecondary, modifier = Modifier.size(13.dp)) }
                    if (avatarId != null && !busy) {
                        AvatarBadge(CoveStyledIcons.Maximize, com.cove.chat.ui.components.t("View photo"), scheme.surface, Color.White, Modifier.align(Alignment.TopEnd), onView, overlay = true)
                        AvatarBadge(CoveStyledIcons.Trash, com.cove.chat.ui.components.t("Remove photo"), scheme.error, scheme.onError, Modifier.align(Alignment.TopStart), onRemove)
                    }
                }
                // Starts just below the banner edge so the text never straddles it.
                Column(Modifier.weight(1f).padding(top = AvatarOverlap.nameTop)) {
                    Text(name, color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(
                        com.cove.chat.ui.components.ltr("@$name" + if (!domain.isNullOrBlank()) " · $domain" else ""),
                        color = c.textMuted, fontSize = CoveType.label.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis
                    )
                }
            }
        }
        if (gallery.size >= 2) {
            Row(
                Modifier.fillMaxWidth().padding(top = Spacing.md).horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(Spacing.sm), verticalAlignment = Alignment.CenterVertically
            ) {
                gallery.forEachIndexed { i, photoId ->
                    Box(
                        Modifier.size(40.dp).clip(CircleShape)
                            .border(2.dp, if (i == 0) scheme.primary else c.border, CircleShape)
                            .clickable(enabled = !busy) { onPhoto(photoId) },
                        contentAlignment = Alignment.Center
                    ) { UserAvatar(userId, size = 36.dp, avatarId = photoId) }
                }
                if (canAdd) {
                    Box(
                        Modifier.size(40.dp).clip(CircleShape).border(1.dp, c.border, CircleShape).clickable(enabled = !busy, onClick = onAdd),
                        contentAlignment = Alignment.Center
                    ) { Icon(CoveStyledIcons.Plus, com.cove.chat.ui.components.t("Add photo"), tint = scheme.primary, modifier = Modifier.size(20.dp)) }
                }
            }
        }
    }
}

/** A small round action badge on the avatar edge. */
@Composable
private fun AvatarBadge(icon: ImageVector, description: String, background: Color, tint: Color, modifier: Modifier, onClick: () -> Unit, overlay: Boolean = false) {
    Box(
        modifier.size(24.dp).clip(CircleShape).background(MaterialTheme.colorScheme.surface).padding(2.dp).clip(CircleShape)
            .background(if (overlay) Color.Black.copy(alpha = 0.7f) else background).clickable(onClick = onClick),
        contentAlignment = Alignment.Center
    ) { Icon(icon, description, tint = tint, modifier = Modifier.size(12.dp)) }
}

internal object AvatarOverlap {
    /** The avatar with its ring: 80dp, the ring 3dp of it. */
    val ring = 80.dp
    val ringWidth = 3.dp
    val avatar = ring - ringWidth * 2
    /** The camera badge, ring included. */
    val badge = 28.dp
    val banner = 96.dp
    /** The avatar overlaps the banner's bottom edge by half its height. */
    private val overlap = ring / 2
    /** Avatar row: the whole avatar (its top half is over the banner) plus 16dp under it. */
    val rowHeight = ring + 16.dp
    val total = banner - overlap + rowHeight
    /** Distance from the top of the avatar row to just under the banner edge. */
    val nameTop = overlap + 6.dp
}

/** The banner colour picker, opened from the chip in the banner corner. */
@Composable
internal fun BannerColorSheet(swatches: List<String>, selected: String, parse: (String) -> Color, onPick: (String) -> Unit, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    ModalBottomSheet(onDismissRequest = onDismiss, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true), containerColor = MaterialTheme.colorScheme.surface) {
        Column(Modifier.fillMaxWidth().padding(horizontal = Spacing.lg).padding(bottom = Spacing.xl), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
            Text("Banner colour", color = c.textPrimary, fontSize = CoveType.title.fontSize, fontWeight = FontWeight.Bold)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(Spacing.md), verticalArrangement = Arrangement.spacedBy(Spacing.md)) {
                swatches.forEach { hex ->
                    val on = hex.equals(selected, true)
                    Box(
                        Modifier.size(44.dp).clip(CircleShape).background(parse(hex))
                            .border(if (on) 3.dp else 1.dp, if (on) c.textPrimary else c.border, CircleShape)
                            .clickable { onPick(hex) },
                        contentAlignment = Alignment.Center
                    ) { if (on) Icon(CoveStyledIcons.Check, null, tint = Color.White, modifier = Modifier.size(22.dp)) }
                }
            }
            Spacer(Modifier.width(1.dp))
        }
    }
}

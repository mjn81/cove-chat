package com.cove.chat.ui.screens

import com.cove.chat.ui.theme.CoveShapes
import com.cove.chat.ui.icons.CoveStyledIcons
import com.cove.chat.ui.theme.CoveType
import com.cove.chat.ui.theme.Radius
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.CoveListRow
import com.cove.chat.ui.theme.Spacing
import androidx.compose.material3.MaterialTheme
import kotlinx.coroutines.launch
import kotlinx.coroutines.delay
import android.os.SystemClock
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.produceState
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.Canvas
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.RepeatMode
import com.cove.chat.CoveApp
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.draw.rotate
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.interaction.PressInteraction
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.animation.togetherWith
import androidx.compose.animation.scaleOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.shrinkVertically
import androidx.compose.animation.fadeOut
import androidx.compose.animation.fadeIn
import androidx.compose.animation.expandVertically
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import com.cove.chat.ui.components.t
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.style.TextDirection
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.mirrorInRtl
import com.cove.chat.ui.theme.CoveTheme

/** What the reply/edit banner above the input shows. [messageId] lets a tap on the banner jump to the original. */
class InputContext(val isEdit: Boolean, val author: String, val snippet: String, val messageId: String? = null)


/**
 * Colours of a composer. The main chat uses the app theme ([chatComposerPalette]); Whisper passes its own darker
 * palette so both chats share one component and stay visually consistent.
 */
class ComposerPalette(
    val card: Color, val border: Color, val focusBorder: Color, val text: Color, val muted: Color,
    val accent: Color, val onAccent: Color, val popover: Color
)

/** The main chat's palette, derived from the active theme. */
@Composable
fun chatComposerPalette(): ComposerPalette {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    return ComposerPalette(c.card, com.cove.chat.ui.components.FieldStyle.rest(c), com.cove.chat.ui.components.FieldStyle.focusRing(c), c.textPrimary, c.textMuted, primary, MaterialTheme.colorScheme.onPrimary, c.popover)
}

private val FieldShape = RoundedCornerShape(24.dp)

/**
 * The composer's one text style, shared by the field and its placeholder. The app's face (Vazirmatn) covers Persian,
 * Arabic and Latin; other scripts fall back to the system. The line box is centred and the font padding removed so the
 * text sits on the centre line of the 48dp icon buttons beside it.
 */
private val composerTextStyle = TextStyle(
    fontFamily = com.cove.chat.ui.theme.CoveFontFamily,
    fontSize = 16.sp, lineHeight = 24.sp, textDirection = TextDirection.Content,
    lineHeightStyle = LineHeightStyle(LineHeightStyle.Alignment.Center, LineHeightStyle.Trim.None),
    platformStyle = androidx.compose.ui.text.PlatformTextStyle(includeFontPadding = false)
)

/**
 * Telegram-style message composer shared by the chat and Whisper. One rounded pill holds the reply strip, the emoji
 * toggle, the text and the attach button; a separate round button on its end is a mic while the field is empty (hold
 * = push-to-talk, slide towards the start edge = cancel, slide up = lock, short tap = hands-free) and a send
 * button once there is text, swapping with a short scale animation. The emoji panel replaces the keyboard instead of
 * stacking with it, at the keyboard's own height so the layout does not jump. Emoji insert at the cursor and the
 * most recent ones are remembered.
 *
 * @param placeholder hint text; defaults to "Message <targetLabel>".
 * @param onAttach when set, the paperclip calls it instead of opening the built-in attachment sheet (Whisper has its own).
 */
@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.ExperimentalFoundationApi::class)
@Composable
fun ChatInputBar(
    input: String,
    onInputChange: (String) -> Unit,
    targetLabel: String,
    context: InputContext?,
    onCancelContext: () -> Unit,
    onJumpToContext: () -> Unit = {},
    uploading: Boolean,
    recording: Boolean,
    elapsedSeconds: Int,
    onSend: () -> Unit,
    onPickMedia: () -> Unit = {},
    onPickAudio: () -> Unit = {},
    onPickFile: () -> Unit = {},
    onStartRecording: () -> Unit,
    onCancelRecording: () -> Unit,
    onFinishRecording: () -> Unit,
    onVideo: () -> Unit = {},
    onStopRecording: (() -> Unit)? = null,
    liveLevels: List<Int> = emptyList(),
    pendingVoice: VoiceRecorder.Result? = null,
    onSendPendingVoice: (VoiceRecorder.Result) -> Unit = {},
    onDiscardPendingVoice: () -> Unit = {},
    palette: ComposerPalette = chatComposerPalette(),
    placeholder: String = "Message $targetLabel",
    onAttach: (() -> Unit)? = null,
    /** Sticker picking; null hides the Stickers tab (Whisper has no stickers). */
    onSendSticker: ((packId: String, item: com.cove.chat.data.model.PackItem) -> Unit)? = null,
    /** Sends a picked GIF; the panel adds its GIFs tab only if the server has the picker on. */
    onSendGif: ((com.cove.chat.data.model.GifResult) -> Unit)? = null,
    /** Opens the Create poll form; null hides the Poll entry (Whisper, and chats shared with another server). */
    onPoll: (() -> Unit)? = null,
    /** Opens the Schedule dialog for the typed text (long-press on Send); null hides the option (Whisper, edits, shared chats). */
    onSchedule: (() -> Unit)? = null,
    /** How many scheduled messages of this chat are pending; above 0 a button with a badge opens their list. */
    scheduledCount: Int = 0,
    onOpenScheduled: () -> Unit = {},
    /** Slow mode: seconds a plain member still has to wait; above 0 the send button is disabled and shows the countdown. */
    slowModeWaitSeconds: Int = 0,
    /** The text field gained or lost focus (the chat uses it to sync the draft and not to overwrite typing). */
    onFocusChange: (Boolean) -> Unit = {}
) {
    val c = CoveTheme.extendedColors
    val density = LocalDensity.current
    val haptic = LocalHapticFeedback.current
    val keyboard = LocalSoftwareKeyboardController.current
    val prefs = CoveApp.instance.preferencesManager
    var sheetOpen by remember { mutableStateOf(false) }
    var emojiOpen by remember { mutableStateOf(false) }
    var locked by remember { mutableStateOf(false) }
    var dragHint by remember { mutableStateOf(0f) } // 0..1: how close the hold gesture is to cancelling
    var focused by remember { mutableStateOf(false) }
    var lockHint by remember { mutableStateOf(0f) } // 0..1: how far the mic has been slid up towards locking
    var discarding by remember { mutableStateOf(false) }
    var scheduleMenu by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val discardT by animateFloatAsState(if (discarding) 1f else 0f, tween(280), label = "discard")
    // The field keeps its own selection so emoji land at the cursor; the parent still owns the plain text.
    var field by remember { mutableStateOf(TextFieldValue(input)) }
    // The last text both sides agreed on. Only a value the parent changed by itself (send, edit, a draft) replaces the
    // field. This is decided during composition: an effect runs later and would put back an older value over characters
    // typed in the meantime.
    val synced = remember { arrayOf(input) }
    if (input != synced[0]) {
        synced[0] = input
        if (input != field.text) field = TextFieldValue(input, TextRange(input.length))
    }

    // Remember the keyboard's height so the emoji panel can take exactly its place.
    val imeBottom = WindowInsets.ime.getBottom(density)
    var keyboardDp by rememberSaveable { mutableStateOf(280f) }
    LaunchedEffect(imeBottom) { if (imeBottom > 0) keyboardDp = with(density) { imeBottom.toDp().value }.coerceIn(220f, 420f) }

    val hasText = input.isNotBlank()
    val canSend = hasText && !uploading && slowModeWaitSeconds == 0
    val rtl = AppLanguage.isRtl
    val borderColor by animateColorAsState(if (focused) palette.focusBorder else palette.border, tween(150), label = "composerBorder")
    LaunchedEffect(recording) { if (!recording) { locked = false; dragHint = 0f; lockHint = 0f } }

    // Cancel plays a short shrink-and-fade (the recording collapses away) before the recording is dropped.
    fun cancelAnimated() {
        if (discarding) return
        discarding = true
        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
        scope.launch { delay(300); onCancelRecording(); discarding = false }
    }

    fun insert(s: String) {
        val sel = field.selection
        val text = field.text.replaceRange(sel.min, sel.max, s)
        field = TextFieldValue(text, TextRange(sel.min + s.length))
        synced[0] = text
        onInputChange(text)
    }

    if (sheetOpen) {
        AttachmentSheet(
            listOfNotNull(
                AttachAction(CoveStyledIcons.Image, "Photo or Video", Color(0xFF6EA8F0), onPickMedia),
                AttachAction(CoveStyledIcons.Music, "Audio", Color(0xFFEC86AE), onPickAudio),
                AttachAction(CoveStyledIcons.FileText, "Document / File", Color(0xFF4FC9BA), onPickFile),
                AttachAction(CoveStyledIcons.Video, "Video message", Color(0xFFA594F9), onVideo),
                onPoll?.let { AttachAction(CoveStyledIcons.Poll, "Poll", Color(0xFFF2A45B), it) }
            ),
            container = palette.popover, accent = palette.accent, labelColor = palette.text, onDismiss = { sheetOpen = false }
        )
    }

    Column(Modifier.fillMaxWidth().padding(start = Spacing.sm, end = Spacing.sm, top = Spacing.xs, bottom = Spacing.sm)) {
        Row(verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(Spacing.xs)) {
            Column(
                Modifier.weight(1f).clip(FieldShape).background(palette.card).border(1.dp, borderColor, FieldShape).animateContentSize(tween(150))
            ) {
                // Keep the last context while the strip animates out, otherwise its text would vanish before it collapses.
                var lastContext by remember { mutableStateOf(context) }
                if (context != null) lastContext = context
                AnimatedVisibility(
                    visible = context != null,
                    enter = expandVertically(tween(200)) + fadeIn(tween(200)),
                    exit = shrinkVertically(tween(160)) + fadeOut(tween(120))
                ) {
                    lastContext?.let { ReplyBanner(it, palette, onCancelContext, onJumpToContext) }
                }

                Row(verticalAlignment = Alignment.Bottom) {
                    if (pendingVoice != null) {
                        VoicePreview(pendingVoice, palette, onDiscardPendingVoice, onSendPendingVoice)
                    } else if (recording) {
                        RecordingRow(palette, locked, rtl, dragHint, discardT, liveLevels, ::cancelAnimated, onStopRecording, Modifier.weight(1f))
                    } else {
                        CoveIconButton(
                            if (emojiOpen) CoveStyledIcons.Keyboard else CoveStyledIcons.Smile, if (emojiOpen) "Show keyboard" else "Add emoji",
                            { if (emojiOpen) { emojiOpen = false; keyboard?.show() } else { emojiOpen = true; keyboard?.hide() } },
                            tint = if (emojiOpen) palette.accent else palette.muted, size = 48.dp, iconSize = 24.dp
                        )
                        // One 48dp line like the icon buttons around it: the field, its placeholder and the icons all sit on
                        // the same centre line. The placeholder uses exactly the field's text style (same face, 24sp line,
                        // centred in the line box, no font padding), otherwise its glyphs sit a pixel or two off.
                        Box(Modifier.weight(1f).heightIn(min = 48.dp, max = 174.dp).padding(vertical = 12.dp), contentAlignment = Alignment.CenterStart) {
                            if (field.text.isEmpty()) {
                                Text(
                                    placeholder, color = palette.muted, style = composerTextStyle,
                                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.fillMaxWidth()
                                )
                            }
                            val press = remember { MutableInteractionSource() }
                            // Tapping the field while the emoji panel is open hands the space back to the keyboard.
                            LaunchedEffect(press) { press.interactions.collect { if (it is PressInteraction.Press) emojiOpen = false } }
                            BasicTextField(
                                value = field,
                                onValueChange = { field = it; if (it.text != synced[0]) { synced[0] = it.text; onInputChange(it.text) } },
                                textStyle = composerTextStyle.copy(color = palette.text),
                                cursorBrush = SolidColor(palette.accent),
                                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences),
                                maxLines = 6,
                                interactionSource = press,
                                modifier = Modifier.fillMaxWidth().onFocusChanged { focused = it.isFocused; onFocusChange(it.isFocused) }
                            )
                        }
                        if (scheduledCount > 0) Box(Modifier.size(48.dp).clip(CircleShape).clickable(role = androidx.compose.ui.semantics.Role.Button, onClickLabel = t("Scheduled messages")) { onOpenScheduled() }, contentAlignment = Alignment.Center) {
                            Icon(CoveStyledIcons.Clock, t("Scheduled messages"), tint = palette.accent, modifier = Modifier.size(24.dp))
                            com.cove.chat.ui.components.CoveBadge(scheduledCount, brand = false, modifier = Modifier.align(Alignment.TopEnd).padding(top = 6.dp, end = 4.dp))
                        }
                        Box(Modifier.size(48.dp).clip(CircleShape).clickable(enabled = !uploading) {
                            emojiOpen = false
                            if (onAttach != null) onAttach() else sheetOpen = true
                        }, contentAlignment = Alignment.Center) {
                            if (uploading) CircularProgressIndicator(color = palette.accent, strokeWidth = 2.dp, modifier = Modifier.size(22.dp))
                            else Icon(CoveStyledIcons.Attach, "Add attachment", tint = palette.muted, modifier = Modifier.size(24.dp).rotate(45f))
                        }
                    }
                }
            }

            // One trailing button: send when there is text (or while a locked recording is running), mic otherwise.
            val showSend = hasText || (recording && locked)
            if (pendingVoice == null) Box(contentAlignment = Alignment.Center) {
                val sendT by animateFloatAsState(if (showSend) 1f else 0f, tween(160), label = "micSendSwap")
                // The mic stays composed for the whole gesture. Swapping it out when the recording locks would cancel
                // the drag under the finger, and a clipping container (AnimatedContent) cut off the part of the mic
                // that follows the finger outside its 48dp slot, which is what made it look misplaced.
                Box(Modifier.graphicsLayer { alpha = 1f - sendT; scaleX = 1f - 0.5f * sendT; scaleY = 1f - 0.5f * sendT }) {
                    MicButton(
                        enabled = !uploading && !showSend, recording = recording, rtl = rtl, palette = palette,
                        level = (liveLevels.lastOrNull() ?: 0) / 100f,
                        onStart = { emojiOpen = false; haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove); onStartRecording() },
                        onCancel = ::cancelAnimated, onFinish = onFinishRecording,
                        onLock = { locked = true; haptic.performHapticFeedback(HapticFeedbackType.LongPress) },
                        onDrag = { dragHint = it }, onLockHint = { lockHint = it }
                    )
                }
                if (sendT > 0f) {
                    // Send and its options read as one control (web `send-split`): one pill, parts clipped by it so a press
                    // never spills out. Without scheduling (edits, attachments, Whisper) it is the plain send button.
                    val split = onSchedule != null && !recording
                    val sendActive = canSend || recording
                    val tint = if (sendActive || slowModeWaitSeconds == 0) c.link else palette.muted
                    Row(
                        Modifier.graphicsLayer { alpha = sendT; scaleX = 0.5f + 0.5f * sendT; scaleY = 0.5f + 0.5f * sendT }
                            .height(44.dp).clip(CircleShape).background(c.link.copy(alpha = if (split) 0.16f else 0f)),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(
                            Modifier.fillMaxHeight().widthIn(min = 44.dp).padding(horizontal = if (slowModeWaitSeconds > 0 && !recording) 8.dp else 0.dp)
                                .alpha(if (sendActive) 1f else 0.5f)
                                .combinedClickable(
                                    enabled = showSend && sendActive,
                                    role = androidx.compose.ui.semantics.Role.Button,
                                    onClickLabel = t(if (recording) "Send voice message" else "Send message"),
                                    onClick = {
                                        haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                        if (recording) onFinishRecording() else onSend()
                                    },
                                    onLongClick = if (split) ({
                                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                        scheduleMenu = true
                                    }) else null
                                ),
                            contentAlignment = Alignment.Center
                        ) {
                            if (slowModeWaitSeconds > 0 && !recording) Text(com.cove.chat.data.model.SlowModeLogic.countdownLabel(slowModeWaitSeconds), color = palette.muted, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                            else Icon(CoveStyledIcons.Send, null, tint = tint, modifier = Modifier.size(24.dp))
                        }
                        if (split) {
                            Box(Modifier.fillMaxHeight().width(1.dp).background(c.link.copy(alpha = 0.28f)))
                            Box(
                                Modifier.fillMaxHeight().width(28.dp).alpha(if (canSend) 1f else 0.5f)
                                    .clickable(enabled = canSend, role = androidx.compose.ui.semantics.Role.Button, onClickLabel = t("More send options")) { scheduleMenu = true },
                                contentAlignment = Alignment.Center
                            ) { Icon(CoveStyledIcons.ChevronDown, null, tint = c.link, modifier = Modifier.size(16.dp)) }
                        }
                    }
                }
                if (onSchedule != null) DropdownMenu(expanded = scheduleMenu, onDismissRequest = { scheduleMenu = false }, containerColor = palette.popover) {
                    DropdownMenuItem(
                        text = { Text("Schedule message", color = palette.text) },
                        leadingIcon = { Icon(CoveStyledIcons.Clock, null, tint = palette.accent) },
                        enabled = canSend,
                        onClick = { scheduleMenu = false; onSchedule() }
                    )
                }
                // The capsule floats above the mic. As a plain child it is taller than the mic's 48dp slot, which made the
                // slot (and with it the whole input row) grow while recording and pushed the chat up. A fixed 48dp holder
                // with an unbounded child keeps the layout size constant.
                if (recording && !locked) Box(Modifier.align(Alignment.TopCenter).size(48.dp)) {
                    LockCapsule(lockHint, palette, Modifier.wrapContentSize(Alignment.TopCenter, unbounded = true).offset(y = (-116).dp))
                }
            }
        }

        if (emojiOpen && !recording) {
            Spacer(Modifier.height(6.dp))
            EmojiStickerPanel(height = keyboardDp.dp, onEmoji = { insert(it) }, onSticker = onSendSticker?.let { send -> { p, i -> send(p, i) } }, onDismiss = { emojiOpen = false; keyboard?.show() }, onGif = onSendGif)
        }
    }
}

/**
 * Mic button with the gesture state machine: press starts recording and the button grows and follows the finger;
 * releasing after a long press sends, releasing after a short tap locks it hands-free, sliding towards the start edge
 * past 80dp cancels, sliding up past 64dp locks (the lock capsule above fills as you go).
 */
@Composable
private fun MicButton(
    enabled: Boolean, recording: Boolean, rtl: Boolean, palette: ComposerPalette, level: Float,
    onStart: () -> Unit, onCancel: () -> Unit, onFinish: () -> Unit, onLock: () -> Unit, onDrag: (Float) -> Unit, onLockHint: (Float) -> Unit
) {
    val density = LocalDensity.current
    val cancelPx = with(density) { 80.dp.toPx() }
    val lockPx = with(density) { 64.dp.toPx() }
    val currentEnabled by rememberUpdatedState(enabled)
    val start by rememberUpdatedState(onStart)
    val cancel by rememberUpdatedState(onCancel)
    val finish by rememberUpdatedState(onFinish)
    val lock by rememberUpdatedState(onLock)
    val drag by rememberUpdatedState(onDrag)
    val lockHint by rememberUpdatedState(onLockHint)
    var offset by remember { mutableStateOf(Offset.Zero) }
    // Spring overshoot on press, like Telegram's mic growing under the finger.
    val scale by animateFloatAsState(
        if (recording) 1.3f else 1f, spring(dampingRatio = 0.5f, stiffness = 500f), label = "micScale"
    )
    // The halo follows the voice: a short tween smooths the level samples (about 10 per second) into a steady swell.
    val halo by animateFloatAsState(if (recording) level.coerceIn(0f, 1f) else 0f, tween(110), label = "micHalo")
    val haloColor = MaterialTheme.colorScheme.error
    // The touch target stays put and only the visual follows the finger; moving the target itself would shift the
    // coordinates the gesture is measured in.
    Box(
        Modifier.size(48.dp)
            .pointerInput(rtl, cancelPx, lockPx) {
                awaitEachGesture {
                    val down = awaitFirstDown()
                    if (!currentEnabled) return@awaitEachGesture
                    down.consume()
                    start()
                    val t0 = System.currentTimeMillis()
                    var resolved = false
                    while (true) {
                        val ev = awaitPointerEvent()
                        val ch = ev.changes.firstOrNull { it.id == down.id } ?: break
                        val dx = ch.position.x - down.position.x
                        val dy = ch.position.y - down.position.y
                        val towardsCancel = if (rtl) dx else -dx
                        if (!resolved) {
                            offset = Offset((if (rtl) 1f else -1f) * towardsCancel.coerceIn(0f, cancelPx), dy.coerceIn(-lockPx, 0f))
                            drag((towardsCancel / cancelPx).coerceIn(0f, 1f))
                            lockHint((-dy / lockPx).coerceIn(0f, 1f))
                        }
                        if (!resolved && towardsCancel > cancelPx) { resolved = true; cancel() }
                        else if (!resolved && -dy > lockPx) { resolved = true; lock() }
                        ch.consume()
                        if (!ch.pressed) break
                    }
                    if (!resolved) {
                        // A quick tap leaves the recorder running hands-free; a held press is push-to-talk.
                        if (System.currentTimeMillis() - t0 < 350) lock() else finish()
                    }
                    offset = Offset.Zero
                    drag(0f)
                    lockHint(0f)
                }
            },
        contentAlignment = Alignment.Center
    ) {
        if (recording) {
            // Two translucent rings behind the mic whose radius tracks the input level; they move with the finger.
            Canvas(Modifier.size(48.dp).graphicsLayer { translationX = offset.x; translationY = offset.y }) {
                val base = size.minDimension / 2f * 1.3f
                drawCircle(haloColor.copy(alpha = 0.12f), radius = base + 34.dp.toPx() * halo)
                drawCircle(haloColor.copy(alpha = 0.18f), radius = base + 16.dp.toPx() * halo)
            }
        }
        Box(
            Modifier.size(48.dp)
                .graphicsLayer { translationX = offset.x; translationY = offset.y; scaleX = scale; scaleY = scale }
                .clip(CircleShape).background(if (recording) MaterialTheme.colorScheme.error else palette.card)
                .then(if (recording) Modifier else Modifier.border(1.dp, palette.border, CircleShape)),
            contentAlignment = Alignment.Center
        ) {
            Icon(CoveStyledIcons.Mic, "Record voice message", tint = if (recording) MaterialTheme.colorScheme.onError else palette.accent, modifier = Modifier.size(24.dp))
        }
    }
}

/** The capsule above the mic while recording: it shrinks and its padlock closes as the mic is slid up to lock. */
@Composable
private fun LockCapsule(hint: Float, palette: ComposerPalette, modifier: Modifier = Modifier) {
    val shape = RoundedCornerShape(20.dp)
    Column(
        modifier.width(40.dp).height((96f - 28f * hint).dp).clip(shape).background(palette.card).border(1.dp, palette.border, shape),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center
    ) {
        Icon(if (hint > 0.6f) CoveStyledIcons.Lock else CoveStyledIcons.LockOpen, null, tint = palette.accent, modifier = Modifier.size(20.dp))
        Icon(CoveStyledIcons.ChevronUp, null, tint = palette.muted, modifier = Modifier.size(18.dp).alpha(1f - hint))
    }
}

/**
 * The recording state inside the composer pill. Held: a pulsing red dot, a tenths timer and the slide-to-cancel hint.
 * Locked: delete, a live waveform that scrolls with the mic level, and a stop button that opens the preview. On
 * cancel the whole row shrinks and fades ([discardT] 0..1) before the recording is dropped.
 */
@Composable
private fun RecordingRow(
    palette: ComposerPalette, locked: Boolean, rtl: Boolean, dragHint: Float, discardT: Float, liveLevels: List<Int>,
    onDelete: () -> Unit, onStop: (() -> Unit)?, modifier: Modifier = Modifier
) {
    val error = MaterialTheme.colorScheme.error
    val pulse by rememberInfiniteTransition(label = "rec").animateFloat(
        1f, 0.3f, infiniteRepeatable(tween(650), RepeatMode.Reverse), label = "recDot"
    )
    val elapsedMs by produceState(0L) {
        val t0 = SystemClock.elapsedRealtime()
        while (true) { value = SystemClock.elapsedRealtime() - t0; delay(100) }
    }
    Row(
        modifier.heightIn(min = 48.dp).graphicsLayer { alpha = 1f - discardT; scaleX = 1f - 0.25f * discardT; scaleY = 1f - 0.25f * discardT },
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (locked) CoveIconButton(CoveStyledIcons.Trash, "Cancel recording", onDelete, tint = error, size = 48.dp, iconSize = 24.dp)
        else Spacer(Modifier.width(Spacing.lg))
        Box(Modifier.size(12.dp).alpha(pulse).clip(CircleShape).background(error))
        Spacer(Modifier.width(8.dp))
        androidx.compose.material3.Text(
            "%d:%02d,%d".format(elapsedMs / 60000, elapsedMs / 1000 % 60, elapsedMs % 1000 / 100),
            color = palette.text, fontSize = 16.sp, fontWeight = FontWeight.Medium
        )
        Spacer(Modifier.width(10.dp))
        if (locked) {
            Canvas(Modifier.weight(1f).height(28.dp)) {
                val barW = 3.dp.toPx()
                val gap = 2.dp.toPx()
                val fit = (size.width / (barW + gap)).toInt().coerceAtLeast(1)
                val data = liveLevels.takeLast(fit)
                data.forEachIndexed { i, v ->
                    val h = maxOf(4.dp.toPx(), size.height * v / 100f)
                    val x = size.width - (data.size - i) * (barW + gap)
                    drawRoundRect(palette.accent, Offset(x, (size.height - h) / 2f), Size(barW, h), CornerRadius(barW / 2f))
                }
            }
            if (onStop != null) {
                Box(
                    Modifier.padding(horizontal = 6.dp).size(36.dp).clip(CircleShape).background(error.copy(alpha = 0.16f)).clickable(onClick = onStop),
                    contentAlignment = Alignment.Center
                ) { Box(Modifier.size(13.dp).clip(RoundedCornerShape(3.dp)).background(error)) }
            } else Spacer(Modifier.width(Spacing.md))
        } else {
            Row(Modifier.weight(1f).alpha(1f - dragHint * 0.6f), horizontalArrangement = Arrangement.End, verticalAlignment = Alignment.CenterVertically) {
                Icon(CoveStyledIcons.ChevronLeft, null, tint = palette.muted, modifier = Modifier.size(18.dp))
                Text(if (rtl) "Slide right to cancel" else "Slide left to cancel", color = palette.muted, fontSize = 14.sp, maxLines = 1, modifier = Modifier.padding(end = Spacing.md))
            }
        }
    }
}

/**
 * Reply / edit strip inside the composer, Telegram style: an accent icon, a primary accent bar and two lines (who or
 * what, then the quoted text). Tapping it jumps to the original message; the close button cancels.
 */
@Composable
private fun ReplyBanner(ctx: InputContext, palette: ComposerPalette, onCancel: () -> Unit, onJump: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(enabled = ctx.messageId != null, onClick = onJump)
            .padding(start = 14.dp, end = 4.dp, top = 8.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(
            if (ctx.isEdit) CoveStyledIcons.Edit else CoveStyledIcons.Reply, null,
            tint = palette.accent, modifier = Modifier.size(22.dp)
        )
        Spacer(Modifier.width(10.dp))
        Box(Modifier.width(3.dp).height(34.dp).clip(RoundedCornerShape(2.dp)).background(palette.accent))
        Spacer(Modifier.width(8.dp))
        Column(Modifier.weight(1f)) {
            Text(
                if (ctx.isEdit) "Editing message" else "Replying to ${ctx.author}",
                color = palette.accent, fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis
            )
            Text(ctx.snippet, color = palette.text.copy(alpha = 0.8f), fontSize = CoveType.label.fontSize, maxLines = 1, overflow = TextOverflow.Ellipsis, style = androidx.compose.ui.text.TextStyle(textDirection = androidx.compose.ui.text.style.TextDirection.Content))
        }
        CoveIconButton(CoveStyledIcons.Close, "Cancel", onCancel, tint = palette.muted, size = 36.dp, iconSize = 18.dp)
    }
}

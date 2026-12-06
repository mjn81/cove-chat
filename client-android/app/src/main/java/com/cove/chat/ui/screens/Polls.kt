package com.cove.chat.ui.screens

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.Close
import androidx.compose.material.icons.outlined.MoreVert
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SelectableDates
import androidx.compose.material3.TextButton
import androidx.compose.material3.TimePicker
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.material3.rememberTimePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.cove.chat.polls.PollBody
import com.cove.chat.polls.PollLogic
import com.cove.chat.polls.PollSettings
import com.cove.chat.polls.PollState
import com.cove.chat.ui.components.AppLanguage
import com.cove.chat.ui.components.ButtonSize
import com.cove.chat.ui.components.ButtonVariant
import com.cove.chat.ui.components.CoveButton
import com.cove.chat.ui.components.CoveDialog
import com.cove.chat.ui.components.CoveIconButton
import com.cove.chat.ui.components.CoveSwitchRow
import com.cove.chat.ui.components.CoveTextField
import com.cove.chat.ui.components.DialogSize
import com.cove.chat.ui.components.FieldLabel
import com.cove.chat.ui.components.Text
import com.cove.chat.ui.components.t
import com.cove.chat.ui.theme.CoveTheme
import com.cove.chat.ui.theme.CoveType
import kotlinx.coroutines.delay
import java.time.ZoneId

/** Keeps a poll's "closed" flag honest while it is on screen: the clock reading moves on when the close time passes. */
@Composable
private fun rememberPollClock(closesAt: Long?): Long {
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(closesAt) {
        now = System.currentTimeMillis()
        while (closesAt != null && now < closesAt) {
            delay((closesAt - now).coerceIn(250L, 600_000L))
            now = System.currentTimeMillis()
        }
    }
    return now
}

/**
 * A poll message: the question, the options with a live result bar (width = share of the voters, animated), a count per
 * option, and the labels below. Tapping an option votes (see [PollLogic.toggle]); a closed poll is not tappable. The menu
 * has View votes (non-anonymous only), Retract vote and Close poll.
 */
@OptIn(ExperimentalFoundationApi::class, ExperimentalLayoutApi::class)
@Composable
internal fun PollCard(
    body: PollBody?,
    settings: PollSettings?,
    pollState: PollState?,
    senderId: String,
    me: String,
    myRole: Int,
    onVote: (Int) -> Unit,
    onRetract: () -> Unit,
    onClosePoll: () -> Unit,
    onViewVotes: () -> Unit,
    onLongPress: () -> Unit,
    modifier: Modifier = Modifier
) {
    val c = CoveTheme.extendedColors
    if (body == null || settings == null || body.options.size != settings.options) {
        Text("This poll can't be shown.", color = c.textMuted, fontSize = CoveType.label.fontSize, modifier = modifier)
        return
    }
    val primary = MaterialTheme.colorScheme.primary
    val closesAt = PollLogic.closesAtMillis(settings)
    val clock = rememberPollClock(closesAt)
    val state = PollLogic.view(pollState, settings)
    val closed = PollLogic.isClosed(settings, state, clock)
    val shape = RoundedCornerShape(12.dp)
    var menu by remember { mutableStateOf(false) }
    val canView = PollLogic.canViewVotes(settings)
    val canRetract = PollLogic.canRetract(state, closed)
    val canClose = PollLogic.canClose(senderId, me, myRole, closed)

    Column(
        modifier
            .padding(top = 4.dp)
            .widthIn(max = 420.dp)
            .fillMaxWidth()
            .clip(shape)
            .background(c.card)
            .border(1.dp, c.border, shape)
            .padding(12.dp)
    ) {
        Row(verticalAlignment = Alignment.Top) {
            Text(body.question, color = c.textPrimary, fontSize = CoveType.body.fontSize, fontWeight = FontWeight.Bold, modifier = Modifier.weight(1f).padding(top = 4.dp))
            if (canView || canRetract || canClose) {
                Box {
                    CoveIconButton(Icons.Outlined.MoreVert, "Poll options", { menu = true }, size = 32.dp, iconSize = 18.dp)
                    DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                        if (canView) DropdownMenuItem(text = { Text("View votes") }, onClick = { menu = false; onViewVotes() })
                        if (canRetract) DropdownMenuItem(text = { Text("Retract vote") }, onClick = { menu = false; onRetract() })
                        if (canClose) DropdownMenuItem(text = { Text("Close poll", color = MaterialTheme.colorScheme.error) }, onClick = { menu = false; onClosePoll() })
                    }
                }
            }
        }
        Spacer(Modifier.size(8.dp))
        Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
            body.options.forEachIndexed { i, label ->
                val mine = i in state.myVotes
                val count = state.counts[i]
                val frac by animateFloatAsState(PollLogic.fraction(count, state.totalVoters), tween(400), label = "pollBar")
                val optionShape = RoundedCornerShape(8.dp)
                Box(
                    Modifier
                        .fillMaxWidth()
                        .clip(optionShape)
                        .background(primary.copy(alpha = 0.08f))
                        .border(1.dp, if (mine) primary else Color0, optionShape)
                        .combinedClickable(
                            enabled = !closed, role = if (settings.multiple) Role.Checkbox else Role.RadioButton,
                            onClick = { onVote(i) }, onLongClick = onLongPress
                        )
                ) {
                    Box(Modifier.matchParentSize()) {
                        Box(Modifier.fillMaxWidth(frac).fillMaxHeight().background(primary.copy(alpha = if (mine) 0.30f else 0.18f)))
                    }
                    Row(Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically) {
                        PollIndicator(mine, settings.multiple, closed)
                        Spacer(Modifier.width(10.dp))
                        Text(label, color = c.textPrimary, fontSize = CoveType.body.fontSize, modifier = Modifier.weight(1f))
                        Spacer(Modifier.width(8.dp))
                        Text(
                            "${PollLogic.percent(count, state.totalVoters)}%", color = c.textPrimary,
                            fontSize = CoveType.label.fontSize, fontWeight = FontWeight.Bold
                        )
                        Spacer(Modifier.width(6.dp))
                        Text(count.toString(), color = c.textMuted, fontSize = CoveType.caption.fontSize)
                    }
                }
            }
        }
        Spacer(Modifier.size(8.dp))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(PollLogic.countLabel(state.totalVoters, settings.multiple), color = c.textMuted, fontSize = CoveType.caption.fontSize)
            if (settings.anonymous) Text("Anonymous poll", color = c.textMuted, fontSize = CoveType.caption.fontSize)
            if (closed) Text("Poll closed", color = c.textMuted, fontSize = CoveType.caption.fontSize, fontWeight = FontWeight.Bold)
            else if (closesAt != null) Text(
                t("Closes") + " " + PollLogic.formatCloseTime(closesAt, AppLanguage.code),
                color = c.textMuted, fontSize = CoveType.caption.fontSize
            )
        }
    }
}

private val Color0 = androidx.compose.ui.graphics.Color.Transparent

/** The radio circle (one answer) or check square (several) in front of an option. */
@Composable
private fun PollIndicator(selected: Boolean, multiple: Boolean, closed: Boolean) {
    val c = CoveTheme.extendedColors
    val primary = MaterialTheme.colorScheme.primary
    val shape = if (multiple) RoundedCornerShape(5.dp) else CircleShape
    val edge = if (selected) primary else c.textMuted.copy(alpha = if (closed) 0.5f else 1f)
    Box(
        Modifier.size(20.dp).clip(shape).background(if (selected) primary else androidx.compose.ui.graphics.Color.Transparent).border(1.5.dp, edge, shape),
        contentAlignment = Alignment.Center
    ) {
        if (selected) Icon(Icons.Outlined.Check, null, tint = androidx.compose.ui.graphics.Color.White, modifier = Modifier.size(14.dp))
    }
}

/** Who voted for what in a non-anonymous poll: per option its text and count, the listed voters, then "and N more". */
@Composable
internal fun PollVotesDialog(body: PollBody, settings: PollSettings, pollState: PollState?, nameOf: (String) -> String, onDismiss: () -> Unit) {
    val c = CoveTheme.extendedColors
    val state = PollLogic.view(pollState, settings)
    CoveDialog(onDismiss = onDismiss, size = DialogSize.Sm, title = "Poll votes") {
        Column(Modifier.heightIn(max = 480.dp).verticalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp)) {
            Text(body.question, color = c.textPrimary, fontWeight = FontWeight.Bold, fontSize = CoveType.body.fontSize)
            Spacer(Modifier.size(4.dp))
            if (state.totalVoters == 0) Text("No votes yet", color = c.textMuted, fontSize = CoveType.body.fontSize, modifier = Modifier.padding(vertical = 8.dp))
            body.options.forEachIndexed { i, label ->
                val count = state.counts[i]
                if (count == 0 && state.totalVoters == 0) return@forEachIndexed
                val listed = state.voters?.getOrNull(i).orEmpty()
                Row(Modifier.fillMaxWidth().padding(top = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(label, color = c.textPrimary, fontWeight = FontWeight.Bold, fontSize = CoveType.body.fontSize, modifier = Modifier.weight(1f))
                    Spacer(Modifier.width(8.dp))
                    Text(count.toString(), color = c.textMuted, fontSize = CoveType.body.fontSize)
                }
                listed.forEach { Text(nameOf(it), color = c.textPrimary, fontSize = CoveType.body.fontSize, modifier = Modifier.padding(vertical = 3.dp)) }
                val more = (count - listed.size).coerceAtLeast(0)
                if (more > 0) Text("and $more more", color = c.textMuted, fontSize = CoveType.body.fontSize, modifier = Modifier.padding(vertical = 3.dp))
            }
        }
    }
}

private fun draftErrorText(e: PollLogic.DraftError): String = when (e) {
    PollLogic.DraftError.EmptyQuestion -> "Add a question."
    PollLogic.DraftError.TooFewOptions -> "Add at least 2 different options."
    PollLogic.DraftError.TooManyOptions -> "Add at least 2 different options."
    PollLogic.DraftError.CloseInPast -> "Pick a closing time in the future."
    PollLogic.DraftError.CloseTooFar -> "Pick a closing time within the next year."
}

private const val MAX_QUESTION_CHARS = 300
private const val MAX_OPTION_CHARS = 100

/**
 * The Create poll form: question, 2 to 10 options (add and remove rows), the two switches and an optional close time.
 * [onCreate] gets the plaintext body to encrypt and the settings to send next to it.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun CreatePollDialog(onDismiss: () -> Unit, onCreate: (body: String, settings: PollSettings) -> Unit) {
    val c = CoveTheme.extendedColors
    val context = LocalContext.current
    val zone = remember { ZoneId.systemDefault() }
    var question by remember { mutableStateOf("") }
    val options = remember { mutableStateListOf("", "") }
    var multiple by remember { mutableStateOf(false) }
    var anonymous by remember { mutableStateOf(false) }
    var closesAt by remember { mutableStateOf<Long?>(null) }
    var pickDate by remember { mutableStateOf(false) }
    var pickedDay by remember { mutableStateOf<Long?>(null) }
    var error by remember { mutableStateOf<PollLogic.DraftError?>(null) }
    val closeError = closesAt?.let { PollLogic.closeTimeError(it, System.currentTimeMillis()) }

    CoveDialog(
        onDismiss = onDismiss, title = "Create poll",
        footer = {
            CoveButton("Cancel", onDismiss, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            CoveButton("Create poll", {
                when (val d = PollLogic.buildDraft(question, options.toList(), multiple, anonymous, closesAt, System.currentTimeMillis())) {
                    is PollLogic.Draft.Ok -> onCreate(d.body, d.settings)
                    is PollLogic.Draft.Invalid -> error = d.error
                }
            }, size = ButtonSize.Sm)
        }
    ) {
        Column(
            Modifier.heightIn(max = 480.dp).verticalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            FieldLabel("Question", required = true)
            CoveTextField(question, { if (it.length <= MAX_QUESTION_CHARS) question = it; error = null }, placeholder = "Ask a question", singleLine = false, height = 56.dp)
            Spacer(Modifier.size(4.dp))
            FieldLabel("Options", required = true)
            options.forEachIndexed { i, value ->
                CoveTextField(
                    value, { if (it.length <= MAX_OPTION_CHARS) options[i] = it; error = null },
                    placeholder = "Option ${i + 1}",
                    trailing = {
                        CoveIconButton(Icons.Outlined.Close, "Remove option", { options.removeAt(i); error = null }, enabled = options.size > PollLogic.MIN_OPTIONS, size = 28.dp, iconSize = 16.dp)
                    }
                )
            }
            CoveButton(
                "Add option", { options.add(""); error = null }, variant = ButtonVariant.Outline, size = ButtonSize.Sm,
                enabled = options.size < PollLogic.MAX_OPTIONS
            )
            Spacer(Modifier.size(4.dp))
            CoveSwitchRow("Allow multiple answers", multiple, onChange = { multiple = it })
            CoveSwitchRow("Anonymous voting", anonymous, caption = "Nobody can see who voted for what.", onChange = { anonymous = it })
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).clickable { pickDate = true }.padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text("Close at", color = c.textPrimary, style = CoveType.body, fontWeight = FontWeight.Medium)
                    Text(
                        closesAt?.let { PollLogic.formatCloseTime(it, AppLanguage.code, zone) } ?: "Not set",
                        color = c.textMuted, style = CoveType.label, fontWeight = FontWeight.Normal
                    )
                }
                if (closesAt != null) CoveButton("Clear", { closesAt = null }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
            }
            val shownError = closeError ?: error
            if (shownError != null) Text(draftErrorText(shownError), color = MaterialTheme.colorScheme.error, fontSize = CoveType.caption.fontSize)
        }
    }

    if (pickDate) {
        val nowMs = System.currentTimeMillis()
        val today = PollLogic.dayPickerMillis(nowMs, zone)
        val lastDay = PollLogic.dayPickerMillis(nowMs + PollLogic.MAX_CLOSE_DAYS * 86_400_000L, zone)
        val dateState = rememberDatePickerState(
            initialSelectedDateMillis = PollLogic.dayPickerMillis(closesAt ?: (nowMs + 86_400_000L), zone),
            selectableDates = object : SelectableDates {
                override fun isSelectableDate(utcTimeMillis: Long) = utcTimeMillis in today..lastDay
            }
        )
        DatePickerDialog(
            onDismissRequest = { pickDate = false },
            confirmButton = {
                TextButton(onClick = { dateState.selectedDateMillis?.let { pickedDay = it; pickDate = false } }) { Text("OK") }
            },
            dismissButton = { TextButton(onClick = { pickDate = false }) { Text("Cancel") } }
        ) { DatePicker(state = dateState) }
    }
    pickedDay?.let { day ->
        val initial = (closesAt ?: (System.currentTimeMillis() + 3_600_000L)).let { java.time.Instant.ofEpochMilli(it).atZone(zone) }
        val timeState = rememberTimePickerState(initial.hour, initial.minute, android.text.format.DateFormat.is24HourFormat(context))
        CoveDialog(
            onDismiss = { pickedDay = null }, size = DialogSize.Sm, title = "Pick a time",
            footer = {
                CoveButton("Cancel", { pickedDay = null }, variant = ButtonVariant.Ghost, size = ButtonSize.Sm)
                CoveButton("OK", {
                    closesAt = PollLogic.combineDateTime(day, timeState.hour, timeState.minute, zone)
                    error = null
                    pickedDay = null
                }, size = ButtonSize.Sm)
            }
        ) {
            Box(Modifier.fillMaxWidth().padding(vertical = 16.dp), contentAlignment = Alignment.Center) { TimePicker(state = timeState) }
        }
    }
}

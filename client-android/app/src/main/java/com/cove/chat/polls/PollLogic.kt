package com.cove.chat.polls

import com.cove.chat.data.model.Message
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.put
import java.time.Instant
import java.time.LocalDate
import java.time.LocalTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale
import kotlin.math.roundToInt

/** The decrypted body of a `poll` message: the question and its options (the JSON `{"q": ..., "o": [...]}`). */
data class PollBody(val question: String, val options: List<String>)

/** Pure poll rules, free of Android types so they are unit-tested directly (PollLogicTest). */
object PollLogic {
    const val MIN_OPTIONS = 2
    const val MAX_OPTIONS = 10

    /** The server lists at most this many voters per option; the rest is "and N more". */
    const val MAX_VOTERS_SHOWN = 100

    /** A close time must lie within this many days of now. */
    const val MAX_CLOSE_DAYS = 365L

    private const val DAY_MILLIS = 86_400_000L

    // ── Message body ────────────────────────────────────────────────────────────

    /** The body to encrypt for a poll: `{"q": question, "o": [options]}`, the same JSON the web client writes. */
    fun encodeBody(question: String, options: List<String>): String = buildJsonObject {
        put("q", question)
        put("o", JsonArray(options.map { JsonPrimitive(it) }))
    }.toString()

    /** Reads a decrypted poll body; null when it is not a valid poll (not an object, no question, options not strings). */
    fun decodeBody(body: String): PollBody? {
        val obj = runCatching { Json.parseToJsonElement(body) as? JsonObject }.getOrNull() ?: return null
        val q = (obj["q"] as? JsonPrimitive)?.takeIf { it.isString }?.contentOrNull ?: return null
        val arr = obj["o"] as? JsonArray ?: return null
        val options = arr.map { el -> (el as? JsonPrimitive)?.takeIf { it.isString }?.contentOrNull ?: return null }
        return PollBody(q, options)
    }

    /** Chat-list, reply, pin and notification text for a poll with the decrypted [body]. */
    fun previewText(body: String?): String {
        val q = body?.let { decodeBody(it) }?.question?.trim().orEmpty().replace('\n', ' ')
        return if (q.isEmpty()) "📊 Poll" else "📊 Poll: $q"
    }

    // ── Creating a poll ─────────────────────────────────────────────────────────

    enum class DraftError { EmptyQuestion, TooFewOptions, TooManyOptions, CloseInPast, CloseTooFar }

    sealed interface Draft {
        data class Ok(val body: String, val settings: PollSettings) : Draft
        data class Invalid(val error: DraftError) : Draft
    }

    /** Option fields trimmed, blank ones dropped and repeats removed (first spelling wins). */
    fun cleanOptions(raw: List<String>): List<String> = raw.map { it.trim() }.filter { it.isNotEmpty() }.distinct()

    /** RFC3339 UTC for the poll settings, to whole seconds. */
    fun closesAtString(epochMillis: Long): String = Instant.ofEpochSecond(epochMillis / 1000).toString()

    /**
     * Checks the create-poll form and builds what is sent. [closesAtMillis] is the optional close time; [now] is the clock
     * (epoch millis), passed in so the rule is testable.
     */
    fun buildDraft(
        question: String, rawOptions: List<String>, multiple: Boolean, anonymous: Boolean, closesAtMillis: Long?, now: Long
    ): Draft {
        val q = question.trim()
        if (q.isEmpty()) return Draft.Invalid(DraftError.EmptyQuestion)
        val options = cleanOptions(rawOptions)
        if (options.size < MIN_OPTIONS) return Draft.Invalid(DraftError.TooFewOptions)
        if (options.size > MAX_OPTIONS) return Draft.Invalid(DraftError.TooManyOptions)
        if (closesAtMillis != null) {
            closeTimeError(closesAtMillis, now)?.let { return Draft.Invalid(it) }
        }
        val settings = PollSettings(
            options = options.size, multiple = multiple, anonymous = anonymous,
            closesAt = closesAtMillis?.let { closesAtString(it) }
        )
        return Draft.Ok(encodeBody(q, options), settings)
    }

    /** Why [closesAtMillis] cannot be used (not in the future, or more than a year away), or null when it is fine. */
    fun closeTimeError(closesAtMillis: Long, now: Long): DraftError? = when {
        closesAtMillis / 1000 * 1000 <= now -> DraftError.CloseInPast
        closesAtMillis > now + MAX_CLOSE_DAYS * DAY_MILLIS -> DraftError.CloseTooFar
        else -> null
    }

    /** The picked day (the date picker gives UTC midnight of it) and clock time as epoch millis in [zone]. */
    fun combineDateTime(dateUtcMillis: Long, hour: Int, minute: Int, zone: ZoneId): Long {
        val date = Instant.ofEpochMilli(dateUtcMillis).atZone(ZoneOffset.UTC).toLocalDate()
        return date.atTime(LocalTime.of(hour, minute)).atZone(zone).toInstant().toEpochMilli()
    }

    /** [date] at the clock time [hour]:[minute] in [zone], as epoch millis. */
    fun combineDateTime(date: LocalDate, hour: Int, minute: Int, zone: ZoneId): Long =
        date.atTime(LocalTime.of(hour, minute)).atZone(zone).toInstant().toEpochMilli()

    /** UTC-midnight millis of the local day of [epochMillis] (what the date picker takes as its selection). */
    fun dayPickerMillis(epochMillis: Long, zone: ZoneId): Long {
        val d: LocalDate = Instant.ofEpochMilli(epochMillis).atZone(zone).toLocalDate()
        return d.atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()
    }

    // ── Showing a poll ──────────────────────────────────────────────────────────

    /** The state to draw: what the server told, padded or cut to the option count; no state at all means no votes. */
    fun view(state: PollState?, settings: PollSettings): PollState {
        val n = settings.options.coerceAtLeast(0)
        val s = state ?: PollState()
        val counts = List(n) { s.counts.getOrElse(it) { 0 }.coerceAtLeast(0) }
        val voters = if (settings.anonymous) null else s.voters?.let { v -> List(n) { v.getOrElse(it) { emptyList() } } }
        return s.copy(counts = counts, myVotes = sanitizeSelection(s.myVotes, settings), voters = voters)
    }

    /** Close time as epoch millis, or null when there is none or it does not parse. */
    fun closesAtMillis(settings: PollSettings): Long? {
        val s = settings.closesAt?.takeIf { it.isNotBlank() } ?: return null
        return runCatching { Instant.parse(s).toEpochMilli() }.getOrNull()
    }

    /** A poll is closed when the server says so or its close time has passed (checked against [now], epoch millis). */
    fun isClosed(settings: PollSettings, state: PollState?, now: Long): Boolean {
        if (state?.closed == true) return true
        val at = closesAtMillis(settings) ?: return false
        return at <= now
    }

    /** Bar fill for an option: its share of the voters, 0 when nobody voted. */
    fun fraction(count: Int, totalVoters: Int): Float =
        if (totalVoters <= 0 || count <= 0) 0f else (count.toFloat() / totalVoters).coerceIn(0f, 1f)

    /** Whole percent shown next to the bar (rounded, 0 when nobody voted). */
    fun percent(count: Int, totalVoters: Int): Int = (fraction(count, totalVoters) * 100f).roundToInt()

    /** "1 vote" / "N votes" (one choice) or "1 voter" / "N voters" (several answers allowed); translated by the UI patterns. */
    fun countLabel(totalVoters: Int, multiple: Boolean): String {
        val word = if (multiple) "voter" else "vote"
        return "$totalVoters ${if (totalVoters == 1) word else word + "s"}"
    }

    /** The close time as a short local date and time in the UI language [lang] (e.g. "Dec 7, 2026, 2:30 PM"). */
    fun formatCloseTime(epochMillis: Long, lang: String, zone: ZoneId = ZoneId.systemDefault()): String =
        DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT)
            .withLocale(Locale.forLanguageTag(lang)).format(Instant.ofEpochMilli(epochMillis).atZone(zone))

    /** The poll creator or an admin / owner (role >= 10) may close an open poll early. */
    fun canClose(senderId: String, me: String, myRole: Int, closed: Boolean): Boolean =
        !closed && (senderId == me || myRole >= 10)

    /** Who may be listed: only a non-anonymous poll has voters to show. */
    fun canViewVotes(settings: PollSettings): Boolean = !settings.anonymous

    fun canRetract(state: PollState, closed: Boolean): Boolean = !closed && state.myVotes.isNotEmpty()

    // ── Voting ──────────────────────────────────────────────────────────────────

    /** A selection that fits the poll: in range, no repeats, sorted, and a single-choice poll keeps at most one. */
    fun sanitizeSelection(selection: List<Int>, settings: PollSettings): List<Int> {
        val ok = selection.filter { it in 0 until settings.options }.distinct().sorted()
        return if (settings.multiple) ok else ok.take(1)
    }

    /**
     * My whole new selection after tapping [index]: single choice replaces the selection (tapping my own option again
     * retracts it); several answers toggles that option. An index outside the poll changes nothing.
     */
    fun toggle(current: List<Int>, index: Int, settings: PollSettings): List<Int> {
        val now = sanitizeSelection(current, settings)
        if (index !in 0 until settings.options) return now
        return if (settings.multiple) {
            sanitizeSelection(if (index in now) now - index else now + index, settings)
        } else {
            if (now == listOf(index)) emptyList() else listOf(index)
        }
    }

    // ── Applying events ─────────────────────────────────────────────────────────

    /**
     * Applies `poll_update`: the tally replaces the old one (a poll never reopens). My own votes are not touched (they come
     * from `poll_me`). For a non-anonymous poll the voter's new selection moves them between the option lists; an
     * anonymous poll keeps no voters.
     */
    fun applyUpdate(state: PollState?, settings: PollSettings, u: PollUpdate): PollState {
        val base = view(state, settings)
        val n = settings.options
        val counts = List(n) { u.counts.getOrElse(it) { 0 }.coerceAtLeast(0) }
        var voters = base.voters
        val id = u.voterId
        val picked = u.voterOptions
        if (!settings.anonymous && !id.isNullOrEmpty() && picked != null) {
            val lists = (voters ?: List(n) { emptyList() }).map { l -> l.filter { it != id } }.toMutableList()
            picked.filter { it in 0 until n }.distinct().forEach { i ->
                if (lists[i].size < MAX_VOTERS_SHOWN) lists[i] = lists[i] + id
            }
            voters = lists
        }
        return base.copy(counts = counts, totalVoters = u.totalVoters.coerceAtLeast(0), closed = base.closed || u.closed, voters = voters)
    }

    /** Applies `poll_me`: my selection as the server holds it. */
    fun applyMe(state: PollState?, settings: PollSettings, myVotes: List<Int>): PollState =
        view(state, settings).copy(myVotes = sanitizeSelection(myVotes, settings))

    /** Applies `poll_error`: only `poll_closed` changes the poll (it is closed). */
    fun applyError(state: PollState?, settings: PollSettings, code: String): PollState =
        view(state, settings).let { if (code == "poll_closed") it.copy(closed = true) else it }

    /** My selection shown at once, before the server's `poll_me` confirms it. */
    fun applyLocalVote(state: PollState?, settings: PollSettings, selection: List<Int>): PollState =
        view(state, settings).copy(myVotes = sanitizeSelection(selection, settings))

    // ── The same on the message list ────────────────────────────────────────────

    private fun List<Message>.mapPoll(id: String, f: (Message, PollSettings) -> PollState): List<Message> =
        map { m -> val s = m.poll; if (m.id == id && s != null) m.copy(pollState = f(m, s)) else m }

    fun applyUpdate(messages: List<Message>, u: PollUpdate): List<Message> =
        messages.mapPoll(u.messageId) { m, s -> applyUpdate(m.pollState, s, u) }

    fun applyMe(messages: List<Message>, e: PollMe): List<Message> =
        messages.mapPoll(e.messageId) { m, s -> applyMe(m.pollState, s, e.myVotes) }

    fun applyError(messages: List<Message>, e: PollError): List<Message> =
        messages.mapPoll(e.messageId) { m, s -> applyError(m.pollState, s, e.code) }

    fun applyLocalVote(messages: List<Message>, messageId: String, selection: List<Int>): List<Message> =
        messages.mapPoll(messageId) { m, s -> applyLocalVote(m.pollState, s, selection) }

    /** A freshly loaded history page: the server's tallies win for the messages it returned, the rest stay as shown. */
    fun mergeHistory(shown: List<Message>, page: List<Message>): List<Message> {
        val byId = page.associateBy { it.id }
        return shown.map { m -> byId[m.id]?.takeIf { it.poll != null }?.let { m.copy(pollState = it.pollState) } ?: m }
    }
}

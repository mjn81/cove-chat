package com.cove.chat.export

import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonArray
import kotlinx.serialization.json.putJsonObject
import java.net.URLEncoder

/** What a document header says about the export. */
data class ExportDocContext(
    val chat: ExportChatInfo,
    val options: ExportOptions,
    val exportedAt: String,
    val labels: ExportLabels,
    val rtl: Boolean,
    val lang: String
)

/** Writes a chat document piece by piece, oldest message first. The same two formats as the web client. */
interface ExportWriter {
    val extension: String
    fun begin(ctx: ExportDocContext): String
    fun message(m: ExportMessage, ctx: ExportDocContext): String
    fun end(stats: ExportStats, ctx: ExportDocContext): String
}

fun exportWriter(format: ExportFormat): ExportWriter = if (format == ExportFormat.JSON) JsonExportWriter() else HtmlExportWriter()

/** Escapes a string for HTML text and quoted attribute values. Every piece of user text goes through this. */
fun escapeHtml(value: String): String = buildString(value.length + 16) {
    for (c in value) when (c) {
        '&' -> append("&amp;")
        '<' -> append("&lt;")
        '>' -> append("&gt;")
        '"' -> append("&quot;")
        '\'' -> append("&#39;")
        else -> append(c)
    }
}

private fun hrefOf(path: String): String =
    escapeHtml(path.split('/').joinToString("/") { URLEncoder.encode(it, "UTF-8").replace("+", "%20") })

private fun humanSize(bytes: Long): String {
    if (bytes <= 0) return ""
    val units = listOf("B", "KB", "MB", "GB")
    var i = 0
    var v = bytes.toDouble()
    while (v >= 1024 && i < units.size - 1) { v /= 1024; i++ }
    return if (i == 0) "${bytes} B" else "%.1f %s".format(java.util.Locale.ROOT, v, units[i])
}

// A script-free page: the CSP forbids scripts, remote loads and forms even if something slipped through escaping.
private const val CSP = "default-src 'none'; img-src 'self' data:; media-src 'self'; style-src 'unsafe-inline'"

private const val STYLE = """
:root{color-scheme:light dark;--bg:#f4f5f7;--card:#fff;--fg:#1b1d21;--muted:#6b7280;--line:#e2e5ea;--accent:#2f6fed;--chip:#eef1f6}
@media (prefers-color-scheme:dark){:root{--bg:#14161a;--card:#1d2026;--fg:#e8eaee;--muted:#9aa3b2;--line:#2b2f37;--accent:#7aa2ff;--chip:#262a32}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);font:15px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
.wrap{max-width:760px;margin:0 auto;padding:24px 16px 64px}
header.top{margin-bottom:20px}
header.top h1{margin:0 0 4px;font-size:22px}
header.top p{margin:2px 0;color:var(--muted);font-size:13px}
.day{margin:22px 0 10px;text-align:center;color:var(--muted);font-size:12px;font-weight:600;letter-spacing:.04em}
.msg{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:10px 14px;margin:8px 0}
.msg.system{background:transparent;border-style:dashed}
.msg:target{outline:2px solid var(--accent)}
.meta{display:flex;flex-wrap:wrap;gap:6px 10px;align-items:baseline;margin-bottom:4px;font-size:13px}
.name{font-weight:700}
.user,.time{color:var(--muted)}
.badge{background:var(--chip);border-radius:6px;padding:0 6px;font-size:11px;color:var(--muted)}
.body{white-space:pre-wrap;overflow-wrap:anywhere}
.reply,.fwd{border-inline-start:3px solid var(--accent);padding:2px 8px;margin:2px 0 6px;color:var(--muted);font-size:13px}
.reply a{color:inherit}
.att{margin:6px 0}
.att img,.att video{max-width:100%;max-height:420px;border-radius:8px;display:block}
.att audio{width:100%}
.att a{color:var(--accent)}
.omitted{color:var(--muted);font-style:italic}
.poll{border:1px solid var(--line);border-radius:8px;padding:8px 10px;margin:4px 0}
.poll .q{font-weight:700;margin-bottom:6px}
.poll .opt{display:flex;justify-content:space-between;gap:12px;padding:2px 0}
.poll .foot{margin-top:6px;color:var(--muted);font-size:12px}
.react{display:flex;flex-wrap:wrap;gap:6px;margin-top:6px}
.react span{background:var(--chip);border-radius:999px;padding:1px 9px;font-size:13px}
.flags{margin-top:6px;color:var(--muted);font-size:12px}
.empty{text-align:center;color:var(--muted);padding:40px 0}
"""

/** Single-file, script-free, RTL-aware HTML transcript (the same page client-web writes). */
class HtmlExportWriter : ExportWriter {
    override val extension = "html"
    private var lastDay = ""
    private var count = 0

    override fun begin(ctx: ExportDocContext): String {
        val l = ctx.labels
        val range = "${ctx.options.from ?: l.fromStart} - ${ctx.options.to ?: l.untilNow}"
        return "<!DOCTYPE html>\n<html lang=\"${escapeHtml(ctx.lang)}\" dir=\"${if (ctx.rtl) "rtl" else "ltr"}\"><head><meta charset=\"utf-8\">" +
            "<meta http-equiv=\"Content-Security-Policy\" content=\"${escapeHtml(CSP)}\">" +
            "<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
            "<title>${escapeHtml(ctx.chat.name)}</title><style>$STYLE</style></head><body><div class=\"wrap\">" +
            "<header class=\"top\"><h1 dir=\"auto\">${escapeHtml(ctx.chat.name)}</h1>" +
            (ctx.chat.description?.takeIf { it.isNotBlank() }?.let { "<p dir=\"auto\">${escapeHtml(it)}</p>" } ?: "") +
            "<p>${escapeHtml(l.exportedAt)}: <time datetime=\"${escapeHtml(ctx.exportedAt)}\">${escapeHtml(ctx.exportedAt)}</time></p>" +
            "<p>${escapeHtml(l.range)}: ${escapeHtml(range)}</p></header><main>\n"
    }

    override fun message(m: ExportMessage, ctx: ExportDocContext): String {
        count++
        val out = StringBuilder()
        if (m.day != lastDay) {
            lastDay = m.day
            out.append("<div class=\"day\">${escapeHtml(m.day)}</div>\n")
        }
        return out.append(messageHtml(m, ctx.labels)).toString()
    }

    override fun end(stats: ExportStats, ctx: ExportDocContext): String {
        val empty = if (count == 0) "<div class=\"empty\">${escapeHtml(ctx.labels.noMessages)}</div>" else ""
        return "$empty</main><footer class=\"top\"><p>${escapeHtml(ctx.labels.messages)}: ${stats.messages}</p></footer></div></body></html>\n"
    }

    private fun attachmentHtml(a: ExportAttachment, l: ExportLabels): String {
        val size = humanSize(a.size)
        val label = escapeHtml(a.name) + if (size.isNotEmpty()) " (${escapeHtml(size)})" else ""
        val path = a.path ?: return "<div class=\"att omitted\">$label - ${escapeHtml(l.attachmentOmitted)}</div>"
        val href = hrefOf(path)
        return when {
            a.mime.startsWith("image/") && !a.mime.contains("svg") ->
                "<div class=\"att\"><a href=\"$href\"><img src=\"$href\" alt=\"${escapeHtml(a.name)}\" loading=\"lazy\"></a></div>"
            a.kind == "video" || a.mime.startsWith("video/") ->
                "<div class=\"att\"><video controls preload=\"none\" src=\"$href\"></video><a href=\"$href\">$label</a></div>"
            a.kind == "voice" || a.mime.startsWith("audio/") ->
                "<div class=\"att\"><audio controls preload=\"none\" src=\"$href\"></audio><a href=\"$href\">$label</a></div>"
            else -> "<div class=\"att\"><a href=\"$href\">$label</a></div>"
        }
    }

    private fun pollHtml(p: ExportPoll, l: ExportLabels): String {
        val opts = p.options.joinToString("") { (text, votes) ->
            "<div class=\"opt\"><span dir=\"auto\">${escapeHtml(text)}</span><span>$votes</span></div>"
        }
        val foot = "${escapeHtml(l.pollVotes)}: ${p.totalVoters}" + if (p.closed) " - ${escapeHtml(l.pollClosed)}" else ""
        return "<div class=\"poll\"><div class=\"q\" dir=\"auto\">${escapeHtml(l.poll)}: ${escapeHtml(p.question)}</div>$opts<div class=\"foot\">$foot</div></div>"
    }

    private fun messageHtml(m: ExportMessage, l: ExportLabels): String {
        val meta = listOf(
            "<span class=\"name\" dir=\"auto\">${escapeHtml(m.sender.name)}</span>",
            if (m.sender.username != m.sender.name) "<span class=\"user\" dir=\"ltr\">@${escapeHtml(m.sender.username)}</span>" else "",
            if (m.system) "<span class=\"badge\">${escapeHtml(l.system)}</span>" else "",
            if (m.sender.bot) "<span class=\"badge\">BOT</span>" else "",
            "<time class=\"time\" datetime=\"${escapeHtml(m.sentAt)}\" title=\"${escapeHtml(m.sentAt)}\">${escapeHtml(m.sentAtLocal)}</time>",
            m.editedAt?.let { "<span class=\"badge\" title=\"${escapeHtml(it)}\">${escapeHtml(l.edited)}</span>" } ?: ""
        ).joinToString("")

        val body = StringBuilder()
        m.replyTo?.let { r ->
            val who = r.sender?.let { "${escapeHtml(it)}: " } ?: ""
            val preview = r.preview?.let { escapeHtml(it) } ?: ""
            body.append("<div class=\"reply\" dir=\"auto\"><a href=\"#m-${escapeHtml(r.id)}\">${escapeHtml(l.replyTo)}</a> $who$preview</div>")
        }
        val fwd = ChatExportLogic.forwardHeader(m.text)
        val text = if (fwd != null && m.text != null) m.text.substring(fwd.length).removePrefix("\n") else m.text
        if (fwd != null) body.append("<div class=\"fwd\" dir=\"auto\">${escapeHtml(fwd)}</div>")
        if (m.undecryptable) body.append("<div class=\"omitted\">${escapeHtml(l.undecryptable)}</div>")
        if (!text.isNullOrEmpty()) body.append("<div class=\"body\" dir=\"auto\">${escapeHtml(text)}</div>")
        m.attachment?.let { body.append(attachmentHtml(it, l)) }
        m.poll?.let { body.append(pollHtml(it, l)) }
        m.sticker?.let { body.append("<div class=\"body\" dir=\"auto\">${escapeHtml(l.sticker)}: ${escapeHtml(it.second)}</div>") }
        m.invite?.let { body.append("<div class=\"body\" dir=\"auto\">${escapeHtml(l.invite)}${if (it.isNotEmpty()) ": ${escapeHtml(it)}" else ""}</div>") }
        if (m.reactions.isNotEmpty()) {
            body.append("<div class=\"react\" title=\"${escapeHtml(l.reactions)}\">")
            m.reactions.forEach { body.append("<span title=\"${escapeHtml(it.by.joinToString(", "))}\">${escapeHtml(it.emoji)} ${it.count}</span>") }
            body.append("</div>")
        }
        m.pinned?.let { body.append("<div class=\"flags\">${escapeHtml(l.pinned)}${it.by?.let { b -> " - ${escapeHtml(b)}" } ?: ""}</div>") }
        return "<article class=\"msg${if (m.system) " system" else ""}\" id=\"m-${escapeHtml(m.id)}\"><div class=\"meta\">$meta</div>$body</article>\n"
    }
}

/** Machine-readable writer: one JSON object, messages oldest first. The shape matches client-web's JSON export (version 1). */
class JsonExportWriter : ExportWriter {
    override val extension = "json"
    private var first = true

    override fun begin(ctx: ExportDocContext): String {
        val head = buildJsonObject {
            put("format", "cove-chat-export")
            put("version", 1)
            put("exported_at", ctx.exportedAt)
            putJsonObject("chat") {
                put("id", ctx.chat.id)
                put("name", ctx.chat.name)
                put("type", ctx.chat.type)
                ctx.chat.description?.let { put("description", it) }
                ctx.chat.createdAt?.let { put("createdAt", it) }
            }
            putJsonObject("range") {
                put("from", ctx.options.from?.toString()?.let { JsonPrimitive(it) } ?: JsonNull)
                put("to", ctx.options.to?.toString()?.let { JsonPrimitive(it) } ?: JsonNull)
            }
            put("include_attachments", ctx.options.includeAttachments)
        }.toString()
        return "${head.removeSuffix("}")},\"messages\":[\n"
    }

    override fun message(m: ExportMessage, ctx: ExportDocContext): String {
        val out = (if (first) "" else ",\n") + messageJson(m).toString()
        first = false
        return out
    }

    override fun end(stats: ExportStats, ctx: ExportDocContext): String =
        "\n],\"stats\":${buildJsonObject {
            put("messages", stats.messages)
            put("attachments", stats.attachments)
            put("omitted_attachments", stats.omittedAttachments)
        }}}\n"

    companion object {
        /** The JSON object of one message; keys and nesting are the contract with external tools. */
        fun messageJson(m: ExportMessage): JsonObject = buildJsonObject {
            put("id", m.id)
            put("sent_at", m.sentAt)
            put("sent_at_local", m.sentAtLocal)
            putJsonObject("sender") {
                put("id", m.sender.id)
                put("name", m.sender.name)
                put("username", m.sender.username)
                if (m.sender.system) put("system", true)
                if (m.sender.bot) put("bot", true)
            }
            put("type", m.type)
            if (m.system) put("system", true)
            m.text?.let { put("text", it) }
            if (m.undecryptable) put("undecryptable", true)
            if (m.editedAt != null) { put("edited", true); put("edited_at", m.editedAt) } else put("edited", false)
            m.replyTo?.let { r ->
                putJsonObject("reply_to") {
                    put("id", r.id)
                    r.sender?.let { put("sender", it) }
                    r.preview?.let { put("preview", it) }
                }
            }
            m.attachment?.let { a ->
                putJsonObject("attachment") {
                    put("kind", a.kind)
                    put("name", a.name)
                    put("mime", a.mime)
                    put("size", a.size)
                    a.durationSec?.let { put("duration_sec", it) }
                    a.path?.let { put("path", it) }
                    a.omitted?.let { put("omitted", it) }
                }
            }
            m.poll?.let { p ->
                putJsonObject("poll") {
                    put("question", p.question)
                    putJsonArray("options") {
                        p.options.forEach { (text, votes) -> add(buildJsonObject { put("text", text); put("votes", votes) }) }
                    }
                    put("total_voters", p.totalVoters)
                    put("closed", p.closed)
                    put("multiple", p.multiple)
                    put("anonymous", p.anonymous)
                    p.closesAt?.let { put("closes_at", it) }
                }
            }
            m.sticker?.let { (pack, id) -> putJsonObject("sticker") { put("pack", pack); put("id", id) } }
            m.invite?.let { name -> putJsonObject("invite") { if (name.isNotEmpty()) put("name", name) } }
            if (m.reactions.isNotEmpty()) {
                putJsonArray("reactions") {
                    m.reactions.forEach { r ->
                        add(buildJsonObject {
                            put("emoji", r.emoji)
                            put("count", r.count)
                            put("by", JsonArray(r.by.map { JsonPrimitive(it) }) as JsonElement)
                        })
                    }
                }
            }
            m.pinned?.let { p -> putJsonObject("pinned") { put("at", p.at); p.by?.let { put("by", it) } } }
        }
    }
}

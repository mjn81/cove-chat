import type { ExportAttachment, ExportDocumentContext, ExportMessage, ExportStats } from '../types/export.types';
import { forwardHeader } from './export-model';
import type { ChatWriter } from './export-writers';

/** Escapes a string for HTML text and quoted attribute values. Every piece of user text goes through this. */
export function escapeHtml(value: string): string {
	return value
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&#39;');
}

/** A relative `files/...` path as an attribute value: percent-encoded per segment, then escaped. */
function hrefOf(path: string): string {
	return escapeHtml(path.split('/').map(encodeURIComponent).join('/'));
}

function humanSize(bytes: number): string {
	if (!bytes || bytes <= 0) return '';
	const units = ['B', 'KB', 'MB', 'GB'];
	const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
	return `${(bytes / 1024 ** i).toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

// A script-free page: the CSP forbids scripts, remote loads and forms even if something slipped through escaping.
const CSP = "default-src 'none'; img-src 'self' data:; media-src 'self'; style-src 'unsafe-inline'";

const STYLE = `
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
`;

function attachmentHtml(a: ExportAttachment, ctx: ExportDocumentContext): string {
	const size = humanSize(a.size);
	const label = `${escapeHtml(a.name)}${size ? ` (${escapeHtml(size)})` : ''}`;
	if (!a.path) {
		return `<div class="att omitted">${label} - ${escapeHtml(ctx.labels.attachmentOmitted)}</div>`;
	}
	const href = hrefOf(a.path);
	if (a.mime.startsWith('image/') && !a.mime.includes('svg')) {
		return `<div class="att"><a href="${href}"><img src="${href}" alt="${escapeHtml(a.name)}" loading="lazy"></a></div>`;
	}
	if (a.kind === 'video' || a.mime.startsWith('video/')) {
		return `<div class="att"><video controls preload="none" src="${href}"></video><a href="${href}">${label}</a></div>`;
	}
	if (a.kind === 'voice' || a.mime.startsWith('audio/')) {
		return `<div class="att"><audio controls preload="none" src="${href}"></audio><a href="${href}">${label}</a></div>`;
	}
	return `<div class="att"><a href="${href}">${label}</a></div>`;
}

function pollHtml(m: ExportMessage, ctx: ExportDocumentContext): string {
	const p = m.poll;
	if (!p) return '';
	const opts = p.options
		.map((o) => `<div class="opt"><span dir="auto">${escapeHtml(o.text)}</span><span>${o.votes}</span></div>`)
		.join('');
	const foot = `${escapeHtml(ctx.labels.pollVotes)}: ${p.totalVoters}${p.closed ? ` - ${escapeHtml(ctx.labels.pollClosed)}` : ''}`;
	return `<div class="poll"><div class="q" dir="auto">${escapeHtml(ctx.labels.poll)}: ${escapeHtml(p.question)}</div>${opts}<div class="foot">${foot}</div></div>`;
}

function messageHtml(m: ExportMessage, ctx: ExportDocumentContext): string {
	const L = ctx.labels;
	const meta = [
		`<span class="name" dir="auto">${escapeHtml(m.sender.name)}</span>`,
		m.sender.username !== m.sender.name ? `<span class="user" dir="ltr">@${escapeHtml(m.sender.username)}</span>` : '',
		m.system ? `<span class="badge">${escapeHtml(L.system)}</span>` : '',
		m.sender.bot ? '<span class="badge">BOT</span>' : '',
		`<time class="time" datetime="${escapeHtml(m.sentAt)}" title="${escapeHtml(m.sentAt)}">${escapeHtml(m.sentAtLocal)}</time>`,
		m.editedAt ? `<span class="badge" title="${escapeHtml(m.editedAt)}">${escapeHtml(L.edited)}</span>` : '',
	].join('');

	let body = '';
	if (m.replyTo) {
		const who = m.replyTo.sender ? `${escapeHtml(m.replyTo.sender)}: ` : '';
		const preview = m.replyTo.preview ? escapeHtml(m.replyTo.preview) : '';
		body += `<div class="reply" dir="auto"><a href="#m-${escapeHtml(m.replyTo.id)}">${escapeHtml(L.replyTo)}</a> ${who}${preview}</div>`;
	}
	const fwd = forwardHeader(m.text);
	const text = fwd && m.text ? m.text.slice(fwd.length).replace(/^\n/, '') : m.text;
	if (fwd) body += `<div class="fwd" dir="auto">${escapeHtml(fwd)}</div>`;
	if (m.undecryptable) body += `<div class="omitted">${escapeHtml(L.undecryptable)}</div>`;
	if (text) body += `<div class="body" dir="auto">${escapeHtml(text)}</div>`;
	if (m.attachment) body += attachmentHtml(m.attachment, ctx);
	if (m.poll) body += pollHtml(m, ctx);
	if (m.sticker) body += `<div class="body" dir="auto">${escapeHtml(L.sticker)}: ${escapeHtml(m.sticker.id)}</div>`;
	if (m.invite) body += `<div class="body" dir="auto">${escapeHtml(L.invite)}${m.invite.name ? `: ${escapeHtml(m.invite.name)}` : ''}</div>`;
	if (m.reactions?.length) {
		body += `<div class="react" title="${escapeHtml(L.reactions)}">${m.reactions
			.map((r) => `<span title="${escapeHtml(r.by.join(', '))}">${escapeHtml(r.emoji)} ${r.count}</span>`)
			.join('')}</div>`;
	}
	if (m.pinned) {
		body += `<div class="flags">${escapeHtml(L.pinned)}${m.pinned.by ? ` - ${escapeHtml(m.pinned.by)}` : ''}</div>`;
	}
	return `<article class="msg${m.system ? ' system' : ''}" id="m-${escapeHtml(m.id)}"><div class="meta">${meta}</div>${body}</article>\n`;
}

/** Writer of the single-file, script-free, RTL-aware HTML transcript. */
export function createHtmlWriter(): ChatWriter {
	let lastDay = '';
	let count = 0;
	return {
		extension: 'html',
		mime: 'text/html',
		begin(ctx) {
			const L = ctx.labels;
			const range = `${ctx.options.from || L.fromStart} - ${ctx.options.to || L.untilNow}`;
			return (
				`<!DOCTYPE html>\n<html lang="${escapeHtml(ctx.lang)}" dir="${ctx.dir}"><head><meta charset="utf-8">` +
				`<meta http-equiv="Content-Security-Policy" content="${escapeHtml(CSP)}">` +
				`<meta name="viewport" content="width=device-width,initial-scale=1">` +
				`<title>${escapeHtml(ctx.chat.name)}</title><style>${STYLE}</style></head><body><div class="wrap">` +
				`<header class="top"><h1 dir="auto">${escapeHtml(ctx.chat.name)}</h1>` +
				(ctx.chat.description ? `<p dir="auto">${escapeHtml(ctx.chat.description)}</p>` : '') +
				`<p>${escapeHtml(L.exportedAt)}: <time datetime="${escapeHtml(ctx.exportedAt)}">${escapeHtml(ctx.exportedAt)}</time></p>` +
				`<p>${escapeHtml(L.range)}: ${escapeHtml(range)}</p></header><main>\n`
			);
		},
		message(m, ctx) {
			count++;
			let out = '';
			if (m.day !== lastDay) {
				lastDay = m.day;
				out += `<div class="day">${escapeHtml(m.day)}</div>\n`;
			}
			return out + messageHtml(m, ctx);
		},
		end(stats: ExportStats, ctx) {
			const empty = count === 0 ? `<div class="empty">${escapeHtml(ctx.labels.noMessages)}</div>` : '';
			return `${empty}</main><footer class="top"><p>${escapeHtml(ctx.labels.messages)}: ${stats.messages}</p></footer></div></body></html>\n`;
		},
	};
}

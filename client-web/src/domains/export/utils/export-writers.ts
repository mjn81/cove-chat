import type { ExportDocumentContext, ExportFormat, ExportMessage, ExportStats } from '../types/export.types';
import { createHtmlWriter } from './export-html';

/** Writes a chat document piece by piece, oldest message first, so the whole text never sits in one string. */
export interface ChatWriter {
	extension: string;
	mime: string;
	begin(ctx: ExportDocumentContext): string;
	message(m: ExportMessage, ctx: ExportDocumentContext): string;
	end(stats: ExportStats, ctx: ExportDocumentContext): string;
}

/** The JSON shape of one message in the export. Stable: external tools may rely on it (`version` in the header). */
export function messageToJson(m: ExportMessage) {
	return {
		id: m.id,
		sent_at: m.sentAt,
		sent_at_local: m.sentAtLocal,
		sender: {
			id: m.sender.id,
			name: m.sender.name,
			username: m.sender.username,
			...(m.sender.system ? { system: true } : {}),
			...(m.sender.bot ? { bot: true } : {}),
		},
		type: m.type,
		...(m.system ? { system: true } : {}),
		...(m.text !== undefined ? { text: m.text } : {}),
		...(m.undecryptable ? { undecryptable: true } : {}),
		...(m.editedAt ? { edited: true, edited_at: m.editedAt } : { edited: false }),
		...(m.replyTo
			? { reply_to: { id: m.replyTo.id, ...(m.replyTo.sender ? { sender: m.replyTo.sender } : {}), ...(m.replyTo.preview ? { preview: m.replyTo.preview } : {}) } }
			: {}),
		...(m.attachment
			? {
					attachment: {
						kind: m.attachment.kind,
						name: m.attachment.name,
						mime: m.attachment.mime,
						size: m.attachment.size,
						...(m.attachment.durationSec !== undefined ? { duration_sec: m.attachment.durationSec } : {}),
						...(m.attachment.path ? { path: m.attachment.path } : {}),
						...(m.attachment.omitted ? { omitted: m.attachment.omitted } : {}),
					},
				}
			: {}),
		...(m.poll
			? {
					poll: {
						question: m.poll.question,
						options: m.poll.options,
						total_voters: m.poll.totalVoters,
						closed: m.poll.closed,
						multiple: m.poll.multiple,
						anonymous: m.poll.anonymous,
						...(m.poll.closesAt ? { closes_at: m.poll.closesAt } : {}),
					},
				}
			: {}),
		...(m.sticker ? { sticker: m.sticker } : {}),
		...(m.invite ? { invite: m.invite } : {}),
		...(m.reactions ? { reactions: m.reactions } : {}),
		...(m.pinned ? { pinned: { at: m.pinned.at, ...(m.pinned.by ? { by: m.pinned.by } : {}) } } : {}),
	};
}

/** Machine-readable writer: one JSON object, messages oldest first. */
export function createJsonWriter(): ChatWriter {
	let first = true;
	return {
		extension: 'json',
		mime: 'application/json',
		begin(ctx) {
			const head = {
				format: 'cove-chat-export',
				version: 1,
				exported_at: ctx.exportedAt,
				chat: ctx.chat,
				range: { from: ctx.options.from || null, to: ctx.options.to || null },
				include_attachments: ctx.options.includeAttachments,
			};
			return `${JSON.stringify(head, null, 1).replace(/\n}$/, '')},\n "messages": [\n`;
		},
		message(m) {
			const out = `${first ? '' : ',\n'}${JSON.stringify(messageToJson(m))}`;
			first = false;
			return out;
		},
		end(stats) {
			const s = {
				messages: stats.messages,
				attachments: stats.attachments,
				omitted_attachments: stats.omittedAttachments,
			};
			return `\n ],\n "stats": ${JSON.stringify(s)}\n}\n`;
		},
	};
}

const mdLine = (s: string) => s.replace(/\r?\n/g, ' ').replace(/([\\`*_[\]<>#|])/g, '\\$1');

/** Plain Markdown writer: user text sits in block quotes, names and metadata are escaped. */
export function createMarkdownWriter(): ChatWriter {
	let lastDay = '';
	return {
		extension: 'md',
		mime: 'text/markdown',
		begin(ctx) {
			const L = ctx.labels;
			return `# ${mdLine(ctx.chat.name)}\n\n${L.exportedAt}: ${ctx.exportedAt}\n\n${L.range}: ${ctx.options.from || L.fromStart} - ${ctx.options.to || L.untilNow}\n\n`;
		},
		message(m, ctx) {
			const L = ctx.labels;
			let out = '';
			if (m.day !== lastDay) {
				lastDay = m.day;
				out += `## ${m.day}\n\n`;
			}
			const flags = [m.editedAt ? L.edited : '', m.pinned ? L.pinned : '', m.system ? L.system : ''].filter(Boolean).join(', ');
			out += `**${mdLine(m.sender.name)}** (${mdLine(m.sender.username)}) - ${m.sentAtLocal} (${m.sentAt})${flags ? ` [${flags}]` : ''}\n\n`;
			const quote = (s: string) => `${s.split(/\r?\n/).map((l) => `> ${mdLine(l)}`).join('\n')}\n\n`;
			if (m.replyTo) out += quote(`${L.replyTo} ${m.replyTo.sender ? `${m.replyTo.sender}: ` : ''}${m.replyTo.preview ?? m.replyTo.id}`);
			if (m.undecryptable) out += quote(L.undecryptable);
			if (m.text) out += quote(m.text);
			if (m.attachment) {
				const a = m.attachment;
				out += a.path ? `[${mdLine(a.name)}](${a.path.split('/').map(encodeURIComponent).join('/')})\n\n` : quote(`${a.name} - ${L.attachmentOmitted}`);
			}
			if (m.poll) {
				out += quote(`${L.poll}: ${m.poll.question}\n${m.poll.options.map((o) => `${o.text}: ${o.votes}`).join('\n')}\n${L.pollVotes}: ${m.poll.totalVoters}${m.poll.closed ? ` - ${L.pollClosed}` : ''}`);
			}
			if (m.sticker) out += quote(`${L.sticker}: ${m.sticker.id}`);
			if (m.invite) out += quote(`${L.invite}${m.invite.name ? `: ${m.invite.name}` : ''}`);
			if (m.reactions?.length) out += `${m.reactions.map((r) => `${r.emoji} ${r.count}`).join('  ')}\n\n`;
			return out;
		},
		end(stats, ctx) {
			return `---\n${ctx.labels.messages}: ${stats.messages}\n`;
		},
	};
}

/** The writer for a format. */
export function createWriter(format: ExportFormat): ChatWriter {
	if (format === 'json') return createJsonWriter();
	if (format === 'markdown') return createMarkdownWriter();
	return createHtmlWriter();
}

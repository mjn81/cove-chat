import { parseBotMessage } from '@/domains/bots/utils/bot-message';
import { parseInvite } from '@/domains/channels/utils/invite-message';
import { parsePoll } from '@/domains/polls/utils/polls';
import { parseSticker } from '@/domains/stickers/utils/sticker-message';
import type { Channel } from '@/types/api';
import type {
	AttachmentMeta,
	ExportAttachment,
	ExportMessage,
	ExportPinInfo,
	ExportPoll,
	ExportSender,
	ExportSourceMessage,
} from '../types/export.types';

const pad2 = (n: number) => String(n).padStart(2, '0');

/** `YYYY-MM-DD` of a moment in the local time zone. */
export function localDay(date: Date): string {
	return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
}

/** The instant a local `YYYY-MM-DD` day starts (`end` false) or ends, 23:59:59.999 (`end` true). `null` for bad input. */
export function dayBoundary(day: string | undefined, end: boolean): Date | null {
	const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day ?? '');
	if (!m) return null;
	const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
	return end ? new Date(y, mo - 1, d, 23, 59, 59, 999) : new Date(y, mo - 1, d, 0, 0, 0, 0);
}

/** How the sender of a message is named, resolved from the channel's member maps. */
export function senderOf(channel: Pick<Channel, 'member_names' | 'member_domains' | 'member_remote' | 'member_system' | 'member_bots'>, id: string): ExportSender {
	const name = channel.member_names?.[id] ?? '';
	// Only people of another server carry an address; local accounts are plain usernames.
	const domain = channel.member_remote?.[id] ? channel.member_domains?.[id] : undefined;
	const sender: ExportSender = {
		id,
		name: name || id,
		username: name ? (domain ? `${name}@${domain}` : name) : id,
	};
	if (channel.member_system?.[id]) sender.system = true;
	if (channel.member_bots?.[id]) sender.bot = true;
	return sender;
}

/**
 * Reads the JSON body of a file, voice or video message.
 *
 * @returns The attachment facts, or `null` when the body is damaged or still encrypted.
 */
export function parseAttachmentMeta(type: string, text: string | undefined): AttachmentMeta | null {
	if (!text) return null;
	let data: unknown;
	try {
		data = JSON.parse(text);
	} catch {
		return null;
	}
	if (typeof data !== 'object' || data === null || Array.isArray(data)) return null;
	const d = data as Record<string, unknown>;
	if (typeof d.file_id !== 'string' || d.file_id === '' || typeof d.nonce !== 'string' || typeof d.mime !== 'string') return null;
	return {
		fileId: d.file_id,
		name: typeof d.name === 'string' && d.name ? d.name : type === 'voice' ? 'voice' : 'file',
		mime: d.mime,
		size: typeof d.size === 'number' && d.size > 0 ? d.size : 0,
		nonce: d.nonce,
		durationSec: typeof d.duration === 'number' ? d.duration : undefined,
		// Audio is stored without compression, everything else is zstd-compressed (see forward-copy.ts).
		asAudio: d.mime.startsWith('audio/') || type === 'voice',
	};
}

/** Whether a message type carries a downloadable file. */
export function isFileType(type: string): type is 'file' | 'voice' | 'video' {
	return type === 'file' || type === 'voice' || type === 'video';
}

/** A file name that is safe inside a ZIP and on every file system: no path parts or reserved characters. */
export function safeFileName(name: string): string {
	// eslint-disable-next-line no-control-regex
	let n = name.replace(/[\u0000-\u001f<>:"/\\|?*\u007f]/g, '_').replace(/^\.+/, '_').trim();
	if (n.length > 80) {
		const dot = n.lastIndexOf('.');
		const ext = dot > 0 && n.length - dot <= 10 ? n.slice(dot) : '';
		n = n.slice(0, 80 - ext.length) + ext;
	}
	return n || 'file';
}

/** Short one-line form of a message body, for the reply reference. */
export function previewOf(m: ExportMessage, max = 120): string {
	let s = m.text ?? '';
	if (m.poll) s = m.poll.question;
	else if (m.attachment) s = m.text || m.attachment.name;
	else if (m.sticker) s = m.sticker.id;
	s = s.replace(/\s+/g, ' ').trim();
	return s.length > max ? `${s.slice(0, max - 1)}…` : s;
}

/** The attribution line a forwarded or saved message starts with (`↪ Saved from #x · 2026-01-02`), if any. */
export function forwardHeader(text: string | undefined): string | null {
	if (!text?.startsWith('↪ ')) return null;
	const first = text.split('\n', 1)[0];
	return first.length > 1 ? first : null;
}

/** Builds the poll block from the decrypted body and the server's tally. */
function pollOf(src: ExportSourceMessage): ExportPoll | undefined {
	const body = parsePoll(src.text);
	if (!body) return undefined;
	const state = src.poll_state;
	return {
		question: body.q,
		options: body.o.map((text, i) => ({ text, votes: state?.counts?.[i] ?? 0 })),
		totalVoters: state?.total_voters ?? 0,
		closed: Boolean(state?.closed),
		multiple: Boolean(src.poll?.multiple),
		anonymous: Boolean(src.poll?.anonymous),
		closesAt: src.poll?.closes_at,
	};
}

/**
 * Turns one decrypted history message into its export form.
 *
 * @param src - The message with `text` filled in (`[encrypted]` / `[decryption failed]` when it could not be read).
 * @param channel - The chat, for the sender names.
 * @param pins - Pin facts by message id.
 * @param formatLocal - Local-time rendering of an ISO timestamp.
 */
export function toExportMessage(
	src: ExportSourceMessage,
	channel: Channel,
	pins: Map<string, ExportPinInfo>,
	formatLocal: (iso: string) => string,
): ExportMessage {
	const sent = new Date(src.sent_at);
	const sender = senderOf(channel, src.sender_id);
	const out: ExportMessage = {
		id: src.id,
		sentAt: sent.toISOString(),
		sentAtLocal: formatLocal(sent.toISOString()),
		day: localDay(sent),
		sender,
		type: src.type,
	};
	if (sender.system) out.system = true;
	if (src.edited_at) out.editedAt = new Date(src.edited_at).toISOString();
	if (src.reply_to_id) out.replyTo = { id: src.reply_to_id };

	const text = src.text;
	if (text === '[encrypted]' || text === '[decryption failed]') {
		out.undecryptable = true;
	} else if (src.type === 'text') {
		out.text = text ?? '';
	} else if (src.type === 'poll') {
		out.poll = pollOf(src);
	} else if (src.type === 'sticker') {
		const s = parseSticker(text);
		if (s) out.sticker = { pack: s.pack_id, id: s.sticker_id };
	} else if (src.type === 'invite') {
		const inv = text ? parseInvite(text) : null;
		out.invite = { name: inv?.name };
	} else if (src.type === 'bot') {
		out.text = parseBotMessage(text)?.text ?? '';
	}

	if (src.reactions?.length) {
		out.reactions = src.reactions.map((r) => ({
			emoji: r.emoji,
			count: r.count,
			by: (r.user_ids ?? []).map((id) => senderOf(channel, id).name),
		}));
	}
	const pin = pins.get(src.id);
	if (pin) out.pinned = { by: pin.pinnedBy ? senderOf(channel, pin.pinnedBy).name : undefined, at: pin.pinnedAt };
	return out;
}

/** The attachment block of a message whose bytes are (or are not) part of the export. */
export function attachmentOf(type: 'file' | 'voice' | 'video', meta: AttachmentMeta, patch: Partial<ExportAttachment>): ExportAttachment {
	return { kind: type, name: meta.name, mime: meta.mime, size: meta.size, durationSec: meta.durationSec, ...patch };
}

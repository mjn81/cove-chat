import { decryptMessage, getChannelKey, base64ToBytes } from '@/ws';
import { isAnimatedMime } from '@/domains/gifs/utils/animated';
import { foldForSearch } from '@/utils/search';
import { formatMonthYear } from '@/lib/calendar';
import i18n from '@/i18n';
import type { ChannelFileEntry } from '@/api/client';
import type { Message } from '@/types/api';
import type { LinkRow } from '@/lib/history-filter';

/** What the Files tab shows for one entry, read from the encrypted message body on the client. */
export interface FileItem {
	entry: ChannelFileEntry;
	/** The linked message in the shape the chat components expect. */
	message: Message;
	name: string;
	caption?: string;
	mime: string;
	size: number;
	/** A decrypted thumbnail as an object URL (images and videos only). */
	thumbUrl?: string;
	/** A GIF or other animated image: counted as a GIF, not as an ordinary photo. */
	animated: boolean;
	/** Length of a video or voice message in seconds, when the sender recorded it. */
	durationSec?: number;
}

interface FileBody {
	name?: string;
	caption?: string;
	text?: string;
	mime?: string;
	size?: number;
	thumb_ciphertext?: string;
	thumb_nonce?: string;
	as_document?: boolean;
	gif?: boolean;
	duration?: number;
}

/** The entry's message as the chat code sees it, so the existing decryption and bubbles can be reused. */
export function entryMessage(e: ChannelFileEntry): Message {
	return {
		id: e.message_id,
		channel_id: e.channel_id,
		sender_id: e.owner_id,
		type: e.message_type,
		ciphertext: e.message_ciphertext,
		nonce: e.message_nonce,
		compression: e.message_compression,
		sent_at: e.message_sent_at,
	};
}

/**
 * Decrypts one entry with the channel key, using the same message decryption as the chat. Never throws: an entry
 * that cannot be read (key not loaded yet, odd body) still lists with its MIME type and size from the server.
 */
export async function describeEntry(e: ChannelFileEntry, withThumb: boolean): Promise<FileItem> {
	const message = entryMessage(e);
	const item: FileItem = { entry: e, message, name: '', mime: e.mime, size: e.size, animated: isAnimatedMime(e.mime) };
	try {
		const plain = await decryptMessage(message);
		if (plain === '[encrypted]' || plain === '[decryption failed]') return item;
		const body = JSON.parse(plain) as FileBody;
		item.name = body.name ?? '';
		item.caption = body.caption ?? body.text;
		item.mime = body.mime ?? e.mime;
		item.size = body.size ?? e.size;
		if (typeof body.duration === 'number' && body.duration > 0) item.durationSec = body.duration;
		item.animated = !body.as_document && (body.gif === true || isAnimatedMime(item.mime));
		if (withThumb && !body.as_document && body.thumb_ciphertext && body.thumb_nonce) {
			item.thumbUrl = await decryptThumb(e.channel_id, body.thumb_ciphertext, body.thumb_nonce);
		}
	} catch {
		// Leave the plain server-side facts.
	}
	return item;
}

async function decryptThumb(channelId: string, cipher: string, nonce: string): Promise<string | undefined> {
	const key = getChannelKey(channelId);
	if (!key) return undefined;
	const cryptoKey = await crypto.subtle.importKey('raw', key.buffer as ArrayBuffer, { name: 'AES-GCM' }, false, ['decrypt']);
	const bytes = await crypto.subtle.decrypt(
		{ name: 'AES-GCM', iv: base64ToBytes(nonce) as BufferSource },
		cryptoKey,
		base64ToBytes(cipher) as BufferSource,
	);
	return URL.createObjectURL(new Blob([bytes], { type: 'image/webp' }));
}

/** Keeps the items whose name or caption contains `query` (accent- and case-insensitive); an empty query keeps all. */
export function filterByName(items: FileItem[], query: string): FileItem[] {
	const q = foldForSearch(query.trim());
	if (!q) return items;
	return items.filter((i) => foldForSearch(`${i.name} ${i.caption ?? ''}`).includes(q));
}

/** `m:ss` (or `h:mm:ss`) for a length in seconds. */
export function formatDuration(totalSec: number): string {
	const s = Math.max(0, Math.round(totalSec));
	const h = Math.floor(s / 3600);
	const m = Math.floor((s % 3600) / 60);
	const sec = String(s % 60).padStart(2, '0');
	return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${sec}` : `${m}:${sec}`;
}

/** A file size as B, KB, MB or GB with at most one decimal. */
export function formatFileSize(bytes: number): string {
	if (bytes >= 1 << 30) return `${(bytes / (1 << 30)).toFixed(1)} GB`;
	if (bytes >= 1 << 20) return `${(bytes / (1 << 20)).toFixed(1)} MB`;
	if (bytes >= 1 << 10) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
	return `${Math.max(0, bytes)} B`;
}

export type FileKind = 'pdf' | 'doc' | 'sheet' | 'archive' | 'audio' | 'video' | 'image' | 'text' | 'other';

/** The icon family of a file, from its MIME type and, when that is generic, its extension. */
export function fileKind(mime: string, name = ''): FileKind {
	const m = mime.toLowerCase();
	const ext = name.toLowerCase().split('.').pop() ?? '';
	if (m.startsWith('audio/')) return 'audio';
	if (m.startsWith('video/')) return 'video';
	if (m.startsWith('image/')) return 'image';
	if (m === 'application/pdf' || ext === 'pdf') return 'pdf';
	if (/(zip|rar|7z|tar|gzip|compressed)/.test(m) || ['zip', 'rar', '7z', 'tar', 'gz'].includes(ext)) return 'archive';
	if (/(spreadsheet|excel|csv)/.test(m) || ['xls', 'xlsx', 'csv', 'ods'].includes(ext)) return 'sheet';
	if (/(word|document|presentation|powerpoint|rtf)/.test(m) || ['doc', 'docx', 'ppt', 'pptx', 'odt', 'rtf'].includes(ext)) return 'doc';
	if (m.startsWith('text/') || ['txt', 'md', 'log', 'json', 'xml'].includes(ext)) return 'text';
	return 'other';
}

/** Items grouped by the calendar month they were sent in, in the order given (newest first stays newest first). */
export interface MonthGroup<T> {
	/** `YYYY-MM`, stable for keys. */
	key: string;
	/** First instant of the month, for formatting the header. */
	date: Date;
	items: T[];
}

export function groupByMonth<T>(items: T[], sentAt: (item: T) => string): MonthGroup<T>[] {
	const groups: MonthGroup<T>[] = [];
	for (const item of items) {
		const d = new Date(sentAt(item));
		const valid = !Number.isNaN(d.getTime());
		const key = valid ? `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}` : 'unknown';
		let g = groups[groups.length - 1];
		if (!g || g.key !== key) {
			g = { key, date: valid ? new Date(d.getFullYear(), d.getMonth(), 1) : new Date(0), items: [] };
			groups.push(g);
		}
		g.items.push(item);
	}
	return groups;
}

/** "December 2026" in the app language (the Gregorian calendar, also in Persian and Arabic); `locale` overrides the UI language. */
export function monthLabel(date: Date, locale?: string): string {
	return formatMonthYear(locale || i18n.language || 'en', date);
}

/** The row title: the first line of the message when it says more than the bare link, otherwise the domain. */
export function linkTitle(row: Pick<LinkRow, 'url' | 'domain' | 'message'>): string {
	const line = row.message.text
		.split('\n')
		.map((l) => l.replace(row.url, '').replace(/\s+/g, ' ').trim())
		.find((l) => l.length > 0);
	if (!line) return row.domain;
	return line.length > 90 ? `${line.slice(0, 90)}…` : line;
}

/** The letter drawn in the favicon tile. No real favicon is fetched: that request would tell the site who is reading. */
export function linkInitial(domain: string): string {
	const bare = domain.replace(/^www\./i, '');
	return (bare.charAt(0) || '?').toUpperCase();
}

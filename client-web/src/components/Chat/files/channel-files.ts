import { decryptMessage, getChannelKey, base64ToBytes } from '@/ws';
import { isAnimatedMime } from '@/domains/gifs/utils/animated';
import { foldForSearch } from '@/utils/search';
import type { ChannelFileEntry } from '@/api/client';
import type { Message } from '@/types/api';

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

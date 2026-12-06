/**
 * Link previews that stay private: the SENDER's app fetches the page (on the device, or through the server only when
 * the admin enabled that), builds this small object and puts it, encrypted with the channel key, in the message's
 * `preview` field. Readers decrypt it and draw the card; nobody else ever fetches the link, and the server only sees
 * an opaque blob. The Android client reads and writes the same format (`LinkPreviewPayload.kt`).
 *
 * Wire format of `Message.preview`: base64 of `nonce (12 bytes) || AES-256-GCM(channel key, nonce, utf8 JSON)`, where
 * the JSON is {@link LinkPreview}. Unknown versions and anything that fails to decrypt or parse give no card.
 */
import { extractLinks } from './link-extract';

export const PREVIEW_VERSION = 1;
const MAX_DESC = 300;
const MAX_TITLE = 200;
const MAX_SITE = 100;
const NONCE_BYTES = 12;

/** The encrypted thumbnail of a preview: an AES-256-GCM encrypted JPEG uploaded like any encrypted file. */
export interface PreviewImage {
	file_id: string;
	/** Base64 12-byte nonce the image was encrypted with. */
	nonce: string;
	mime: string;
	w?: number;
	h?: number;
}

/** The decrypted preview. */
export interface LinkPreview {
	v: number;
	/** The link as typed in the message (the first one); the card shows only while it is still the first link. */
	url: string;
	site?: string;
	title?: string;
	desc?: string;
	img?: PreviewImage;
}

function clip(value: unknown, max: number): string | undefined {
	if (typeof value !== 'string') return undefined;
	const s = value.replace(/\s+/g, ' ').trim();
	if (!s) return undefined;
	const chars = [...s];
	return chars.length <= max ? s : `${chars.slice(0, max - 1).join('')}…`;
}

/** Builds a payload from fetched page data, clipping every field to its limit. */
export function buildPreview(
	url: string,
	data: { site?: string; title?: string; desc?: string },
	img?: PreviewImage,
): LinkPreview {
	return {
		v: PREVIEW_VERSION,
		url,
		site: clip(data.site, MAX_SITE),
		title: clip(data.title, MAX_TITLE),
		desc: clip(data.desc, MAX_DESC),
		img,
	};
}

/** Whether a preview has anything worth showing. */
export function hasContent(p: Pick<LinkPreview, 'site' | 'title' | 'desc'>): boolean {
	return Boolean(p.title || p.desc || p.site);
}

function bytesToBase64(bytes: Uint8Array): string {
	let s = '';
	for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
	return btoa(s);
}

function base64ToBytes(b64: string): Uint8Array {
	const s = atob(b64);
	const out = new Uint8Array(s.length);
	for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i);
	return out;
}

async function aesKey(raw: Uint8Array): Promise<CryptoKey> {
	return crypto.subtle.importKey('raw', raw.buffer.slice(raw.byteOffset, raw.byteOffset + raw.byteLength) as ArrayBuffer, 'AES-GCM', false, [
		'encrypt',
		'decrypt',
	]);
}

/**
 * Encrypts a preview for the `preview` field of an outgoing message.
 *
 * @param preview - The preview to embed.
 * @param channelKey - The raw 32-byte channel key the message body is encrypted with.
 * @returns Base64 of nonce || ciphertext.
 */
export async function encodePreview(preview: LinkPreview, channelKey: Uint8Array): Promise<string> {
	const nonce = crypto.getRandomValues(new Uint8Array(NONCE_BYTES));
	const ct = new Uint8Array(
		await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce }, await aesKey(channelKey), new TextEncoder().encode(JSON.stringify(preview))),
	);
	const out = new Uint8Array(nonce.length + ct.length);
	out.set(nonce);
	out.set(ct, nonce.length);
	return bytesToBase64(out);
}

/**
 * Decrypts the `preview` field of a received message.
 *
 * @returns The preview, or `null` when it is missing, from another version, not decryptable with this key, or not
 *   a well-formed preview (a bad blob must never break rendering).
 */
export async function decodePreview(blob: string | undefined, channelKey: Uint8Array | undefined): Promise<LinkPreview | null> {
	if (!blob || !channelKey) return null;
	try {
		const raw = base64ToBytes(blob);
		if (raw.length <= NONCE_BYTES) return null;
		const plain = await crypto.subtle.decrypt(
			{ name: 'AES-GCM', iv: raw.subarray(0, NONCE_BYTES) as BufferSource },
			await aesKey(channelKey),
			raw.subarray(NONCE_BYTES) as BufferSource,
		);
		const j = JSON.parse(new TextDecoder().decode(plain)) as Record<string, unknown>;
		if (j.v !== PREVIEW_VERSION || typeof j.url !== 'string' || !j.url) return null;
		const img = j.img as Record<string, unknown> | undefined;
		const image: PreviewImage | undefined =
			img && typeof img.file_id === 'string' && typeof img.nonce === 'string'
				? {
						file_id: img.file_id,
						nonce: img.nonce,
						mime: typeof img.mime === 'string' ? img.mime : 'image/jpeg',
						w: typeof img.w === 'number' ? img.w : undefined,
						h: typeof img.h === 'number' ? img.h : undefined,
					}
				: undefined;
		const p: LinkPreview = {
			v: PREVIEW_VERSION,
			url: j.url,
			site: clip(j.site, MAX_SITE),
			title: clip(j.title, MAX_TITLE),
			desc: clip(j.desc, MAX_DESC),
			img: image,
		};
		return hasContent(p) ? p : null;
	} catch {
		return null;
	}
}

/** The one link of a message that gets a preview: its first. */
export function firstLink(text: string): string | null {
	return extractLinks(text)[0]?.url ?? null;
}

function sameUrl(a: string, b: string): boolean {
	return a.replace(/\/+$/, '') === b.replace(/\/+$/, '');
}

/**
 * Whether a preview still belongs to the message text: it shows only while the text's first link is the previewed
 * one, so an edit that removes or replaces the link hides a stale card.
 */
export function previewMatchesText(preview: Pick<LinkPreview, 'url'>, text: string | undefined): boolean {
	const first = text ? firstLink(text) : null;
	return first !== null && sameUrl(first, preview.url);
}

/** Decrypts the thumbnail bytes of a preview (the downloaded file body) with its own nonce. */
export async function decryptPreviewImage(cipher: Uint8Array, img: PreviewImage, channelKey: Uint8Array): Promise<Uint8Array> {
	const plain = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: base64ToBytes(img.nonce) as BufferSource }, await aesKey(channelKey), cipher as BufferSource);
	return new Uint8Array(plain);
}

/** Encrypts thumbnail bytes; returns the ciphertext and the base64 nonce to store in {@link PreviewImage}. */
export async function encryptPreviewImage(bytes: Uint8Array, channelKey: Uint8Array): Promise<{ cipher: Uint8Array; nonce: string }> {
	const nonce = crypto.getRandomValues(new Uint8Array(NONCE_BYTES));
	const cipher = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce }, await aesKey(channelKey), bytes as BufferSource));
	return { cipher, nonce: bytesToBase64(nonce) };
}

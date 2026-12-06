import { apiLinkPreview, apiUploadFile } from '@/api/client';
import { encryptPreviewImage, buildPreview, hasContent, type LinkPreview } from '@/lib/link-preview';
import { isWails } from '@/utils/wails';
import { logger } from '@/utils/logger';

/** Page data before it is turned into a message payload. */
export interface FetchedPage {
	title?: string;
	desc?: string;
	site?: string;
	/** Base64 of the original picture, if the page has one. */
	imageBase64?: string;
	imageMime?: string;
}

/** Longest edge of the thumbnail, and the size cap of its JPEG. */
export const THUMB_MAX_EDGE = 320;
export const THUMB_MAX_BYTES = 100 * 1024;

/** A fetch that failed for a reason that may pass (rate limit, network, 5xx): the caller must not remember it. */
export class TransientPreviewError extends Error {}

/** Server answers that are final for a link: feature off, blocked or invalid target, nothing to show / not HTML. */
const DEFINITIVE_STATUSES = new Set([400, 404, 422]);

/**
 * Fetches a page for a preview. On the desktop app the Go side fetches it on this device; in a browser the server
 * does, but only when the admin enabled that (`serverFetch`); otherwise there is simply no preview.
 *
 * @param serverOnly - Never fetch on this device, not even in the desktop app. Used for received messages: a direct
 *   fetch would tell the link's owner the reader's IP address and when the message was read.
 * @returns The page data, or `null` when there is definitively nothing to show for this link.
 * @throws TransientPreviewError when the fetch failed in a way that may succeed later (429, 5xx, network).
 */
export async function fetchPage(url: string, serverFetch: boolean, serverOnly = false): Promise<FetchedPage | null> {
	try {
		if (isWails() && !serverOnly) {
			const { FetchLinkPreview } = await import('@/wailsjs/go/main/App');
			const r = await FetchLinkPreview(url);
			return { title: r.title, desc: r.description, site: r.site_name, imageBase64: r.image || undefined, imageMime: r.image_mime || undefined };
		}
		if (!serverFetch) return null;
		const r = await apiLinkPreview(url);
		return { title: r.title, desc: r.description, site: r.site_name, imageBase64: r.image, imageMime: r.image_mime };
	} catch (err) {
		logger.debug('link preview fetch failed', { error: String(err) });
		const status = (err as { status?: unknown } | null)?.status;
		if (typeof status === 'number' && DEFINITIVE_STATUSES.has(status)) return null;
		throw new TransientPreviewError(String(err));
	}
}

/** Draws [bitmap] at most THUMB_MAX_EDGE wide and re-encodes it as JPEG, lowering quality until it fits the cap. */
async function toJpeg(bitmap: ImageBitmap): Promise<{ bytes: Uint8Array; w: number; h: number } | null> {
	const scale = Math.min(1, THUMB_MAX_EDGE / Math.max(bitmap.width, bitmap.height));
	const w = Math.max(1, Math.round(bitmap.width * scale));
	const h = Math.max(1, Math.round(bitmap.height * scale));
	const canvas = document.createElement('canvas');
	canvas.width = w;
	canvas.height = h;
	const ctx = canvas.getContext('2d');
	if (!ctx) return null;
	ctx.fillStyle = '#fff'; // JPEG has no alpha
	ctx.fillRect(0, 0, w, h);
	ctx.drawImage(bitmap, 0, 0, w, h);
	for (const q of [0.8, 0.65, 0.5, 0.35]) {
		const blob = await new Promise<Blob | null>((res) => canvas.toBlob(res, 'image/jpeg', q));
		if (blob && blob.size <= THUMB_MAX_BYTES) return { bytes: new Uint8Array(await blob.arrayBuffer()), w, h };
	}
	return null;
}

/** Resizes the page picture client-side to a small JPEG, or `null` when it is unusable. */
export async function makeThumbnail(base64: string, mime: string): Promise<{ bytes: Uint8Array; w: number; h: number } | null> {
	try {
		const bin = atob(base64);
		const raw = new Uint8Array(bin.length);
		for (let i = 0; i < bin.length; i++) raw[i] = bin.charCodeAt(i);
		const bitmap = await createImageBitmap(new Blob([raw], { type: mime }));
		try {
			return await toJpeg(bitmap);
		} finally {
			bitmap.close();
		}
	} catch {
		return null;
	}
}

/**
 * Turns fetched page data into the payload to embed. The picture, when there is one, is shrunk, encrypted with the
 * channel key and uploaded like any encrypted file; a failed picture only means a card without a thumbnail.
 *
 * @returns The preview, or `null` when the page had nothing worth showing.
 */
export async function buildPreviewPayload(
	url: string,
	page: FetchedPage,
	channelKey: Uint8Array,
	channelId: string,
): Promise<LinkPreview | null> {
	const base = buildPreview(url, { site: page.site, title: page.title, desc: page.desc });
	if (!hasContent(base)) return null;
	if (page.imageBase64 && page.imageMime) {
		const thumb = await makeThumbnail(page.imageBase64, page.imageMime);
		if (thumb) {
			try {
				const { cipher, nonce } = await encryptPreviewImage(thumb.bytes, channelKey);
				const res = await apiUploadFile(new Blob([cipher as BlobPart], { type: 'application/octet-stream' }), 'application/octet-stream', undefined, undefined, undefined, channelId);
				base.img = { file_id: res.id, nonce, mime: 'image/jpeg', w: thumb.w, h: thumb.h };
			} catch (err) {
				logger.warn('Could not upload the link preview picture', { error: String(err) });
			}
		}
	}
	return base;
}

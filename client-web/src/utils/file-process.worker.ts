/// <reference lib="webworker" />
/**
 * Off-main-thread half of `encryptAndCompressFile`: image downscale to WebP, the blur thumbnail, ZSTD and AES-GCM.
 * Everything here is DOM-free (OffscreenCanvas, createImageBitmap, crypto.subtle, WASM), so a 20 MB photo no longer
 * blocks the composer for a few hundred milliseconds. Buffers are handed back by transfer, not copied.
 *
 * Videos and audio only get their main data processed here; their thumbnail and waveform need a media element or
 * an audio context, which only the page has, so `encryptAndCompressFile` finishes those itself.
 */
import { compress, init } from '@bokuweb/zstd-wasm';
import { resolveMime } from '@/domains/files/utils/audio-mime';
import { isAmbiguousImageMime, sniffAnimated, SNIFF_BYTES } from '@/domains/gifs/utils/animated';
import { fitWithin } from './fit-within';
import type { WorkerRequest, WorkerResponse } from './file-process-protocol';

let zstdReady: Promise<void> | null = null;
const ensureZstd = () => (zstdReady ??= init().then(() => undefined));

const NOT_COMPRESSIBLE = (type: string) =>
	!type.startsWith('image/') || type === 'image/gif' || type.includes('svg') || type.includes('heic') || type.includes('heif');

/** Image to WebP at most `maxDimension` on the long side; the original file when that does not make it smaller. */
async function compressImage(file: File, maxDimension = 1920, quality = 0.82): Promise<{ file: File; bitmap: ImageBitmap | null }> {
	if (NOT_COMPRESSIBLE(file.type)) return { file, bitmap: null };
	if (isAmbiguousImageMime(file.type) && sniffAnimated(new Uint8Array(await file.slice(0, SNIFF_BYTES).arrayBuffer()))) {
		return { file, bitmap: null };
	}
	const bitmap = await createImageBitmap(file);
	const { width, height } = fitWithin(bitmap.width, bitmap.height, maxDimension);
	const canvas = new OffscreenCanvas(width, height);
	const ctx = canvas.getContext('2d');
	if (!ctx) return { file, bitmap };
	ctx.drawImage(bitmap, 0, 0, width, height);
	const blob = await canvas.convertToBlob({ type: 'image/webp', quality });
	// Some engines cannot encode WebP here and return PNG; keep the original then.
	if (blob.type !== 'image/webp' || blob.size >= file.size) return { file, bitmap };
	return { file: new File([blob], file.name.replace(/\.[^/.]+$/, '') + '.webp', { type: 'image/webp' }), bitmap };
}

async function thumbnail(bitmap: ImageBitmap, maxSide = 48): Promise<Uint8Array | null> {
	const { width, height } = fitWithin(bitmap.width, bitmap.height, maxSide);
	const canvas = new OffscreenCanvas(width, height);
	const ctx = canvas.getContext('2d');
	if (!ctx) return null;
	ctx.drawImage(bitmap, 0, 0, width, height);
	const blob = await canvas.convertToBlob({ type: 'image/webp', quality: 0.5 });
	return blob.type === 'image/webp' ? new Uint8Array(await blob.arrayBuffer()) : null;
}

async function run(req: WorkerRequest): Promise<WorkerResponse> {
	await ensureZstd();
	let effective = req.file;
	let bitmap: ImageBitmap | null = null;
	if (!req.asDocument) {
		const out = await compressImage(req.file);
		effective = out.file;
		bitmap = out.bitmap;
	}
	const raw = await effective.arrayBuffer();
	const mimeType = resolveMime(effective.type, effective.name);
	const data = mimeType.startsWith('audio/') ? new Uint8Array(raw) : compress(new Uint8Array(raw), 10);

	const key = await crypto.subtle.importKey('raw', req.channelKey as BufferSource, 'AES-GCM', false, ['encrypt']);
	const nonce = crypto.getRandomValues(new Uint8Array(12));
	const cipher = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce }, key, data as BufferSource));

	const result: Extract<WorkerResponse, { ok: true }>['result'] = {
		ciphertext: cipher,
		nonce,
		mimeType,
		fileName: effective.name,
		originalSize: effective.size,
		rawBytes: new Uint8Array(raw),
	};
	// The blur thumbnail of an (undecoded-by-the-browser-for-HEIC excluded) image is cheap to make from the same bitmap.
	if (!req.asDocument && effective.type.startsWith('image/') && !effective.type.includes('heic') && !effective.type.includes('heif')) {
		const source = bitmap ?? (await createImageBitmap(effective));
		const thumb = await thumbnail(source);
		if (thumb) {
			const thumbNonce = crypto.getRandomValues(new Uint8Array(12));
			result.thumbnailCipher = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: thumbNonce }, key, thumb as BufferSource));
			result.thumbnailNonce = thumbNonce;
		}
		source.close();
	}
	bitmap?.close();
	return { id: req.id, ok: true, result };
}

self.onmessage = (e: MessageEvent<WorkerRequest>) => {
	const req = e.data;
	run(req).then(
		(res) => {
			const r = res as Extract<WorkerResponse, { ok: true }>;
			const transfer: Transferable[] = [r.result.ciphertext.buffer, r.result.nonce.buffer, r.result.rawBytes.buffer];
			if (r.result.thumbnailCipher) transfer.push(r.result.thumbnailCipher.buffer, r.result.thumbnailNonce!.buffer);
			(self as unknown as Worker).postMessage(res, transfer);
		},
		(err) => (self as unknown as Worker).postMessage({ id: req.id, ok: false, error: String(err) } satisfies WorkerResponse),
	);
};

/**
 * Detecting animated images. A GIF is shown as a GIF (looping, silent, paused for reduced motion) wherever it
 * appears, whether it came from the picker, was uploaded as a file or was forwarded. The MIME type is trusted when it
 * is specific (image/gif, image/apng); for the generic ones (image/webp, image/png, or a type the OS did not know)
 * the magic bytes decide.
 */

/** How many leading bytes {@link sniffAnimated} needs: the APNG animation chunk comes before the pixel data. */
export const SNIFF_BYTES = 64 * 1024;

const ascii = (b: Uint8Array, at: number, s: string): boolean => {
	if (b.length < at + s.length) return false;
	for (let i = 0; i < s.length; i++) if (b[at + i] !== s.charCodeAt(i)) return false;
	return true;
};

/** GIF87a / GIF89a header. */
export function isGifBytes(b: Uint8Array): boolean {
	return ascii(b, 0, 'GIF87a') || ascii(b, 0, 'GIF89a');
}

/** WebP with the animation flag (bit 1 of the VP8X flags byte) set. */
export function isAnimatedWebpBytes(b: Uint8Array): boolean {
	return ascii(b, 0, 'RIFF') && ascii(b, 8, 'WEBP') && ascii(b, 12, 'VP8X') && b.length > 20 && (b[20] & 0x02) !== 0;
}

/** PNG that has an acTL (animation control) chunk before its first IDAT. */
export function isApngBytes(b: Uint8Array): boolean {
	const sig = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
	if (b.length < 8 || sig.some((v, i) => b[i] !== v)) return false;
	let at = 8;
	while (at + 8 <= b.length) {
		const len = ((b[at] << 24) | (b[at + 1] << 16) | (b[at + 2] << 8) | b[at + 3]) >>> 0;
		if (ascii(b, at + 4, 'acTL')) return true;
		if (ascii(b, at + 4, 'IDAT') || ascii(b, at + 4, 'IEND')) return false;
		at += 12 + len;
	}
	return false;
}

/** True when the leading bytes of a file are a GIF, an animated WebP or an APNG. */
export function sniffAnimated(bytes: Uint8Array): boolean {
	return isGifBytes(bytes) || isAnimatedWebpBytes(bytes) || isApngBytes(bytes);
}

/** MIME types that are animations by definition. */
export function isAnimatedMime(mime: string): boolean {
	const m = mime.toLowerCase().split(';')[0].trim();
	return m === 'image/gif' || m === 'image/apng';
}

/** MIME types too generic to decide: the bytes have to be looked at. */
export function isAmbiguousImageMime(mime: string): boolean {
	const m = mime.toLowerCase().split(';')[0].trim();
	return m === 'image/webp' || m === 'image/png' || m === 'image/octet-stream' || m === 'application/octet-stream' || m === '';
}

/** Decides from the MIME type alone, or the bytes when the type is generic and bytes are at hand. */
export function isAnimatedImage(mime: string, bytes?: Uint8Array): boolean {
	if (isAnimatedMime(mime)) return true;
	if (bytes && isAmbiguousImageMime(mime)) return sniffAnimated(bytes);
	return false;
}

/** Whether the decrypted bytes of an image attachment should auto-open and play: small animated images only. */
export const MAX_AUTO_OPEN_BYTES = 8 * 1024 * 1024;

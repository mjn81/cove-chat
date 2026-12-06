import { describe, expect, it } from 'vitest';

import {
	isAmbiguousImageMime,
	isAnimatedImage,
	isAnimatedMime,
	isApngBytes,
	isAnimatedWebpBytes,
	isGifBytes,
	sniffAnimated,
} from './animated';

const ascii = (s: string) => Array.from(s).map((c) => c.charCodeAt(0));
const be32 = (n: number) => [(n >>> 24) & 255, (n >>> 16) & 255, (n >>> 8) & 255, n & 255];
const chunk = (type: string, data: number[]) => [...be32(data.length), ...ascii(type), ...data, 0, 0, 0, 0];
const PNG_SIG = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];

const gif = new Uint8Array([...ascii('GIF89a'), 1, 0, 1, 0, 0, 0, 0]);
const ihdr = chunk('IHDR', new Array(13).fill(0));
const apng = new Uint8Array([...PNG_SIG, ...ihdr, ...chunk('acTL', [0, 0, 0, 2, 0, 0, 0, 0]), ...chunk('IDAT', [1, 2])]);
const png = new Uint8Array([...PNG_SIG, ...ihdr, ...chunk('IDAT', [1, 2]), ...chunk('IEND', [])]);
const webp = (flags: number, fourcc = 'VP8X') =>
	new Uint8Array([...ascii('RIFF'), 30, 0, 0, 0, ...ascii('WEBP'), ...ascii(fourcc), 10, 0, 0, 0, flags, 0, 0, 0, 0, 0, 0, 0, 0, 0]);

describe('animated image detection', () => {
	it('trusts specific MIME types', () => {
		expect(isAnimatedMime('image/gif')).toBe(true);
		expect(isAnimatedMime('IMAGE/GIF; charset=binary')).toBe(true);
		expect(isAnimatedMime('image/apng')).toBe(true);
		expect(isAnimatedMime('image/png')).toBe(false);
		expect(isAnimatedMime('image/webp')).toBe(false);
		expect(isAnimatedMime('video/mp4')).toBe(false);
	});

	it('knows which MIME types are too generic to decide', () => {
		for (const m of ['image/webp', 'image/png', 'application/octet-stream', '']) expect(isAmbiguousImageMime(m)).toBe(true);
		for (const m of ['image/jpeg', 'image/gif', 'video/mp4']) expect(isAmbiguousImageMime(m)).toBe(false);
	});

	it('recognises GIF magic bytes', () => {
		expect(isGifBytes(gif)).toBe(true);
		expect(isGifBytes(new Uint8Array([...ascii('GIF87a')]))).toBe(true);
		expect(isGifBytes(png)).toBe(false);
		expect(isGifBytes(new Uint8Array([71, 73]))).toBe(false);
	});

	it('recognises an APNG by its acTL chunk and a still PNG by its absence', () => {
		expect(isApngBytes(apng)).toBe(true);
		expect(isApngBytes(png)).toBe(false);
		expect(isApngBytes(new Uint8Array(PNG_SIG))).toBe(false);
	});

	it('recognises an animated WebP by the VP8X animation flag only', () => {
		expect(isAnimatedWebpBytes(webp(0x12))).toBe(true);
		expect(isAnimatedWebpBytes(webp(0x10))).toBe(false); // alpha only
		expect(isAnimatedWebpBytes(webp(0x02, 'VP8 '))).toBe(false); // a simple lossy WebP has no flags
		expect(isAnimatedWebpBytes(new Uint8Array(30))).toBe(false);
	});

	it('decides by bytes when the MIME type is generic, and by MIME alone when it is specific', () => {
		expect(isAnimatedImage('image/webp', webp(0x02))).toBe(true);
		expect(isAnimatedImage('image/webp', webp(0))).toBe(false);
		expect(isAnimatedImage('image/png', apng)).toBe(true);
		expect(isAnimatedImage('application/octet-stream', gif)).toBe(true);
		expect(isAnimatedImage('image/gif')).toBe(true);
		expect(isAnimatedImage('image/webp')).toBe(false);
		expect(isAnimatedImage('image/jpeg', gif)).toBe(false); // a specific, non-animated type is not second-guessed
		expect(sniffAnimated(png)).toBe(false);
	});
});

import { describe, it, expect } from 'vitest';
import { compressImageFile, decryptAndDecompressFile, encryptAndCompressFile, formatFileSize, isZstdFrame } from './file';

describe('file compression utilities', () => {
	it('skips non-image files and returns them unchanged', async () => {
		const textFile = new File(['hello world'], 'test.txt', { type: 'text/plain' });
		const result = await compressImageFile(textFile);
		expect(result).toBe(textFile);
		expect(result.name).toBe('test.txt');
	});

	it('skips animated GIF files to preserve animation frames', async () => {
		const gifFile = new File(['GIF89a...'], 'animated.gif', { type: 'image/gif' });
		const result = await compressImageFile(gifFile);
		expect(result).toBe(gifFile);
		expect(result.name).toBe('animated.gif');
	});

	it('skips SVG vector files to preserve resolution independence', async () => {
		const svgFile = new File(['<svg></svg>'], 'icon.svg', { type: 'image/svg+xml' });
		const result = await compressImageFile(svgFile);
		expect(result).toBe(svgFile);
	});

	it('encryptAndCompressFile returns rawBytes for immediate client caching', async () => {
		const channelKey = new Uint8Array(32);
		const file = new File(['test file content'], 'test.txt', { type: 'text/plain' });
		const processed = await encryptAndCompressFile(file, channelKey);
		expect(processed.rawBytes).toBeDefined();
		expect(new TextDecoder().decode(processed.rawBytes)).toBe('test file content');
	});

	it('formats file sizes accurately into human-readable strings', () => {
		expect(formatFileSize(0)).toBe('0 B');
		expect(formatFileSize(-10)).toBe('0 B');
		expect(formatFileSize(500)).toBe('500 B');
		expect(formatFileSize(1024)).toBe('1.0 KB');
		expect(formatFileSize(2048)).toBe('2.0 KB');
		expect(formatFileSize(1024 * 1024)).toBe('1.0 MB');
		expect(formatFileSize(1024 * 1024 * 5.5)).toBe('5.5 MB');
	});
});



describe('decryptAndDecompressFile', () => {
	const seal = async (key: Uint8Array, plain: Uint8Array) => {
		const iv = crypto.getRandomValues(new Uint8Array(12));
		const k = await crypto.subtle.importKey('raw', key.buffer as ArrayBuffer, 'AES-GCM', false, ['encrypt']);
		return { iv, ct: new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, k, plain as BufferSource)) };
	};

	it('round-trips a file that this client compressed', async () => {
		const key = new Uint8Array(32).fill(7);
		const file = new File(['compressed round trip '.repeat(20)], 'a.txt', { type: 'text/plain' });
		const sent = await encryptAndCompressFile(file, key);
		const out = await decryptAndDecompressFile(sent.ciphertext, sent.nonce, key);
		expect(new TextDecoder().decode(out)).toBe('compressed round trip '.repeat(20));
	});

	it('opens a file that a bot or the API uploaded without zstd (AES-GCM only)', async () => {
		const key = new Uint8Array(32).fill(9);
		const raw = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 1, 2, 3, 4, 5]);
		const { iv, ct } = await seal(key, raw);
		const out = await decryptAndDecompressFile(ct, iv, key);
		expect(Array.from(out)).toEqual(Array.from(raw));
	});

	it('detects the zstd frame magic', () => {
		expect(isZstdFrame(new Uint8Array([0x28, 0xb5, 0x2f, 0xfd, 0]))).toBe(true);
		expect(isZstdFrame(new Uint8Array([0x89, 0x50, 0x4e, 0x47]))).toBe(false);
		expect(isZstdFrame(new Uint8Array([0x28, 0xb5]))).toBe(false);
	});
});

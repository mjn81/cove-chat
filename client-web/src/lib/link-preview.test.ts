import { describe, expect, it } from 'vitest';

import {
	buildPreview,
	decodePreview,
	decryptPreviewImage,
	encodePreview,
	encryptPreviewImage,
	firstLink,
	previewMatchesText,
	type LinkPreview,
} from './link-preview';

const key = () => crypto.getRandomValues(new Uint8Array(32));

function b64(bytes: Uint8Array): string {
	return btoa(String.fromCharCode(...bytes));
}

async function encryptRaw(json: unknown, k: Uint8Array): Promise<string> {
	const nonce = crypto.getRandomValues(new Uint8Array(12));
	const ck = await crypto.subtle.importKey('raw', k as BufferSource, 'AES-GCM', false, ['encrypt']);
	const ct = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv: nonce }, ck, new TextEncoder().encode(JSON.stringify(json))));
	return b64(new Uint8Array([...nonce, ...ct]));
}

describe('preview payload', () => {
	it('round-trips through the channel key', async () => {
		const k = key();
		const p = buildPreview('https://example.com/a', { site: 'Example', title: 'Title', desc: 'Desc' }, { file_id: 'f1', nonce: 'AAAAAAAAAAAAAAAA', mime: 'image/jpeg', w: 320, h: 180 });
		const blob = await encodePreview(p, k);
		expect(await decodePreview(blob, k)).toEqual(p);
	});

	it('is nonce(12) followed by the ciphertext, with a fresh nonce every time', async () => {
		const k = key();
		const p = buildPreview('https://example.com', { title: 'T' });
		const a = await encodePreview(p, k);
		const b = await encodePreview(p, k);
		expect(a).not.toEqual(b);
		expect(atob(a).length).toBeGreaterThan(12 + 16);
	});

	it('never exposes the url in the blob', async () => {
		const blob = await encodePreview(buildPreview('https://secret.example/path', { title: 'T' }), key());
		expect(atob(blob)).not.toContain('secret.example');
	});

	it('yields nothing for a wrong key, garbage, an unknown version or a missing url', async () => {
		const k = key();
		const blob = await encodePreview(buildPreview('https://example.com', { title: 'T' }), k);
		expect(await decodePreview(blob, key())).toBeNull();
		expect(await decodePreview('not base64 !!', k)).toBeNull();
		expect(await decodePreview(b64(new Uint8Array(5)), k)).toBeNull();
		expect(await decodePreview(undefined, k)).toBeNull();
		expect(await decodePreview(blob, undefined)).toBeNull();
		expect(await decodePreview(await encryptRaw({ v: 2, url: 'https://x.com', title: 'T' }, k), k)).toBeNull();
		expect(await decodePreview(await encryptRaw({ v: 1, title: 'T' }, k), k)).toBeNull();
		expect(await decodePreview(await encryptRaw({ v: 1, url: 'https://x.com' }, k), k)).toBeNull(); // nothing to show
	});

	it('ignores unknown fields and clips oversized ones', async () => {
		const k = key();
		const blob = await encryptRaw({ v: 1, url: 'https://x.com', title: 'T', desc: 'é'.repeat(500), future: { a: 1 } }, k);
		const p = (await decodePreview(blob, k)) as LinkPreview;
		expect([...(p.desc ?? '')]).toHaveLength(300);
		expect(p.desc?.endsWith('…')).toBe(true);
		expect('future' in p).toBe(false);
	});

	it('encrypts the thumbnail with its own nonce', async () => {
		const k = key();
		const bytes = crypto.getRandomValues(new Uint8Array(500));
		const { cipher, nonce } = await encryptPreviewImage(bytes, k);
		const back = await decryptPreviewImage(cipher, { file_id: 'f', nonce, mime: 'image/jpeg' }, k);
		expect(Array.from(back)).toEqual(Array.from(bytes));
		await expect(decryptPreviewImage(cipher, { file_id: 'f', nonce, mime: 'image/jpeg' }, key())).rejects.toThrow();
	});
});

describe('which link gets a preview', () => {
	it('only the first link', () => {
		expect(firstLink('see https://a.com/x and https://b.com')).toBe('https://a.com/x');
		expect(firstLink('www.a.com hi')).toBe('https://www.a.com');
		expect(firstLink('no links')).toBeNull();
	});

	it('the card shows only while the text still starts with the previewed link', () => {
		const p = { url: 'https://a.com/x' };
		expect(previewMatchesText(p, 'look https://a.com/x ok')).toBe(true);
		expect(previewMatchesText(p, 'look https://a.com/x/ ok')).toBe(true);
		expect(previewMatchesText(p, 'now https://b.com first, then https://a.com/x')).toBe(false);
		expect(previewMatchesText(p, 'link removed')).toBe(false);
		expect(previewMatchesText(p, undefined)).toBe(false);
	});
});

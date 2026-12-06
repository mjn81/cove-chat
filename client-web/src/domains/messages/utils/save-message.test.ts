import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Channel, Message } from '@/types/api';

vi.mock('i18next', () => ({ default: { t: (key: string) => key } }));

const wsSendMessage = vi.fn();
const decryptMessage = vi.fn();
const getChannelKey = vi.fn();
vi.mock('@/ws', () => ({
	wsSendMessage: (...a: unknown[]) => wsSendMessage(...a),
	decryptMessage: (...a: unknown[]) => decryptMessage(...a),
	getChannelKey: (...a: unknown[]) => getChannelKey(...a),
	base64ToBytes: (s: string) => new TextEncoder().encode(s),
}));

const apiGetFile = vi.fn();
vi.mock('@/api/client', () => ({ apiGetFile: (...a: unknown[]) => apiGetFile(...a) }));

const decryptAndDecompressFile = vi.fn();
vi.mock('@/utils/file', () => ({ decryptAndDecompressFile: (...a: unknown[]) => decryptAndDecompressFile(...a) }));

const encryptAndUploadFile = vi.fn();
vi.mock('@/domains/files/utils/upload-encrypted-file', () => ({
	encryptAndUploadFile: (...a: unknown[]) => encryptAndUploadFile(...a),
}));

import { canSaveMessage, saveMessageToSaved, savedSourceLabel } from './save-message';

const SENT = new Date(2026, 11, 5, 10, 0).toISOString();
const HEADER_GROUP = '↪ Saved from #general · 2026-12-05';

const group = { id: 'g1', name: 'general', members: ['me', 'u2', 'u3'] } as Channel;
const dm = { id: 'd1', name: '', members: ['me', 'u2'], member_names: { u2: 'bob' } } as unknown as Channel;
const saved = { id: 's1', name: '', kind: 'saved', members: ['me'] } as Channel;

function msg(type: string, text: string, channel_id = 'g1'): Message & { text?: string } {
	return { id: 'm1', channel_id, type, sender_id: 'u2', sent_at: SENT, text } as unknown as Message & { text?: string };
}

const SOURCE_KEY = new Uint8Array([1]);
const SAVED_KEY = new Uint8Array([2]);

beforeEach(() => {
	vi.clearAllMocks();
	wsSendMessage.mockResolvedValue(true);
	getChannelKey.mockImplementation((id: string) => (id === 's1' ? SAVED_KEY : SOURCE_KEY));
});

describe('savedSourceLabel', () => {
	it('prefixes # for named channels and uses the person for DMs', () => {
		expect(savedSourceLabel(group, 'me')).toBe('#general');
		expect(savedSourceLabel(dm, 'me')).toBe('bob');
	});
});

describe('canSaveMessage', () => {
	it('hides Save inside Saved Messages and for undecryptable messages', () => {
		expect(canSaveMessage(msg('text', 'hi'), group)).toBe(true);
		expect(canSaveMessage(msg('text', 'hi', 's1'), saved)).toBe(false);
		expect(canSaveMessage(msg('text', '[decryption failed]'), group)).toBe(false);
	});

	it('hides Save for polls (a copy would lose the settings and votes)', () => {
		expect(canSaveMessage(msg('poll', '{"q":"a","o":["b","c"]}'), group)).toBe(false);
	});
});

describe('saveMessageToSaved', () => {
	const base = { source: group, saved, currentUserId: 'me', label: 'Saved from' };

	it('sends ONE combined message for a text message', async () => {
		await saveMessageToSaved({ ...base, message: msg('text', 'hello') });
		expect(wsSendMessage).toHaveBeenCalledTimes(1);
		expect(wsSendMessage).toHaveBeenCalledWith('s1', `${HEADER_GROUP}\nhello`, 'text');
	});

	it('uses the person name for a DM source', async () => {
		await saveMessageToSaved({ ...base, source: dm, message: msg('text', 'yo', 'd1') });
		expect(wsSendMessage).toHaveBeenCalledWith('s1', '↪ Saved from bob · 2026-12-05\nyo', 'text');
	});

	it.each([
		['sticker', JSON.stringify({ pack_id: 'p', sticker_id: 's', file_id: '' })],
		['invite', JSON.stringify({ code: 'abc' })],
	])('sends a header message, then the %s verbatim', async (type, body) => {
		await saveMessageToSaved({ ...base, message: msg(type, body) });
		expect(wsSendMessage).toHaveBeenCalledTimes(2);
		expect(wsSendMessage).toHaveBeenNthCalledWith(1, 's1', HEADER_GROUP, 'text');
		expect(wsSendMessage).toHaveBeenNthCalledWith(2, 's1', body, type);
	});

	it('re-uploads a file with the saved chat key after the header', async () => {
		const meta = { file_id: 'f1', name: 'a.png', mime: 'image/png', nonce: 'n' };
		apiGetFile.mockResolvedValue(new ArrayBuffer(4));
		decryptAndDecompressFile.mockResolvedValue(new Uint8Array([9, 9]));
		encryptAndUploadFile.mockResolvedValue({ metadata: () => '{"file_id":"f2"}' });

		await saveMessageToSaved({ ...base, message: msg('file', JSON.stringify(meta)) });

		// Decrypted with the source key, encrypted again with the saved chat's key.
		expect(decryptAndDecompressFile.mock.calls[0][2]).toBe(SOURCE_KEY);
		expect(encryptAndUploadFile).toHaveBeenCalledWith(
			expect.objectContaining({ channelKey: SAVED_KEY, channelId: 's1' }),
		);
		expect(wsSendMessage).toHaveBeenCalledTimes(2);
		expect(wsSendMessage).toHaveBeenNthCalledWith(1, 's1', HEADER_GROUP, 'text');
		expect(wsSendMessage).toHaveBeenNthCalledWith(2, 's1', '{"file_id":"f2"}', 'file', 'zstd');
	});

	it('sends nothing when the message cannot be decrypted', async () => {
		decryptMessage.mockResolvedValue('[decryption failed]');
		await expect(saveMessageToSaved({ ...base, message: msg('file', '[encrypted]') })).rejects.toThrow();
		expect(wsSendMessage).not.toHaveBeenCalled();
	});
});

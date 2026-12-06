import { beforeEach, describe, expect, it, vi } from 'vitest';
import { renderHook } from '@testing-library/react';

const wsSendMessage = vi.fn();
vi.mock('@/ws', () => ({ wsSendMessage: (...a: unknown[]) => wsSendMessage(...a) }));
const state = { wsState: 'connected' };
vi.mock('@/store/store', () => ({ useAppStore: { getState: () => state } }));
vi.mock('@/utils/notifications', () => ({ playNotificationSound: vi.fn() }));
const upload = vi.fn();
vi.mock('@/domains/files/utils/upload-encrypted-file', () => ({ encryptAndUploadFile: (...a: unknown[]) => upload(...a) }));
const apiGifFull = vi.fn();
vi.mock('../api/gifs.api', () => ({ apiGifFull: (...a: unknown[]) => apiGifFull(...a) }));

import { gifFileName, useSendGif } from './use-send-gif';

const key = new Uint8Array(32);

beforeEach(() => {
	wsSendMessage.mockReset().mockResolvedValue(true);
	upload.mockReset().mockResolvedValue({ metadata: (extra: object) => JSON.stringify({ file_id: 'f1', mime: 'image/gif', ...extra }) });
	apiGifFull.mockReset().mockResolvedValue(new Uint8Array([0x47, 0x49, 0x46, 0x38]).buffer);
	state.wsState = 'connected';
});

describe('gifFileName', () => {
	it('slugs the title and falls back to the id', () => {
		expect(gifFileName({ id: 'x1', title: 'Happy Cat!! Dance' })).toBe('happy-cat-dance.gif');
		expect(gifFileName({ id: 'x1', title: '' })).toBe('x1.gif');
		expect(gifFileName({ id: 'x1', title: 'ünïcode' })).toBe('n-code.gif');
	});
});

describe('useSendGif', () => {
	it('downloads through the proxy, uploads encrypted, and sends a file message flagged as a GIF', async () => {
		const { result } = renderHook(() => useSendGif('c1', key));
		expect(await result.current({ id: 'g1', title: 'cat' }, 'm9')).toBe(true);
		expect(apiGifFull).toHaveBeenCalledWith('g1');
		const arg = upload.mock.calls[0][0];
		expect(arg.channelId).toBe('c1');
		expect(arg.channelKey).toBe(key);
		expect(arg.file.type).toBe('image/gif');
		expect(arg.file.name).toBe('cat.gif');
		const [channel, body, type, compression, reply] = wsSendMessage.mock.calls[0];
		expect([channel, type, compression, reply]).toEqual(['c1', 'file', 'zstd', 'm9']);
		expect(JSON.parse(body)).toMatchObject({ file_id: 'f1', gif: true, name: 'cat.gif' });
	});

	it('does nothing while the socket is down', async () => {
		state.wsState = 'disconnected';
		const { result } = renderHook(() => useSendGif('c1', key));
		expect(await result.current({ id: 'g1' })).toBe(false);
		expect(apiGifFull).not.toHaveBeenCalled();
	});

	it('reports false when the download or upload fails', async () => {
		apiGifFull.mockRejectedValue(new Error('502'));
		const { result } = renderHook(() => useSendGif('c1', key));
		expect(await result.current({ id: 'g1' })).toBe(false);
		expect(wsSendMessage).not.toHaveBeenCalled();
	});
});

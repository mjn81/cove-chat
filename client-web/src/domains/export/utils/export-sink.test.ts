import { describe, expect, it, vi } from 'vitest';
import { bytesToBase64Chunked, createBlobSink, createRemoteSink } from './export-sink';

describe('createBlobSink', () => {
	it('hands the concatenated bytes over as one typed Blob on close', async () => {
		const done = vi.fn();
		const sink = createBlobSink('application/zip', done);
		sink.write(new Uint8Array([1, 2]));
		await sink.drain();
		sink.write(new Uint8Array([3]));
		expect(await sink.close()).toBeNull();
		const blob = done.mock.calls[0][0] as Blob;
		expect(blob.type).toBe('application/zip');
		expect(blob.size).toBe(3);
	});

	it('produces nothing after abort', async () => {
		const done = vi.fn();
		const sink = createBlobSink('text/html', done);
		sink.write(new Uint8Array(10));
		await sink.abort();
		expect(done).not.toHaveBeenCalled();
	});
});

describe('createRemoteSink', () => {
	const api = () => ({
		begin: vi.fn(async () => 'id1'),
		append: vi.fn(async () => {}),
		end: vi.fn(async () => 'C:/Downloads/Cove/chat.zip'),
		abort: vi.fn(async () => {}),
	});

	it('streams in big chunks (not one write per piece) and returns the saved path', async () => {
		const a = api();
		const sink = createRemoteSink('chat.zip', a);
		for (let i = 0; i < 100; i++) sink.write(new Uint8Array(100));
		await sink.drain(); // below the flush threshold: nothing is sent yet
		expect(a.append).not.toHaveBeenCalled();
		sink.write(new Uint8Array(5 * 1024 * 1024));
		await sink.drain();
		expect(a.begin).toHaveBeenCalledWith('chat.zip');
		expect(a.append).toHaveBeenCalledTimes(1);
		sink.write(new Uint8Array([7]));
		expect(await sink.close()).toBe('C:/Downloads/Cove/chat.zip');
		expect(a.append).toHaveBeenCalledTimes(2);
		expect(a.end).toHaveBeenCalledWith('id1');
	});

	it('abort tells the shell to delete the partial file, and never starts one if nothing was sent', async () => {
		const a = api();
		const sink = createRemoteSink('chat.zip', a);
		sink.write(new Uint8Array(5 * 1024 * 1024));
		await sink.drain();
		await sink.abort();
		expect(a.abort).toHaveBeenCalledWith('id1');

		const b = api();
		const idle = createRemoteSink('chat.zip', b);
		await idle.abort();
		expect(b.begin).not.toHaveBeenCalled();
	});

	it('base64 of a large buffer matches btoa', () => {
		const bytes = new Uint8Array(100_000).map((_, i) => i % 251);
		let bin = '';
		for (const b of bytes) bin += String.fromCharCode(b);
		expect(bytesToBase64Chunked(bytes)).toBe(btoa(bin));
	});
});

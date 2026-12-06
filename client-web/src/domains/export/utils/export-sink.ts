/**
 * Where the export bytes go. `write` is synchronous (the ZIP library calls it from its callback) and only queues;
 * `drain` is awaited by the runner between pieces of work, which is where memory is released and the UI gets to breathe.
 */
export interface ExportSink {
	write(chunk: Uint8Array): void;
	drain(): Promise<void>;
	/** Finishes the output; resolves to where it went (a path on desktop, `null` for a browser download). */
	close(): Promise<string | null>;
	/** Throws everything away (cancel or failure). */
	abort(): Promise<void>;
}

/** Bytes queued before a drain hands them on. */
const FLUSH_BYTES = 4 * 1024 * 1024;

/**
 * Collects the output into Blob parts. A Blob lets the browser keep large content outside the JS heap, so memory
 * stays bounded by the queue, not by the size of the export.
 *
 * @param mime - Type of the final file.
 * @param onBlob - Receives the finished file (the caller starts the download).
 */
export function createBlobSink(mime: string, onBlob: (blob: Blob) => void): ExportSink {
	let parts: Uint8Array[] = [];
	let queued = 0;
	const blobs: Blob[] = [];
	const seal = () => {
		if (parts.length > 0) blobs.push(new Blob(parts as BlobPart[]));
		parts = [];
		queued = 0;
	};
	return {
		write(chunk) {
			parts.push(chunk);
			queued += chunk.byteLength;
		},
		async drain() {
			if (queued >= FLUSH_BYTES) seal();
		},
		async close() {
			seal();
			onBlob(new Blob(blobs, { type: mime }));
			return null;
		},
		async abort() {
			parts = [];
			blobs.length = 0;
			queued = 0;
		},
	};
}

/** The desktop shell's chunked writer (Go side: `BeginExport`, `AppendExport`, `EndExport`, `AbortExport`). */
export interface RemoteExportApi {
	begin(fileName: string): Promise<string>;
	append(id: string, base64: string): Promise<void>;
	end(id: string): Promise<string>;
	abort(id: string): Promise<void>;
}

/** Base64 of bytes without building a huge intermediate array of characters. */
export function bytesToBase64Chunked(bytes: Uint8Array): string {
	let bin = '';
	for (let i = 0; i < bytes.length; i += 0x8000) {
		bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
	}
	return btoa(bin);
}

/**
 * Streams the output to the desktop app in chunks, so a big export never exists as one base64 string.
 *
 * @param fileName - Suggested file name.
 * @param api - The bridge to the shell.
 */
export function createRemoteSink(fileName: string, api: RemoteExportApi): ExportSink {
	let queue: Uint8Array[] = [];
	let queued = 0;
	let id: Promise<string> | null = null;
	const ensure = () => (id ??= api.begin(fileName));
	const flush = async () => {
		if (queued === 0) return;
		const merged = new Uint8Array(queued);
		let at = 0;
		for (const c of queue) {
			merged.set(c, at);
			at += c.byteLength;
		}
		queue = [];
		queued = 0;
		await api.append(await ensure(), bytesToBase64Chunked(merged));
	};
	return {
		write(chunk) {
			queue.push(chunk);
			queued += chunk.byteLength;
		},
		async drain() {
			if (queued >= FLUSH_BYTES) await flush();
		},
		async close() {
			await flush();
			return api.end(await ensure());
		},
		async abort() {
			queue = [];
			queued = 0;
			if (id) await api.abort(await id).catch(() => {});
		},
	};
}

import type { ProcessedFile, WorkerRequest, WorkerResponse } from './file-process-protocol';

let worker: Worker | null = null;
let broken = false;
let seq = 0;
const pending = new Map<number, { resolve: (r: ProcessedFile | null) => void }>();

/** Whether this engine can do the image work off the main thread (Safari before 16.4, for one, cannot). */
export function canProcessInWorker(): boolean {
	return (
		!broken &&
		typeof Worker !== 'undefined' &&
		typeof OffscreenCanvas !== 'undefined' &&
		typeof createImageBitmap === 'function' &&
		typeof crypto !== 'undefined' &&
		!!crypto.subtle
	);
}

function failAll() {
	for (const p of pending.values()) p.resolve(null);
	pending.clear();
}

function getWorker(): Worker {
	if (worker) return worker;
	const w = new Worker(new URL('./file-process.worker.ts', import.meta.url), { type: 'module' });
	w.onmessage = (e: MessageEvent<WorkerResponse>) => {
		const p = pending.get(e.data.id);
		if (!p) return;
		pending.delete(e.data.id);
		p.resolve(e.data.ok ? e.data.result : null);
	};
	w.onerror = () => {
		// The worker could not start (blocked by a policy, unsupported module workers): use the main thread from now on.
		broken = true;
		worker = null;
		failAll();
	};
	worker = w;
	return w;
}

/**
 * Compresses (images), ZSTD-packs and encrypts a file in a Web Worker.
 *
 * @returns the processed buffers (transferred, not copied), or null when the worker is unavailable or the file could
 *   not be handled there, in which case the caller runs the same work on the main thread.
 */
export function processInWorker(file: File, channelKey: Uint8Array, asDocument: boolean): Promise<ProcessedFile | null> {
	if (!canProcessInWorker()) return Promise.resolve(null);
	return new Promise((resolve) => {
		try {
			const id = ++seq;
			pending.set(id, { resolve });
			const req: WorkerRequest = { id, file, channelKey: channelKey.slice(), asDocument };
			getWorker().postMessage(req);
		} catch {
			broken = true;
			resolve(null);
		}
	});
}

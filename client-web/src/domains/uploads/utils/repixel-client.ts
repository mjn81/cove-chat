import { buildStages, type Paper, type PixelBuffer } from './dither';

export interface RepixelRequest {
	id: number;
	width: number;
	height: number;
	/** RGBA pixels of the picture at output size (a copy; the page keeps its own). */
	data: ArrayBuffer;
	ink: Paper;
	paper: Paper;
	scale: number;
}

export interface RepixelResponse {
	id: number;
	/** RGBA buffers of the looks before the picture itself, in order. */
	buffers: ArrayBuffer[];
}

let worker: Worker | null = null;
let broken = false;
let seq = 0;
interface Job {
	src: PixelBuffer;
	ink: Paper;
	paper: Paper;
	scale: number;
	resolve: (stages: PixelBuffer[]) => void;
}
const pending = new Map<number, Job>();

function getWorker(): Worker {
	if (worker) return worker;
	const w = new Worker(new URL('./repixel.worker.ts', import.meta.url), { type: 'module' });
	w.onmessage = (e: MessageEvent<RepixelResponse>) => {
		const job = pending.get(e.data.id);
		if (!job) return;
		pending.delete(e.data.id);
		const { src } = job;
		const looks = e.data.buffers.map((b) => ({ width: src.width, height: src.height, data: new Uint8ClampedArray(b) }));
		job.resolve([...looks, src]);
	};
	w.onerror = () => {
		// The worker could not start: build on the main thread from now on, for the jobs already waiting too.
		broken = true;
		worker = null;
		for (const job of pending.values()) job.resolve(buildStages(job.src, job.ink, job.paper, job.scale));
		pending.clear();
	};
	worker = w;
	return w;
}

/**
 * Renders the looks of {@link buildStages} in a Web Worker, so the page never stalls while a picture is prepared.
 * Where workers are unavailable the same work runs on the main thread, in a later task.
 *
 * @returns The looks, the last one being `src` itself.
 */
export function buildStagesAsync(src: PixelBuffer, ink: Paper, paper: Paper, scale: number): Promise<PixelBuffer[]> {
	if (!broken && typeof Worker !== 'undefined') {
		try {
			return new Promise((resolve) => {
				const id = ++seq;
				pending.set(id, { src, ink, paper, scale, resolve });
				const data = src.data.slice().buffer;
				const req: RepixelRequest = { id, width: src.width, height: src.height, data, ink, paper, scale };
				getWorker().postMessage(req, [data]);
			});
		} catch {
			broken = true;
		}
	}
	return new Promise((resolve) => setTimeout(() => resolve(buildStages(src, ink, paper, scale)), 0));
}

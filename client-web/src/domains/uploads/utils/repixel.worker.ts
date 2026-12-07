/// <reference lib="webworker" />
import { buildStages } from './dither';
import type { RepixelRequest, RepixelResponse } from './repixel-client';

/** Renders the re-pixel looks of a picture off the main thread and hands the pixel buffers back without copying. */
self.onmessage = (e: MessageEvent<RepixelRequest>) => {
	const { id, width, height, data, ink, paper, scale } = e.data;
	const src = { width, height, data: new Uint8ClampedArray(data) };
	// The last look is the picture itself, which the page already has.
	const looks = buildStages(src, ink, paper, scale).slice(0, -1);
	const buffers = looks.map((l) => l.data.buffer as ArrayBuffer);
	const res: RepixelResponse = { id, buffers };
	(self as unknown as Worker).postMessage(res, buffers);
};

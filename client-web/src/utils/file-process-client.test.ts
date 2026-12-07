import { describe, expect, it } from 'vitest';

import { fitWithin } from './fit-within';
import { canProcessInWorker, processInWorker } from './file-process-client';

describe('fitWithin', () => {
	it('never scales up and keeps the aspect ratio', () => {
		expect(fitWithin(800, 600, 1920)).toEqual({ width: 800, height: 600 });
		expect(fitWithin(4000, 2000, 1920)).toEqual({ width: 1920, height: 960 });
		expect(fitWithin(2000, 4000, 1920)).toEqual({ width: 960, height: 1920 });
		expect(fitWithin(5000, 1, 48)).toEqual({ width: 48, height: 1 });
	});
});

describe('processInWorker', () => {
	it('reports "no worker" in an engine without OffscreenCanvas, so the caller falls back to the main thread', async () => {
		expect(canProcessInWorker()).toBe(false);
		await expect(processInWorker(new File(['x'], 'a.txt'), new Uint8Array(32), false)).resolves.toBeNull();
	});
});

import { afterEach, describe, expect, it, vi } from 'vitest';

import { cleanDuration, readMediaInfo } from './media-info';

/** A stand-in <video> whose header has no length until it is seeked far ahead (like MediaRecorder WebM). */
function fakeVideo(initialDuration: number, durationAfterSeek: number) {
	const el = new EventTarget() as EventTarget & Record<string, unknown>;
	let duration = initialDuration;
	let src = '';
	Object.defineProperty(el, 'duration', { get: () => duration });
	Object.defineProperty(el, 'currentTime', {
		get: () => 0,
		set: () => {
			duration = durationAfterSeek;
			setTimeout(() => el.dispatchEvent(new Event('durationchange')), 0);
		},
	});
	Object.defineProperty(el, 'src', {
		get: () => src,
		set: (value: string) => {
			src = value;
			setTimeout(() => (el.onloadedmetadata as () => void)?.(), 0);
		},
	});
	return el;
}

function stubVideo(el: unknown) {
	vi.stubGlobal('URL', { createObjectURL: () => 'blob:x', revokeObjectURL: () => {} });
	vi.spyOn(document, 'createElement').mockReturnValue(el as HTMLElement);
}

afterEach(() => {
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

describe('cleanDuration', () => {
	it('keeps a normal length', () => {
		expect(cleanDuration(4.2)).toBe(4.2);
	});

	it('drops Infinity, NaN, zero, negative and missing values', () => {
		expect(cleanDuration(Infinity)).toBeUndefined();
		expect(cleanDuration(NaN)).toBeUndefined();
		expect(cleanDuration(0)).toBeUndefined();
		expect(cleanDuration(-1)).toBeUndefined();
		expect(cleanDuration(undefined)).toBeUndefined();
		expect(cleanDuration(null)).toBeUndefined();
	});
});

describe('readMediaInfo with an unknown length', () => {
	it('reads the real length after seeking when the header reports Infinity', async () => {
		stubVideo(fakeVideo(Infinity, 3.96));
		const info = await readMediaInfo(new Blob(['x']), 'video');
		expect(info.duration).toBe(4);
	});

	it('reads a finite length straight away', async () => {
		stubVideo(fakeVideo(12.34, 12.34));
		const info = await readMediaInfo(new Blob(['x']), 'video');
		expect(info.duration).toBe(12.3);
	});

	it('leaves the length out when it stays unknown (NaN)', async () => {
		stubVideo(fakeVideo(NaN, NaN));
		vi.useFakeTimers();
		const pending = readMediaInfo(new Blob(['x']), 'video');
		await vi.advanceTimersByTimeAsync(5000);
		vi.useRealTimers();
		expect((await pending).duration).toBeUndefined();
	});
});

import { describe, expect, it } from 'vitest';

import { isVideoTooLong, resolveVideoDuration } from './use-send-media';

const blob = new Blob(['x']);

describe('resolveVideoDuration', () => {
	it('prefers the recorder time over what the file reports', async () => {
		expect(await resolveVideoDuration(blob, 4.2, async () => Infinity)).toBe(4.2);
	});

	it('ignores an unusable recorder time and reads the file', async () => {
		expect(await resolveVideoDuration(blob, NaN, async () => 7)).toBe(7);
	});

	it('is unknown when the file reports Infinity or NaN and nothing else is known', async () => {
		expect(await resolveVideoDuration(blob, undefined, async () => Infinity)).toBeUndefined();
		expect(await resolveVideoDuration(blob, undefined, async () => NaN)).toBeUndefined();
	});
});

describe('isVideoTooLong', () => {
	it('does not block a 4 second clip', () => {
		expect(isVideoTooLong(4)).toBe(false);
	});

	it('does not block when the length is unknown', () => {
		expect(isVideoTooLong(undefined)).toBe(false);
	});

	it('allows exactly the limit and blocks beyond it', () => {
		expect(isVideoTooLong(60)).toBe(false);
		expect(isVideoTooLong(60.2)).toBe(false);
		expect(isVideoTooLong(75)).toBe(true);
	});
});

describe('isVideoTooLong with the server limit', () => {
	it('uses the limit the admin set', () => {
		expect(isVideoTooLong(90, 120)).toBe(false);
		expect(isVideoTooLong(130, 120)).toBe(true);
		expect(isVideoTooLong(20, 15)).toBe(true);
	});
});

import { describe, expect, it } from 'vitest';

import { SWIPE_MAX, SWIPE_THRESHOLD, indicatorLook, swipeAction, swipeOffset, swipeProgress } from './swipe-reply';

describe('swipe to reply / forward', () => {
	it('commits only past the threshold, left to reply and right to forward', () => {
		expect(swipeAction(-(SWIPE_THRESHOLD - 1))).toBeNull();
		expect(swipeAction(-SWIPE_THRESHOLD)).toBe('reply');
		expect(swipeAction(SWIPE_THRESHOLD)).toBe('forward');
		expect(swipeAction(0)).toBeNull();
	});

	it('reports progress from 0 to 1', () => {
		expect(swipeProgress(0)).toBe(0);
		expect(swipeProgress(SWIPE_THRESHOLD / 2)).toBeCloseTo(0.5);
		expect(swipeProgress(-500)).toBe(1);
	});

	it('follows the finger up to the threshold, then rubber-bands and never passes the maximum', () => {
		expect(swipeOffset(40)).toBe(40);
		expect(swipeOffset(-40)).toBe(-40);
		expect(swipeOffset(SWIPE_THRESHOLD + 40)).toBeLessThan(SWIPE_THRESHOLD + 40);
		expect(swipeOffset(1000)).toBe(SWIPE_MAX);
		expect(swipeOffset(-1000)).toBe(-SWIPE_MAX);
		// The committed offset is itself a committing offset, so the release action matches what the user saw.
		expect(swipeAction(swipeOffset(-SWIPE_THRESHOLD - 10))).toBe('reply');
	});

	it('fades and scales the indicator in with the drag', () => {
		expect(indicatorLook(0)).toEqual({ opacity: 0, scale: 0.6 });
		const mid = indicatorLook(SWIPE_THRESHOLD / 2);
		expect(mid.opacity).toBeGreaterThan(0.5);
		expect(mid.scale).toBeGreaterThan(0.6);
		expect(indicatorLook(SWIPE_THRESHOLD)).toEqual({ opacity: 1, scale: 1 });
	});
});

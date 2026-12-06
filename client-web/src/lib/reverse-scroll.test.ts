import { describe, expect, it, vi } from 'vitest';
import { reverseElementScroll } from './reverse-scroll';

describe('reverseElementScroll', () => {
	it('writes a negative scrollTop for a distance from the bottom', () => {
		const scrollTo = vi.fn();
		reverseElementScroll(500, {}, { scrollElement: { scrollTo } as unknown as Element });
		expect(scrollTo).toHaveBeenCalledWith({ top: -500, behavior: undefined });
	});

	it('adds the adjustment before flipping the sign', () => {
		const scrollTo = vi.fn();
		reverseElementScroll(500, { adjustments: 30, behavior: 'smooth' }, { scrollElement: { scrollTo } as unknown as Element });
		expect(scrollTo).toHaveBeenCalledWith({ top: -530, behavior: 'smooth' });
	});

	it('goes to the bottom (top 0) for a zero offset', () => {
		const scrollTo = vi.fn();
		reverseElementScroll(0, {}, { scrollElement: { scrollTo } as unknown as Element });
		expect(Object.is(scrollTo.mock.calls[0][0].top, 0)).toBe(true);
	});

	it('does nothing without a scroll element', () => {
		expect(() => reverseElementScroll(10, {}, { scrollElement: null })).not.toThrow();
	});
});

import { describe, expect, it } from 'vitest';
import { MAX_GRADIENT_STOPS, stopsOf, withStops } from './gradient-stops';

const g = { type: 'gradient', from: 'a', to: 'b', angle: 90 } as const;

describe('gradient stops', () => {
	it('lists the start, the middle stops and the end in order', () => {
		expect(stopsOf(g)).toEqual(['a', 'b']);
		expect(stopsOf({ ...g, mid: ['m1', 'm2'] })).toEqual(['a', 'm1', 'm2', 'b']);
	});

	it('rebuilds a gradient from 2 to 4 stops and never keeps more than four', () => {
		expect(withStops(g, ['x', 'y'])).toEqual({ type: 'gradient', angle: 90, from: 'x', to: 'y' });
		expect(withStops(g, ['1', '2', '3', '4', '5'])).toEqual({ type: 'gradient', angle: 90, from: '1', to: '4', mid: ['2', '3'] });
		expect(MAX_GRADIENT_STOPS).toBe(4);
	});
});

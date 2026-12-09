import { describe, expect, it } from 'vitest';

import { hslTokenToRgb } from './window-background';

describe('hslTokenToRgb', () => {
	it('converts the Tidewater dark and Paper backgrounds', () => {
		expect(hslTokenToRgb('214 35% 8%')).toEqual([13, 19, 28]);
		expect(hslTokenToRgb('39 39% 93%')).toEqual([244, 239, 230]);
	});
	it('rejects values that are not HSL triples', () => {
		expect(hslTokenToRgb('#fff')).toBeNull();
		expect(hslTokenToRgb('')).toBeNull();
	});
});

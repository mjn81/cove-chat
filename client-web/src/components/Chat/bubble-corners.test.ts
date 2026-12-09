import { describe, expect, it } from 'vitest';

import { bubbleCorners } from './bubble-corners';

describe('bubbleCorners (Telegram Web A radii)', () => {
	it('is 15px with a long shallow tail corner on the last own bubble of a block', () => {
		expect(bubbleCorners(true, false, true)).toContain('rounded-ee-[15.61px_17.82px]');
		expect(bubbleCorners(true, false, true)).not.toContain('rounded-se-[6px]');
	});
	it('tightens the top corner on the line-up side once the bubble continues a block', () => {
		expect(bubbleCorners(false, true, true)).toContain('rounded-ss-[6px]');
		expect(bubbleCorners(false, true, true)).toContain('rounded-es-[15.61px_17.82px]');
	});
	it('uses 6px at the bottom when there is no tail', () => {
		expect(bubbleCorners(true, true, false)).toContain('rounded-ee-[6px]');
		expect(bubbleCorners(false, false, false)).toContain('rounded-es-[6px]');
	});
});

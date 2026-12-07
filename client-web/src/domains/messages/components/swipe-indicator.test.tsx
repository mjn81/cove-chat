import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { paintSwipe, SWIPE_STRIP_WIDTH } from '../utils/swipe-paint';
import { SWIPE_MAX, SWIPE_THRESHOLD } from '../utils/swipe-reply';
import { SwipeIndicator } from './swipe-indicator';

/** The part of the strip that is on screen: its fixed width minus how far it is still pushed off the edge. */
const visible = (strip: HTMLElement) => SWIPE_STRIP_WIDTH - Math.abs(Number(/translate3d\((-?[\d.]+)px/.exec(strip.style.transform)?.[1] ?? 0));

function setup() {
	const body = document.createElement('div');
	render(<SwipeIndicator />);
	return { body, strip: screen.getByTestId('swipe-indicator') };
}

describe('SwipeIndicator and paintSwipe', () => {
	it('rests off the edge, hidden, with no round badge', () => {
		const { strip } = setup();
		expect(visible(strip)).toBe(0);
		expect(strip.className).toContain('inset-y-0');
		expect(strip.querySelector('.rounded-full')).toBeNull();
	});

	it('reveals a strip as wide as the drag, by transform only (never width)', () => {
		const { body, strip } = setup();
		paintSwipe(body, strip, -30, false);
		expect(visible(strip)).toBe(30);
		paintSwipe(body, strip, -60, false);
		expect(visible(strip)).toBe(60);
		expect(strip.style.width).toBe(`${SWIPE_STRIP_WIDTH}px`);
		expect(body.style.transform).toBe('translate3d(-60px, 0px, 0px)');
		expect(body.dataset.swiping).toBe('true');
	});

	it('is the reply colour on the right edge and the forward colour on the left edge', () => {
		const { body, strip } = setup();
		paintSwipe(body, strip, -20, false);
		expect(strip.dataset.side).toBe('reply');
		paintSwipe(body, strip, 20, false);
		expect(strip.dataset.side).toBe('forward');
		// slides in from the left: pushed off to the negative side
		expect(strip.style.transform).toContain(`-${SWIPE_STRIP_WIDTH - 20}px`);
	});

	it('arms at the threshold, and springs back to nothing on the same side with a transition', () => {
		const { body, strip } = setup();
		paintSwipe(body, strip, -SWIPE_THRESHOLD + 1, false);
		expect(strip.dataset.armed).toBe('false');
		paintSwipe(body, strip, -SWIPE_THRESHOLD, false);
		expect(strip.dataset.armed).toBe('true');
		paintSwipe(body, strip, 0, true);
		expect(visible(strip)).toBe(0);
		expect(strip.dataset.side).toBe('reply');
		expect(strip.style.transition).toContain('transform');
		expect(body.style.transform).toBe('');
		expect(body.dataset.swiping).toBe('false');
		expect(body.style.willChange).toBe('');
	});

	it('never shows more than the maximum', () => {
		const { body, strip } = setup();
		paintSwipe(body, strip, -500, false);
		expect(visible(strip)).toBe(SWIPE_MAX);
	});
});

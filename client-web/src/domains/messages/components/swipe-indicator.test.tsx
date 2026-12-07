import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { SWIPE_THRESHOLD } from '../utils/swipe-reply';
import { SwipeIndicator } from './swipe-indicator';

describe('SwipeIndicator', () => {
	it('fills the revealed strip edge to edge, growing with the drag, with no round badge', () => {
		const { rerender, container } = render(<SwipeIndicator dx={-30} />);
		const strip = screen.getByTestId('swipe-indicator');
		expect(strip.style.width).toBe('30px');
		expect(strip.style.right).toBe('0px');
		expect(strip.className).toContain('inset-y-0');
		expect(container.querySelector('.rounded-full')).toBeNull();
		rerender(<SwipeIndicator dx={-60} />);
		expect(screen.getByTestId('swipe-indicator').style.width).toBe('60px');
	});

	it('is the reply colour on the right and the forward colour on the left', () => {
		const { rerender } = render(<SwipeIndicator dx={-20} />);
		expect(screen.getByTestId('swipe-indicator').dataset.side).toBe('reply');
		expect(screen.getByTestId('swipe-indicator').style.background).toContain('--swipe-reply');
		rerender(<SwipeIndicator dx={20} />);
		const forward = screen.getByTestId('swipe-indicator');
		expect(forward.dataset.side).toBe('forward');
		expect(forward.style.left).toBe('0px');
		expect(forward.style.background).toContain('--swipe-forward');
	});

	it('arms at the threshold and collapses to zero width on release', () => {
		const { rerender } = render(<SwipeIndicator dx={-SWIPE_THRESHOLD + 1} />);
		expect(screen.getByTestId('swipe-indicator').dataset.armed).toBe('false');
		rerender(<SwipeIndicator dx={-SWIPE_THRESHOLD} />);
		expect(screen.getByTestId('swipe-indicator').dataset.armed).toBe('true');
		rerender(<SwipeIndicator dx={0} />);
		const strip = screen.getByTestId('swipe-indicator');
		expect(strip.style.width).toBe('0px');
		expect(strip.dataset.side).toBe('reply');
	});
});

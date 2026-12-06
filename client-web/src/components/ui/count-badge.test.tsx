import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';

import { BADGE_MAX, CountBadge, badgeLabel } from './count-badge';

describe('badgeLabel', () => {
	it('shows the number, capped with a plus', () => {
		expect(badgeLabel(1)).toBe('1');
		expect(badgeLabel(BADGE_MAX)).toBe('99');
		expect(badgeLabel(BADGE_MAX + 1)).toBe('99+');
		expect(badgeLabel(-3)).toBe('0');
	});
});

describe('CountBadge', () => {
	it('is a circle for one digit and a pill for more', () => {
		const { rerender } = render(<CountBadge count={1} data-testid="b" />);
		expect(screen.getByTestId('b')).toHaveAttribute('data-shape', 'circle');
		rerender(<CountBadge count={12} data-testid="b" />);
		expect(screen.getByTestId('b')).toHaveAttribute('data-shape', 'pill');
		rerender(<CountBadge count={120} data-testid="b" />);
		expect(screen.getByTestId('b')).toHaveTextContent('99+');
	});

	it('uses tabular lining numerals and a one-line line box so digits centre optically', () => {
		render(<CountBadge count={11} data-testid="b" />);
		const el = screen.getByTestId('b');
		expect(el.style.fontVariantNumeric).toContain('tabular-nums');
		expect(el.style.fontVariantNumeric).toContain('lining-nums');
		expect(el.className).toContain('leading-none');
		expect(el.className).toContain('items-center');
		expect(el.className).toContain('justify-center');
	});

	it('renders a mention mark as a circle', () => {
		render(<CountBadge data-testid="b">@</CountBadge>);
		expect(screen.getByTestId('b')).toHaveAttribute('data-shape', 'circle');
	});
});

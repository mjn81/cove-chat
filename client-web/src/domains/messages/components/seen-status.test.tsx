import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { SeenTicks } from './seen-status';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o ? `${k}:${Object.values(o).join('|')}` : k),
	}),
}));

const nameOf = (id: string) => ({ a: 'Alice', b: 'Bob', c: 'Carol', d: 'Dan', e: 'Eve' })[id] ?? id;
const reader = (userId: string, at = 1_700_000_000_000) => ({ userId, at });

describe('SeenTicks', () => {
	it('shows the sent state until somebody has seen the message', () => {
		render(<SeenTicks info={{ seenBy: [] }} nameOf={nameOf} />);
		expect(screen.getByTestId('seen-ticks').getAttribute('data-seen')).toBe('false');
		expect(screen.getByText('seen.sent')).toBeTruthy();
	});

	it('shows the seen state and lists who saw it in the tooltip', () => {
		render(<SeenTicks info={{ seenBy: [reader('a'), reader('b')] }} nameOf={nameOf} />);
		const el = screen.getByTestId('seen-ticks');
		expect(el.getAttribute('data-seen')).toBe('true');
		expect(el.getAttribute('title')).toContain('Alice');
		expect(el.getAttribute('title')).toContain('Bob');
	});
});

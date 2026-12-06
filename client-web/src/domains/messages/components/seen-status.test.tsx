import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { SeenSummary, SeenTicks } from './seen-status';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o ? `${k}:${Object.values(o).join('|')}` : k),
	}),
}));

vi.mock('@/components/Avatar', () => ({ Avatar: ({ userId }: { userId: string }) => <i data-testid="avatar">{userId}</i> }));

const nameOf = (id: string) => ({ a: 'Alice', b: 'Bob', c: 'Carol', d: 'Dan', e: 'Eve' })[id] ?? id;
const reader = (userId: string, at = 1_700_000_000_000) => ({ userId, at });

describe('SeenTicks', () => {
	it('shows the sent state until somebody has seen the message', () => {
		render(<SeenTicks info={{ seenBy: [], summary: false }} nameOf={nameOf} />);
		expect(screen.getByTestId('seen-ticks').getAttribute('data-seen')).toBe('false');
		expect(screen.getByText('seen.sent')).toBeTruthy();
	});

	it('shows the seen state and lists who saw it in the tooltip', () => {
		render(<SeenTicks info={{ seenBy: [reader('a'), reader('b')], summary: false }} nameOf={nameOf} />);
		const el = screen.getByTestId('seen-ticks');
		expect(el.getAttribute('data-seen')).toBe('true');
		expect(el.getAttribute('title')).toContain('Alice');
		expect(el.getAttribute('title')).toContain('Bob');
	});
});

describe('SeenSummary', () => {
	it('lists the names when there are few readers', () => {
		render(<SeenSummary info={{ seenBy: [reader('a'), reader('b')], summary: true }} nameOf={nameOf} />);
		expect(screen.getByRole('button').textContent).toContain('seen.seen_by_names');
		expect(screen.getByRole('button').textContent).toMatch(/Alice.*Bob/);
	});

	it('falls back to a count for many readers, and tapping lists who and when', () => {
		render(
			<SeenSummary
				info={{ seenBy: ['a', 'b', 'c', 'd', 'e'].map((u) => reader(u)), summary: true }}
				nameOf={nameOf}
			/>,
		);
		expect(screen.getByRole('button').textContent).toContain('seen.seen_by_count:5');
		// A stack of three tiny avatars and +2, not a sentence.
		expect(screen.getAllByTestId('avatar')).toHaveLength(3);
		expect(screen.getByText('+2')).toBeTruthy();
		expect(screen.queryAllByRole('listitem')).toHaveLength(0);
		fireEvent.click(screen.getByRole('button'));
		expect(screen.getAllByRole('listitem')).toHaveLength(5);
	});

	it('renders nothing when nobody has seen it', () => {
		const { container } = render(<SeenSummary info={{ seenBy: [], summary: false }} nameOf={nameOf} />);
		expect(container.innerHTML).toBe('');
	});
});

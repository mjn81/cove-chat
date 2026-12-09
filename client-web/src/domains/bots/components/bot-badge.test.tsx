import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o?.parent !== undefined ? `${k}:${o.parent}` : k),
	}),
}));

import { BotBadge } from './bot-badge';

describe('BotBadge', () => {
	it('shows only the BOT badge for an ordinary bot', () => {
		render(<BotBadge />);
		expect(screen.getByText('bots.badge')).toBeTruthy();
		expect(screen.queryByText(/bots\.via/)).toBeNull();
	});

	it('adds a "via @parent" label for a sub-bot', () => {
		render(<BotBadge parent="parentbot" />);
		expect(screen.getByText('bots.badge')).toBeTruthy();
		expect(screen.getByText('bots.via:parentbot')).toBeTruthy();
		// Without a handler it is plain text, not a link.
		expect(screen.queryByRole('button')).toBeNull();
	});

	it('makes the label a link to the parent when a handler is given', () => {
		const open = vi.fn();
		render(<BotBadge parent="parentbot" onParentClick={open} />);
		fireEvent.click(screen.getByRole('button', { name: 'bots.via:parentbot' }));
		expect(open).toHaveBeenCalledTimes(1);
	});
});

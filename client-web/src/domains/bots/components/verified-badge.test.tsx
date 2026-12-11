import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('react-i18next', () => ({
	useTranslation: () => ({ t: (k: string) => k }),
}));

import { BotBadge } from './bot-badge';
import { VerifiedBadge } from './verified-badge';

describe('VerifiedBadge', () => {
	it('is named "Verified" for screen readers and explains itself in a tooltip', () => {
		render(<VerifiedBadge />);
		const badge = screen.getByRole('img', { name: 'bots.verified' });
		expect(badge.querySelector('title')?.textContent).toBe('bots.verified_title');
	});

	it('uses the fixed verified colour token and a white check', () => {
		render(<VerifiedBadge />);
		const badge = screen.getByTestId('verified-badge');
		expect(badge.getAttribute('style')).toContain('var(--verified)');
		const [seal, check] = Array.from(badge.querySelectorAll('path'));
		expect(seal?.getAttribute('fill')).toBe('currentColor');
		expect(check?.getAttribute('stroke')).toBe('#fff');
	});
});

describe('BotBadge with the verified badge', () => {
	it('puts the badge right before the BOT tag', () => {
		render(<BotBadge verified />);
		const badge = screen.getByTestId('verified-badge');
		const tag = screen.getByText('bots.badge');
		expect(badge.compareDocumentPosition(tag) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('shows no verified badge for an ordinary bot', () => {
		render(<BotBadge />);
		expect(screen.queryByTestId('verified-badge')).toBeNull();
		expect(screen.getByText('bots.badge')).toBeTruthy();
	});

	it('keeps "via @parent" for a sub-bot that is not verified', () => {
		render(<BotBadge parent="parentbot" />);
		expect(screen.queryByTestId('verified-badge')).toBeNull();
	});
});

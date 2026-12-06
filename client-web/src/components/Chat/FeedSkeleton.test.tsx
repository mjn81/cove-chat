import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';

import '@/i18n';
import { FeedSkeleton } from './FeedSkeleton';

describe('FeedSkeleton', () => {
	it('is a busy status region, so a loading channel is announced and not read as empty', () => {
		render(<FeedSkeleton />);
		const region = screen.getByRole('status', { name: 'Loading' });
		expect(region).toHaveAttribute('aria-busy', 'true');
		expect(region.querySelectorAll('.animate-pulse').length).toBeGreaterThan(6);
	});

	it('carries no "start of the conversation" text', () => {
		render(<FeedSkeleton />);
		expect(screen.getByTestId('feed-skeleton')).toHaveTextContent('');
	});
});

import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const mutateAsync = vi.fn();
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('@/domains/bots/hooks/use-bots', () => ({ useSetBotListed: () => ({ isPending: false, mutateAsync }) }));

import { toast } from 'sonner';
import { BotListedRow, BotListedToggle } from './bot-listed-switch';

describe('BotListedToggle', () => {
	beforeEach(() => {
		mutateAsync.mockReset();
		vi.mocked(toast.error).mockClear();
	});

	it('is view-only for moderators', () => {
		render(<BotListedToggle botId="b1" listed canChange={false} />);
		expect(screen.getByRole('switch')).toBeDisabled();
	});

	it('unlists the bot for admins and says so', async () => {
		mutateAsync.mockResolvedValue({});
		render(<BotListedToggle botId="b1" listed canChange />);
		fireEvent.click(screen.getByRole('switch'));
		await waitFor(() => expect(mutateAsync).toHaveBeenCalledWith({ id: 'b1', listed: false }));
		expect(toast.success).toHaveBeenCalledWith('admin.bot_listing.unlisted_toast');
	});

	it('shows a toast when the server refuses', async () => {
		mutateAsync.mockRejectedValue(new Error('Only server bots'));
		render(<BotListedToggle botId="b1" listed={false} canChange />);
		fireEvent.click(screen.getByRole('switch'));
		await waitFor(() => expect(toast.error).toHaveBeenCalledWith('Only server bots'));
	});
});

describe('BotListedRow', () => {
	it('explains what members cannot do while it is off', () => {
		const { rerender } = render(<BotListedRow checked={false} onCheckedChange={() => {}} />);
		expect(screen.getByText('admin.bot_listing.off_hint')).toBeTruthy();
		rerender(<BotListedRow checked onCheckedChange={() => {}} />);
		expect(screen.queryByText('admin.bot_listing.off_hint')).toBeNull();
	});
});

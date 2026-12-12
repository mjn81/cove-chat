import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const start = vi.fn();
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string, o?: Record<string, unknown>) => (o?.count !== undefined ? `${k}:${o.count}` : k) }) }));
vi.mock('@/components/Avatar', () => ({ Avatar: () => null }));
vi.mock('sonner', () => ({ toast: { info: vi.fn(), error: vi.fn() } }));
vi.mock('@/store/store', () => ({ useChannelStore: { getState: () => ({ refreshChannels: vi.fn().mockResolvedValue(undefined) }) } }));
vi.mock('../hooks/use-bots', () => ({ useStartBot: () => ({ mutateAsync: start }) }));

import { BotsExplore } from './bots-explore';

const bot = { id: 'b1', username: 'dicebot', description: 'rolls dice', command_count: 3, public: true, disabled: false, online: true, install_count: 0, owner_id: 'o', created_at: '' };
const other = { ...bot, id: 'b2', username: 'quizbot' };

function renderExplore(props: Partial<React.ComponentProps<typeof BotsExplore>> = {}) {
	return render(<BotsExplore bots={[bot, other]} isFetching={false} selectedIndex={0} onHover={() => undefined} onOpened={() => undefined} {...props} />);
}

describe('BotsExplore', () => {
	beforeEach(() => start.mockReset());

	it('lists a public bot with its badge, description and command count', () => {
		renderExplore({ bots: [bot] });
		expect(screen.getByText('dicebot')).toBeTruthy();
		expect(screen.getByText('bots.badge')).toBeTruthy();
		expect(screen.getByText(/rolls dice/)).toBeTruthy();
		expect(screen.getByText(/bots\.explore\.commands:3/)).toBeTruthy();
	});

	it('opens the bot profile when its row is clicked', () => {
		const onOpenProfile = vi.fn();
		renderExplore({ onOpenProfile });
		fireEvent.click(screen.getByText('quizbot'));
		expect(onOpenProfile).toHaveBeenCalledWith('b2');
		expect(start).not.toHaveBeenCalled();
	});

	it('highlights the row under the mouse', () => {
		const onHover = vi.fn();
		renderExplore({ onHover });
		fireEvent.mouseEnter(screen.getByText('quizbot'));
		expect(onHover).toHaveBeenCalledWith(1);
	});

	it('Message starts the chat and hands the DM id over without opening the profile', async () => {
		start.mockResolvedValue({ channel_id: 'dm1', created: true, delivered: true });
		const opened = vi.fn();
		const onOpenProfile = vi.fn();
		renderExplore({ bots: [bot], onOpened: opened, onOpenProfile });
		fireEvent.click(screen.getByRole('button', { name: 'bots.explore.start' }));
		await waitFor(() => expect(opened).toHaveBeenCalledWith('dm1'));
		expect(start).toHaveBeenCalledWith('b1');
		expect(onOpenProfile).not.toHaveBeenCalled();
	});

	it('says so when there are no bots', () => {
		renderExplore({ bots: [] });
		expect(screen.getByText('bots.explore.empty')).toBeTruthy();
	});
});

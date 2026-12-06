import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

const ws = vi.hoisted(() => ({ vote: vi.fn(() => true), close: vi.fn(() => true) }));

vi.mock('react-i18next', () => ({
	useTranslation: () => ({
		t: (k: string, o?: Record<string, unknown>) => (o && 'count' in o ? `${k}:${o.count}` : k),
		i18n: { language: 'en' },
	}),
}));
vi.mock('@/ws', () => ({ wsPollVote: ws.vote, wsPollClose: ws.close }));
vi.mock('@/store/store', () => ({ useAuthStore: (sel: (s: unknown) => unknown) => sel({ user: { id: 'me' } }) }));
vi.mock('@/lib/page-activity', () => ({ useAppIdle: () => false, useVisibleInterval: () => {} }));

import { PollMessage } from './poll-message';
import { encodePoll } from '../utils/polls';
import type { Channel, Message } from '@/types/api';

const channel = { id: 'c1', name: 'team', members: ['me', 'u2'], member_names: { me: 'Me', u2: 'Alice' }, user_role: 0 } as unknown as Channel;
const make = (extra: Partial<Message> & { text?: string } = {}, poll = { options: 2, multiple: false, anonymous: false }) =>
	({
		id: 'm1', channel_id: 'c1', sender_id: 'u2', type: 'poll', sent_at: '', ciphertext: '', nonce: '', compression: 'none',
		text: encodePoll('Lunch?', ['Pizza', 'Sushi']), poll, ...extra,
	}) as Message & { text: string };

function view(msg: Message & { text?: string }, ch = channel) {
	const qc = new QueryClient();
	return render(
		<QueryClientProvider client={qc}>
			<PollMessage msg={msg} channel={ch} />
		</QueryClientProvider>,
	);
}

describe('PollMessage', () => {
	beforeEach(() => ws.vote.mockClear());

	it('shows the question, options, percentages and the voter count', () => {
		view(make({ poll_state: { counts: [3, 1], total_voters: 4, closed: false, my_votes: [], voters: [[], []] } }));
		expect(screen.getByText('Lunch?')).toBeInTheDocument();
		expect(screen.getByText('75% · 3')).toBeInTheDocument();
		expect(screen.getByText('25% · 1')).toBeInTheDocument();
		expect(screen.getByText('poll.total_votes:4')).toBeInTheDocument();
	});

	it('votes with the whole new selection and retracts on a second tap', () => {
		view(make({ poll_state: { counts: [0, 1], total_voters: 1, closed: false, my_votes: [1], voters: [[], []] } }));
		fireEvent.click(screen.getByRole('radio', { name: /Sushi/ }));
		expect(ws.vote).toHaveBeenLastCalledWith('c1', 'm1', []);
		fireEvent.click(screen.getByRole('radio', { name: /Pizza/ }));
		expect(ws.vote).toHaveBeenLastCalledWith('c1', 'm1', [0]);
	});

	it('quick taps on a multiple-choice poll build on each other before the first one re-renders', () => {
		view(make({}, { options: 2, multiple: true, anonymous: false }));
		fireEvent.click(screen.getByRole('checkbox', { name: /Pizza/ }));
		fireEvent.click(screen.getByRole('checkbox', { name: /Sushi/ }));
		expect(ws.vote).toHaveBeenNthCalledWith(1, 'c1', 'm1', [0]);
		expect(ws.vote).toHaveBeenNthCalledWith(2, 'c1', 'm1', [0, 1]);
	});

	it('does not take votes on a closed poll', () => {
		view(make({ poll_state: { counts: [1, 0], total_voters: 1, closed: true, my_votes: [], voters: [[], []] } }));
		expect(screen.getByRole('radio', { name: /Pizza/ })).toBeDisabled();
		expect(screen.getByText(/poll.closed/)).toBeInTheDocument();
	});

	it('a poll without readable body shows a notice', () => {
		view(make({ text: 'garbage' }));
		expect(screen.getByText('poll.unavailable')).toBeInTheDocument();
	});
});

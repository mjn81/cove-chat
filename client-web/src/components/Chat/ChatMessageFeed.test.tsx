import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

vi.mock('react-i18next', () => ({
	initReactI18next: { type: '3rdParty', init: () => {} },
	useTranslation: () => ({ t: (k: string, o?: { name?: string }) => (o?.name ? `${k}:${o.name}` : k) }),
}));
// jsdom has no layout, so the virtualizer is replaced by one that "renders" every row.
vi.mock('@tanstack/react-virtual', () => ({
	useVirtualizer: (opts: { count: number }) => ({
		getVirtualItems: () =>
			Array.from({ length: opts.count }, (_, index) => ({ index, key: index, start: 0, end: 0, size: 0 })),
		getTotalSize: () => 0,
		measureElement: () => {},
		measurementsCache: [],
		scrollOffset: 0,
		scrollRect: { height: 0 },
		scrollToIndex: () => {},
		scrollToOffset: () => {},
		options: {},
	}),
}));
vi.mock('./MessageItem', () => ({ MessageItem: () => null }));
vi.mock('@/domains/messages/hooks/use-seen-reads', () => ({ useSeenReads: () => {} }));
vi.mock('@/domains/messages/hooks/use-row-channel', () => ({ useRowChannel: (c: unknown) => c }));
vi.mock('@/components/doodles', () => ({
	DmStartDoodle: () => <div data-testid="dm-doodle" />,
	ChatStartDoodle: () => <div data-testid="group-doodle" />,
}));
vi.mock('@/store/seenStore', () => ({ useSeenStore: (sel: (s: { reads: object }) => unknown) => sel({ reads: {} }) }));
vi.mock('@/store/store', () => {
	const auth = { user: { id: 'me', send_read_receipts: true } };
	const app = { messageLayout: 'bubbles' };
	const chan = { unreadAnchor: null };
	return {
		useAuthStore: (sel: (s: typeof auth) => unknown) => sel(auth),
		useAppStore: (sel: (s: typeof app) => unknown) => sel(app),
		useChannelStore: (sel: (s: typeof chan) => unknown) => sel(chan),
		getChannelDisplayName: (c: { name?: string }) => c.name || 'Alex',
	};
});

import { ChatMessageFeed } from './ChatMessageFeed';

const dm = { id: 'd1', name: '', kind: 'direct', members: ['me', 'alex'] } as never;
const group = { id: 'g1', name: 'Team', kind: 'group', members: ['me', 'a', 'b'] } as never;

describe('ChatMessageFeed empty chat', () => {
	it('shows the direct message start block once history has loaded', () => {
		render(<ChatMessageFeed messages={[]} channel={dm} historyLoaded />);
		expect(screen.getByTestId('dm-doodle')).toBeTruthy();
		expect(screen.getByText('chat.start_dm:Alex')).toBeTruthy();
	});

	it('shows the group start block for an empty group', () => {
		render(<ChatMessageFeed messages={[]} channel={group} historyLoaded />);
		expect(screen.getByTestId('group-doodle')).toBeTruthy();
		expect(screen.getByText('chat.start_channel:Team')).toBeTruthy();
	});

	it('shows no start block while the first page is loading', () => {
		render(<ChatMessageFeed messages={[]} channel={dm} historyLoaded={false} />);
		expect(screen.queryByTestId('dm-doodle')).toBeNull();
		expect(screen.queryByText('chat.start_dm:Alex')).toBeNull();
	});
});

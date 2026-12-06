import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';

vi.mock('@/components/Avatar', () => ({ Avatar: () => <i data-testid="user-avatar" />, ChannelInitialsAvatar: () => <i /> }));
vi.mock('./files/ChannelFilesTab', () => ({ ChannelFilesTab: () => <div data-testid="files-tab" /> }));
vi.mock('../FriendPickerModal', () => ({ FriendPickerModal: () => null }));
vi.mock('@/store/auth.slice', () => ({
	useAuthStore: (sel: (s: unknown) => unknown) => sel({ user: { id: 'me' } }),
}));
vi.mock('@/store/channels.slice', () => ({
	useChannelStore: (sel: (s: { channels: unknown[] }) => unknown) => sel({ channels: [] }),
}));

import '@/i18n';
import { ChannelInfoModal } from './ChannelInfoModal';
import type { Channel } from '@/types/api';

const group = {
	id: 'c1',
	name: 'general',
	description: 'Everything and anything',
	members: ['me', 'u2', 'u3'],
	created_at: '2026-01-02T00:00:00Z',
} as unknown as Channel;

const dm = {
	id: 'd1',
	name: '',
	members: ['me', 'u2'],
	member_names: { me: 'me', u2: 'Alice' },
	created_at: '2026-01-02T00:00:00Z',
} as unknown as Channel;

describe('ChannelInfoModal', () => {
	it('shows the banner, big avatar and description on the Info tab', () => {
		render(<ChannelInfoModal channel={group} open onOpenChange={() => {}} />);
		expect(screen.queryByTestId('channel-info-compact-header')).toBeNull();
		expect(screen.getByText('Everything and anything')).toBeInTheDocument();
	});

	it('swaps the banner for a one-line header on the Files tab so the list gets the height', () => {
		render(<ChannelInfoModal channel={group} open onOpenChange={() => {}} />);
		fireEvent.click(screen.getByRole('tab', { name: 'Files' }));
		const header = screen.getByTestId('channel-info-compact-header');
		expect(header).toHaveTextContent('general');
		expect(screen.getByTestId('files-tab')).toBeInTheDocument();
		expect(screen.queryByText('Everything and anything')).toBeNull();
		fireEvent.click(screen.getByRole('tab', { name: 'Info' }));
		expect(screen.queryByTestId('channel-info-compact-header')).toBeNull();
	});

	it('opened from a direct message, starts on the files with the other person named', () => {
		render(<ChannelInfoModal channel={dm} open onOpenChange={() => {}} initialTab="files" />);
		expect(screen.getByTestId('channel-info-compact-header')).toHaveTextContent('Alice');
		expect(screen.getByTestId('user-avatar')).toBeInTheDocument();
		expect(screen.getByTestId('files-tab')).toBeInTheDocument();
	});

	it('gives the close button its own surface over the banner', () => {
		render(<ChannelInfoModal channel={group} open onOpenChange={() => {}} />);
		const close = screen.getByRole('button', { name: 'Close' });
		expect(close.className).toContain('bg-background/90');
	});
});

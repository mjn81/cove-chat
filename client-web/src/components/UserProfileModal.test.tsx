import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

const h = vi.hoisted(() => ({
	user: { id: 'u2', username: 'alice', domain: 'localhost', status: 'online', custom_msg: 'Hello there', is_remote: false },
	mute: vi.fn(),
	startVoice: vi.fn(),
	relationshipAction: vi.fn(),
}));

vi.mock('@/api/client', () => ({
	apiGetUser: vi.fn(async () => h.user),
	getFileUrl: (id: string) => `/f/${id}`,
}));
vi.mock('@/components/Avatar', () => ({ Avatar: () => <i data-testid="user-avatar" /> }));
vi.mock('@/components/ProfilePhotoViewerModal', () => ({ ProfilePhotoViewerModal: () => null }));
vi.mock('@/lib/avatarCache', () => ({ evictStaleAvatars: vi.fn(async () => {}), prewarmAvatars: vi.fn(async () => {}) }));
vi.mock('@/components/Chat/files/ChannelFilesTab', () => ({
	ChannelFilesTab: (p: { filters?: string[] }) => <div data-testid="files-tab">{p.filters?.join(',')}</div>,
}));
vi.mock('@/components/Chat/DeleteChatModal', () => ({ DeleteChatModal: () => <div data-testid="delete-modal" /> }));
vi.mock('@/domains/export/components/export-chat-dialog', () => ({ ExportChatDialog: () => <div data-testid="export-dialog" /> }));
vi.mock('@/domains/reports/components/report-dialog', () => ({ ReportDialog: () => <div data-testid="report-dialog" /> }));
vi.mock('@/domains/channels/hooks/use-open-direct-message', () => ({ useOpenDirectMessage: () => vi.fn(async () => {}) }));
vi.mock('@/domains/channels/hooks/use-chat-prefs-actions', () => ({ useChatPrefsActions: () => ({ mute: h.mute }) }));
vi.mock('@/hooks/useVoiceChat', () => ({ useVoiceChat: () => ({ startVoice: h.startVoice, callsBlocked: false }) }));
vi.mock('@/store/store', () => {
	const auth = { user: { id: 'me' }, relationships: [], incomingRequests: [], relationshipAction: h.relationshipAction };
	const useAuthStore = (sel: (s: unknown) => unknown) => sel(auth);
	const useChannelStore = Object.assign((sel: (s: unknown) => unknown) => sel({ channels: [] }), {
		getState: () => ({ channels: [] }),
	});
	return { useAuthStore, useChannelStore };
});

import '@/i18n';
import { UserProfileModal } from './UserProfileModal';
import type { Channel } from '@/types/api';

const dm = { id: 'd1', name: '', members: ['me', 'u2'], member_names: { me: 'me', u2: 'alice' } } as unknown as Channel;

describe('UserProfileModal as a full profile', () => {
	it('shows name, @username, status and bio in the header and info rows', async () => {
		render(<UserProfileModal userId="u2" open onOpenChange={() => {}} dmChannel={dm} />);
		expect(await screen.findByRole('heading', { name: 'alice' })).toBeInTheDocument();
		expect(screen.getByTestId('profile-status')).toHaveTextContent('Online');
		expect(screen.getAllByText('Hello there').length).toBeGreaterThan(0);
		expect(screen.getByText(/@alice/)).toBeInTheDocument();
	});

	it('offers message, call, mute, search in chat and more, and the shared tabs inline', async () => {
		const search = vi.fn();
		const close = vi.fn();
		render(<UserProfileModal userId="u2" open onOpenChange={close} dmChannel={dm} onSearchInChat={search} />);
		await screen.findByRole('heading', { name: 'alice' });
		const row = screen.getByTestId('profile-actions');
		for (const name of ['Message', 'Call', 'Mute', 'Search in chat', 'More']) {
			expect(row).toHaveTextContent(name);
		}
		expect(screen.getByTestId('files-tab')).toHaveTextContent('media,files,links,gifs');

		fireEvent.click(screen.getByRole('button', { name: 'Call' }));
		expect(h.startVoice).toHaveBeenCalledWith('d1');
		fireEvent.click(screen.getByRole('button', { name: 'Search in chat' }));
		expect(search).toHaveBeenCalled();
		expect(close).toHaveBeenCalledWith(false);
	});

	it('lists export chat, report user, block user and delete chat', async () => {
		render(<UserProfileModal userId="u2" open onOpenChange={() => {}} dmChannel={dm} />);
		await screen.findByRole('heading', { name: 'alice' });
		fireEvent.click(screen.getByTestId('export-chat-item'));
		expect(screen.getByTestId('export-dialog')).toBeInTheDocument();
		fireEvent.click(screen.getByTestId('report-user'));
		expect(screen.getByTestId('report-dialog')).toBeInTheDocument();
		fireEvent.click(screen.getByTestId('delete-chat-item'));
		expect(screen.getByTestId('delete-modal')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'Block user' }));
		await waitFor(() => expect(h.relationshipAction).toHaveBeenCalledWith('u2', 'block'));
	});

	it('without a direct chat it keeps to message, more, report and block', async () => {
		render(<UserProfileModal userId="u2" open onOpenChange={() => {}} />);
		await screen.findByRole('heading', { name: 'alice' });
		expect(screen.queryByTestId('files-tab')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Call' })).toBeNull();
		expect(screen.queryByTestId('export-chat-item')).toBeNull();
		expect(screen.queryByTestId('delete-chat-item')).toBeNull();
		expect(screen.getByTestId('report-user')).toBeInTheDocument();
	});
});

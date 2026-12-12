import { describe, expect, it, vi, beforeEach } from 'vitest';
import { fireEvent, render as rtlRender, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactElement } from 'react';

const h = vi.hoisted(() => ({
	user: { id: 'b1', username: 'dicebot', domain: 'localhost', status: 'online', is_bot: true, verified: true, is_remote: false },
	card: null as null | Record<string, unknown>,
	startBotChat: vi.fn(),
	setActive: vi.fn(),
	channels: [] as unknown[],
}));

const baseCard = {
	id: 'b1', username: 'dicebot', name: 'Dice', description: 'Rolls dice for your chat', verified: true, kind: 'marketplace', listed: true,
	online: true, can_add_to_chat: true, can_message: true, added_by: 'admin1', version: '1.2.0',
	commands: [{ name: 'roll', description: 'Roll a die' }, { name: 'flip', description: 'Flip a coin' }],
};

vi.mock('@/api/client', () => ({ apiGetUser: vi.fn(async () => h.user), getFileUrl: (id: string) => `/f/${id}` }));
vi.mock('@/components/Avatar', () => ({ Avatar: () => <i />, ChannelAvatar: () => <i /> }));
vi.mock('@/components/ProfilePhotoViewerModal', () => ({ ProfilePhotoViewerModal: () => null }));
vi.mock('@/lib/avatarCache', () => ({ evictStaleAvatars: vi.fn(async () => {}), prewarmAvatars: vi.fn(async () => {}) }));
vi.mock('@/components/Chat/files/ChannelFilesTab', () => ({ ChannelFilesTab: () => null }));
vi.mock('@/components/Chat/DeleteChatModal', () => ({ DeleteChatModal: () => null }));
vi.mock('@/domains/export/components/export-chat-dialog', () => ({ ExportChatDialog: () => null }));
vi.mock('@/domains/reports/components/report-dialog', () => ({ ReportDialog: () => null }));
vi.mock('@/domains/channels/hooks/use-open-direct-message', () => ({ useOpenDirectMessage: () => vi.fn(async () => {}) }));
vi.mock('@/domains/channels/hooks/use-chat-prefs-actions', () => ({ useChatPrefsActions: () => ({ mute: vi.fn() }) }));
vi.mock('@/hooks/useVoiceChat', () => ({ useVoiceChat: () => ({ startVoice: vi.fn(), callsBlocked: false }) }));
vi.mock('@/domains/bots/hooks/use-bots', () => ({ useBotProfile: () => ({ data: h.card ?? undefined }) }));
vi.mock('@/domains/bots/utils/start-bot-chat', () => ({ startBotChat: (b: unknown) => h.startBotChat(b) }));
vi.mock('@/store/store', () => {
	const auth = { user: { id: 'me' }, relationships: [], incomingRequests: [], relationshipAction: vi.fn() };
	const useAuthStore = (sel: (s: unknown) => unknown) => sel(auth);
	const state = () => ({ channels: h.channels, setActiveChannel: h.setActive });
	const useChannelStore = Object.assign((sel: (s: unknown) => unknown) => sel(state()), { getState: state });
	return { useAuthStore, useChannelStore, getChannelDisplayName: (c: { name: string }) => c.name };
});

import '@/i18n';
import { UserProfileModal } from './UserProfileModal';

// The add-to-chat dialog invalidates queries after installing.
const render = (ui: ReactElement) => rtlRender(<QueryClientProvider client={new QueryClient()}>{ui}</QueryClientProvider>);

describe('UserProfileModal for a bot', () => {
	beforeEach(() => {
		h.card = { ...baseCard };
		h.channels = [{ id: 'g1', name: 'Team', members: ['me', 'a', 'b'], user_role: 10 }];
		h.startBotChat.mockReset();
		h.setActive.mockReset();
	});

	it('shows the description, author line, commands with descriptions and who added it', async () => {
		render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		expect(await screen.findByRole('heading', { name: 'Dice' })).toBeInTheDocument();
		expect(await screen.findByText('Rolls dice for your chat')).toBeInTheDocument();
		expect(screen.getByText('@admin1')).toBeInTheDocument();
		expect(screen.getByText('1.2.0')).toBeInTheDocument();
		const commands = screen.getByTestId('bot-profile-commands');
		expect(commands).toHaveTextContent('/roll');
		expect(commands).toHaveTextContent('Roll a die');
		expect(commands).toHaveTextContent('/flip');
		expect(screen.getByTestId('profile-verified')).toBeInTheDocument();
	});

	it('messages the bot through the start endpoint and activates the chat', async () => {
		h.startBotChat.mockResolvedValue('dm1');
		h.channels = [...h.channels, { id: 'dm1', name: '', members: ['me', 'b1'] }];
		const onStarted = vi.fn();
		render(<UserProfileModal userId="b1" open onOpenChange={() => {}} onStartedChat={onStarted} />);
		await screen.findByText('Rolls dice for your chat');
		fireEvent.click(screen.getByRole('button', { name: 'Message' }));
		await waitFor(() => expect(onStarted).toHaveBeenCalledWith('dm1'));
		expect(h.startBotChat).toHaveBeenCalledWith({ id: 'b1', username: 'dicebot' });
		expect(h.setActive).toHaveBeenCalled();
	});

	it('disables Message when the bot cannot be messaged', async () => {
		h.card = { ...baseCard, can_message: false };
		render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		await screen.findByText('Rolls dice for your chat');
		expect(screen.getByRole('button', { name: 'Message' })).toBeDisabled();
	});

	it('offers "Add to a chat" only when allowed and the user administers a group', async () => {
		const { unmount } = render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		fireEvent.click(await screen.findByTestId('bot-add-to-chat'));
		expect(screen.getByTestId('add-bot-groups')).toHaveTextContent('Team');
		unmount();

		h.card = { ...baseCard, can_add_to_chat: false };
		const second = render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		await screen.findByText('Rolls dice for your chat');
		expect(screen.queryByTestId('bot-add-to-chat')).toBeNull();
		second.unmount();

		h.card = { ...baseCard };
		h.channels = [{ id: 'g1', name: 'Team', members: ['me', 'a', 'b'], user_role: 0 }];
		render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		await screen.findByText('Rolls dice for your chat');
		expect(screen.queryByTestId('bot-add-to-chat')).toBeNull();
	});

	it('shows a plain not-found message instead of a profile', () => {
		render(<UserProfileModal userId={null} notFound open onOpenChange={() => {}} />);
		expect(screen.getByTestId('profile-not-found')).toHaveTextContent("We couldn't find anyone with this name.");
	});

	it('keeps the account profile when the bot has no card (unlisted bot in a chat)', async () => {
		h.card = null;
		render(<UserProfileModal userId="b1" open onOpenChange={() => {}} />);
		expect(await screen.findByRole('heading', { name: 'dicebot' })).toBeInTheDocument();
		expect(screen.queryByTestId('bot-profile-info')).toBeNull();
	});
});

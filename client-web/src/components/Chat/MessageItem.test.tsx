import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render as rtlRender, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactElement } from 'react';

const wsSetReaction = vi.hoisted(() => vi.fn());
vi.mock('@/ws', () => ({ wsEditMessage: vi.fn(), wsDeleteMessage: vi.fn(), wsSetReaction }));
vi.mock('react-i18next', () => ({ useTranslation: () => ({ t: (k: string) => k }) }));
vi.mock('@/hooks/useMediaQuery', () => ({ useMediaQuery: () => false }));
vi.mock('../Avatar', () => ({ Avatar: () => null }));
vi.mock('./FileBubble', () => ({ FileBubble: () => null }));
vi.mock('./VideoMessageBubble', () => ({ VideoMessageBubble: () => null }));
vi.mock('./JoinPreview', () => ({ JoinPreview: () => null }));
vi.mock('@/domains/bots/components/bot-message', () => ({ BotMessage: () => null }));
vi.mock('../ConfirmModal', () => ({ ConfirmModal: () => null }));
vi.mock('@/domains/reports/components/report-dialog', () => ({ ReportDialog: () => null }));
const lookup = vi.hoisted(() => vi.fn());
const federationLookup = vi.hoisted(() => vi.fn());
vi.mock('@/domains/users/api/lookup.api', () => ({
	apiLookupUser: lookup,
	lookupKeys: { username: (n: string) => ['users', 'lookup', n.toLowerCase()] },
}));
vi.mock('@/domains/federation/api/federation.api', () => ({ apiFederationLookup: federationLookup }));
vi.mock('../UserProfileModal', () => ({
	UserProfileModal: ({ userId, notFound }: { userId: string | null; notFound?: boolean }) => (
		<div data-testid="profile-modal">{notFound ? 'not-found' : userId}</div>
	),
}));
// The emoji renderer needs React Query and the API client; these tests only cover message behaviour.
vi.mock('@/domains/emoji/components/emoji', () => ({
	EmojiText: ({ text }: { text: string }) => <>{text}</>,
	Emoji: ({ char }: { char: string }) => <>{char}</>,
}));
vi.mock('@/domains/messages/hooks/use-save-message', () => ({ useSaveMessage: () => ({ canSave: () => false, save: vi.fn() }) }));
vi.mock('@/domains/pins/hooks/use-pins', () => ({
	usePinActions: () => ({ allowed: false, setPin: vi.fn() }),
	useIsPinned: () => false,
}));
vi.mock('@/domains/messages/components/link-preview-card', () => ({ LinkPreviewCard: () => null, FetchedLinkPreviewCard: () => null }));
vi.mock('@/domains/stickers/components/sticker-message', () => ({ StickerMessage: () => null }));
vi.mock('@/domains/stickers/components/pack-share-card', () => ({ PackShareCard: () => null }));
vi.mock('@/domains/emoji/components/big-emoji', () => ({ BigEmoji: () => null }));
vi.mock('@/domains/emoji/hooks/use-emoji-message-class', () => ({ useEmojiMessageClass: () => ({ kind: 'normal' }) }));
vi.mock('@/store/store', () => ({
	useAuthStore: (sel: (s: unknown) => unknown) => sel({ user: { id: 'me', username: 'me' } }),
}));

import { MessageItem } from './MessageItem';

// Mentions and names resolve through React Query, so every render sits in a provider.
const render = (ui: ReactElement) =>
	rtlRender(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>);
import type { Channel, Message } from '@/types/api';

const channel = {
	id: 'c1',
	name: 'general',
	members: ['me', 'u2'],
	member_names: { me: 'me', u2: 'Alice' },
} as unknown as Channel;

const msg = (text: string) =>
	({ id: 'm1', channel_id: 'c1', sender_id: 'u2', type: 'text', sent_at: new Date().toISOString(), text }) as Message & { text: string };

const renderItem = (text: string) =>
	render(<MessageItem msg={msg(text)} channel={channel} grouped={false} formatTime={() => '12:00'} />);

describe('MessageItem', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		Object.assign(navigator, { clipboard: { writeText: vi.fn().mockResolvedValue(undefined) } });
	});
	afterEach(() => vi.useRealTimers());

	it('opens the profile of a mentioned member when the mention is clicked', () => {
		renderItem('hi @alice there');
		expect(screen.queryByTestId('profile-modal')).toBeNull();
		fireEvent.click(screen.getByText('@alice'));
		expect(screen.getByTestId('profile-modal')).toHaveTextContent('u2');
	});

	describe('clickable names', () => {
		beforeEach(() => {
			vi.useRealTimers();
			lookup.mockReset();
			federationLookup.mockReset();
		});

		it('looks up a mentioned user who is not in the chat and opens the profile', async () => {
			lookup.mockResolvedValue({ id: 'u9', username: 'weatherbot' });
			renderItem('ask @weatherbot please');
			fireEvent.click(screen.getByText('@weatherbot'));
			await waitFor(() => expect(screen.getByTestId('profile-modal')).toHaveTextContent('u9'));
			expect(lookup).toHaveBeenCalledWith('weatherbot');
		});

		it('shows the not-found state when the name cannot be resolved', async () => {
			lookup.mockRejectedValue(new Error('not found'));
			renderItem('hi @ghost');
			fireEvent.click(screen.getByText('@ghost'));
			await waitFor(() => expect(screen.getByTestId('profile-modal')).toHaveTextContent('not-found'));
		});

		it('does not look up a chat member, @everyone or @here', () => {
			renderItem('hi @alice @everyone @here');
			fireEvent.click(screen.getByText('@alice'));
			expect(screen.getByTestId('profile-modal')).toHaveTextContent('u2');
			fireEvent.click(screen.getByText('@everyone'));
			fireEvent.click(screen.getByText('@here'));
			expect(lookup).not.toHaveBeenCalled();
			expect(federationLookup).not.toHaveBeenCalled();
		});

		it('opens the sender profile from the name, including people who left the chat', () => {
			render(<MessageItem msg={{ ...msg('hello'), sender_id: 'gone' }} channel={channel} grouped={false} formatTime={() => '12:00'} />);
			fireEvent.click(screen.getByText('gone'));
			expect(screen.getByTestId('profile-modal')).toHaveTextContent('gone');
		});
	});

	describe('message menu', () => {
		const onReply = vi.fn();
		const onForward = vi.fn();
		const open = (text = 'plain message') => {
			render(<MessageItem msg={msg(text)} channel={channel} grouped={false} formatTime={() => '12:00'} onReply={onReply} onForward={onForward} />);
			const row = document.querySelector<HTMLElement>('[data-message-row]')!;
			fireEvent.contextMenu(row, { clientX: 10, clientY: 10 });
			return row;
		};
		beforeEach(() => {
			vi.useRealTimers();
			onReply.mockClear();
			onForward.mockClear();
		});

		it('has no hover toolbar, only one subtle more button', () => {
			renderItem('hello');
			expect(screen.queryByTitle('chat.action_reply')).toBeNull();
			expect(screen.getAllByRole('button', { name: 'chat.menu.more' })).toHaveLength(1);
		});

		it('opens on right-click with a labelled menu, a quick reaction strip and the actions', async () => {
			open();
			const menu = await screen.findByRole('menu', { name: 'chat.menu.label' });
			expect(menu).toBeInTheDocument();
			expect(screen.getByRole('group', { name: 'chat.menu.quick_reactions' })).toBeInTheDocument();
			expect(screen.getAllByRole('menuitem', { name: 'chat.menu.react_with' }).length).toBe(6);
			for (const label of ['chat.action_reply', 'chat.menu.forward', 'chat.menu.copy', 'chat.action_select']) {
				expect(screen.getByRole('menuitem', { name: label })).toBeInTheDocument();
			}
			// Someone else's message: no edit or delete.
			expect(screen.queryByRole('menuitem', { name: 'chat.action_delete' })).toBeNull();
		});

		it('runs reply and closes', async () => {
			open();
			fireEvent.click(await screen.findByRole('menuitem', { name: 'chat.action_reply' }));
			expect(onReply).toHaveBeenCalledTimes(1);
			await waitFor(() => expect(screen.queryByRole('menu')).toBeNull());
		});

		it('picks a quick reaction', async () => {
			wsSetReaction.mockClear();
			open();
			const items = await screen.findAllByRole('menuitem', { name: 'chat.menu.react_with' });
			fireEvent.click(items[0]);
			expect(wsSetReaction).toHaveBeenLastCalledWith('c1', 'm1', '👍', true);
		});

		it('marks my current reaction in the strip, and picking another replaces it (add, no remove)', async () => {
			wsSetReaction.mockClear();
			render(
				<MessageItem
					msg={{ ...msg('hello'), reactions: [{ emoji: '❤️', count: 1, me: true, user_ids: ['me'] }] }}
					channel={channel}
					grouped={false}
					formatTime={() => '12:00'}
				/>,
			);
			fireEvent.contextMenu(document.querySelector('[data-message-row]')!);
			const items = await screen.findAllByRole('menuitem', { name: 'chat.menu.react_with' });
			expect(items.filter((i) => i.getAttribute('aria-current') === 'true')).toHaveLength(1);
			fireEvent.click(items[0]);
			expect(wsSetReaction).toHaveBeenLastCalledWith('c1', 'm1', '👍', true);
		});

		it('copies the message text', async () => {
			open('plain message');
			fireEvent.click(await screen.findByRole('menuitem', { name: 'chat.menu.copy' }));
			await waitFor(() => expect(navigator.clipboard.writeText).toHaveBeenCalledWith('plain message'));
		});

		it('offers to copy just the link when a link was right-clicked', async () => {
			render(<MessageItem msg={msg('see https://example.com/x now')} channel={channel} grouped={false} formatTime={() => '12:00'} />);
			fireEvent.contextMenu(screen.getByText('https://example.com/x'));
			fireEvent.click(await screen.findByRole('menuitem', { name: 'chat.menu.copy_link' }));
			await waitFor(() => expect(navigator.clipboard.writeText).toHaveBeenCalledWith('https://example.com/x'));
		});

		it('opens from the keyboard with the Menu key and with Shift+F10, and closes on Escape', async () => {
			render(<MessageItem msg={msg('hi')} channel={channel} grouped={false} formatTime={() => '12:00'} onReply={onReply} />);
			const row = document.querySelector<HTMLElement>('[data-message-row]')!;
			row.focus();
			fireEvent.keyDown(row, { key: 'ContextMenu' });
			expect(await screen.findByRole('menu')).toBeInTheDocument();
			fireEvent.keyDown(screen.getByRole('menu'), { key: 'Escape' });
			await waitFor(() => expect(screen.queryByRole('menu')).toBeNull());
			fireEvent.keyDown(row, { key: 'F10', shiftKey: true });
			expect(await screen.findByRole('menu')).toBeInTheDocument();
		});

		it('moves through the items with the arrow keys', async () => {
			open();
			const menu = await screen.findByRole('menu');
			fireEvent.keyDown(menu, { key: 'ArrowDown' });
			await waitFor(() => expect(menu.contains(document.activeElement)).toBe(true));
		});

		it('moves along the quick strip with the left and right arrows', async () => {
			open();
			const items = await screen.findAllByRole('menuitem', { name: 'chat.menu.react_with' });
			items[0].focus();
			fireEvent.keyDown(items[0], { key: 'ArrowRight' });
			expect(document.activeElement).toBe(items[1]);
			fireEvent.keyDown(items[1], { key: 'ArrowLeft' });
			expect(document.activeElement).toBe(items[0]);
		});

		it('does not open for a message that is still sending', () => {
			render(<MessageItem msg={{ ...msg('hi'), pending: 'sending' } as Message & { text: string }} channel={channel} grouped={false} formatTime={() => '12:00'} />);
			fireEvent.contextMenu(document.querySelector('[data-message-row]')!);
			expect(screen.queryByRole('menu')).toBeNull();
		});
	});

	it('renders a message from the Cove account as a document, with real lists', () => {
		const cove = { ...channel, member_system: { u2: true } } as unknown as Channel;
		render(<MessageItem msg={msg('What\'s new:\n\n- first\n- second')} channel={cove} grouped={false} formatTime={() => '12:00'} />);
		// The lines become list items instead of literal "- " runs.
		expect(screen.getAllByRole('listitem')).toHaveLength(2);
	});

	it('keeps a person\'s typed list markers as typed', () => {
		renderItem('- not a list');
		expect(screen.queryByRole('listitem')).toBeNull();
		expect(screen.getByText(/- not a list/)).toBeTruthy();
	});

	it('shows the delivery tick at the end of the text line, not as a row below', () => {
		const fed = { ...channel, federated_domain: 'b.fed.test' } as unknown as Channel;
		const own = { ...msg('hello there'), sender_id: 'me', delivery: 'delivered' } as Message & { delivery: string };
		const { container } = render(<MessageItem msg={own} channel={fed} grouped={false} formatTime={() => '12:00'} />);
		// Floated inside the text flow, so it sits at the end of the last line.
		expect(container.querySelector('span.float-end svg')).toBeTruthy();
		// And it is inside the message text container, not a sibling row under it.
		expect(container.querySelector('div[data-selectable] span.float-end')).toBeTruthy();
	});
	it('isolates the time as left-to-right, so "07:01 PM" is not reversed in an RTL page', () => {
		const { container } = render(<MessageItem msg={msg('hi')} channel={channel} grouped={false} formatTime={() => '07:01 PM'} />);
		const time = screen.getByText('07:01 PM');
		expect(time.tagName).toBe('BDI');
		expect(time).toHaveAttribute('dir', 'ltr');
		expect(container.contains(time)).toBe(true);
	});

	it('isolates the hover time of a grouped message too', () => {
		render(<MessageItem msg={msg('hi')} channel={channel} grouped formatTime={() => '07:01 PM'} />);
		expect(screen.getByText('07:01 PM')).toHaveAttribute('dir', 'ltr');
	});

	describe('Saved Messages', () => {
		const saved = { ...channel, kind: 'saved' } as unknown as Channel;
		const attributed = '↪ Saved from #general · 2026-12-06\nDocs are at the link';

		it('shows the attribution line as a quiet header and the saved text below it', () => {
			render(<MessageItem msg={msg(attributed)} channel={saved} grouped={false} formatTime={() => '12:00'} />);
			expect(screen.getByTestId('saved-attribution')).toHaveTextContent('Saved from #general · 2026-12-06');
			expect(screen.getByTestId('saved-attribution')).not.toHaveTextContent('↪');
			expect(screen.getByText('Docs are at the link')).toBeInTheDocument();
		});

		it('leaves the same text alone outside Saved Messages', () => {
			render(<MessageItem msg={msg(attributed)} channel={channel} grouped={false} formatTime={() => '12:00'} />);
			expect(screen.queryByTestId('saved-attribution')).toBeNull();
		});
	});

	describe('reactions', () => {
		const withReactions = (reactions: Message['reactions']) =>
			render(<MessageItem msg={{ ...msg('hello'), reactions }} channel={channel} grouped={false} formatTime={() => '12:00'} />);

		beforeEach(() => wsSetReaction.mockClear());

		it('shows a chip per emoji with its count, highlighted when I reacted', () => {
			withReactions([
				{ emoji: '👍', count: 2, me: true, user_ids: ['me', 'u2'] },
				{ emoji: '🔥', count: 1, me: false, user_ids: ['u2'] },
			]);
			const mine = screen.getByRole('button', { name: 'chat.reactions.chip_label' , pressed: true });
			expect(mine).toHaveTextContent('2');
			expect(screen.getAllByRole('button', { name: 'chat.reactions.chip_label', pressed: false })).toHaveLength(1);
		});

		it('clicking a chip I reacted with removes it, and one I did not adds it', () => {
			withReactions([
				{ emoji: '👍', count: 2, me: true, user_ids: ['me', 'u2'] },
				{ emoji: '🔥', count: 1, me: false, user_ids: ['u2'] },
			]);
			const [mine, other] = [
				screen.getByRole('button', { name: 'chat.reactions.chip_label', pressed: true }),
				screen.getByRole('button', { name: 'chat.reactions.chip_label', pressed: false }),
			];
			fireEvent.click(mine);
			expect(wsSetReaction).toHaveBeenLastCalledWith('c1', 'm1', '👍', false);
			fireEvent.click(other);
			expect(wsSetReaction).toHaveBeenLastCalledWith('c1', 'm1', '🔥', true);
		});

		it('clicking a chip while I hold another reaction sends an add (the server replaces mine)', () => {
			wsSetReaction.mockClear();
			withReactions([
				{ emoji: '👍', count: 1, me: true, user_ids: ['me'] },
				{ emoji: '🔥', count: 3, me: false, user_ids: ['u2'] },
			]);
			fireEvent.click(screen.getByText('3').closest('button')!);
			expect(wsSetReaction).toHaveBeenCalledTimes(1);
			expect(wsSetReaction).toHaveBeenLastCalledWith('c1', 'm1', '🔥', true);
		});

		it('shows no chips for a message without reactions', () => {
			withReactions(undefined);
			expect(screen.queryByRole('group', { name: 'chat.reactions.title' })).toBeNull();
		});
	});

	describe('seen in the menu', () => {
		beforeEach(() => vi.useRealTimers());
		const group = { ...channel, kind: 'group', members: ['me', 'u2', 'u3'], member_names: { me: 'me', u2: 'Alice', u3: 'Bob' } } as unknown as Channel;
		const seen = { seenBy: [{ userId: 'u2', at: Date.now() }, { userId: 'u3', at: Date.now() }] };
		const row = () => fireEvent.contextMenu(document.querySelector('[data-message-row]')!);

		it('puts "Seen by" in the menu of an own message and no row under the bubble', async () => {
			render(<MessageItem msg={{ ...msg('hi'), sender_id: 'me' }} channel={group} grouped={false} formatTime={() => '12:00'} seen={seen} />);
			expect(screen.queryByTestId('seen-summary')).toBeNull();
			row();
			expect((await screen.findByTestId('menu-seen')).textContent).toContain('seen.seen_by_names');
		});

		it('has no seen row on a message from somebody else or without receipts', async () => {
			render(<MessageItem msg={msg('hi')} channel={group} grouped={false} formatTime={() => '12:00'} seen={seen} />);
			row();
			await screen.findByTestId('message-menu');
			expect(screen.queryByTestId('menu-seen')).toBeNull();
		});

		it('has no seen row where receipts do not exist', async () => {
			render(<MessageItem msg={{ ...msg('hi'), sender_id: 'me' }} channel={group} grouped={false} formatTime={() => '12:00'} />);
			row();
			await screen.findByTestId('message-menu');
			expect(screen.queryByTestId('menu-seen')).toBeNull();
		});
	});
});

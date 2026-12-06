import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';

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
vi.mock('../UserProfileModal', () => ({
	UserProfileModal: ({ userId }: { userId: string }) => <div data-testid="profile-modal">{userId}</div>,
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
import { MAX_REACTIONS_PER_USER } from '@/domains/reactions/utils/reactions';
import type { Channel, Message } from '@/types/api';

const channel = {
	id: 'c1',
	name: 'general',
	members: ['me', 'u2'],
	member_names: { me: 'me', u2: 'Alice' },
} as unknown as Channel;

const msg = (text: string) =>
	({ id: 'm1', channel_id: 'c1', sender_id: 'u2', type: 'text', sent_at: new Date().toISOString(), text }) as Message & { text: string };

// jsdom has no PointerEvent, so synthesize pointerdown from a MouseEvent (carries button/clientX/clientY).
const pointerDown = (el: Element) => fireEvent(el, new MouseEvent('pointerdown', { bubbles: true, button: 0, clientX: 0, clientY: 0 }));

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

	it('copies the whole message on long press and confirms with a Copied pill', async () => {
		renderItem('plain message');
		const body = screen.getByText('plain message');
		pointerDown(body);
		await act(async () => void vi.advanceTimersByTime(600));
		expect(navigator.clipboard.writeText).toHaveBeenCalledWith('plain message');
		expect(screen.getByRole('status')).toHaveTextContent('chat.copied');
		await act(async () => void vi.advanceTimersByTime(1500));
		expect(screen.queryByRole('status')).toBeNull();
	});

	it('copies just the link when a link is long-pressed', async () => {
		renderItem('see https://example.com/x now');
		pointerDown(screen.getByText('https://example.com/x'));
		await act(async () => void vi.advanceTimersByTime(600));
		expect(navigator.clipboard.writeText).toHaveBeenCalledWith('https://example.com/x');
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

		it('does not send an add that the per-user limit would refuse', () => {
			const mine = Array.from({ length: MAX_REACTIONS_PER_USER }, (_, i) => ({ emoji: `e${i}`, count: 1, me: true, user_ids: ['me'] }));
			withReactions([...mine, { emoji: '🔥', count: 3, me: false, user_ids: ['u2'] }]);
			fireEvent.click(screen.getByText('3').closest('button')!);
			expect(wsSetReaction).not.toHaveBeenCalled();
		});

		it('shows no chips for a message without reactions', () => {
			withReactions(undefined);
			expect(screen.queryByRole('group', { name: 'chat.reactions.title' })).toBeNull();
		});
	});
});

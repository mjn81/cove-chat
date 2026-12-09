import { render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const { feature } = vi.hoisted(() => ({ feature: { whisper: true } }));
vi.mock('@/domains/system/hooks/use-server-feature', () => ({ useServerFeature: () => feature.whisper }));
vi.mock('@/hooks/useVoiceChat', () => ({ useVoiceChat: () => ({ startVoice: vi.fn(), stopVoice: vi.fn(), callsBlocked: false }) }));
vi.mock('@/hooks/useMediaQuery', () => ({ useMediaQuery: () => false }));
vi.mock('@/hooks/use-element-size', () => ({ useElementSize: () => [{ current: null }, { width: 1200, height: 48 }] }));
vi.mock('../UserProfileModal', () => ({ UserProfileModal: () => null }));
vi.mock('./ChannelInfoModal', () => ({ ChannelInfoModal: () => null }));
vi.mock('./GroupSettingsModal', () => ({ GroupSettingsModal: () => null }));
vi.mock('@/domains/bots/components/bot-chat-menu', () => ({ BotChatMenu: () => null }));
vi.mock('../Avatar', () => ({ Avatar: () => null, ChannelInitialsAvatar: () => null, SavedAvatar: () => null }));
vi.mock('@/domains/emoji/components/emoji', () => ({ EmojiText: ({ text }: { text: string }) => <span>{text}</span> }));

import { useAuthStore, useChannelStore } from '@/store/store';
import type { Channel } from '@/types/api';
import { ChatTopbar } from './ChatTopbar';

const dm = { id: 'c1', name: '', kind: 'dm', members: ['me', 'friend'], user_role: 0 } as unknown as Channel;

function setup() {
	useAuthStore.setState({
		user: { id: 'me', username: 'me' } as never,
		relationships: [{ to_user_id: 'friend', type: 'friend' }] as never,
	});
	useChannelStore.setState({ channels: [dm] as never });
	return render(<ChatTopbar channel={dm} currentUserId="me" searchOpen={false} onSearchOpenChange={() => {}} />);
}

describe('ChatTopbar whisper entry point', () => {
	beforeEach(() => {
		feature.whisper = true;
	});

	it('shows the whisper icon in a friend DM when the server has Whisper on', () => {
		setup();
		expect(screen.getByTestId('whisper-topbar-button')).toBeInTheDocument();
	});

	it('hides the whisper icon when the server turned Whisper off', () => {
		feature.whisper = false;
		setup();
		expect(screen.queryByTestId('whisper-topbar-button')).not.toBeInTheDocument();
	});
});

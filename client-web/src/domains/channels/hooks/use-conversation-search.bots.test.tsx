import { act, renderHook } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const { bots, setActiveChannel } = vi.hoisted(() => ({
	setActiveChannel: vi.fn(),
	bots: [
		{ id: 'b1', username: 'dicebot' },
		{ id: 'b2', username: 'quizbot' },
	],
}));

vi.mock('sonner', () => ({ toast: { error: vi.fn() } }));
vi.mock('@/api/client', () => ({ apiJoinChannel: vi.fn() }));
vi.mock('@/domains/federation/api/federation.api', () => ({ apiFederationLookup: vi.fn() }));
vi.mock('@/domains/system/api/use-server-capabilities', () => ({ useServerCapabilities: () => ({ supports: () => false }) }));
vi.mock('@/hooks/useChannels', () => ({ useExploreChannels: () => ({ data: [], isFetching: false }) }));
vi.mock('@/hooks/useUsers', () => ({ useUserSearch: () => ({ data: [], isFetching: false }) }));
vi.mock('@/hooks/use-debounce', () => ({ useDebounce: (v: string) => v }));
vi.mock('@/domains/bots/hooks/use-bots', () => ({
	useDiscoverBots: (_q: string, enabled = true) => ({ data: enabled ? { items: bots } : undefined, isFetching: false }),
}));
vi.mock('@/store/store', () => {
	const channelState = { channels: [], setActiveChannel };
	const useChannelStore = Object.assign((sel: (s: typeof channelState) => unknown) => sel(channelState), { getState: () => channelState });
	return {
		useAuthStore: (sel: (s: { user: { id: string; username: string } }) => unknown) => sel({ user: { id: 'me', username: 'me' } }),
		useChannelStore,
		getChannelDisplayName: () => '',
	};
});

import { useConversationSearch } from './use-conversation-search';

function setup() {
	const onDone = vi.fn();
	const onOpenProfile = vi.fn();
	const hook = renderHook(() => useConversationSearch(onDone, onOpenProfile));
	return { ...hook, onDone, onOpenProfile };
}

const key = (k: string) => ({ key: k, preventDefault: () => undefined }) as unknown as React.KeyboardEvent;

describe('useConversationSearch on the Bots tab', () => {
	it('lists the bots only while the Bots tab is open', () => {
		const { result } = setup();
		expect(result.current.botItems).toEqual([]);
		act(() => result.current.setFilter('bots'));
		expect(result.current.botItems).toHaveLength(2);
	});

	it('opens the profile of a bot chosen with a click', () => {
		const { result, onDone, onOpenProfile } = setup();
		act(() => result.current.setFilter('bots'));
		act(() => result.current.openBotProfile('b2'));
		expect(onOpenProfile).toHaveBeenCalledWith('b2');
		expect(onDone).toHaveBeenCalled();
	});

	it('moves with the arrow keys and opens the highlighted bot with Enter', () => {
		const { result, onOpenProfile } = setup();
		act(() => result.current.setFilter('bots'));
		act(() => result.current.handleKeyDown(key('ArrowDown')));
		expect(result.current.selectedIndex).toBe(1);
		act(() => result.current.handleKeyDown(key('Enter')));
		expect(onOpenProfile).toHaveBeenCalledWith('b2');
	});

	it('wraps from the last bot to the first', () => {
		const { result } = setup();
		act(() => result.current.setFilter('bots'));
		act(() => result.current.handleKeyDown(key('ArrowUp')));
		expect(result.current.selectedIndex).toBe(1);
	});
});

import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Channel } from '@/types/api';

vi.mock('@/api/client', () => ({
	apiListChannels: vi.fn(),
	apiCreateChannel: vi.fn(),
	apiGetOrCreateSavedChannel: vi.fn(),
}));
vi.mock('@/ws', () => ({ wsSendReadReceipt: vi.fn() }));

const { useChannelStore } = await import('./channels.slice');

const T0 = Date.UTC(2026, 0, 10, 12, 0, 0);
const at = (min: number) => new Date(T0 + min * 60_000).toISOString();
const chat = (id: string, over: Partial<Channel> = {}) =>
	({ id, name: '', members: ['me', 'bob'], unread_count: 0, ...over }) as Channel;

beforeEach(() => {
	useChannelStore.setState({ channels: [], activeChannel: null, isChannelsLoading: false, unreadAnchor: null });
});

describe('unread anchor', () => {
	it('is taken from the read marker the chat had when it was opened, before the counters reset', () => {
		const c = chat('c1', { unread_count: 4, last_read_at: at(5), last_message_at: at(30) });
		useChannelStore.setState({ channels: [c] });
		useChannelStore.getState().setActiveChannel(c);
		expect(useChannelStore.getState().unreadAnchor).toEqual({ channelId: 'c1', lastReadAt: at(5), count: 4 });
		// The list entry is read now, so the next open starts from the new marker.
		const after = useChannelStore.getState().channels[0];
		expect(after.unread_count).toBe(0);
		expect(after.last_read_at).toBe(at(30));
	});

	it('stays frozen while the same chat is clicked again, and is replaced by the next open', () => {
		const a = chat('a', { unread_count: 2, last_read_at: at(1), last_message_at: at(9) });
		const b = chat('b', { unread_count: 0, last_read_at: at(1), last_message_at: at(9) });
		useChannelStore.setState({ channels: [a, b] });
		const s = useChannelStore.getState();
		s.setActiveChannel(a);
		const frozen = useChannelStore.getState().unreadAnchor;
		useChannelStore.getState().setActiveChannel(a);
		expect(useChannelStore.getState().unreadAnchor).toBe(frozen);
		useChannelStore.getState().setActiveChannel(b);
		expect(useChannelStore.getState().unreadAnchor).toBeNull();
		useChannelStore.getState().setActiveChannel(a);
		expect(useChannelStore.getState().unreadAnchor).toBeNull(); // read on the first visit: nothing to show now
	});

	it('is absent when nothing was unread or the server sent no marker, and cleared with no chat open', () => {
		const none = chat('n', { unread_count: 0, last_read_at: at(1) });
		const noMarker = chat('m', { unread_count: 3 });
		useChannelStore.setState({ channels: [none, noMarker] });
		useChannelStore.getState().setActiveChannel(none);
		expect(useChannelStore.getState().unreadAnchor).toBeNull();
		useChannelStore.getState().setActiveChannel(noMarker);
		expect(useChannelStore.getState().unreadAnchor).toBeNull();
		useChannelStore.getState().setActiveChannel(null);
		expect(useChannelStore.getState().unreadAnchor).toBeNull();
	});

	it('moves the local marker forward on a read while viewing, never back', () => {
		useChannelStore.setState({ channels: [chat('c', { last_read_at: at(10) })] });
		useChannelStore.getState().markChannelRead('c', at(20));
		expect(useChannelStore.getState().channels[0].last_read_at).toBe(at(20));
		useChannelStore.getState().markChannelRead('c', at(5));
		expect(useChannelStore.getState().channels[0].last_read_at).toBe(at(20));
	});
});

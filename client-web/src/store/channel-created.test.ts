import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Channel } from '@/types/api';

const apiGetChannel = vi.fn();
vi.mock('@/api/client', () => ({
	apiListChannels: vi.fn().mockResolvedValue([]),
	apiCreateChannel: vi.fn(),
	apiGetOrCreateSavedChannel: vi.fn(),
	apiGetChannel: (id: string) => apiGetChannel(id),
}));
vi.mock('@/ws', () => ({ wsSendReadReceipt: vi.fn() }));

const { useChannelStore } = await import('./channels.slice');
const { handleChannelCreated } = await import('./channel-created');

const saved = { id: 's1', name: '', kind: 'saved', members: ['me'] } as Channel;

beforeEach(() => {
	vi.clearAllMocks();
	useChannelStore.setState({ channels: [], activeChannel: null, isChannelsLoading: false });
});

describe('handleChannelCreated', () => {
	it('adds a channel that is not in the store', async () => {
		await handleChannelCreated(saved);
		expect(useChannelStore.getState().channels.map((c) => c.id)).toEqual(['s1']);
		expect(apiGetChannel).not.toHaveBeenCalled();
	});

	it('does not duplicate or replace a channel that is already known', async () => {
		useChannelStore.setState({ channels: [{ ...saved, pinned: true }] });
		await handleChannelCreated(saved);
		const { channels } = useChannelStore.getState();
		expect(channels).toHaveLength(1);
		expect(channels[0].pinned).toBe(true);
	});

	it('fetches the details when the payload has no member list', async () => {
		apiGetChannel.mockResolvedValue(saved);
		await handleChannelCreated({ id: 's1' });
		expect(apiGetChannel).toHaveBeenCalledWith('s1');
		expect(useChannelStore.getState().channels).toHaveLength(1);
	});

	it('does not duplicate when the fetch resolves after the chat was added', async () => {
		apiGetChannel.mockImplementation(async () => {
			useChannelStore.setState({ channels: [saved] });
			return saved;
		});
		await handleChannelCreated({ id: 's1' });
		expect(useChannelStore.getState().channels).toHaveLength(1);
	});

	it('ignores a payload without an id', async () => {
		await handleChannelCreated({});
		await handleChannelCreated(null);
		expect(useChannelStore.getState().channels).toHaveLength(0);
	});
});

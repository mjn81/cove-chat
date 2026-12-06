import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Channel } from '@/types/api';

const apiGetOrCreateSavedChannel = vi.fn();
vi.mock('@/api/client', () => ({
	apiListChannels: vi.fn(),
	apiCreateChannel: vi.fn(),
	apiGetOrCreateSavedChannel: () => apiGetOrCreateSavedChannel(),
}));
vi.mock('@/ws', () => ({ wsSendReadReceipt: vi.fn() }));

const { useChannelStore } = await import('./channels.slice');

const saved = { id: 's1', name: '', kind: 'saved', members: ['me'] } as Channel;

beforeEach(() => {
	vi.clearAllMocks();
	apiGetOrCreateSavedChannel.mockResolvedValue(saved);
	useChannelStore.setState({ channels: [], activeChannel: null, isChannelsLoading: false });
});

describe('openSavedMessages', () => {
	it('creates the chat once, inserts it and selects it', async () => {
		const ch = await useChannelStore.getState().openSavedMessages();
		expect(ch.id).toBe('s1');
		expect(useChannelStore.getState().channels).toHaveLength(1);
		expect(useChannelStore.getState().activeChannel?.id).toBe('s1');
	});

	it('is idempotent: a second call reuses the stored chat without another request', async () => {
		await useChannelStore.getState().openSavedMessages();
		await useChannelStore.getState().openSavedMessages();
		expect(apiGetOrCreateSavedChannel).toHaveBeenCalledTimes(1);
		expect(useChannelStore.getState().channels).toHaveLength(1);
	});

	it('does not duplicate when the chat arrived in the list while the request was running', async () => {
		apiGetOrCreateSavedChannel.mockImplementation(async () => {
			// The channel_created / key refresh of the same chat lands first.
			useChannelStore.setState({ channels: [{ ...saved, pinned: true }] });
			return saved;
		});
		const ch = await useChannelStore.getState().ensureSavedChannel();
		expect(useChannelStore.getState().channels).toHaveLength(1);
		expect(ch.pinned).toBe(true);
	});

	it('does not call the API when the list already holds the chat', async () => {
		useChannelStore.setState({ channels: [saved] });
		await useChannelStore.getState().ensureSavedChannel();
		expect(apiGetOrCreateSavedChannel).not.toHaveBeenCalled();
	});
});

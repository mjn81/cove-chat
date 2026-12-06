import { beforeEach, describe, expect, it, vi } from 'vitest';

const mockIds = vi.fn();
vi.mock('@/api/client', () => ({ apiGetMentionIds: (...a: unknown[]) => mockIds(...a) }));

const { useMentionStore, seedMentions } = await import('./mentions.store');

beforeEach(() => {
	useMentionStore.getState().reset();
	mockIds.mockReset();
});

describe('mention store', () => {
	it('seeds the unread mentions, oldest first, and counts down as they are jumped to', async () => {
		mockIds.mockResolvedValue(['m3', 'm1']);
		await seedMentions('c1', 2);
		expect(mockIds).toHaveBeenCalledWith('c1', 2);
		expect(useMentionStore.getState().ids.c1).toEqual(['m1', 'm3']);
		useMentionStore.getState().add('c1', ['m5', 'm1']);
		expect(useMentionStore.getState().ids.c1).toEqual(['m1', 'm3', 'm5']);
		useMentionStore.getState().remove('c1', 'm1');
		useMentionStore.getState().remove('c1', 'm3');
		useMentionStore.getState().remove('c1', 'm5');
		expect(useMentionStore.getState().ids.c1).toBeUndefined();
	});

	it('asks for nothing when there are no unread mentions, and survives a failed request', async () => {
		await seedMentions('c1', 0);
		expect(mockIds).not.toHaveBeenCalled();
		mockIds.mockRejectedValue(new Error('offline'));
		await seedMentions('c1', 3);
		expect(useMentionStore.getState().ids.c1).toBeUndefined();
	});
});

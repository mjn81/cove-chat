import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useChannelStore } from '@/store/store';
import { chatFromSearch, openChatWhenAvailable, parseWorkerMessage } from './push-messages';

describe('parseWorkerMessage', () => {
	it('accepts the messages the worker sends', () => {
		expect(parseWorkerMessage({ type: 'cove-open-chat', channel_id: 'abc-123' })).toEqual({ type: 'cove-open-chat', channel_id: 'abc-123' });
		expect(parseWorkerMessage({ type: 'cove-push-resubscribe' })).toEqual({ type: 'cove-push-resubscribe' });
		expect(parseWorkerMessage({ type: 'cove-push-wake', channel_id: 'c', message_id: 'm' })).toEqual({
			type: 'cove-push-wake',
			channel_id: 'c',
			message_id: 'm',
		});
	});

	it('rejects anything else, including a channel id that is not an id', () => {
		for (const bad of [null, undefined, 'x', 3, {}, { type: 'other' }, { type: 'cove-open-chat' }, { type: 'cove-open-chat', channel_id: '../x' }]) {
			expect(parseWorkerMessage(bad)).toBeNull();
		}
	});
});

describe('chatFromSearch', () => {
	it('reads the chat id of a notification click', () => {
		expect(chatFromSearch('?chat=chan-1')).toBe('chan-1');
		expect(chatFromSearch('?a=1&chat=x_y')).toBe('x_y');
	});

	it('ignores a missing or malformed id', () => {
		expect(chatFromSearch('')).toBeNull();
		expect(chatFromSearch('?chat=')).toBeNull();
		expect(chatFromSearch('?chat=a%20b')).toBeNull();
		expect(chatFromSearch('?chat=' + 'a'.repeat(200))).toBeNull();
	});
});

describe('openChatWhenAvailable', () => {
	const channel = { id: 'chan-1', name: 'Room' } as any;
	const setActive = vi.fn();

	beforeEach(() => {
		setActive.mockReset();
		useChannelStore.setState({ channels: [], setActiveChannel: setActive } as any);
	});

	it('opens the chat at once when the channel list has it', () => {
		useChannelStore.setState({ channels: [channel] } as any);
		openChatWhenAvailable('chan-1');
		expect(setActive).toHaveBeenCalledWith(channel);
	});

	it('waits for the list to load, then opens it once', () => {
		openChatWhenAvailable('chan-1');
		expect(setActive).not.toHaveBeenCalled();
		useChannelStore.setState({ channels: [channel] } as any);
		expect(setActive).toHaveBeenCalledTimes(1);
		useChannelStore.setState({ channels: [channel, { id: 'other' } as any] } as any);
		expect(setActive).toHaveBeenCalledTimes(1);
	});

	it('can be cancelled', () => {
		const cancel = openChatWhenAvailable('chan-1');
		cancel();
		useChannelStore.setState({ channels: [channel] } as any);
		expect(setActive).not.toHaveBeenCalled();
	});

	it('gives up after the timeout', () => {
		vi.useFakeTimers();
		openChatWhenAvailable('chan-1', 1000);
		vi.advanceTimersByTime(1500);
		useChannelStore.setState({ channels: [channel] } as any);
		expect(setActive).not.toHaveBeenCalled();
		vi.useRealTimers();
	});
});

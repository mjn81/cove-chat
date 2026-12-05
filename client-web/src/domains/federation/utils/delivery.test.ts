import { afterEach, describe, expect, it, vi } from 'vitest';

import type { Message } from '@/types/api';
import { applyDelivery, deliveryNow, noteDelivery, withLaterDelivery } from './delivery';

const message = (id: string) => ({ id, delivery: 'pending' }) as Message;

afterEach(() => vi.useRealTimers());

describe('applyDelivery', () => {
	it('updates the one message and leaves the rest', () => {
		const data = { pages: [[message('a'), message('b')]], pageParams: [undefined] };
		const next = applyDelivery(data, { channel_id: 'c', message_id: 'b', delivery: 'failed', error: 'refused' });
		expect(next?.pages[0][1]).toMatchObject({ delivery: 'failed', delivery_error: 'refused' });
		expect(next?.pages[0][0]).toBe(data.pages[0][0]);
		expect(next?.pageParams).toBe(data.pageParams);
	});

	it('returns the same data when the message is not loaded', () => {
		const data = { pages: [[message('a')]] };
		expect(applyDelivery(data, { channel_id: 'c', message_id: 'z', delivery: 'delivered' })).toBe(data);
		expect(applyDelivery(undefined, { channel_id: 'c', message_id: 'z', delivery: 'delivered' })).toBeUndefined();
	});
});

// A message is decrypted before it is cached, and an edit is written the same way. On a fast link "delivered" can be
// the very next event after the message event, so the state inside that event is already out of date.
describe('an update that arrives while its message is being cached', () => {
	it('is applied to the message in the end', () => {
		const before = deliveryNow();
		noteDelivery({ channel_id: 'c', message_id: 'late', delivery: 'delivered' });
		expect(withLaterDelivery({ id: 'late', delivery: 'pending', text: 'hi' }, before)).toEqual({
			id: 'late',
			delivery: 'delivered',
			text: 'hi',
		});
	});

	it('keeps the reason of a failure', () => {
		const before = deliveryNow();
		noteDelivery({ channel_id: 'c', message_id: 'gone', delivery: 'failed', error: 'refused' });
		expect(withLaterDelivery({ id: 'gone', delivery: 'pending' }, before)).toMatchObject({
			delivery: 'failed',
			delivery_error: 'refused',
		});
	});

	it('is not applied when it came before the message event', () => {
		noteDelivery({ channel_id: 'c', message_id: 'edited', delivery: 'delivered' });
		const before = deliveryNow();
		// An edit: the server says "pending" again, after the earlier "delivered" of the same message.
		const edited: Pick<Message, 'id' | 'delivery'> = { id: 'edited', delivery: 'pending' };
		expect(withLaterDelivery(edited, before)).toBe(edited);
	});

	it('leaves other messages alone', () => {
		const before = deliveryNow();
		noteDelivery({ channel_id: 'c', message_id: 'other', delivery: 'delivered' });
		const msg: Pick<Message, 'id' | 'delivery'> = { id: 'mine', delivery: 'pending' };
		expect(withLaterDelivery(msg, before)).toBe(msg);
	});

	it('is given up after five minutes', () => {
		vi.useFakeTimers();
		vi.setSystemTime(1_000_000);
		const before = deliveryNow();
		noteDelivery({ channel_id: 'c', message_id: 'old', delivery: 'delivered' });
		vi.setSystemTime(1_000_000 + 5 * 60_000 + 1);
		// Old entries go when the table is full.
		for (let i = 0; i < 500; i++) {
			noteDelivery({ channel_id: 'c', message_id: 'filler-' + i, delivery: 'delivered' });
		}
		expect(withLaterDelivery({ id: 'old', delivery: 'pending' }, before)).toEqual({ id: 'old', delivery: 'pending' });
	});
});

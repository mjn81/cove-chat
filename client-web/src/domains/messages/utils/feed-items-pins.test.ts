import { describe, expect, it } from 'vitest';
import type { Message } from '@/types/api';
import { buildFeedItems } from './feed-items';

type Msg = Message & { text?: string };
const labels = { today: 'Today', yesterday: 'Yesterday' };
const at = (min: number) => new Date(Date.UTC(2026, 5, 1, 10, min)).toISOString();

const msg = (id: string, min: number): Msg =>
	({ id, channel_id: 'c', sender_id: 'a', type: 'text', ciphertext: '', nonce: '', compression: '', sent_at: at(min) }) as Msg;

const event = (id: string, min: number) => ({ id: `pin-${id}`, sent_at: at(min), actorId: 'a', messageId: id });

/** The ids of the message and event rows, newest first. */
const order = (items: ReturnType<typeof buildFeedItems>) =>
	items.filter((i) => i.type === 'msg' || i.type === 'event').map((i) => i.id);

describe('buildFeedItems pin events', () => {
	const messages = [msg('m3', 30), msg('m2', 20), msg('m1', 10)];

	it('places an event line between the messages around its time', () => {
		expect(order(buildFeedItems(messages, false, labels, false, null, [event('m1', 25)]))).toEqual(['m3', 'pin-m1', 'm2', 'm1']);
	});

	it('puts events newer than every message on top, keeping several in time order', () => {
		const items = buildFeedItems(messages, false, labels, false, null, [event('m1', 40), event('m2', 45)]);
		expect(order(items)).toEqual(['pin-m2', 'pin-m1', 'm3', 'm2', 'm1']);
	});

	it('keeps two events between the same messages in time order', () => {
		const items = buildFeedItems(messages, false, labels, false, null, [event('m1', 22), event('m2', 24)]);
		expect(order(items)).toEqual(['m3', 'pin-m2', 'pin-m1', 'm2', 'm1']);
	});

	it('leaves out an event older than the loaded messages while older history can still load', () => {
		expect(order(buildFeedItems(messages, true, labels, false, null, [event('x', 1)]))).toEqual(['m3', 'm2', 'm1']);
		expect(order(buildFeedItems(messages, false, labels, false, null, [event('x', 1)]))).toEqual(['m3', 'm2', 'm1', 'pin-x']);
	});

	it('is unchanged without events', () => {
		expect(buildFeedItems(messages, false, labels)).toEqual(buildFeedItems(messages, false, labels, false, null, []));
	});
});

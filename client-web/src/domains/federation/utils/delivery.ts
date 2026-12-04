import type { Message } from '@/types/api';

/** Payload of the `message_delivery` WebSocket event. */
export interface DeliveryUpdate {
	channel_id: string;
	message_id: string;
	delivery: NonNullable<Message['delivery']>;
	error?: string;
}

interface MessagePages {
	pages?: Message[][];
}

/**
 * Puts a delivery state on the message in a chat's cached pages.
 *
 * @returns the same object when the message is not among them, so nothing re-renders.
 */
export function applyDelivery<T extends MessagePages>(data: T | undefined, update: DeliveryUpdate): T | undefined {
	if (!data?.pages?.some((page) => page.some((m) => m.id === update.message_id))) return data;
	return {
		...data,
		pages: data.pages.map((page) =>
			page.map((m) =>
				m.id === update.message_id ? { ...m, delivery: update.delivery, delivery_error: update.error || undefined } : m,
			),
		),
	};
}

// The newest update of each message that got one recently. A message is decrypted before it is cached, and on a fast
// link the server's "delivered" can be the very next event after the message itself or after its edit: the state
// inside that message event is then already out of date when the message reaches the cache.
interface Noted {
	update: DeliveryUpdate;
	// Higher than that of every update noted before it.
	seq: number;
	at: number;
}
const noted = new Map<string, Noted>();
let notedCount = 0;
// Nothing is kept for long: the map only has to cover the moment a message is cached.
const notedForMs = 5 * 60_000;
const maxNoted = 500;

/** Notes an update as the newest one for its message. Call it before the update is applied anywhere. */
export function noteDelivery(update: DeliveryUpdate): void {
	const now = Date.now();
	if (noted.size >= maxNoted) {
		for (const [id, n] of noted) {
			if (now - n.at > notedForMs) noted.delete(id);
		}
		noted.delete(noted.keys().next().value as string);
	}
	noted.set(update.message_id, { update, seq: ++notedCount, at: now });
}

/**
 * How many updates were noted so far. Read it when a message event arrives, before anything asynchronous, and pass
 * it to {@link withLaterDelivery}.
 */
export function deliveryNow(): number {
	return notedCount;
}

type DeliveryFields = Pick<Message, 'id' | 'delivery' | 'delivery_error'>;

/**
 * The message as it should be cached: with the state of every update that was noted after `since` updates had been
 * noted, which is the state the message event may have missed.
 */
export function withLaterDelivery<T extends DeliveryFields>(msg: T, since: number): T {
	const n = noted.get(msg.id);
	if (!n || n.seq <= since) return msg;
	return { ...msg, delivery: n.update.delivery, delivery_error: n.update.error || undefined };
}

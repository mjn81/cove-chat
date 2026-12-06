import { useChannelStore } from '@/store/store';
import { openNotificationTarget } from '@/domains/desktop/hooks/use-notification-open';

/** Messages the service worker posts to open windows (see `public/cove-sw.js`). */
export type WorkerMessage =
	| { type: 'cove-open-chat'; channel_id: string }
	| { type: 'cove-push-wake'; channel_id: string; message_id: string }
	| { type: 'cove-push-resubscribe' };

const CHANNEL_ID = /^[A-Za-z0-9_-]{1,128}$/;

/** Narrows an untrusted `message` event payload to a worker message, or null. */
export function parseWorkerMessage(data: unknown): WorkerMessage | null {
	if (!data || typeof data !== 'object') return null;
	const m = data as Record<string, unknown>;
	switch (m.type) {
		case 'cove-open-chat':
			return typeof m.channel_id === 'string' && CHANNEL_ID.test(m.channel_id)
				? { type: 'cove-open-chat', channel_id: m.channel_id }
				: null;
		case 'cove-push-wake':
			return {
				type: 'cove-push-wake',
				channel_id: typeof m.channel_id === 'string' ? m.channel_id : '',
				message_id: typeof m.message_id === 'string' ? m.message_id : '',
			};
		case 'cove-push-resubscribe':
			return { type: 'cove-push-resubscribe' };
		default:
			return null;
	}
}

/** Reads the chat a notification click put in the address (`?chat=<id>`), or null. */
export function chatFromSearch(search: string): string | null {
	const id = new URLSearchParams(search).get('chat');
	return id && CHANNEL_ID.test(id) ? id : null;
}

/**
 * Opens a chat as soon as the channel list has it: right away when it is loaded, otherwise when it arrives (a click
 * that started the app has to wait for sign-in and the list). Gives up after `timeoutMs`. Returns a cancel function.
 */
export function openChatWhenAvailable(channelId: string, timeoutMs = 15_000): () => void {
	if (openNotificationTarget({ kind: 'message', channel_id: channelId })) return () => {};
	let done = false;
	const finish = () => {
		done = true;
		unsubscribe();
		clearTimeout(timer);
	};
	const unsubscribe = useChannelStore.subscribe(() => {
		if (!done && openNotificationTarget({ kind: 'message', channel_id: channelId })) finish();
	});
	const timer = setTimeout(() => {
		if (!done) finish();
	}, timeoutMs);
	return () => {
		if (!done) finish();
	};
}

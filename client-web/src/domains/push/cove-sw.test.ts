// @vitest-environment node
/// <reference types="node" />
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

/**
 * The service worker is a plain script in `public/` (no build step), so the tests run the real file against a mock of
 * the worker scope: events are dispatched to the listeners it registered.
 */
const SOURCE = readFileSync(join(__dirname, '../../../public/cove-sw.js'), 'utf8');

type Listener = (event: any) => void;

interface FakeClient {
	visibilityState: 'visible' | 'hidden';
	focused: boolean;
	postMessage: ReturnType<typeof vi.fn>;
	focus: ReturnType<typeof vi.fn>;
}

function client(visible: boolean, focused: boolean): FakeClient {
	return {
		visibilityState: visible ? 'visible' : 'hidden',
		focused,
		postMessage: vi.fn(),
		focus: vi.fn().mockResolvedValue(undefined),
	};
}

function setup(clients: FakeClient[] = []) {
	const listeners: Record<string, Listener> = {};
	const store = new Map<string, Response>();
	const showNotification = vi.fn().mockResolvedValue(undefined);
	const openWindow = vi.fn().mockResolvedValue(undefined);
	const self = {
		addEventListener: (type: string, fn: Listener) => {
			listeners[type] = fn;
		},
		skipWaiting: vi.fn(),
		clients: {
			claim: vi.fn().mockResolvedValue(undefined),
			matchAll: vi.fn().mockResolvedValue(clients),
			openWindow,
		},
		registration: { scope: 'https://chat.example.org/', showNotification },
		caches: {
			open: async () => ({
				match: async (url: string) => store.get(url)?.clone(),
				put: async (url: string, res: Response) => {
					store.set(url, res);
				},
			}),
		},
	};
	new Function('self', 'Response', SOURCE)(self, Response);

	/** Dispatches an event and waits for what the worker handed to `waitUntil`. */
	const fire = async (type: string, event: Record<string, unknown>) => {
		const waits: Promise<unknown>[] = [];
		listeners[type]({ ...event, waitUntil: (p: Promise<unknown>) => waits.push(p) });
		await Promise.all(waits);
	};
	const push = (payload: unknown, raw?: string) =>
		fire('push', {
			data: { json: () => (raw !== undefined ? JSON.parse(raw) : payload) },
		});
	return { listeners, self, fire, push, showNotification, openWindow, clients };
}

describe('cove-sw.js', () => {
	beforeEach(() => vi.clearAllMocks());

	it('registers its handlers and takes control straight away', async () => {
		const sw = setup();
		expect(Object.keys(sw.listeners).sort()).toEqual(['activate', 'install', 'message', 'notificationclick', 'push', 'pushsubscriptionchange']);
		sw.listeners.install({});
		expect(sw.self.skipWaiting).toHaveBeenCalled();
		await sw.fire('activate', {});
		expect(sw.self.clients.claim).toHaveBeenCalled();
	});

	it('does not touch fetches (it caches nothing)', () => {
		const sw = setup();
		expect(sw.listeners.fetch).toBeUndefined();
	});

	it('shows a generic notification for a message wake-up, without any content', async () => {
		const sw = setup();
		await sw.push({ type: 'message', channel_id: 'chan-1', message_id: 'm-9', unread: 1 });
		expect(sw.showNotification).toHaveBeenCalledTimes(1);
		const [title, options] = sw.showNotification.mock.calls[0];
		expect(title).toBe('New message');
		expect(options.body).toBe('Open Cove to read it.');
		expect(options.tag).toBe('cove-chat-chan-1');
		expect(options.renotify).toBe(true);
		expect(options.data).toEqual({ channel_id: 'chan-1', message_id: 'm-9' });
		// Nothing but the ids rides along.
		expect(JSON.stringify([title, options])).not.toMatch(/ciphertext|sender|username/i);
	});

	it('names the number of messages when several arrived', async () => {
		const sw = setup();
		await sw.push({ type: 'message', channel_id: 'chan-1', message_id: 'm-9', unread: 4 });
		expect(sw.showNotification.mock.calls[0][1].body).toBe('4 new messages. Open Cove to read them.');
	});

	it('uses the wording the page stored, in its language', async () => {
		const sw = setup();
		await sw.fire('message', {
			data: { type: 'cove-push-strings', strings: { title: 'Yeni mesaj', body: "Okumak için Cove'u açın.", bodyMany: '{n} yeni mesaj.' } },
		});
		await sw.push({ type: 'message', channel_id: 'c1', unread: 3 });
		const [title, options] = sw.showNotification.mock.calls[0];
		expect(title).toBe('Yeni mesaj');
		expect(options.body).toBe('3 yeni mesaj.');
	});

	it('ignores strings of the wrong shape and keeps the English default', async () => {
		const sw = setup();
		await sw.fire('message', { data: { type: 'cove-push-strings', strings: { title: 42, body: '' } } });
		await sw.push({ type: 'message', channel_id: 'c1' });
		expect(sw.showNotification.mock.calls[0][0]).toBe('New message');
		expect(sw.showNotification.mock.calls[0][1].body).toBe('Open Cove to read it.');
	});

	it('shows a plain notification, with no chat, for a push it cannot read', async () => {
		for (const bad of [{ type: 'other' }, { type: 'message', channel_id: '../../evil?x=1' }, null]) {
			const sw = setup();
			await sw.push(bad);
			expect(sw.showNotification).toHaveBeenCalledTimes(1); // browsers require a visible notification per push
			expect(sw.showNotification.mock.calls[0][1].data).toEqual({ channel_id: '', message_id: '' });
			expect(sw.showNotification.mock.calls[0][1].tag).toBe('cove-message');
		}
		const sw = setup();
		await sw.fire('push', { data: { json: () => { throw new Error('not json'); } } });
		expect(sw.showNotification).toHaveBeenCalledTimes(1);
		const noData = setup();
		await noData.fire('push', { data: null });
		expect(noData.showNotification).toHaveBeenCalledTimes(1);
	});

	it('skips the notification when a window is focused, and tells the windows instead', async () => {
		const focused = client(true, true);
		const background = client(false, false);
		const sw = setup([focused, background]);
		await sw.push({ type: 'message', channel_id: 'chan-1', message_id: 'm-9' });
		expect(sw.showNotification).not.toHaveBeenCalled();
		expect(focused.postMessage).toHaveBeenCalledWith({ type: 'cove-push-wake', channel_id: 'chan-1', message_id: 'm-9' });
		expect(background.postMessage).toHaveBeenCalled();
	});

	it('still notifies when windows are open but hidden or unfocused', async () => {
		const sw = setup([client(false, false), client(true, false)]);
		await sw.push({ type: 'message', channel_id: 'chan-1' });
		expect(sw.showNotification).toHaveBeenCalledTimes(1);
	});

	describe('notificationclick', () => {
		const click = (sw: ReturnType<typeof setup>, data: unknown) => {
			const close = vi.fn();
			return sw.fire('notificationclick', { notification: { data, close } }).then(() => close);
		};

		it('focuses an open window and asks it to open the chat', async () => {
			const win = client(false, false);
			const sw = setup([win]);
			const close = await click(sw, { channel_id: 'chan-1' });
			expect(close).toHaveBeenCalled();
			expect(win.postMessage).toHaveBeenCalledWith({ type: 'cove-open-chat', channel_id: 'chan-1' });
			expect(win.focus).toHaveBeenCalled();
			expect(sw.openWindow).not.toHaveBeenCalled();
		});

		it('opens the app on the chat when no window is open', async () => {
			const sw = setup([]);
			await click(sw, { channel_id: 'chan-1' });
			expect(sw.openWindow).toHaveBeenCalledWith('https://chat.example.org/?chat=chan-1');
		});

		it('opens the app without a chat for a notification that has none', async () => {
			const sw = setup([]);
			await click(sw, {});
			expect(sw.openWindow).toHaveBeenCalledWith('https://chat.example.org/');
		});

		it('never puts a malformed channel id in the address', async () => {
			const sw = setup([]);
			await click(sw, { channel_id: 'x&evil=1' });
			expect(sw.openWindow).toHaveBeenCalledWith('https://chat.example.org/');
		});
	});

	it('asks open windows to register again when the browser rotates the subscription', async () => {
		const win = client(true, true);
		const sw = setup([win]);
		await sw.fire('pushsubscriptionchange', {});
		expect(win.postMessage).toHaveBeenCalledWith({ type: 'cove-push-resubscribe' });
	});
});

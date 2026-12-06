import { beforeEach, describe, expect, it, vi } from 'vitest';

import {
	PUSH_ENABLED_KEY,
	disablePush,
	enablePush,
	isPushFlagged,
	resyncPush,
	toSubscribePayload,
	urlBase64ToUint8Array,
	type PushDeps,
} from './push-client';

// A VAPID public key as the server sends it (65 bytes, base64url).
const KEY_B64 = 'BEl62iUYgUivxIkv69yViEuiBIa-Ib9-SkvMeAtA3LFgDzkrxZJjSgSnfckjBJuBkr3qBUYIHBQFLXYp5Nksh8U';

function fakeSub(opts: { key?: Uint8Array; endpoint?: string; keys?: { p256dh?: string; auth?: string } } = {}) {
	const key = opts.key ?? urlBase64ToUint8Array(KEY_B64);
	return {
		endpoint: opts.endpoint ?? 'https://push.example.net/abc',
		options: { applicationServerKey: key.buffer },
		toJSON: () => ({
			endpoint: opts.endpoint ?? 'https://push.example.net/abc',
			keys: opts.keys ?? { p256dh: 'P256DH', auth: 'AUTH' },
		}),
		unsubscribe: vi.fn().mockResolvedValue(true),
	};
}

function harness(over: Partial<{ permission: NotificationPermission; request: NotificationPermission; existing: ReturnType<typeof fakeSub> | null }> = {}) {
	const existing = over.existing === undefined ? null : over.existing;
	const created = fakeSub();
	const pushManager = {
		getSubscription: vi.fn().mockResolvedValue(existing),
		subscribe: vi.fn().mockResolvedValue(created),
	};
	const deps: PushDeps = {
		currentPermission: () => over.permission ?? 'default',
		requestPermission: vi.fn().mockResolvedValue(over.request ?? 'granted'),
		register: vi.fn().mockResolvedValue({ pushManager } as unknown as ServiceWorkerRegistration),
		subscribeApi: vi.fn().mockResolvedValue({ subscribed: true }),
		unsubscribeApi: vi.fn().mockResolvedValue({ status: 'success' }),
		statusApi: vi.fn().mockResolvedValue({ subscribed: true }),
	};
	return { deps, pushManager, created };
}

beforeEach(() => localStorage.clear());

describe('urlBase64ToUint8Array', () => {
	it('decodes a base64url VAPID key to its 65 bytes', () => {
		const bytes = urlBase64ToUint8Array(KEY_B64);
		expect(bytes).toHaveLength(65);
		expect(bytes[0]).toBe(0x04); // uncompressed P-256 point
	});

	it('accepts padded and unpadded input alike', () => {
		expect(Array.from(urlBase64ToUint8Array('AQID'))).toEqual([1, 2, 3]);
		expect(Array.from(urlBase64ToUint8Array('AQI'))).toEqual([1, 2]);
		expect(Array.from(urlBase64ToUint8Array('AQI='))).toEqual([1, 2]);
		expect(Array.from(urlBase64ToUint8Array('-_8'))).toEqual([251, 255]);
	});
});

describe('toSubscribePayload', () => {
	it('builds the server request from a browser subscription', () => {
		expect(toSubscribePayload(fakeSub() as unknown as PushSubscription, true)).toEqual({
			provider: 'webpush',
			endpoint: 'https://push.example.net/abc',
			keys: { p256dh: 'P256DH', auth: 'AUTH' },
			notify_all_in_muted: true,
		});
	});

	it('refuses a subscription without keys', () => {
		expect(toSubscribePayload(fakeSub({ keys: {} }) as unknown as PushSubscription, false)).toBeNull();
	});
});

describe('enablePush', () => {
	it('asks permission, subscribes with the server key and registers it with the server', async () => {
		const { deps, pushManager, created } = harness();
		expect(await enablePush(KEY_B64, false, deps)).toBe('enabled');
		expect(deps.requestPermission).toHaveBeenCalledTimes(1);
		expect(pushManager.subscribe).toHaveBeenCalledWith({
			userVisibleOnly: true,
			applicationServerKey: urlBase64ToUint8Array(KEY_B64),
		});
		expect(deps.subscribeApi).toHaveBeenCalledWith({
			provider: 'webpush',
			endpoint: created.endpoint,
			keys: { p256dh: 'P256DH', auth: 'AUTH' },
			notify_all_in_muted: false,
		});
		expect(isPushFlagged()).toBe(true);
	});

	it('sends the "@everyone in muted chats" switch along', async () => {
		const { deps } = harness();
		await enablePush(KEY_B64, true, deps);
		expect(deps.subscribeApi).toHaveBeenCalledWith(expect.objectContaining({ notify_all_in_muted: true }));
	});

	it('does not ask again when the permission is already granted', async () => {
		const { deps } = harness({ permission: 'granted' });
		expect(await enablePush(KEY_B64, false, deps)).toBe('enabled');
		expect(deps.requestPermission).not.toHaveBeenCalled();
	});

	it('reports "denied" and subscribes to nothing when the permission is refused', async () => {
		const { deps, pushManager } = harness({ request: 'denied' });
		expect(await enablePush(KEY_B64, false, deps)).toBe('denied');
		expect(pushManager.subscribe).not.toHaveBeenCalled();
		expect(deps.subscribeApi).not.toHaveBeenCalled();
		expect(isPushFlagged()).toBe(false);
	});

	it('reports "denied" when notifications were blocked earlier', async () => {
		const { deps } = harness({ permission: 'denied' });
		expect(await enablePush(KEY_B64, false, deps)).toBe('denied');
		expect(deps.requestPermission).not.toHaveBeenCalled();
	});

	it('reuses an existing subscription made with the same key', async () => {
		const existing = fakeSub();
		const { deps, pushManager } = harness({ permission: 'granted', existing });
		expect(await enablePush(KEY_B64, false, deps)).toBe('enabled');
		expect(pushManager.subscribe).not.toHaveBeenCalled();
		expect(existing.unsubscribe).not.toHaveBeenCalled();
		expect(deps.subscribeApi).toHaveBeenCalledWith(expect.objectContaining({ endpoint: existing.endpoint }));
	});

	it('replaces a subscription made for another server key', async () => {
		const stale = fakeSub({ key: new Uint8Array(65).fill(7) });
		const { deps, pushManager } = harness({ permission: 'granted', existing: stale });
		expect(await enablePush(KEY_B64, false, deps)).toBe('enabled');
		expect(stale.unsubscribe).toHaveBeenCalled();
		expect(pushManager.subscribe).toHaveBeenCalled();
	});

	it('reports "failed" when the server refuses, and does not stay flagged on', async () => {
		const { deps } = harness({ permission: 'granted' });
		(deps.subscribeApi as ReturnType<typeof vi.fn>).mockRejectedValue(new Error('400'));
		expect(await enablePush(KEY_B64, false, deps)).toBe('failed');
		expect(isPushFlagged()).toBe(false);
	});

	it('reports "failed" when the browser cannot subscribe', async () => {
		const { deps, pushManager } = harness({ permission: 'granted' });
		pushManager.subscribe.mockRejectedValue(new Error('AbortError'));
		expect(await enablePush(KEY_B64, false, deps)).toBe('failed');
	});
});

describe('disablePush', () => {
	it('tells the server and forgets the flag, even when the server cannot be reached', async () => {
		localStorage.setItem(PUSH_ENABLED_KEY, '1');
		const { deps } = harness();
		(deps.unsubscribeApi as ReturnType<typeof vi.fn>).mockRejectedValue(new Error('offline'));
		await expect(disablePush(deps)).resolves.toBeUndefined();
		expect(deps.unsubscribeApi).toHaveBeenCalled();
		expect(isPushFlagged()).toBe(false);
	});
});

describe('resyncPush', () => {
	it('re-sends the existing subscription', async () => {
		const existing = fakeSub();
		const { deps } = harness({ permission: 'granted', existing });
		expect(await resyncPush(KEY_B64, true, deps)).toBe(true);
		expect(deps.subscribeApi).toHaveBeenCalledWith(expect.objectContaining({ notify_all_in_muted: true }));
	});

	it('does nothing without the permission or without a subscription', async () => {
		const denied = harness({ permission: 'default' });
		expect(await resyncPush(KEY_B64, false, denied.deps)).toBe(false);
		const none = harness({ permission: 'granted', existing: null });
		expect(await resyncPush(KEY_B64, false, none.deps)).toBe(false);
		expect(none.deps.subscribeApi).not.toHaveBeenCalled();
	});

	it('does not re-register a subscription made for another server key', async () => {
		const stale = fakeSub({ key: new Uint8Array(65).fill(9) });
		const { deps } = harness({ permission: 'granted', existing: stale });
		expect(await resyncPush(KEY_B64, false, deps)).toBe(false);
		expect(deps.subscribeApi).not.toHaveBeenCalled();
	});
});

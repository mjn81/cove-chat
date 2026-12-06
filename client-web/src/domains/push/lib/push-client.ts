import { isWails } from '@/utils/wails';
import {
	apiPushStatus,
	apiPushSubscribe,
	apiPushUnsubscribe,
	type PushSubscribePayload,
	type PushSubscriptionStatus,
} from '../api/push.api';

/**
 * Browser push (Web Push). The server sends a content-free wake-up through the browser vendor's push service; the
 * service worker (`public/cove-sw.js`) shows a generic notification, and clicking it opens the chat in the app. See
 * the header of that file for why the notification cannot show the message text.
 */

/** Where the service worker is served from; its scope is the whole site. */
export const PUSH_WORKER_URL = '/cove-sw.js';

/** localStorage flag: this browser wants push, so the worker is kept registered and the subscription re-synced. */
export const PUSH_ENABLED_KEY = 'cove_push_enabled';

/** What the page needs from the browser and the API. Injectable so the flow can be tested without either. */
export interface PushDeps {
	requestPermission: () => Promise<NotificationPermission>;
	currentPermission: () => NotificationPermission;
	register: () => Promise<ServiceWorkerRegistration>;
	subscribeApi: (body: PushSubscribePayload) => Promise<PushSubscriptionStatus>;
	unsubscribeApi: () => Promise<unknown>;
	statusApi: () => Promise<PushSubscriptionStatus>;
}

export type PushResult = 'enabled' | 'denied' | 'failed';

/** Whether this browser can do Web Push. The desktop app keeps its own native notifications and skips push. */
export function isPushSupported(): boolean {
	if (typeof window === 'undefined' || isWails()) return false;
	return 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;
}

/** Decodes the server's base64url VAPID key to the bytes `pushManager.subscribe` wants. */
export function urlBase64ToUint8Array(b64: string): Uint8Array<ArrayBuffer> {
	const padded = (b64 + '='.repeat((4 - (b64.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/');
	const raw = atob(padded);
	const out = new Uint8Array(new ArrayBuffer(raw.length));
	for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
	return out;
}

/** Whether two key byte strings are equal (a changed VAPID key makes an existing subscription unusable). */
function sameKey(a: ArrayBuffer | null, b: Uint8Array): boolean {
	if (!a) return false;
	const x = new Uint8Array(a);
	return x.length === b.length && x.every((v, i) => v === b[i]);
}

/** Turns a browser subscription into the request body the server expects. */
export function toSubscribePayload(sub: PushSubscription, notifyAllInMuted: boolean): PushSubscribePayload | null {
	const json = sub.toJSON();
	if (!json.endpoint || !json.keys?.p256dh || !json.keys.auth) return null;
	return {
		provider: 'webpush',
		endpoint: json.endpoint,
		keys: { p256dh: json.keys.p256dh, auth: json.keys.auth },
		notify_all_in_muted: notifyAllInMuted,
	};
}

export function browserDeps(): PushDeps {
	return {
		requestPermission: () => Notification.requestPermission(),
		currentPermission: () => Notification.permission,
		register: async () => {
			const reg = await navigator.serviceWorker.register(PUSH_WORKER_URL);
			await navigator.serviceWorker.ready;
			return reg;
		},
		subscribeApi: apiPushSubscribe,
		unsubscribeApi: apiPushUnsubscribe,
		statusApi: apiPushStatus,
	};
}

/** Remembers (or forgets) that this browser wants push. */
function setEnabledFlag(on: boolean) {
	try {
		if (on) localStorage.setItem(PUSH_ENABLED_KEY, '1');
		else localStorage.removeItem(PUSH_ENABLED_KEY);
	} catch {
		// private mode: the flag is only a convenience
	}
}

export function isPushFlagged(): boolean {
	try {
		return localStorage.getItem(PUSH_ENABLED_KEY) === '1';
	} catch {
		return false;
	}
}

/**
 * Turns push on for this browser: asks for the notification permission, registers the worker, subscribes with the
 * server's VAPID key and tells the server where to send wake-ups.
 *
 * @param vapidKey - `push.vapid_public_key` from `/api/server-info`.
 * @param notifyAllInMuted - the device's "@everyone in muted chats" switch, sent along.
 */
export async function enablePush(
	vapidKey: string,
	notifyAllInMuted: boolean,
	deps: PushDeps = browserDeps(),
): Promise<PushResult> {
	try {
		let permission = deps.currentPermission();
		if (permission === 'default') permission = await deps.requestPermission();
		if (permission !== 'granted') return 'denied';

		const reg = await deps.register();
		const key = urlBase64ToUint8Array(vapidKey);
		let sub = await reg.pushManager.getSubscription();
		// A subscription made for another server key can never receive from this server: replace it.
		if (sub && !sameKey(sub.options.applicationServerKey, key)) {
			await sub.unsubscribe();
			sub = null;
		}
		sub ??= await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
		const body = toSubscribePayload(sub, notifyAllInMuted);
		if (!body) return 'failed';
		await deps.subscribeApi(body);
		setEnabledFlag(true);
		return 'enabled';
	} catch {
		return 'failed';
	}
}

/** Turns push off: the server forgets this session's subscription and the browser drops its own. Never throws. */
export async function disablePush(deps: PushDeps = browserDeps()): Promise<void> {
	setEnabledFlag(false);
	await deps.unsubscribeApi().catch(() => {});
	await dropLocalSubscription();
}

/** Drops the browser's own subscription, without telling the server (used when the session is already gone). */
export async function dropLocalSubscription(): Promise<void> {
	setEnabledFlag(false);
	if (!isPushSupported()) return;
	try {
		const reg = await navigator.serviceWorker.getRegistration(PUSH_WORKER_URL);
		const sub = await reg?.pushManager.getSubscription();
		await sub?.unsubscribe();
	} catch {
		// nothing to drop
	}
}

/**
 * Re-sends the existing subscription to the server (idempotent). Called at start-up and when a setting that rides
 * on the subscription changes, so a rotated browser subscription or a new session is registered again.
 * Returns whether the server now has a subscription for this session.
 */
export async function resyncPush(
	vapidKey: string,
	notifyAllInMuted: boolean,
	deps: PushDeps = browserDeps(),
): Promise<boolean> {
	if (deps.currentPermission() !== 'granted') return false;
	try {
		const reg = await deps.register();
		const sub = await reg.pushManager.getSubscription();
		if (!sub || !sameKey(sub.options.applicationServerKey, urlBase64ToUint8Array(vapidKey))) return false;
		const body = toSubscribePayload(sub, notifyAllInMuted);
		if (!body) return false;
		await deps.subscribeApi(body);
		return true;
	} catch {
		return false;
	}
}

/** Whether this browser holds a push subscription and the server knows it. */
export async function currentPushState(deps: PushDeps = browserDeps()): Promise<boolean> {
	if (!isPushSupported() || deps.currentPermission() !== 'granted') return false;
	try {
		const reg = await navigator.serviceWorker.getRegistration(PUSH_WORKER_URL);
		if (!(await reg?.pushManager.getSubscription())) return false;
		return (await deps.statusApi()).subscribed;
	} catch {
		return false;
	}
}

/** The wording the worker uses for its generic notification, in the current language. */
export interface PushStrings {
	title: string;
	body: string;
	/** Contains the literal `{n}`, which the worker replaces with the number of new messages. */
	bodyMany: string;
}

/** Hands the localized wording to the service worker, which keeps it for when the page is closed. */
export async function syncPushStrings(strings: PushStrings): Promise<void> {
	if (!isPushSupported()) return;
	try {
		const reg = await navigator.serviceWorker.getRegistration(PUSH_WORKER_URL);
		const worker = reg?.active ?? reg?.waiting ?? reg?.installing;
		worker?.postMessage({ type: 'cove-push-strings', strings });
	} catch {
		// the worker falls back to English
	}
}

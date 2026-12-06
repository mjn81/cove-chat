/*
 * Cove service worker. Its only job is push notifications; it caches nothing and intercepts no requests, so it
 * cannot interfere with the app, the Vite build or the SharedWorker that owns the WebSocket.
 *
 * What a push contains: {"type":"message","channel_id":"...","message_id":"...","unread":N}, encrypted for this
 * browser by the server (RFC 8291). Never message text, never a sender, never a chat name.
 *
 * Why the notification is generic ("New message"): chat keys exist only in the memory of the open app (the server
 * sends them over the WebSocket after sign-in; they are never written to storage), so this worker has nothing to
 * decrypt with. Showing the real text would need either keys at rest, which would weaken the encryption model, or
 * readable text in the push, which would hand it to the push service. The notification therefore only says that
 * something new arrived; clicking it opens the chat in the app, which then loads and decrypts as usual.
 *
 * The page keeps the localized wording in the Cache API (see cove-push-strings); this file stays plain JavaScript
 * with no build step so the browser can load it from the site root with the widest possible scope.
 */
(function (scope) {
	'use strict';

	var STRINGS_CACHE = 'cove-push-strings';
	var STRINGS_URL = '/cove-push-strings.json';
	var DEFAULT_STRINGS = {
		title: 'New message',
		body: 'Open Cove to read it.',
		bodyMany: '{n} new messages. Open Cove to read them.',
	};
	// Channel ids are server-generated; anything else is ignored rather than put into a URL.
	var CHANNEL_ID = /^[A-Za-z0-9_-]{1,128}$/;

	/** Reads the localized strings the page stored, falling back to English. */
	function loadStrings() {
		if (!scope.caches) return Promise.resolve(DEFAULT_STRINGS);
		return scope.caches
			.open(STRINGS_CACHE)
			.then(function (cache) {
				return cache.match(STRINGS_URL);
			})
			.then(function (res) {
				return res ? res.json() : null;
			})
			.then(function (stored) {
				var out = {};
				for (var k in DEFAULT_STRINGS) {
					out[k] = stored && typeof stored[k] === 'string' && stored[k] ? stored[k] : DEFAULT_STRINGS[k];
				}
				return out;
			})
			.catch(function () {
				return DEFAULT_STRINGS;
			});
	}

	/** Stores the localized strings sent by the page. */
	function saveStrings(strings) {
		if (!scope.caches) return Promise.resolve();
		var clean = {};
		for (var k in DEFAULT_STRINGS) {
			if (typeof strings[k] === 'string') clean[k] = strings[k].slice(0, 200);
		}
		return scope.caches.open(STRINGS_CACHE).then(function (cache) {
			return cache.put(
				STRINGS_URL,
				new Response(JSON.stringify(clean), { headers: { 'Content-Type': 'application/json' } }),
			);
		});
	}

	/** Parses a push into {channelId, messageId, unread}; anything unexpected becomes an empty wake-up. */
	function parsePush(event) {
		var data = null;
		try {
			data = event.data ? event.data.json() : null;
		} catch (e) {
			data = null;
		}
		var out = { channelId: '', messageId: '', unread: 1 };
		if (data && data.type === 'message' && typeof data.channel_id === 'string' && CHANNEL_ID.test(data.channel_id)) {
			out.channelId = data.channel_id;
			if (typeof data.message_id === 'string' && CHANNEL_ID.test(data.message_id)) out.messageId = data.message_id;
			if (typeof data.unread === 'number' && data.unread > 1 && data.unread < 1000) out.unread = Math.floor(data.unread);
		}
		return out;
	}

	function windowClients() {
		return scope.clients.matchAll({ type: 'window', includeUncontrolled: true });
	}

	function handlePush(event) {
		var wake = parsePush(event);
		return windowClients().then(function (list) {
			// A window the person is looking at needs no notification: the app is connected and shows the message.
			var focused = list.some(function (c) {
				return c.visibilityState === 'visible' && c.focused;
			});
			list.forEach(function (c) {
				c.postMessage({ type: 'cove-push-wake', channel_id: wake.channelId, message_id: wake.messageId });
			});
			if (focused) return undefined;
			return loadStrings().then(function (s) {
				var body = wake.unread > 1 ? s.bodyMany.replace('{n}', String(wake.unread)) : s.body;
				return scope.registration.showNotification(s.title, {
					body: body,
					// One notification per chat: a newer wake-up replaces the older one instead of stacking.
					tag: wake.channelId ? 'cove-chat-' + wake.channelId : 'cove-message',
					renotify: true,
					data: { channel_id: wake.channelId, message_id: wake.messageId },
				});
			});
		});
	}

	function handleClick(event) {
		var data = (event.notification && event.notification.data) || {};
		var channelId = typeof data.channel_id === 'string' && CHANNEL_ID.test(data.channel_id) ? data.channel_id : '';
		event.notification.close();
		return windowClients().then(function (list) {
			var target = list.length > 0 ? list[0] : null;
			if (target) {
				if (channelId) target.postMessage({ type: 'cove-open-chat', channel_id: channelId });
				return target.focus ? target.focus() : undefined;
			}
			var url = scope.registration.scope + (channelId ? '?chat=' + encodeURIComponent(channelId) : '');
			return scope.clients.openWindow(url);
		});
	}

	function handleMessage(event) {
		var msg = event.data;
		if (msg && msg.type === 'cove-push-strings' && msg.strings && typeof msg.strings === 'object') {
			event.waitUntil(saveStrings(msg.strings));
		}
	}

	scope.addEventListener('install', function () {
		scope.skipWaiting();
	});
	scope.addEventListener('activate', function (event) {
		event.waitUntil(scope.clients.claim());
	});
	scope.addEventListener('push', function (event) {
		event.waitUntil(handlePush(event));
	});
	scope.addEventListener('notificationclick', function (event) {
		event.waitUntil(handleClick(event));
	});
	scope.addEventListener('message', handleMessage);
	// The browser rotated or dropped the subscription: tell open windows so the app re-registers the new one (the
	// worker has no session of its own to do it with).
	scope.addEventListener('pushsubscriptionchange', function (event) {
		event.waitUntil(
			windowClients().then(function (list) {
				list.forEach(function (c) {
					c.postMessage({ type: 'cove-push-resubscribe' });
				});
			}),
		);
	});
})(self);

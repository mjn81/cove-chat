import { useEffect } from 'react';
import { useTranslation } from 'react-i18next';

import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { useAppStore } from '@/store/store';
import {
	isPushFlagged,
	isPushSupported,
	resyncPush,
	syncPushStrings,
} from '../lib/push-client';
import { chatFromSearch, openChatWhenAvailable, parseWorkerMessage } from '../lib/push-messages';

/**
 * Keeps browser push healthy for the signed-in app: re-registers the subscription at start-up and when the
 * "@everyone in muted chats" switch changes, hands the service worker the wording for the current language, and
 * opens the chat a notification click asked for (either through the address, when the click started the app, or by
 * message from the worker, when the app was already open).
 */
export function usePushSync(): void {
	const { t, i18n } = useTranslation();
	const { data: serverInfo } = useGetServerInfo();
	const notifyAll = useAppStore((s) => s.notifyEveryoneInMuted);
	const vapidKey = serverInfo?.push?.vapid_public_key;

	// Wording for the notification, in the current language.
	useEffect(() => {
		if (!isPushSupported() || !isPushFlagged()) return;
		void syncPushStrings({
			title: t('settings.push_title'),
			body: t('settings.push_body'),
			bodyMany: t('settings.push_body_many', { n: '{n}' }),
		});
	}, [t, i18n.language]);

	// Re-register the subscription: idempotent, and it also repairs one the browser rotated.
	useEffect(() => {
		if (!vapidKey || !isPushSupported() || !isPushFlagged()) return;
		void resyncPush(vapidKey, notifyAll);
	}, [vapidKey, notifyAll]);

	// A click that started the app: ?chat=<id>.
	useEffect(() => {
		const id = chatFromSearch(window.location.search);
		if (!id) return;
		const url = new URL(window.location.href);
		url.searchParams.delete('chat');
		window.history.replaceState({}, '', url.pathname + url.search + url.hash);
		return openChatWhenAvailable(id);
	}, []);

	// Messages from the worker while the app is open.
	useEffect(() => {
		if (!isPushSupported()) return;
		const onMessage = (event: MessageEvent) => {
			const msg = parseWorkerMessage(event.data);
			if (!msg) return;
			if (msg.type === 'cove-open-chat') openChatWhenAvailable(msg.channel_id);
			else if (msg.type === 'cove-push-resubscribe' && vapidKey) void resyncPush(vapidKey, notifyAll);
		};
		navigator.serviceWorker.addEventListener('message', onMessage);
		return () => navigator.serviceWorker.removeEventListener('message', onMessage);
	}, [vapidKey, notifyAll]);
}

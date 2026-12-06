import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';

import { useGetServerInfo } from '@/domains/auth/api/use-get-server-info';
import { useAppStore } from '@/store/store';
import {
	currentPushState,
	disablePush,
	enablePush,
	isPushSupported,
	syncPushStrings,
} from '../lib/push-client';

/** State and action for the "Push notifications" switch in Settings > Notifications. */
export function usePushToggle() {
	const { t } = useTranslation();
	const { data: serverInfo } = useGetServerInfo();
	const notifyAll = useAppStore((s) => s.notifyEveryoneInMuted);
	const vapidKey = serverInfo?.push?.vapid_public_key;
	/** Shown only where it can work: a supporting browser (not the desktop app) and a server with push on. */
	const available = Boolean(vapidKey) && isPushSupported();

	const [enabled, setEnabled] = useState(false);
	const [busy, setBusy] = useState(false);

	useEffect(() => {
		if (!available) return;
		let cancelled = false;
		void currentPushState().then((on) => {
			if (!cancelled) setEnabled(on);
		});
		return () => {
			cancelled = true;
		};
	}, [available]);

	const toggle = useCallback(
		async (next: boolean) => {
			if (!vapidKey || busy) return;
			setBusy(true);
			try {
				if (!next) {
					await disablePush();
					setEnabled(false);
					return;
				}
				const result = await enablePush(vapidKey, notifyAll);
				if (result === 'enabled') {
					setEnabled(true);
					await syncPushStrings({
						title: t('settings.push_title'),
						body: t('settings.push_body'),
						bodyMany: t('settings.push_body_many', { n: '{n}' }),
					});
				} else {
					setEnabled(false);
					toast.error(t(result === 'denied' ? 'settings.notifications_push_denied' : 'settings.notifications_push_failed'));
				}
			} finally {
				setBusy(false);
			}
		},
		[vapidKey, busy, notifyAll, t],
	);

	return { available, enabled, busy, toggle };
}

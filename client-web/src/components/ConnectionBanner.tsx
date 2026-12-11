import { IconLoader, IconWifiOff } from '@cove-suite/icons';
import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useAppStore } from '@/store/store';
import { useEverConnected } from '@/hooks/use-ever-connected';

// Avoids a flash of the banner on the very first connect (wsState starts as
// 'disconnected' before the initial handshake completes) — only shows once
// we've actually been connected before and then dropped. Even then it waits a
// second: the socket now reconnects within a fraction of one, and a warning that
// flashes and is gone helps nobody.
const SHOW_AFTER_MS = 1000;

export function ConnectionBanner() {
	const { t } = useTranslation();
	const wsState = useAppStore((state) => state.wsState);
	const everConnected = useEverConnected();
	const up = wsState === 'connected';
	const [waited, setWaited] = useState(false);

	useEffect(() => {
		if (up) return;
		const timer = setTimeout(() => setWaited(true), SHOW_AFTER_MS);
		return () => {
			clearTimeout(timer);
			setWaited(false);
		};
	}, [up]);

	if (!everConnected || up || !waited) return null;

	return (
		<div className="shrink-0 z-50 flex items-center justify-center gap-2 py-1.5 text-xs font-medium text-warning-foreground bg-warning/95 shadow animate-in fade-in slide-in-from-top-2 duration-200">
			{wsState === 'connecting' ? (
				<>
					<IconLoader size={13} className="animate-spin" />
					<span>{t('connection.reconnecting')}</span>
				</>
			) : (
				<>
					<IconWifiOff size={13} />
					<span>{t('connection.lost')}</span>
				</>
			)}
		</div>
	);
}

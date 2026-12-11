import { IconLoader, IconWifiOff } from '@cove-suite/icons';
import { useTranslation } from 'react-i18next';
import { useAppStore } from '@/store/store';
import { useEverConnected } from '@/hooks/use-ever-connected';

// Avoids a flash of the banner on the very first connect (wsState starts as
// 'disconnected' before the initial handshake completes) — only shows once
// we've actually been connected before and then dropped.
export function ConnectionBanner() {
	const { t } = useTranslation();
	const wsState = useAppStore((state) => state.wsState);
	const everConnected = useEverConnected();

	if (!everConnected || wsState === 'connected') return null;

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

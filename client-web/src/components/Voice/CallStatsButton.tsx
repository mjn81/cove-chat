import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { IconInfo } from '@cove-suite/icons';
import { Popover, PopoverContent, PopoverTrigger } from '@cove-suite/ui';
import { isUdpCall, udpCallStats } from '@/rtc/call-manager';
import type { UdpCallStats } from '@/rtc/udp-bridge';
import { formatKBps, formatRtt, lossPercent } from './call-stats';

/** How often the open panel asks the desktop app for fresh numbers. */
export const STATS_REFRESH_MS = 1000;

/** The rows of the panel, as plain label/value pairs so they can be tested without the popover. */
export const StatsTable: React.FC<{ stats: UdpCallStats | null }> = ({ stats }) => {
	const { t } = useTranslation();
	if (!stats) return <p className="text-xs text-muted-foreground">{t('call.stats.waiting')}</p>;
	const rtt = formatRtt(stats.rttMillis);
	const rows: Array<[string, string]> = [
		[t('call.stats.cipher'), stats.cipher],
		[t('call.stats.epoch'), String(stats.epoch)],
		[t('call.stats.ratchets'), String(stats.ratchets)],
		[t('call.stats.sent'), String(stats.packetsSent)],
		[t('call.stats.received'), String(stats.packetsReceived)],
		[t('call.stats.lost'), `${stats.packetsLost} (${lossPercent(stats)}%)`],
		[t('call.stats.nacks'), String(stats.nacksSent)],
		[t('call.stats.recovered'), String(stats.packetsRecovered)],
		[t('call.stats.up'), t('call.stats.rate', { value: formatKBps(stats.bytesPerSecUp) })],
		[t('call.stats.down'), t('call.stats.rate', { value: formatKBps(stats.bytesPerSecDown) })],
		[t('call.stats.rtt'), rtt === null ? '–' : t('call.stats.ms', { value: rtt })],
	];
	return (
		<dl className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 text-xs">
			{rows.map(([label, value]) => (
				<React.Fragment key={label}>
					<dt className="text-muted-foreground">{label}</dt>
					<dd className="text-end font-mono tabular-nums text-foreground" dir="ltr">
						{value}
					</dd>
				</React.Fragment>
			))}
		</dl>
	);
};

/**
 * An info button for the call dock that opens the call statistics, refreshed every second while open. It renders
 * nothing unless the running call uses the encrypted UDP media path in the desktop app (the only transport with these
 * numbers).
 */
export const CallStatsButton: React.FC<{ className: string }> = ({ className }) => {
	const { t } = useTranslation();
	const [open, setOpen] = useState(false);
	const [stats, setStats] = useState<UdpCallStats | null>(null);
	const udp = isUdpCall();

	useEffect(() => {
		if (!open || !udp) return;
		let alive = true;
		const tick = async () => {
			const s = await udpCallStats();
			if (alive) setStats(s);
		};
		void tick();
		const id = setInterval(() => void tick(), STATS_REFRESH_MS);
		return () => {
			alive = false;
			clearInterval(id);
		};
	}, [open, udp]);

	if (!udp) return null;
	return (
		<Popover open={open} onOpenChange={setOpen}>
			<PopoverTrigger asChild>
				<button type="button" className={className} title={t('call.stats.title')} aria-label={t('call.stats.title')}>
					<IconInfo size={18} />
				</button>
			</PopoverTrigger>
			<PopoverContent side="top" align="center" sideOffset={10} className="w-72 p-3">
				<div className="mb-2 text-xs font-semibold text-foreground">{t('call.stats.title')}</div>
				<StatsTable stats={stats} />
			</PopoverContent>
		</Popover>
	);
};

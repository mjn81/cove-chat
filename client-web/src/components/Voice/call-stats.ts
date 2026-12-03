import type { UdpCallStats } from '@/rtc/udp-bridge';

/** Bytes per second as kilobytes per second with one decimal, e.g. 1536 -> "1.5". */
export function formatKBps(bytesPerSec: number): string {
	if (!Number.isFinite(bytesPerSec) || bytesPerSec <= 0) return '0.0';
	return (bytesPerSec / 1024).toFixed(1);
}

/** Round trip time in whole milliseconds, or null while no HELLO_ACK has answered yet. */
export function formatRtt(rttMillis: number): string | null {
	if (!Number.isFinite(rttMillis) || rttMillis <= 0) return null;
	return String(Math.max(1, Math.round(rttMillis)));
}

/** Share of packets the server sent that never arrived, as a percentage with one decimal ("0.0" when none arrived). */
export function lossPercent(s: Pick<UdpCallStats, 'packetsLost' | 'packetsReceived'>): string {
	const total = s.packetsLost + s.packetsReceived;
	if (total <= 0) return '0.0';
	return ((s.packetsLost / total) * 100).toFixed(1);
}

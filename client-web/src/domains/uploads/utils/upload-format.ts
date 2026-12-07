/** Binary units, the way file managers show sizes. */
const UNITS = ['B', 'KB', 'MB', 'GB', 'TB'] as const;

/** One decimal for MB and up (`8.4 MB`), whole numbers below (`820 KB`). */
function scaled(bytes: number, unitIndex: number): string {
	const value = bytes / 1024 ** unitIndex;
	return unitIndex >= 2 ? value.toFixed(1) : String(Math.round(value));
}

/** Largest unit that keeps the number at 1 or above. */
function unitFor(bytes: number): number {
	let i = 0;
	let v = Math.max(0, bytes);
	while (v >= 1024 && i < UNITS.length - 1) {
		v /= 1024;
		i += 1;
	}
	return i;
}

/**
 * A size for display.
 *
 * @param bytes - Size in bytes.
 * @returns for example `8.4 MB`, `820 KB`, `0 B`.
 */
export function formatBytes(bytes: number): string {
	if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
	const i = unitFor(bytes);
	return `${scaled(bytes, i)} ${UNITS[i]}`;
}

/**
 * "1.6 of 8.4 MB": both numbers use the unit of the total so they can be compared at a glance.
 *
 * @param loaded - Bytes sent so far.
 * @param total - Total bytes.
 * @returns the `loaded` and `total` numbers and the shared unit, so the caller can place the words around them.
 */
export function formatLoadedOfTotal(loaded: number, total: number): { loaded: string; total: string; unit: string } {
	const i = unitFor(total);
	const clamped = Math.min(Math.max(0, loaded), Math.max(0, total));
	return { loaded: scaled(clamped, i), total: scaled(total, i), unit: UNITS[i] };
}

/** A transfer speed, e.g. `2.4 MB/s`. */
export function formatSpeed(bytesPerSecond: number): string {
	return `${formatBytes(bytesPerSecond)}/s`;
}

/** Time left as a unit and a whole number, so the caller can translate the unit. */
export type EtaParts = { unit: 's' | 'min' | 'h'; value: number };

/**
 * Time left, rounded up so it never says "0 s left" while still sending.
 *
 * @param seconds - Estimated seconds remaining.
 */
export function formatEta(seconds: number): EtaParts {
	const s = Math.max(1, Math.ceil(Number.isFinite(seconds) ? seconds : 1));
	if (s < 60) return { unit: 's', value: s };
	if (s < 3600) return { unit: 'min', value: Math.ceil(s / 60) };
	return { unit: 'h', value: Math.ceil(s / 3600) };
}

/**
 * Shortens a long file name in the middle and keeps the extension, so `report-final-v2-signed.pdf` stays recognisable.
 *
 * @param name - File name.
 * @param max - Most characters to keep (at least 8).
 */
export function middleEllipsis(name: string, max: number): string {
	const chars = [...name];
	if (chars.length <= Math.max(8, max)) return name;
	const limit = Math.max(8, max);
	const dot = name.lastIndexOf('.');
	const ext = dot > 0 && name.length - dot <= 6 ? [...name.slice(dot)] : [];
	const tail = ext.length + Math.min(3, Math.max(0, limit - ext.length - 4));
	const head = limit - tail - 1;
	const whole = chars;
	return `${whole.slice(0, head).join('')}…${whole.slice(whole.length - tail).join('')}`;
}

/** Bytes sent for a 0-100 progress value. */
export function loadedBytes(percent: number, total: number): number {
	return Math.round((Math.min(100, Math.max(0, percent)) / 100) * total);
}

/** Seconds as `m:ss` (or `h:mm:ss`), for audio and video lengths. */
export function formatDuration(seconds: number): string {
	if (!Number.isFinite(seconds) || seconds < 0) return '0:00';
	const total = Math.floor(seconds);
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	const s = String(total % 60).padStart(2, '0');
	return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

/** Tracks transfer speed from progress samples, smoothed so the number does not jump about. */
export interface SpeedTracker {
	/** Adds a sample and returns the smoothed speed in bytes per second (0 until two samples exist). */
	push(loaded: number, nowMs: number): number;
	reset(): void;
}

/**
 * @param smoothing - Weight of the newest sample, between 0 and 1.
 */
export function createSpeedTracker(smoothing = 0.3): SpeedTracker {
	let last: { loaded: number; at: number } | null = null;
	let speed = 0;
	return {
		push(loaded, nowMs) {
			if (last && nowMs > last.at && loaded >= last.loaded) {
				const instant = ((loaded - last.loaded) * 1000) / (nowMs - last.at);
				speed = speed === 0 ? instant : speed + (instant - speed) * smoothing;
			}
			if (!last || nowMs > last.at) last = { loaded, at: nowMs };
			return speed;
		},
		reset() {
			last = null;
			speed = 0;
		},
	};
}

/** Seconds left at the given speed, or null when it cannot be told yet. */
export function etaSeconds(total: number, loaded: number, bytesPerSecond: number): number | null {
	if (bytesPerSecond <= 0 || loaded >= total) return null;
	return (total - loaded) / bytesPerSecond;
}

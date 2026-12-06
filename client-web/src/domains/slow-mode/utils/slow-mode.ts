import type { Channel } from '@/types/api';

/** The intervals a channel owner or admin can pick, in seconds (0 = off); the server accepts exactly these. */
export const SLOW_MODE_OPTIONS = [0, 10, 30, 60, 300, 900, 3600] as const;

/** Admins and owners are never held back. */
const ADMIN_ROLE = 10;

export function isSlowModeExempt(role: number | undefined): boolean {
	return (role ?? 0) >= ADMIN_ROLE;
}

/** Slow mode is on in the chat (whoever it applies to). */
export function slowModeOn(channel: Pick<Channel, 'slow_mode_seconds'> | null | undefined): boolean {
	return (channel?.slow_mode_seconds ?? 0) > 0;
}

/** Slow mode holds this person back: it is on and they are a plain member. */
export function slowModeApplies(channel: Pick<Channel, 'slow_mode_seconds' | 'user_role'> | null | undefined): boolean {
	return slowModeOn(channel) && !isSlowModeExempt(channel?.user_role);
}

/** Translation key of an option in the channel settings ("Off", "10 seconds"...). */
export function optionLabelKey(sec: number): string {
	return `slowMode.intervals.s${sec}`;
}

/** Translation key of the short interval in the composer hint ("30s"). */
export function shortLabelKey(sec: number): string {
	return `slowMode.short.s${sec}`;
}

/** A countdown as shown on the send button and in toasts: `12`s become "0:12", a minute and more "1:05", an hour "1:00:00". */
export function formatCountdown(seconds: number): string {
	const s = Math.max(0, Math.ceil(seconds));
	const h = Math.floor(s / 3600);
	const m = Math.floor((s % 3600) / 60);
	const sec = s % 60;
	const two = (n: number) => String(n).padStart(2, '0');
	return h > 0 ? `${h}:${two(m)}:${two(sec)}` : `${m}:${two(sec)}`;
}

/** Seconds left until `deadline` (a performance.now() value), 0 when it has passed or there is none. */
export function secondsLeft(deadline: number | undefined, now: number): number {
	if (!deadline || deadline <= now) return 0;
	return Math.ceil((deadline - now) / 1000);
}

/** The deadline after the server refused a message: `retry_after_ms` from the event, never less than a moment. */
export function deadlineAfterRefusal(now: number, retryAfterMs: unknown): number {
	const ms = typeof retryAfterMs === 'number' && retryAfterMs > 0 ? retryAfterMs : 1000;
	return now + ms;
}

/**
 * The deadline after one of the user's own messages arrived in the chat (from any of their devices): one interval
 * later, only for people slow mode applies to. Undefined when nothing changes.
 */
export function deadlineAfterOwnMessage(now: number, channel: Pick<Channel, 'slow_mode_seconds' | 'user_role'> | undefined): number | undefined {
	if (!channel || !slowModeApplies(channel)) return undefined;
	return now + (channel.slow_mode_seconds ?? 0) * 1000;
}

/** The deadline after the channel was loaded: the server says how long is left (relative, so clock differences do not matter). */
export function deadlineAfterLoad(current: number | undefined, now: number, retryMs: number | undefined): number | undefined {
	if (!retryMs || retryMs <= 0) return current;
	const next = now + retryMs;
	return current && current > next ? current : next;
}

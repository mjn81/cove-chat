import type { TFunction } from 'i18next';

/** Wraps a name in first-strong isolates so a name in another script cannot reorder the sentence around it (RTL-safe). */
export const isolate = (s: string) => `⁨${s}⁩`;

export function whenLabel(at: number): string {
	return new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

/** "today at 14:32" or "Dec 3, 2026 at 14:32": when somebody read a message, as shown in the message menu. */
export function whenShort(at: number, t: TFunction): string {
	const d = new Date(at);
	const time = d.toLocaleTimeString(undefined, { timeStyle: 'short' });
	if (d.toDateString() === new Date().toDateString()) return t('seen.when_today', { time });
	return t('seen.when_date', { date: d.toLocaleDateString(undefined, { dateStyle: 'medium' }), time });
}

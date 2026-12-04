import type { ConfigValue } from '../types/admin.types';

/** Splits typed text into lower-cased domain names; the server validates each one. */
export function parseDomains(text: string): string[] {
	return text
		.split(/[\s,;،]+/)
		.map((d) => d.trim().toLowerCase())
		.filter(Boolean);
}

/** Whether two setting values are the same, lists included. */
export function sameValue(a: ConfigValue, b: ConfigValue): boolean {
	if (Array.isArray(a) && Array.isArray(b)) return a.length === b.length && a.every((v, i) => v === b[i]);
	return a === b;
}

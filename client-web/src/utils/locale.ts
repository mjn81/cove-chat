import i18n from '@/i18n';

/*
 * Formatting that has to follow the app language rather than the browser's. Only Turkish is listed: the other languages
 * keep the browser's formats (Persian and Arabic would otherwise switch calendar and digits).
 */
const FORMAT_LOCALES: Record<string, string> = { tr: 'tr-TR' };

/** The locale to pass to `toLocale*String` and `Intl`; `undefined` keeps the browser default. */
export function formatLocale(): string | undefined {
	return FORMAT_LOCALES[i18n.language?.split('-')[0] ?? ''];
}

/** Upper-cases by the rules of the app language: in Turkish "i" becomes "İ". */
export function upperForUi(text: string): string {
	return text.toLocaleUpperCase(i18n.language || 'en');
}

/** A whole percentage the way the app language writes it: "50%", or "%50" in Turkish. */
export function formatPercent(value: number): string {
	return formatLocale() === 'tr-TR' ? `%${value}` : `${value}%`;
}

/** Keeps a left-to-right token (a domain, a version, a number) in reading order inside right-to-left text. */
export function ltrIsolate(text: string): string {
	return `\u2066${text}\u2069`;
}

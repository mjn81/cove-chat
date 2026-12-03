/**
 * Lower-cases text for matching what a user typed. The Turkish dotted and dotless i (İ, I, ı, i) all become `i`, so
 * "istanbul" finds "İstanbul" and "ışık" finds "IŞIK" whatever the app language is.
 */
export function foldForSearch(text: string): string {
	return text.replace(/[İı]/g, 'i').toLowerCase();
}

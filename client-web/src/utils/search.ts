/**
 * Normalises text for matching what a user typed. The Turkish dotted and dotless i (İ, I, ı, i) all become `i`, the
 * text is lower-cased, decomposed (NFD), stripped of combining marks and recomposed (NFC). So "cagri" finds "Çağrı",
 * "елка" finds "ёлка" and an Arabic word with harakat is found without them. Persian letters are left unchanged.
 */
export function foldForSearch(text: string): string {
	return text
		.replace(/[İı]/g, 'i')
		.toLowerCase()
		.normalize('NFD')
		.replace(/\p{M}/gu, '')
		.normalize('NFC');
}

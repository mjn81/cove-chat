/**
 * Direction of a piece of user text, found the way dir="auto" finds it: the first strong character decides.
 * Message text, previews and names follow their own content, not the UI language, so an English message in an
 * Arabic UI reads left to right while the bubble itself stays on the UI's side.
 *
 * URLs, @usernames and code spans are skipped when looking for the first strong character: they are always
 * left to right and must not decide the direction of the sentence around them.
 */

/** Code point ranges of right-to-left scripts: Hebrew, Arabic (and supplements, presentation forms), Syriac, Thaana, NKo, and the RTL planes. */
const RTL_RANGES: ReadonlyArray<readonly [number, number]> = [
	[0x0590, 0x08ff],
	[0xfb1d, 0xfdff],
	[0xfe70, 0xfefe],
	[0x10800, 0x10fff],
	[0x1e800, 0x1efff],
];

const LETTER = /\p{L}/u;
const LTR_TOKENS = /(https?:\/\/\S+|www\.\S+|@[\w.-]+|`[^`]*`)/gu;

export type TextDirection = 'rtl' | 'ltr';

function isRtlCodePoint(cp: number): boolean {
	return RTL_RANGES.some(([lo, hi]) => cp >= lo && cp <= hi);
}

/** The direction of the first strong letter, or null when the text has none (digits, punctuation, emoji only). */
export function firstStrongDirection(text: string): TextDirection | null {
	const stripped = text.replace(LTR_TOKENS, ' ');
	for (const ch of stripped) {
		if (isRtlCodePoint(ch.codePointAt(0) ?? 0)) return 'rtl';
		if (LETTER.test(ch)) return 'ltr';
	}
	return null;
}

/** Value for a dir attribute: the content's own direction, or the fallback for text with no strong letter. */
export function textDirection(text: string | null | undefined, fallback: TextDirection | 'auto' = 'auto'): TextDirection | 'auto' {
	return (text ? firstStrongDirection(text) : null) ?? fallback;
}

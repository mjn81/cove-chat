export type Direction = 'ltr' | 'rtl';

/** The user's layout-direction setting: follow the language, or force one direction. */
export type LayoutDirectionChoice = 'language' | Direction;

// Farsi is deliberately NOT included: per product decision, switching to Farsi only swaps translated text and
// does not flip the layout. A user who wants it can pick "Right to left".
export const RTL_LANGUAGES = new Set(['ar', 'he', 'ur']);

export const LAYOUT_DIRECTION_CHOICES: readonly LayoutDirectionChoice[] = ['language', 'ltr', 'rtl'];

export function isLayoutDirectionChoice(v: unknown): v is LayoutDirectionChoice {
	return v === 'language' || v === 'ltr' || v === 'rtl';
}

/** A language's natural layout direction (what "Match language" gives). */
export function languageDirection(language: string | undefined): Direction {
	return RTL_LANGUAGES.has((language ?? 'en').split('-')[0]) ? 'rtl' : 'ltr';
}

/**
 * The one resolved layout direction every consumer reads: the user's explicit choice, or the language's natural
 * direction. Layout only; message text direction is always decided per content (`dir="auto"`).
 */
export function resolveDirection(choice: LayoutDirectionChoice, language: string | undefined): Direction {
	return choice === 'ltr' || choice === 'rtl' ? choice : languageDirection(language);
}

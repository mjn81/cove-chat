export type Direction = 'ltr' | 'rtl';

/**
 * The user's layout-direction setting. It is the ONLY thing that decides the layout direction: the UI language never
 * flips the layout, it only swaps the translated text.
 */
export type LayoutDirectionChoice = Direction;

export const DEFAULT_LAYOUT_DIRECTION: LayoutDirectionChoice = 'ltr';

export const LAYOUT_DIRECTION_CHOICES: readonly LayoutDirectionChoice[] = ['ltr', 'rtl'];

export function isLayoutDirectionChoice(v: unknown): v is LayoutDirectionChoice {
	return v === 'ltr' || v === 'rtl';
}

/** Languages whose script is written right to left. Text direction only, never the layout (see `languageTextDirection`). */
export const RTL_TEXT_LANGUAGES = new Set(['ar', 'he', 'ur', 'fa']);

/**
 * The direction the UI strings of a language read in. Only used to detect a layout/text mismatch
 * (`html[data-layout-mismatch]`, styles/layout-direction.css) so those strings stay readable; it never picks the layout.
 */
export function languageTextDirection(language: string | undefined): Direction {
	return RTL_TEXT_LANGUAGES.has((language ?? 'en').split('-')[0]) ? 'rtl' : 'ltr';
}

/** The layout direction: the user's setting, nothing else. Anything unrecognised is the default (LTR). */
export function resolveDirection(choice: unknown): Direction {
	return isLayoutDirectionChoice(choice) ? choice : DEFAULT_LAYOUT_DIRECTION;
}

/**
 * The layout direction saved in the persisted app settings, read straight from storage so it can be applied before the
 * first paint (the store is not loaded yet at boot). Any stored version works: an old 'language' choice, or anything
 * missing or unreadable, resolves to LTR.
 */
export function readStoredDirection(storage: Pick<Storage, 'getItem'> | undefined = globalThis.localStorage): Direction {
	try {
		const raw = storage?.getItem('app-settings');
		const parsed = raw ? (JSON.parse(raw) as { state?: { layoutDirection?: unknown } } | null) : null;
		return resolveDirection(parsed?.state?.layoutDirection);
	} catch {
		return DEFAULT_LAYOUT_DIRECTION;
	}
}

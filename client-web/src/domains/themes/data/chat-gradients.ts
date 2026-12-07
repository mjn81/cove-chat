import type { ThemeMode } from '../types/themes.types';

/**
 * The Telegram-style chat wallpaper: a calm, near-solid base, with the multi-colour gradient showing ONLY through the
 * doodle pattern (the pattern shapes are filled by the gradient, the gaps stay the base).
 *
 * The hooks (custom properties, set per theme in `index.css` or inline on `<html>`; `ChatBackgroundPattern` reads them):
 *  - `--chat-background`: the base layer. Any CSS `background` value: a colour, a gradient or an image.
 *  - `--chat-pattern-fill`: what the pattern shapes are filled with. Any CSS `background` value; a theme that leaves it
 *    unset gets the plain foreground tint it always had.
 *  - `--chat-pattern-opacity`: how strongly the filled pattern shows (0 to 1; default 1).
 *
 * This file keeps the colours as data so the contrast tests can check bubbles, borders and pills against the base AND
 * against the strongest pixel the pattern can produce; a test checks that `index.css` uses exactly these values.
 * Colours are `H S% L%` triplets.
 */
export interface ChatWallpaper {
	/** The calm base surface. */
	base: string;
	/** Colour stops of the gradient running (135deg) through the pattern. */
	fill: readonly string[];
	/** Opacity of the filled pattern over the base. */
	opacity: number;
}

export const CHAT_WALLPAPERS: Record<'cove' | 'telegram', Record<ThemeMode, ChatWallpaper>> = {
	cove: {
		// Terracotta, amber and plum through the doodles, on a soft warm paper base.
		light: { base: '36 36% 93%', fill: ['14 58% 56%', '34 80% 55%', '330 34% 56%', '10 56% 52%'], opacity: 0.3 },
		// On the near-black warm charcoal the app already uses.
		dark: { base: '24 16% 6%', fill: ['16 72% 52%', '36 82% 52%', '330 38% 50%', '12 62% 46%'], opacity: 0.2 },
	},
	telegram: {
		// Greens and teals on a pale green base.
		light: { base: '104 30% 88%', fill: ['120 42% 40%', '170 46% 38%', '86 46% 42%', '150 40% 40%'], opacity: 0.32 },
		// Blue to purple on near-black blue.
		dark: { base: '240 22% 8%', fill: ['240 62% 62%', '270 56% 60%', '214 70% 56%', '290 46% 56%'], opacity: 0.24 },
	},
};

/** The CSS `background` of the gradient that fills the pattern. */
export function patternFillCss(w: ChatWallpaper): string {
	const n = w.fill.length;
	return `linear-gradient(135deg, ${w.fill.map((c, i) => `hsl(${c}) ${Math.round((i / (n - 1)) * 100)}%`).join(', ')})`;
}

/** The base surface as the CSS value `--chat-background` holds. */
export function chatBaseCss(w: ChatWallpaper): string {
	return `hsl(${w.base})`;
}

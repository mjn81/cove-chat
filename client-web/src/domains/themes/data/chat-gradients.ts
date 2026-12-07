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
		// Deep terracotta, bright amber, magenta-plum and a teal corner through the doodles ("calm": muted, 40-55% saturation, about 1.3-1.8:1 against the base), on a soft warm paper base.
		light: { base: '36 36% 93%', fill: ['12 52% 50%', '36 55% 50%', '326 40% 52%', '176 40% 42%'], opacity: 0.42 },
		// On the near-black warm charcoal the app already uses.
		dark: { base: '24 16% 6%', fill: ['14 54% 44%', '38 55% 42%', '326 40% 44%', '176 42% 38%'], opacity: 0.34 },
	},
	telegram: {
		// Greens and teals on a pale green base.
		light: { base: '104 30% 88%', fill: ['128 40% 36%', '172 42% 36%', '96 40% 40%', '190 40% 40%'], opacity: 0.42 },
		// Blue to purple on near-black blue.
		dark: { base: '240 22% 8%', fill: ['240 46% 52%', '276 42% 50%', '210 52% 48%', '310 40% 48%'], opacity: 0.32 },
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

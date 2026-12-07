import type { ThemeMode } from '../types/themes.types';
import { contrastRatio, hexToHslTriplet, hslToTriplet, mixHex, tripletToHex, tripletToHsl } from '../utils/color';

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

// ---------------------------------------------------------------------------------------------------------------
// Every other theme (built-in and custom) gets its wallpaper derived from its own palette.

/** Per-theme corrections for a derived wallpaper, where the automatic result looks off. */
export interface WallpaperTuning {
	/** Replaces the hue of the first stop (the others follow it). */
	hue?: number;
	/** Replaces the computed opacity. */
	opacity?: number;
}
export const WALLPAPER_TUNING: Record<string, Partial<Record<ThemeMode, WallpaperTuning>>> = {};

const clampN = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, n));
/** The stroke-vs-base contrast the derived wallpapers aim for ("calm": clearly visible, never harsh). */
export const WALLPAPER_TARGET_CONTRAST = 1.5;

/** The tokens a wallpaper is derived from (`H S% L%` triplets). `card` and `muted-foreground` let it keep the pills readable. */
export interface WallpaperTokens {
	background: string;
	primary: string;
	link: string;
	card?: string;
	'muted-foreground'?: string;
}

/** Lightness steps tried, in order, for the stroke colour of a light and a dark theme. */
const LIGHTNESS: Record<ThemeMode, readonly number[]> = { light: [47, 43, 39, 35, 51, 55], dark: [52, 56, 60, 48, 64, 44] };

/**
 * Derives a calm wallpaper from a theme's palette: the primary hue, its two analogous neighbours and, last and far
 * away in the corner, the complementary hue; saturation 38 to 52%; and a stroke lightness (first of a few tried) and
 * opacity such that the strongest stroke reaches about 1.5:1 against the base (1.2 to 1.8, opacity 0.2 to 0.6) without
 * making the translucent date and unread pills harder to read than they are on the plain base.
 *
 * @param tokens The resolved palette.
 * @param mode The mode the palette was resolved for.
 * @param tuning Optional per-theme corrections.
 */
export function deriveWallpaper(tokens: WallpaperTokens, mode: ThemeMode, tuning?: WallpaperTuning): ChatWallpaper {
	const [ph, ps] = tripletToHsl(tokens.primary);
	// A grey primary has no hue worth following: use the link colour, then a neutral warm hue.
	const [lh, ls] = tripletToHsl(tokens.link);
	const hue = tuning?.hue ?? (ps >= 12 ? ph : ls >= 12 ? lh : 30);
	const sat = clampN(ps >= 12 ? ps * 0.8 : 40, 38, 52);
	const hues = [hue, hue + 34, hue - 34, hue + 180].map((h) => (h + 360) % 360);
	const base = tokens.background;
	const baseHex = tripletToHex(base);
	const pixel = (c: string, alpha: number) => hexToHslTriplet(mixHex(baseHex, tripletToHex(c), alpha));
	const pillText = (px: string) => {
		if (!tokens.card || !tokens['muted-foreground']) return Infinity;
		const pill = hexToHslTriplet(mixHex(tripletToHex(px), tripletToHex(tokens.card), 0.7));
		return contrastRatio(tokens['muted-foreground'], pill);
	};
	const floor = Math.min(4.5, pillText(base)) - 0.25;

	let best: ChatWallpaper | null = null;
	let bestGap = Infinity;
	for (const light of LIGHTNESS[mode]) {
		const fill = hues.map((h) => hslToTriplet(h, sat, light));
		const strongest = (alpha: number) => Math.max(...fill.map((c) => contrastRatio(pixel(c, alpha), base)));
		let opacity = tuning?.opacity;
		if (opacity === undefined) {
			let lo = 0.2;
			let hi = 0.6;
			for (let k = 0; k < 12; k++) {
				const mid = (lo + hi) / 2;
				if (strongest(mid) < WALLPAPER_TARGET_CONTRAST) lo = mid;
				else hi = mid;
			}
			opacity = Math.round(((lo + hi) / 2) * 100) / 100;
		}
		const ratio = strongest(opacity);
		const readable = Math.min(...fill.map((c) => pillText(pixel(c, opacity)))) >= floor;
		const candidate = { base, fill, opacity };
		const gap = Math.abs(ratio - WALLPAPER_TARGET_CONTRAST) + (readable ? 0 : 10);
		if (gap < bestGap) {
			best = candidate;
			bestGap = gap;
		}
		if (ratio >= 1.15 && ratio <= 1.8 && readable) return candidate;
	}
	return best as ChatWallpaper;
}

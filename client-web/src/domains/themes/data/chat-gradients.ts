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
		// Tidewater: three evenly weighted colours (stops 0 / 50 / 100): harbour blue, soft periwinkle, warm sand-coral, through the doodles ("calm": muted, 36-56% saturation, about 1.3-1.8:1 against the base), on the sand paper base.
		light: { base: '39 39% 93%', fill: ['209 48% 42%', '254 34% 60%', '16 55% 60%'], opacity: 0.42 },
		// On the deep navy of the dark palette: the same three, deeper.
		dark: { base: '214 35% 8%', fill: ['211 50% 46%', '254 36% 52%', '14 52% 54%'], opacity: 0.34 },
	},
	telegram: {
		// Green, teal and blue on a pale green base.
		light: { base: '104 30% 88%', fill: ['128 40% 36%', '184 42% 36%', '226 40% 46%'], opacity: 0.42 },
		// Blue, purple and pink on near-black blue.
		dark: { base: '240 22% 8%', fill: ['216 52% 48%', '262 44% 52%', '318 40% 50%'], opacity: 0.32 },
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
/**
 * Paper: the automatic wallpaper is too strong on the cream base. A warm sand hue (35) keeps it with the paper palette,
 * and the lowest opacity the wallpaper tests allow (0.2) pins the strokes at the darkest lightness the solver
 * will use, so they land at about 1.4:1 against the base instead of the 1.75:1 target: a faint texture.
 * (Paper is a light theme, so the dark entry only covers it ever being resolved in dark mode.)
 */
export const WALLPAPER_TUNING: Record<string, Partial<Record<ThemeMode, WallpaperTuning>>> = {
	paper: { light: { hue: 35, opacity: 0.2 }, dark: { hue: 35, opacity: 0.2 } },
};

const clampN = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, n));
/** The stroke-vs-base contrast the derived wallpapers aim for ("calm": clearly visible, never harsh). */
/** Light themes aim higher (as visible as Cove light, 1.75:1); on dark bases 1.5:1 already reads clearly. */
export const WALLPAPER_TARGET_CONTRAST: Record<ThemeMode, number> = { light: 1.75, dark: 1.5 };

/** The tokens a wallpaper is derived from (`H S% L%` triplets). `card` and `muted-foreground` let it keep the pills readable. */
export interface WallpaperTokens {
	background: string;
	primary: string;
	link: string;
	card?: string;
	'muted-foreground'?: string;
}

/** Opacities tried, in order, for the derived pattern. */
const OPACITIES: readonly number[] = [0.4, 0.34, 0.28, 0.46, 0.52];

/**
 * Derives a calm wallpaper from a theme's palette: the primary hue, a neighbour 62 degrees along and, last and far
 * away in the corner, the complementary hue (three evenly weighted stops: 0 / 50 / 100, no hue band covers much more than a third); saturation 38 to 52%; each stop gets the lightness at which it reaches the
 * target contrast against the base (1.75:1 light, 1.5:1 dark; the hues differ in luminance, so they differ in lightness),
 * at the first opacity that leaves the translucent date and unread pills as readable as on the plain base.
 *
 * @param tokens The resolved palette.
 * @param mode The mode the palette was resolved for.
 * @param tuning Optional per-theme corrections.
 */
export function deriveWallpaper(tokens: WallpaperTokens, _mode: ThemeMode, tuning?: WallpaperTuning): ChatWallpaper {
	const [ph, ps] = tripletToHsl(tokens.primary);
	// A grey primary has no hue worth following: use the link colour, then a neutral warm hue.
	const [lh, ls] = tripletToHsl(tokens.link);
	const hue = tuning?.hue ?? (ps >= 12 ? ph : ls >= 12 ? lh : 30);
	const sat = clampN(ps >= 12 ? ps * 0.8 : 40, 38, 52);
	const hues = [hue, hue + 62, hue + 180].map((h) => (h + 360) % 360);
	const base = tokens.background;
	const baseHex = tripletToHex(base);
	const pixel = (c: string, alpha: number) => hexToHslTriplet(mixHex(baseHex, tripletToHex(c), alpha));
	const pillText = (px: string) => {
		if (!tokens.card || !tokens['muted-foreground']) return Infinity;
		const pill = hexToHslTriplet(mixHex(tripletToHex(px), tripletToHex(tokens.card), 0.85));
		return contrastRatio(tokens['muted-foreground'], pill);
	};
	const floor = Math.min(4.5, pillText(base)) - 0.25;

	// The base decides, not the mode: a theme can sit on a dark base in light mode (and the other way round).
	const lightBase = contrastRatio(base, '0 0% 0%') > contrastRatio(base, '0 0% 100%');
	const target = WALLPAPER_TARGET_CONTRAST[lightBase ? 'light' : 'dark'];
	/** The lightness at which a stop of this hue reaches the target contrast against the base at this opacity. */
	const solve = (h: number, alpha: number) => {
		// Lighter strokes show more on a dark base, darker ones on a light base.
		let lo = lightBase ? 20 : 30;
		let hi = lightBase ? 75 : 90;
		for (let k = 0; k < 14; k++) {
			const mid = (lo + hi) / 2;
			const ratio = contrastRatio(pixel(hslToTriplet(h, sat, mid), alpha), base);
			// More contrast than wanted: move toward the base's lightness.
			if (ratio > target === lightBase) lo = mid;
			else hi = mid;
		}
		return hslToTriplet(h, sat, (lo + hi) / 2);
	};

	let best: ChatWallpaper | null = null;
	for (const alpha of tuning?.opacity !== undefined ? [tuning.opacity] : OPACITIES) {
		const fill = hues.map((h) => solve(h, alpha));
		const candidate = { base, fill, opacity: alpha };
		best ??= candidate;
		if (Math.min(...fill.map((c) => pillText(pixel(c, alpha)))) >= floor) return candidate;
	}
	return best as ChatWallpaper;
}

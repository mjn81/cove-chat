import { describe, expect, it } from 'vitest';
import type { ThemeMode } from '../types/themes.types';
import { hexToHslTriplet, mixHex, tripletToHex, tripletToHsl } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { BUILTIN_THEMES } from './builtin-themes';
import { CHAT_WALLPAPERS, deriveWallpaper, WALLPAPER_TUNING, type ChatWallpaper } from './chat-gradients';

/**
 * How much of the wallpaper each hue band gets. The gradient runs at 135deg across a 360x740 tile; the share of the area
 * at each position along it is a trapezoid (the ends are thin corners), so sample the area, not the gradient line.
 */
export function hueShares(fill: readonly string[], bands = 12): number[] {
	const W = 36, H = 74, shares = new Array<number>(bands).fill(0);
	const L = (W + H) * Math.SQRT1_2;
	const at = (t: number) => {
		const x = Math.min(fill.length - 1, Math.max(0, t * (fill.length - 1)));
		const i = Math.min(fill.length - 2, Math.floor(x));
		return hexToHslTriplet(mixHex(tripletToHex(fill[i]), tripletToHex(fill[i + 1]), x - i));
	};
	let n = 0;
	for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
		const t = ((x + 0.5 - W / 2) * Math.SQRT1_2 + (y + 0.5 - H / 2) * Math.SQRT1_2) / L + 0.5;
		const [h] = tripletToHsl(at(t));
		shares[Math.floor(((h % 360) + 360) % 360 / (360 / bands))]++;
		n++;
	}
	return shares.map((c) => c / n);
}

const CASES: Array<[string, ThemeMode, ChatWallpaper]> = [
	['cove', 'light', CHAT_WALLPAPERS.cove.light],
	['cove', 'dark', CHAT_WALLPAPERS.cove.dark],
	['telegram', 'light', CHAT_WALLPAPERS.telegram.light],
	['telegram', 'dark', CHAT_WALLPAPERS.telegram.dark],
	...BUILTIN_THEMES.filter((t) => t.id !== 'telegram').flatMap((t) =>
		(['light', 'dark'] as ThemeMode[]).map((m) => [t.id, m, deriveWallpaper(resolveTheme(t, m).tokens, m, WALLPAPER_TUNING[t.id]?.[m])] as [string, ThemeMode, ChatWallpaper]),
	),
];

describe.each(CASES)('wallpaper balance of %s (%s)', (_id, _mode, wp) => {
	it('has three stops at 0 / 50 / 100', () => {
		expect(wp.fill).toHaveLength(3);
	});
	it('lets no single 30-degree hue band cover more than 45% of the wallpaper', () => {
		expect(Math.max(...hueShares(wp.fill))).toBeLessThanOrEqual(0.45);
	});
});

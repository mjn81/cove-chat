import { describe, expect, it } from 'vitest';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex, tripletToHsl } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import type { ThemeMode } from '../types/themes.types';
import { BUILTIN_THEMES } from './builtin-themes';
import { deriveWallpaper, WALLPAPER_TUNING } from './chat-gradients';

const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));
const CASES = BUILTIN_THEMES.flatMap((t) => (['light', 'dark'] as ThemeMode[]).map((m) => [t.id, m] as const));

describe.each(CASES)('derived wallpaper of %s (%s)', (id, mode) => {
	const theme = BUILTIN_THEMES.find((t) => t.id === id)!;
	const t = resolveTheme(theme, mode).tokens;
	const wp = deriveWallpaper(t, mode, WALLPAPER_TUNING[id]?.[mode]);
	const pixels = [wp.base, ...wp.fill.map((c) => over(c, wp.base, wp.opacity))];

	it('is calm: strokes visible against the base but never harsh, no neon stops', () => {
		for (const stop of wp.fill) {
			const ratio = contrastRatio(over(stop, wp.base, wp.opacity), wp.base);
			expect(ratio).toBeGreaterThanOrEqual(contrastRatio(wp.base, '0 0% 0%') > contrastRatio(wp.base, '0 0% 100%') ? 1.35 : 1.1);
			expect(ratio).toBeLessThanOrEqual(1.9);
			expect(tripletToHsl(stop)[1]).toBeLessThanOrEqual(55);
		}
		expect(wp.opacity).toBeGreaterThanOrEqual(0.2);
		expect(wp.opacity).toBeLessThanOrEqual(0.6);
	});

	it('keeps the date and unread pills readable on every pixel', () => {
		for (const px of pixels) {
			const pill = over(t.card, px, 0.85);
			const onBase = contrastRatio(t['muted-foreground'], over(t.card, wp.base, 0.85));
			// A stroke pixel under a pill costs at most 0.3 of the contrast the pill has on the plain base (and keeps 4.5:1 where it has headroom).
			expect(contrastRatio(t['muted-foreground'], pill)).toBeGreaterThanOrEqual(Math.min(4.5, onBase) - 0.3);
		}
	});

	it('leaves the bubble text contrast untouched (the bubble fill is opaque)', () => {
		expect(contrastRatio(t['message-incoming-foreground'], t['message-incoming'])).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t['message-own-foreground'], t['message-own'])).toBeGreaterThanOrEqual(4.5);
	});
});

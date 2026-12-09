import { describe, expect, it } from 'vitest';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { getBuiltinTheme } from './builtin-themes';
import { deriveWallpaper, WALLPAPER_TARGET_CONTRAST, WALLPAPER_TUNING } from './chat-gradients';

const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));

describe('the Paper wallpaper tuning', () => {
	const paper = getBuiltinTheme('paper')!;

	it.each(['light', 'dark'] as const)('keeps the stops off the bright yellow-green band, near the target contrast (%s)', (mode) => {
		const t = resolveTheme(paper, mode).tokens;
		const wp = deriveWallpaper(t, mode, WALLPAPER_TUNING.paper?.[mode]);
		for (const stop of wp.fill) {
			const h = Number(stop.split(' ')[0]);
			expect(h < 60 || h > 150).toBe(true);
			const ratio = contrastRatio(over(stop, wp.base, wp.opacity), wp.base);
			expect(Math.abs(ratio - WALLPAPER_TARGET_CONTRAST.light)).toBeLessThanOrEqual(0.15);
		}
	});
});

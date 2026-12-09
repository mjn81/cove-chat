import { describe, expect, it } from 'vitest';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { getBuiltinTheme } from './builtin-themes';
import { deriveWallpaper, WALLPAPER_TARGET_CONTRAST, WALLPAPER_TUNING } from './chat-gradients';

const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));

describe('the Paper wallpaper tuning', () => {
	const paper = getBuiltinTheme('paper')!;

	it.each(['light', 'dark'] as const)('is a warm, quiet texture: sand hue, well under the target contrast (%s)', (mode) => {
		const t = resolveTheme(paper, mode).tokens;
		const wp = deriveWallpaper(t, mode, WALLPAPER_TUNING.paper?.[mode]);
		expect(wp.opacity).toBe(0.2);
		expect(Number(wp.fill[0].split(' ')[0])).toBe(35);
		for (const stop of wp.fill) {
			const ratio = contrastRatio(over(stop, wp.base, wp.opacity), wp.base);
			expect(ratio).toBeLessThanOrEqual(1.5);
			expect(ratio).toBeLessThan(WALLPAPER_TARGET_CONTRAST.light - 0.25);
		}
	});
});

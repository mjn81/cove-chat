import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import type { TokenSet } from '../types/themes.types';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { BUBBLE_BORDER_CONTRAST } from '../utils/tokens';
import { BUILTIN_THEMES, COVE_TOKENS, DEFAULT_CHAT_PATTERN, getBuiltinTheme } from './builtin-themes';
import { CHAT_WALLPAPERS, chatBaseCss, patternFillCss } from './chat-gradients';

const telegram = getBuiltinTheme('telegram')!;
const SETS: ReadonlyArray<['cove' | 'telegram', 'light' | 'dark', TokenSet]> = [
	['cove', 'light', COVE_TOKENS.light],
	['cove', 'dark', COVE_TOKENS.dark],
	['telegram', 'light', resolveTheme(telegram, 'light').tokens],
	['telegram', 'dark', resolveTheme(telegram, 'dark').tokens],
];

/** `top` drawn at `alpha` over `under` (both triplets), as a triplet: how a translucent layer looks on what is below. */
const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));
const norm = (s: string) => s.replace(/\s+/g, ' ');
const css = norm(readFileSync(join(__dirname, '../../../index.css'), 'utf8'));

describe('the chat wallpaper hooks in index.css', () => {
	it.each(SETS)('%s %s uses exactly the colours of chat-gradients.ts', (name, mode) => {
		const w = CHAT_WALLPAPERS[name][mode];
		expect(css).toContain(norm(`--chat-background: ${chatBaseCss(w)}; --chat-pattern-fill: ${patternFillCss(w)}; --chat-pattern-opacity: ${w.opacity};`));
	});

	it('gives every other theme its flat background and the plain pattern tint', () => {
		expect(css).toMatch(/\[data-cove-theme\]\s*\{\s*--chat-background: hsl\(var\(--background\)\);\s*--chat-pattern-fill: initial;/);
	});

	it('turns the default pattern on for Cove and Telegram only', () => {
		for (const th of BUILTIN_THEMES) {
			const bg = th.chat?.background;
			if (th.id === 'cove' || th.id === 'telegram') expect(bg).toEqual({ type: 'pattern', pattern: DEFAULT_CHAT_PATTERN });
			else expect(bg).toBeUndefined();
		}
	});
});

describe.each(SETS)('%s (%s) on the wallpaper', (name, mode, t) => {
	const w = CHAT_WALLPAPERS[name][mode];
	// The base, and the strongest pixel the gradient can make through the pattern.
	const pixels = [w.base, ...w.fill.map((c) => over(c, w.base, w.opacity))];

	it('keeps the base close to the theme background', () => {
		expect(Math.abs(contrastRatio(w.base, t.background) - 1)).toBeLessThan(0.2);
	});

	it('keeps message text readable on the bubble fills', () => {
		expect(contrastRatio(t['message-own-foreground'], t['message-own'])).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t['message-incoming-foreground'], t['message-incoming'])).toBeGreaterThanOrEqual(4.5);
	});

	it('draws a clear outline against the fill, the base and the strongest pattern pixel', () => {
		for (const [border, fill] of [
			[t['message-incoming-border'], t['message-incoming']],
			[t['message-own-border'], t['message-own']],
		] as const) {
			expect(contrastRatio(border, fill)).toBeGreaterThanOrEqual(BUBBLE_BORDER_CONTRAST);
			for (const px of pixels) expect(contrastRatio(border, px)).toBeGreaterThanOrEqual(BUBBLE_BORDER_CONTRAST);
		}
	});

	it('keeps the date and unread pills readable on every pixel', () => {
		for (const px of pixels) {
			const pill = over(t.card, px, 0.7);
			const text = over(t.foreground, pill, 0.7);
			expect(contrastRatio(text, pill)).toBeGreaterThanOrEqual(4.5);
		}
	});
});

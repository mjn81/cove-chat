import { describe, expect, it } from 'vitest';
import type { TokenSet } from '../types/themes.types';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { COVE_TOKENS, getBuiltinTheme } from './builtin-themes';

/**
 * Reaction pills and the time / ticks inside an own bubble (classes in reaction-chips.tsx OWN_CHIP and MessageItem):
 * pill fill = own text colour at 20% (black at 20% on dark themes), pill edge = own text colour at 60% (85% on dark) (3:1 against the bubble, WCAG 1.4.11), count text
 * = own text colour (4.5:1 on the pill), the pill I picked is solid text colour with the bubble colour as its text, and
 * the time / ticks are the text colour at 70% (full colour on dark: at 85% it is only 3.8:1) (4.5:1, they are small text).
 */
const telegram = getBuiltinTheme('telegram')!;
const SETS: ReadonlyArray<[string, TokenSet]> = [
	['cove light', COVE_TOKENS.light],
	['cove dark', COVE_TOKENS.dark],
	['telegram light', resolveTheme(telegram, 'light').tokens],
	['telegram dark', resolveTheme(telegram, 'dark').tokens],
];
const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));

describe.each(SETS)('%s: reactions inside an own bubble', (n, t) => {
	const bubble = t['message-own'];
	const fg = t['message-own-foreground'];
	const dark = n.endsWith('dark');
	// On dark themes (light text on a mid-tone bubble) the pill fill is black, not light, so the text keeps its contrast.
	const fill = dark ? over('0 0% 0%', bubble, 0.2) : over(fg, bubble, 0.2);
	const EDGE = dark ? 0.85 : 0.6;
	const META = dark ? 1 : 0.7;

	it('draws the pill edge at 3:1 against the bubble', () => {
		expect(contrastRatio(over(fg, bubble, EDGE), bubble)).toBeGreaterThanOrEqual(3);
	});

	it('keeps the count readable on the translucent pill', () => {
		expect(contrastRatio(fg, fill)).toBeGreaterThanOrEqual(4.5);
	});

	it('shows the chosen pill inverted, readable and distinct from the bubble', () => {
		expect(contrastRatio(bubble, fg)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(fg, bubble)).toBeGreaterThanOrEqual(3);
	});

	it.runIf(!dark)('shows the chosen pill in the theme primary with its foreground (light themes), readable and distinct from the bubble', () => {
		expect(contrastRatio(t['primary-foreground'], t.primary)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t.primary, bubble)).toBeGreaterThanOrEqual(1.5);
	});

	it('keeps the time and ticks (70%) readable on the bubble', () => {
		expect(contrastRatio(over(fg, bubble, META), bubble)).toBeGreaterThanOrEqual(4.5);
	});
});

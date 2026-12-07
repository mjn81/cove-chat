import { describe, expect, it } from 'vitest';
import type { TokenSet } from '../types/themes.types';
import { contrastRatio, hexToHslTriplet, mixHex, tripletToHex } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { FIELD_BORDER_CONTRAST } from '../utils/tokens';
import { COVE_TOKENS, getBuiltinTheme } from './builtin-themes';
import { CHAT_WALLPAPERS } from './chat-gradients';

/**
 * WCAG 2.2 SC 1.4.11 (non-text contrast) and 1.4.3 for the controls: every field, search box, select and switch
 * boundary needs 3:1 against the surface next to it, the focus ring 3:1 against both the field and the surface,
 * placeholders 4.5:1 on the field fill, and disabled text stays legible.
 */
const telegram = getBuiltinTheme('telegram')!;
const SETS: ReadonlyArray<['cove' | 'telegram', 'light' | 'dark', TokenSet]> = [
	['cove', 'light', COVE_TOKENS.light],
	['cove', 'dark', COVE_TOKENS.dark],
	['telegram', 'light', resolveTheme(telegram, 'light').tokens],
	['telegram', 'dark', resolveTheme(telegram, 'dark').tokens],
];

const over = (top: string, under: string, alpha: number) => hexToHslTriplet(mixHex(tripletToHex(under), tripletToHex(top), alpha));

describe.each(SETS)('%s (%s) controls', (name, mode, t) => {
	const base = CHAT_WALLPAPERS[name][mode].base;
	/** Everything a field can sit on: sidebar and bars (card), dialogs and menus (popover), chat area, tinted areas. */
	const surfaces: Record<string, string> = { background: t.background, card: t.card, popover: t.popover, secondary: t.secondary, muted: t.muted, 'chat base': base };
	/** What a field is filled with: its own background, or the secondary surface of the search pill. */
	const fills: Record<string, string> = { background: t.background, secondary: t.secondary, card: t.card, muted: t.muted };

	it.each(Object.entries(surfaces))('field boundary reaches 3:1 against %s', (_n, surface) => {
		expect(contrastRatio(t.input, surface)).toBeGreaterThanOrEqual(FIELD_BORDER_CONTRAST - 0.05);
	});

	it.each(Object.entries(fills))('field boundary reaches 3:1 against a %s fill', (_n, fill) => {
		expect(contrastRatio(t.input, fill)).toBeGreaterThanOrEqual(FIELD_BORDER_CONTRAST - 0.05);
	});

	it.each(Object.entries({ ...surfaces, ...Object.fromEntries(Object.entries(fills).map(([k, v]) => [`${k} fill`, v])) }))(
		'focus ring reaches 3:1 against %s',
		(_n, surface) => {
			expect(contrastRatio(t.ring, surface)).toBeGreaterThanOrEqual(3);
		},
	);

	it.each(Object.entries(fills))('placeholder text reaches 4.5:1 on a %s fill', (_n, fill) => {
		expect(contrastRatio(t['muted-foreground'], fill)).toBeGreaterThanOrEqual(4.5);
	});

	it.each(Object.entries(fills))('disabled text (50%) stays legible at 3:1 on a %s fill', (_n, fill) => {
		expect(contrastRatio(over(t.foreground, fill, 0.5), fill)).toBeGreaterThanOrEqual(3);
	});

	it('keeps the checked switch track and the checkbox border at 3:1 on the surfaces', () => {
		for (const surface of [t.background, t.card, t.popover]) expect(contrastRatio(t.primary, surface)).toBeGreaterThanOrEqual(3);
	});
});

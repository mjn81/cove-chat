import { describe, expect, it } from 'vitest';
import type { TokenSet } from '../types/themes.types';
import { contrastRatio } from '../utils/color';
import { resolveTheme } from '../utils/resolve-theme';
import { BUILTIN_THEMES, COVE_TOKENS, getBuiltinTheme } from './builtin-themes';

const telegram = getBuiltinTheme('telegram')!;
const PALETTES: ReadonlyArray<[string, 'light' | 'dark', TokenSet]> = [
	['cove', 'light', COVE_TOKENS.light],
	['cove', 'dark', COVE_TOKENS.dark],
	['telegram', 'light', resolveTheme(telegram, 'light').tokens],
	['telegram', 'dark', resolveTheme(telegram, 'dark').tokens],
];

describe.each(PALETTES)('%s palette (%s)', (_name, _mode, t) => {
	it('reaches 4.5:1 for text on the primary colour (buttons, badges)', () => {
		expect(contrastRatio(t['primary-foreground'], t.primary)).toBeGreaterThanOrEqual(4.5);
	});

	it('keeps links readable on the chat area and the bars', () => {
		expect(contrastRatio(t.link, t.background)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t.link, t.card)).toBeGreaterThanOrEqual(4.5);
	});

	it('keeps muted text readable on every surface it sits on', () => {
		for (const s of [t.background, t.card, t.popover, t.muted]) {
			expect(contrastRatio(t['muted-foreground'], s)).toBeGreaterThanOrEqual(4.5);
		}
	});

	it('draws the own bubble visibly apart from the chat area', () => {
		expect(contrastRatio(t['message-own'], t.background)).toBeGreaterThanOrEqual(1.15);
	});

	it('keeps message text readable on its message colour', () => {
		expect(contrastRatio(t['message-own-foreground'], t['message-own'])).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t['message-incoming-foreground'], t['message-incoming'])).toBeGreaterThanOrEqual(4.5);
	});
});

describe('every built-in theme', () => {
	it.each(BUILTIN_THEMES.map((th) => [th.id, th] as const))('%s links stay readable (3:1 at least) on the chat area', (_id, th) => {
		for (const mode of ['light', 'dark'] as const) {
			const t = resolveTheme(th, mode).tokens;
			expect(contrastRatio(t.link, t.background)).toBeGreaterThanOrEqual(3);
		}
	});
});

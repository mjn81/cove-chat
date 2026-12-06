import { describe, expect, it } from 'vitest';
import { contrastRatio } from '../utils/color';
import { COVE_TOKENS } from './builtin-themes';

/** WCAG contrast of the default (Cove) theme's brand colour, in both modes. */
describe.each(['light', 'dark'] as const)('default theme primary (%s)', (mode) => {
	const t = COVE_TOKENS[mode];

	it('reaches 4.5:1 for text on the primary colour', () => {
		expect(contrastRatio(t['primary-foreground'], t.primary)).toBeGreaterThanOrEqual(4.5);
	});

	it('stays readable as link / site-name text on the page and panel surfaces', () => {
		expect(contrastRatio(t.primary, t.background)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t.primary, t.card)).toBeGreaterThanOrEqual(4.5);
	});
});

describe('default theme light primary', () => {
	it('keeps white text above AA', () => {
		expect(COVE_TOKENS.light['primary-foreground']).toBe('0 0% 100%');
	});
});

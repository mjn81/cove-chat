import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { contrastRatio, hslTripletToRgb, relativeLuminance, type Rgb } from '../utils/color';
import { COVE_TOKENS } from './builtin-themes';

// The light/dark palettes and the --state-*-mix shares live in the shared tokens package.
const css = readFileSync(resolve(process.cwd(), 'node_modules/@cove-suite/tokens/tokens.css'), 'utf8');

/** Reads `--state-<kind>-mix` out of the `.dark` / `.light` block of tokens.css. */
function mix(block: 'dark' | 'light', kind: 'hover' | 'selected'): number {
	const start = css.indexOf(block === 'dark' ? '.dark {' : '.light {');
	const m = new RegExp(`--state-${kind}-mix: (\\d+)%`).exec(css.slice(start, start + 4000));
	if (!m) throw new Error(`missing --state-${kind}-mix in ${block}`);
	return Number(m[1]) / 100;
}

const ratio = (a: Rgb, b: Rgb) => {
	const [hi, lo] = [relativeLuminance(a), relativeLuminance(b)].sort((x, y) => y - x);
	return (hi + 0.05) / (lo + 0.05);
};

/** Same maths as `color-mix(in srgb, fg p, surface)`. */
function mixed(fg: string, surface: string, p: number): Rgb {
	const a = hslTripletToRgb(fg);
	const b = hslTripletToRgb(surface);
	return [0, 1, 2].map((i) => a[i] * p + b[i] * (1 - p)) as Rgb;
}

describe.each(['light', 'dark'] as const)('hover and selected steps (%s)', (mode) => {
	const t = COVE_TOKENS[mode];
	const surfaces = { background: t.background, card: t.card, popover: t.popover };

	it.each(Object.entries(surfaces))('hover is visibly distinct on %s', (_name, surface) => {
		const hover = mixed(t.foreground, surface, mix(mode, 'hover'));
		expect(ratio(hover, hslTripletToRgb(surface))).toBeGreaterThanOrEqual(1.15);
	});

	it.each(Object.entries(surfaces))('selected is a clear step above hover on %s', (_name, surface) => {
		const hover = mixed(t.foreground, surface, mix(mode, 'hover'));
		const selected = mixed(t.foreground, surface, mix(mode, 'selected'));
		expect(ratio(selected, hover)).toBeGreaterThanOrEqual(1.05);
		expect(ratio(selected, hslTripletToRgb(surface))).toBeGreaterThanOrEqual(1.25);
	});

	it('the shared accent hover colour is visible on every surface', () => {
		for (const surface of Object.values(surfaces)) {
			expect(ratio(hslTripletToRgb(t.accent), hslTripletToRgb(surface))).toBeGreaterThanOrEqual(1.15);
		}
	});

	it('keeps secondary text readable and the brand colour at 4.5:1', () => {
		expect(contrastRatio(t['muted-foreground'], t.card)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t['muted-foreground'], t.background)).toBeGreaterThanOrEqual(4.5);
		expect(contrastRatio(t['primary-foreground'], t.primary)).toBeGreaterThanOrEqual(4.5);
	});
});

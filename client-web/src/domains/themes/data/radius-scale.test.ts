import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const SRC = resolve(process.cwd(), 'src');
const css = readFileSync(join(SRC, 'index.css'), 'utf8');

function walk(dir: string, out: string[] = []): string[] {
	for (const name of readdirSync(dir)) {
		const p = join(dir, name);
		if (statSync(p).isDirectory()) walk(p, out);
		else if (p.endsWith('.tsx') && !p.endsWith('.test.tsx')) out.push(p);
	}
	return out;
}

/**
 * The one radius scale for anything that paints a hover or selected fill: menu items and small controls use
 * rounded-md, list rows and cards rounded-lg, pills and avatars rounded-full. A stray rounded-[7px] or rounded-sm /
 * rounded-xl on a hover surface is the "random radius" the owner reported.
 */
const ALLOWED = /\brounded(-(md|lg|full|none))?\b|\brounded-(s|e|t|b|l|r|ss|se|es|ee|tl|tr|bl|br)(-(md|lg|full|none))?\b/;
const ANY_ROUNDED = /\brounded(-[a-z]{1,2})?(-(sm|md|lg|xl|2xl|3xl|full|none|\[[^\]]+\]))?\b/g;
const HOVER_FILL = /(hover|focus|data-\[highlighted\]|data-\[state=open\]):bg-(hover|selected)|\bbg-selected(-card|-popover)?\b/;

describe('radius scale on hover and selected surfaces', () => {
	const offenders: string[] = [];
	let checked = 0;
	for (const file of walk(SRC)) {
		const lines = readFileSync(file, 'utf8').split(/\r?\n/);
		lines.forEach((line, i) => {
			if (!HOVER_FILL.test(line)) return;
			if (/\brounded/.test(line)) checked++;
			const radii = line.match(ANY_ROUNDED) ?? [];
			for (const r of radii) {
				if (!ALLOWED.test(r) || /\[/.test(r)) offenders.push(`${file.replace(SRC, 'src')}:${i + 1} uses ${r}`);
			}
		});
	}

	it('only uses rounded-md, rounded-lg or rounded-full next to a hover / selected fill', () => {
		expect(checked).toBeGreaterThan(8);
		expect(offenders).toEqual([]);
	});
});

describe('message rows', () => {
	it('never show the not-allowed cursor over a selectable row, and pointer in selection mode', () => {
		expect(css).toMatch(/\[data-message-row\]\[data-disabled\][\s\S]*?cursor: default !important/);
		expect(css).toMatch(/\[data-message-row\]\[data-selecting\][\s\S]*?cursor: pointer !important/);
	});

	it('keeps the delivery tick still while a row is swiped', () => {
		expect(css).toMatch(/\.swipe-fixed\s*\{[^}]*translateX\(calc\(var\(--swipe-x, 0px\) \* -1\)\)/);
	});
});

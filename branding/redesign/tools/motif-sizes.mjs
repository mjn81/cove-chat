// On-tile motif size of each placed item: bounding-box diagonal in tile units (median, mean, sd, spread = sd / median, p10, p90).
//   node motif-sizes.mjs [id ...]
// Lucide tiles: one <path transform=matrix(..)> per placement. Sticker tiles: <use> of a symbol. getBBox() gives the item's own
// box, the scale comes from the transform; wrap copies are counted once.
import fs from 'node:fs';
import { createRequire } from 'node:module';

const here = decodeURIComponent(new URL('.', import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
const dir = here + '../../../client-web/src/assets/patterns/';
const W = 1440, H = 2960;

export async function motifSizes(ids) {
	const { chromium } = createRequire(here)(here + '../../../client-web/node_modules/.pnpm/playwright-core@1.65.1/node_modules/playwright-core');
	const b = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
	const p = await b.newPage();
	const res = {};
	for (const id of ids) {
		const svg = fs.readFileSync(dir + id + '.svg', 'utf8');
		const diags = await p.evaluate(([svg, W, H]) => {
			document.body.innerHTML = svg.replace('<svg ', '<svg width="1440" height="2960" ');
			const s = document.querySelector('svg'), out = new Map();
			for (const e of s.querySelectorAll('path[transform^="matrix"], use')) {
				const t = e.getAttribute('transform') || '';
				let x, y, k;
				const m = /matrix\(([-\d.e ]+)\)/.exec(t), u = /translate\(([-\d.e]+) ([-\d.e]+)\) rotate\(([-\d.e]+)\) scale\(([-\d.e]+) ([-\d.e]+)\)/.exec(t);
				if (m) { const v = m[1].split(/\s+/).map(Number); k = Math.hypot(v[0], v[1]); x = v[4]; y = v[5]; }
				else if (u) { k = Math.abs(+u[5]); x = +u[1]; y = +u[2]; } else continue;
				const bb = e.getBBox(); if (!bb.width && !bb.height) continue;
				const key = `${Math.round((((x % W) + W) % W) / 4)},${Math.round((((y % H) + H) % H) / 4)}`;
				if (!out.has(key)) out.set(key, Math.hypot(bb.width, bb.height) * k);
			}
			return [...out.values()];
		}, [svg, W, H]);
		diags.sort((a, c) => a - c);
		const n = diags.length, med = diags[Math.floor(n / 2)], mean = diags.reduce((a, c) => a + c, 0) / n, sd = Math.sqrt(diags.reduce((a, c) => a + (c - mean) ** 2, 0) / n);
		res[id] = { n, median: med, mean, sd, spread: sd / med, p10: diags[Math.floor(n * 0.1)], p90: diags[Math.floor(n * 0.9)] };
	}
	await b.close();
	return res;
}
const me = decodeURIComponent(new URL(import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
if (process.argv[1] && process.argv[1].replace(/\\/g, '/') === me) {
	const ids = process.argv.slice(2);
	const r = await motifSizes(ids.length ? ids : fs.readdirSync(dir).filter((f) => f.endsWith('.svg')).map((f) => f.slice(0, -4)).sort());
	console.log('id          n  median  mean   sd  spread  p10  p90');
	for (const [id, v] of Object.entries(r)) console.log(id.padEnd(10), String(v.n).padStart(4), v.median.toFixed(0).padStart(6), v.mean.toFixed(0).padStart(5), v.sd.toFixed(0).padStart(4), v.spread.toFixed(2).padStart(7), v.p10.toFixed(0).padStart(5), v.p90.toFixed(0).padStart(4));
}

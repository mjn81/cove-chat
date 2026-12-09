// Objective tile metrics for the chat-wallpaper packs.
//   node pattern-stats.mjs [id ...]        (no ids = every tile in client-web/src/assets/patterns)
//   node pattern-stats.mjs --json out.json id ...
//
// Pixel metrics (any tile, rendered 720x1480 = 2x the 360x740 mask size, wrapped so the seam counts):
//   cover       ink share of the tile
//   maxEmpty    radius (in px at 360x740) of the largest circle on the tile (wrapping) that holds no ink
//   cellMean/cellSd/cellMin   ink share per 120-tile-unit cell (12 x 24 cells), mean, standard deviation, emptiest cell
// Placement metrics (tiles that keep their transforms: Lucide `matrix(...)` paths and `<use ... rotate() scale()>`):
//   n, rotation (deg, folded to -180..180): mean, sd, share within +-35 / +-60, scale mean / sd / min / max / cv,
//   nearest-neighbour centre spacing (tile units, wrapping): mean, min, p10
import fs from 'node:fs';
import { createRequire } from 'node:module';

const here = decodeURIComponent(new URL('.', import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
const dir = here + '../../../client-web/src/assets/patterns/';
const W = 1440, H = 2960;

// ---- placement metrics ----
export function placements(svg) {
	const out = [];
	for (const m of svg.matchAll(/<path transform="matrix\(([-\d.e ]+)\)"/g)) {
		const [a, b, , , e, f] = m[1].split(/\s+/).map(Number);
		out.push({ x: e, y: f, rot: Math.atan2(b, a) * 180 / Math.PI, sc: Math.hypot(a, b), lucide: true });
	}
	for (const m of svg.matchAll(/<use href="#([^"]+)" transform="translate\(([-\d.e]+) ([-\d.e]+)\) rotate\(([-\d.e]+)\) scale\(([-\d.e]+) ([-\d.e]+)\)"/g)) {
		out.push({ id: m[1], x: +m[2], y: +m[3], rot: +m[4], sc: Math.abs(+m[5]) });
	}
	// one entry per placement: wrap copies share a position modulo the tile
	const seen = new Map();
	for (const p of out) {
		const x = ((p.x % W) + W) % W, y = ((p.y % H) + H) % H;
		const k = `${Math.round(x / 4)},${Math.round(y / 4)}`;
		if (!seen.has(k)) seen.set(k, { ...p, x, y });
	}
	return [...seen.values()];
}
const stat = (v) => { const n = v.length, m = v.reduce((a, b) => a + b, 0) / n; return { m, sd: Math.sqrt(v.reduce((a, b) => a + (b - m) ** 2, 0) / n) }; };
const fold = (d) => { d = ((d % 360) + 540) % 360 - 180; return d; };
function placementStats(svg) {
	const ps = placements(svg);
	if (!ps.length) return null;
	// lucide glyphs are 24 units wide at scale s; compare sizes as scale relative to the pack's own mean
	const rot = ps.map((p) => fold(p.rot)), sc = ps.map((p) => p.sc);
	const nn = ps.map((p, i) => Math.min(...ps.filter((_, j) => j !== i).map((q) => { let dx = Math.abs(p.x - q.x), dy = Math.abs(p.y - q.y); dx = Math.min(dx, W - dx); dy = Math.min(dy, H - dy); return Math.hypot(dx, dy); }))).sort((a, b) => a - b);
	const rs = stat(rot), ss = stat(sc), ns = stat(nn);
	return {
		n: ps.length, rotMean: rs.m, rotSd: rs.sd, within35: rot.filter((r) => Math.abs(r) <= 35).length / ps.length, within60: rot.filter((r) => Math.abs(r) <= 60).length / ps.length,
		scMean: ss.m, scSd: ss.sd, scCv: ss.sd / ss.m, scMin: Math.min(...sc) / ss.m, scMax: Math.max(...sc) / ss.m, nnMean: ns.m, nnMin: nn[0], nnP10: nn[Math.floor(nn.length * 0.1)],
	};
}

// ---- pixel metrics ----
function edt1d(f, n, d, v, z) { // Felzenszwalb squared distance transform of one row
	let k = 0; v[0] = 0; z[0] = -1e20; z[1] = 1e20;
	for (let q = 1; q < n; q++) {
		let s;
		for (;;) { s = ((f[q] + q * q) - (f[v[k]] + v[k] * v[k])) / (2 * q - 2 * v[k]); if (s <= z[k]) k--; else break; if (k < 0) { k = 0; break; } }
		k++; v[k] = q; z[k] = s; z[k + 1] = 1e20;
	}
	k = 0;
	for (let q = 0; q < n; q++) { while (z[k + 1] < q) k++; d[q] = (q - v[k]) ** 2 + f[v[k]]; }
}
function maxEmpty(ink, w, h) { // wrapped: transform a 3x3 tiling, read the middle tile
	const W3 = w * 3, H3 = h * 3, INF = 1e12, g = new Float64Array(W3 * H3);
	for (let y = 0; y < H3; y++) for (let x = 0; x < W3; x++) g[y * W3 + x] = ink[(y % h) * w + (x % w)] ? 0 : INF;
	const n = Math.max(W3, H3), f = new Float64Array(n), d = new Float64Array(n), v = new Int32Array(n), z = new Float64Array(n + 1);
	for (let x = 0; x < W3; x++) { for (let y = 0; y < H3; y++) f[y] = g[y * W3 + x]; edt1d(f, H3, d, v, z); for (let y = 0; y < H3; y++) g[y * W3 + x] = d[y]; }
	for (let y = 0; y < H3; y++) { for (let x = 0; x < W3; x++) f[x] = g[y * W3 + x]; edt1d(f, W3, d, v, z); for (let x = 0; x < W3; x++) g[y * W3 + x] = d[x]; }
	let best = 0, bx = 0, by = 0;
	for (let y = h; y < 2 * h; y++) for (let x = w; x < 2 * w; x++) { const val = g[y * W3 + x]; if (val > best) { best = val; bx = x - w; by = y - h; } }
	return { r: Math.sqrt(best), x: bx, y: by };
}

export async function rasterise(ids, { scale = 2 } = {}) {
	const { chromium } = createRequire(here)(here + '../../../client-web/node_modules/.pnpm/playwright-core@1.65.1/node_modules/playwright-core');
	const b = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
	const p = await b.newPage();
	await p.setContent('<body></body>');
	const out = {};
	for (const id of ids) {
		const uri = 'data:image/svg+xml;base64,' + fs.readFileSync(dir + id + '.svg').toString('base64');
		const w = 360 * scale, h = 740 * scale;
		const arr = await p.evaluate(async ([u, w, h]) => {
			const img = new Image(); img.src = u; await img.decode();
			const c = document.createElement('canvas'); c.width = w; c.height = h;
			const g = c.getContext('2d'); g.drawImage(img, 0, 0, w, h);
			const d = g.getImageData(0, 0, w, h).data, a = new Array(w * h);
			for (let i = 0; i < w * h; i++) a[i] = d[i * 4 + 3];
			return a;
		}, [uri, w, h]);
		out[id] = { w, h, alpha: Uint8Array.from(arr) };
	}
	await b.close();
	return out;
}

export function pixelStats({ w, h, alpha }, scale = 2) {
	const ink = new Uint8Array(w * h); let a = 0;
	for (let i = 0; i < ink.length; i++) { a += alpha[i]; ink[i] = alpha[i] > 100 ? 1 : 0; }
	const me = maxEmpty(ink, w, h);
	const CX = 12, CY = 24, cells = new Array(CX * CY).fill(0), cnt = new Array(CX * CY).fill(0);
	for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) { const k = Math.floor(y * CY / h) * CX + Math.floor(x * CX / w); cells[k] += alpha[y * w + x] / 255; cnt[k]++; }
	const cov = cells.map((c, i) => c / cnt[i]), s = stat(cov);
	return { cover: a / 255 / (w * h), maxEmpty: me.r / scale, maxEmptyAt: [me.x / scale, me.y / scale], cellMean: s.m, cellSd: s.sd, cellMin: Math.min(...cov), cellCv: s.sd / s.m };
}

export const allIds = () => fs.readdirSync(dir).filter((f) => f.endsWith('.svg')).map((f) => f.slice(0, -4)).sort();
export async function measure(ids) {
	const rs = await rasterise(ids);
	const res = {};
	for (const id of ids) res[id] = { ...pixelStats(rs[id]), place: placementStats(fs.readFileSync(dir + id + '.svg', 'utf8')) };
	return res;
}

if (process.argv[1] && decodeURIComponent(new URL(import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1') === process.argv[1].replace(/\\/g, '/')) {
	const args = process.argv.slice(2);
	const ji = args.indexOf('--json');
	const jsonOut = ji >= 0 ? args.splice(ji, 2)[1] : null;
	const ids = args.length ? args : allIds();
	const res = await measure(ids);
	const f = (v, d = 1) => (v == null ? '-' : v.toFixed(d));
	console.log('id          cover%  maxEmpty  cellSd%  cellCv  cellMin% | n   rotSd  <=35  <=60  scCv  scMin scMax  nnMean nnMin nnP10');
	for (const id of ids) {
		const r = res[id], p = r.place;
		console.log(id.padEnd(11), f(r.cover * 100, 2).padStart(6), f(r.maxEmpty).padStart(8), f(r.cellSd * 100, 2).padStart(8), f(r.cellCv, 2).padStart(7), f(r.cellMin * 100, 2).padStart(8), '|',
			p ? `${String(p.n).padStart(3)} ${f(p.rotSd, 0).padStart(5)} ${f(p.within35 * 100, 0).padStart(5)} ${f(p.within60 * 100, 0).padStart(5)} ${f(p.scCv, 2).padStart(5)} ${f(p.scMin, 2).padStart(5)} ${f(p.scMax, 2).padStart(5)} ${f(p.nnMean, 0).padStart(7)} ${f(p.nnMin, 0).padStart(5)} ${f(p.nnP10, 0).padStart(5)}` : '(no transforms)');
	}
	if (jsonOut) fs.writeFileSync(jsonOut, JSON.stringify(res, null, 1));
}

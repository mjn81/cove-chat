// Builds the seamless chat-wallpaper tiles for the new built-in patterns from the Recraft motif sheets in
// patterns-raw/. Output: client-web/src/assets/patterns/<id>.svg (viewBox 0 0 1440 2960, like nature.svg).
//
//   node build-patterns.mjs <id|all> [--debug]
//
// How it works
//  1. Each sheet is a vector trace: black outline paths and white fill paths, in paint order. Paths are clustered into
//     motifs by bounding-box proximity (union-find). `CONFIG[id].drop` removes clusters that are noise or broken,
//     `merge` joins clusters the proximity rule split.
//  2. Motifs are placed on a staggered grid with seeded jitter (rotation, scale, position), then a second pass drops the
//     tiny confetti motifs into the biggest holes left. Wrap-around copies keep the tile seamless.
//  3. The tile is used as a CSS mask, so only alpha matters. The sheets' white fills must be HOLES, so the motifs are
//     composed inside one <mask> (ink -> white, paper -> black) and a single black rect is drawn through it: the opaque
//     pixels are exactly the black line art.
//  --debug writes patterns-raw/debug-<id>.svg: the sheet with each cluster's index, to choose `drop` / `merge`.
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const OUT = path.resolve(root, '../../client-web/src/assets/patterns');
const W = 1440, H = 2960; // same viewBox as nature.svg; rendered at 360x740 (PATTERN_SIZE)

/** Per pack: seed, target size and the sheets the motifs come from. Per sheet: `keep` = the cluster indices to use (--debug shows them; the
 *  rest are duplicates of a motif already used, fragments, lettering, skulls, math symbols, ...), `gap` = clustering distance, `erode` = shave (> 0) or embolden (< 0) the
 *  line art by that many tile units (the first sheets have heavier lines than the second ones). A sheet can also lend a few motifs to another pack. */
const THIN = -1.2; // the second sheets have thin hairlines: emboldened toward nature's 1px line
const CONFIG = {
	cove: { seed: 12, target: 76, gap: 16, fill: 46, sheets: [
		{ sheet: 'cove-motifs', gap: 30, erode: 0.5, keep: [12, 29, 7, 22, 24, 15, 0, 2] },
		{ sheet: 'cove-2', gap: 40, erode: -2.4, keep: [7, 8, 6, 27, 20, 12, 1, 24, 34, 19, 11, 37, 31, 9, 29, 26, 3, 25, 21, 30, 10, 22, 33, 5, 2, 15, 35, 13, 41, 17, 36, 39, 14, 0, 32, 18, 23, 38, 40] },
		{ sheet: 'city-2', gap: 40, erode: -2.4, keep: [40, 24, 47, 48, 42, 34, 31] },
		{ sheet: 'botanical-2', gap: 40, erode: -2.4, keep: [36, 13, 44, 16, 23, 39] },
		{ sheet: 'mythic-2', gap: 40, erode: -2.4, keep: [0, 9, 15, 12] },
		{ sheet: 'science-2', gap: 40, erode: -2.4, keep: [30, 3, 12] }] },
	botanical: { seed: 11, target: 82, gap: 16, fill: 46, sheets: [
		{ sheet: 'botanical', gap: 40, keep: [24, 10, 38, 3, 1, 21, 22, 16, 7, 0, 25, 31, 14, 4, 11, 2, 17, 9] },
		{ sheet: 'botanical-2', gap: 40, erode: THIN, keep: [3, 12, 30, 29, 18, 38, 21, 22, 28, 35, 7, 10, 9, 17, 8, 31, 6, 5, 34, 14, 43, 2, 40, 39, 16, 26, 37, 36, 19, 44, 41, 13, 23, 11, 25, 42, 32, 33, 15, 20, 24, 4, 0, 1] },
		{ sheet: 'science-2', gap: 40, erode: THIN, keep: [8] },
		{ sheet: 'mythic-2', gap: 40, erode: THIN, keep: [48, 11, 6] }] },
	mythic: { seed: 23, target: 77, gap: 16, fill: 46, sheets: [
		{ sheet: 'mythic', gap: 40, keep: [0, 4, 6, 12, 14, 5, 21, 3, 1, 2, 9, 15, 17, 22, 24, 18, 23, 26, 10, 7, 19, 29] },
		{ sheet: 'mythic-2', gap: 40, erode: -2.2, keep: [5, 18, 2, 23, 22, 24, 29, 33, 31, 38, 49, 16, 30, 7, 28, 17, 8, 34, 21, 46, 27, 25, 44, 15, 3, 19, 26, 14, 45, 48, 4, 32, 51, 0, 12, 6, 9, 20, 43, 11] }] },
	// the two 3x3 dot grids and the dash groups were split into single dots by the gap rule: merged back. Each shape also appears rotated and rescaled.
	memphis: { seed: 7, target: 100, gap: 16, fill: 44, noHollow: true,
		variants: [{ rot: 0, sc: 1 }, { rot: 70, sc: 0.78 }, { rot: -55, sc: 1.18 }, { rot: 150, sc: 0.92 }],
		sheets: [{ sheet: 'memphis', legacy: true, gap: 40, keep: [16, 12, 23, 15, 7, 6, 37, 35, 2, 5, 45, 14, 30, 17, 21, 33, 22],
			merge: [[45,47], [45,55], [45,58], [45,49], [45,54], [45,57], [45,61], [45,48], [46,60], [46,53], [46,59], [46,56], [46,50], [46,51], [46,52], [46,62], [37, 41], [37, 43], [38, 36], [38, 40], [38, 44], [39, 42]] }] },
	city: { seed: 31, target: 73, gap: 16, fill: 46, sheets: [
		{ sheet: 'city', gap: 40, erode: 0.5, keep: [2, 4, 1, 15, 9, 13, 3, 11, 0, 7, 14, 18, 12] },
		{ sheet: 'city-2', gap: 40, erode: -2.2, keep: [6, 31, 20, 29, 37, 3, 7, 39, 10, 28, 40, 34, 44, 26, 13, 15, 14, 42, 22, 17, 12, 18, 16, 23, 32, 36, 46, 30, 45, 0, 4, 11, 27, 2, 38, 41, 21, 47, 48, 33, 24, 19, 25] },
		{ sheet: 'science-2', gap: 40, erode: -2.2, keep: [45, 14, 21, 6, 22, 2, 9, 4] }] },
	studio: { seed: 17, target: 81, gap: 16, fill: 46, sheets: [
		{ sheet: 'studio', gap: 40, keep: [12, 18, 14, 11, 1, 26, 9, 3, 21, 5, 17, 8] },
		{ sheet: 'studio-2', gap: 40, erode: -1.8, keep: [0, 16, 28, 30, 4, 3, 21, 27, 29, 31, 10, 6, 40, 19, 15, 35, 33, 13, 14, 9, 36, 42, 34, 8, 25, 18, 24, 20, 2, 5, 22, 38, 26, 41, 1, 17, 7, 12, 32] },
		{ sheet: 'city', gap: 40, erode: 0.9, keep: [18] },
		{ sheet: 'city-2', gap: 40, erode: -1.8, keep: [19, 23, 2, 33, 46, 4, 14, 11] },
		{ sheet: 'mythic-2', gap: 40, erode: -1.8, keep: [44] },
		{ sheet: 'science-2', gap: 40, erode: -1.8, keep: [9] }] },
	science: { seed: 41, target: 82, gap: 16, fill: 46, sheets: [
		{ sheet: 'science', gap: 40, keep: [8, 0, 14, 5, 17, 9, 1, 11, 2, 13, 22, 16, 10, 7, 3, 18] },
		{ sheet: 'science-2', gap: 40, erode: THIN, keep: [6, 21, 1, 12, 23, 27, 16, 41, 22, 25, 36, 44, 37, 48, 38, 32, 15, 35, 31, 4, 43, 34, 10, 47, 3, 30, 5, 17, 8, 19, 13, 14, 26, 33, 20, 40, 45, 2, 11, 29, 18, 0, 7, 9] },
		{ sheet: 'botanical-2', gap: 40, erode: THIN, keep: [5, 23, 36, 44] }] },
};
const HOLLOW = 22;       // a black shape in which a circle of this radius fits (3072-wide sheet units) is a solid blob: drawn as an outline
const HOLLOW_LINE = 3.6; // outline width of a hollowed blob (tile units)
const MAX_USES = 7;      // a motif appears at most this many times per tile
const MIN_SAME = 700;    // identical motifs stay at least this far apart (tile units, wrap aware)

// Per sheet (CONFIG): `target` = longest side of a full-size motif in tile units (4 units = 1px at 360px wide), `cols` x `rows` = the
// staggered grid, `erode` = how many tile units of stroke are shaved off the line art (thins heavy sheets to nature's 1px line).
// They are tuned so each tile's ink coverage and icon size match nature.svg at 360x740 (see the coverage report in the PR).
let TARGET = 110, ERODE = 0;
const SMALL_FRACTION = 0.45; // motifs under this fraction of the median size are "confetti"

function rng(seed) {
	let a = seed >>> 0;
	return () => { a |= 0; a = a + 0x6D2B79F5 | 0; let t = Math.imul(a ^ a >>> 15, 1 | a); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; };
}

const inside = (pts, x, y) => { let c = false; for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) { const [xi, yi] = pts[i], [xj, yj] = pts[j]; if ((yi > y) !== (yj > y) && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi) c = !c; } return c; };
function inkRadius(p, holes) {
	const bd = [p.pts, ...holes.map((h) => h.pts)].flat();
	const step = Math.max(6, Math.max(p.x1 - p.x0, p.y1 - p.y0) / 40);
	let best = 0;
	for (let y = p.y0 + step / 2; y < p.y1; y += step) for (let x = p.x0 + step / 2; x < p.x1; x += step) {
		if (!inside(p.pts, x, y) || holes.some((h) => x > h.x0 && x < h.x1 && y > h.y0 && y < h.y1 && inside(h.pts, x, y))) continue;
		let d = 1e9;
		for (const [bx, by] of bd) { const e = (bx - x) ** 2 + (by - y) ** 2; if (e < d) d = e; if (d < best * best) break; }
		best = Math.max(best, Math.sqrt(d));
	}
	return best;
}

function parseSheet(file, noHollow) {
	const s = fs.readFileSync(file, 'utf8').replace(/<metadata>[\s\S]*?<\/metadata>/, '');
	const vb = s.match(/viewBox="0 0 (\d+) (\d+)"/).slice(1).map(Number);
	const raw = [...s.matchAll(/<path\b[^>]*?\/>/g)].map((m) => m[0]).slice(1); // [0] is the white background rect
	const paths = raw.map((p, i) => {
		const d = p.match(/ d="([^"]+)"/)[1];
		const fill = p.match(/fill="([^"]+)"/)[1];
		const n = d.match(/-?\d+(\.\d+)?/g).map(Number);
		let x0 = 1e9, y0 = 1e9, x1 = -1e9, y1 = -1e9;
		for (let k = 0; k + 1 < n.length; k += 2) { x0 = Math.min(x0, n[k]); x1 = Math.max(x1, n[k]); y0 = Math.min(y0, n[k + 1]); y1 = Math.max(y1, n[k + 1]); }
		const m = fill.match(/rgb\((\d+),(\d+),(\d+)\)/);
		const paper = !!m && m.slice(1).every((v) => +v > 235); // anything not near-white (gradients, greys, the coral accents) is ink
		// outline polyline (Bezier curves sampled): proximity clustering, plus area / perimeter to tell solid blobs from line art
		const tok = d.match(/[MLCz]|-?\d+(\.\d+)?/g);
		const pts = []; let area = 0, perim = 0, cx = 0, cy = 0, sx = 0, sy = 0;
		const push = (x, y) => { const pv = pts[pts.length - 1]; if (pv) { const L = Math.hypot(x - pv[0], y - pv[1]); perim += L; area += pv[0] * y - x * pv[1]; const st = Math.floor(L / 6); for (let t = 1; t <= st; t++) pts.push([pv[0] + (x - pv[0]) * t / (st + 1), pv[1] + (y - pv[1]) * t / (st + 1)]); } pts.push([x, y]); cx = x; cy = y; };
		for (let k = 0; k < tok.length;) {
			const c = tok[k++];
			if (c === 'M') { sx = +tok[k++]; sy = +tok[k++]; push(sx, sy); }
			else if (c === 'L') { push(+tok[k++], +tok[k++]); }
			else if (c === 'C') { const x1 = +tok[k++], y1 = +tok[k++], x2 = +tok[k++], y2 = +tok[k++], x3 = +tok[k++], y3 = +tok[k++], x0 = cx, y0 = cy; for (let t = 1; t <= 6; t++) { const u = t / 6, v = 1 - u; push(v * v * v * x0 + 3 * v * v * u * x1 + 3 * v * u * u * x2 + u * u * u * x3, v * v * v * y0 + 3 * v * v * u * y1 + 3 * v * u * u * y2 + u * u * u * y3); } }
			else if (c === 'z') push(sx, sy);
		}
		return { i, pts, area: Math.abs(area / 2), perim, d: d.replace(/(\d+\.\d)\d+/g, '$1'), paper, x0, y0, x1, y1 };
	});
	// the black silhouettes are traced as one filled shape, with the paper holes painted over them. Net ink thickness = 2 * (area minus the paper
	// areas inside) / (perimeter plus the paper perimeters): about the line width for line art, the radius for a solid blob.
	const u = vb[0] / 3072;
	for (const p of paths) {
		if (p.paper) { p.hollow = false; continue; }
		let a = p.area, pr = p.perim;
		for (const q of paths) if (q.paper && q.x0 >= p.x0 - 4 && q.x1 <= p.x1 + 4 && q.y0 >= p.y0 - 4 && q.y1 <= p.y1 + 4) { a -= q.area; pr += q.perim; }
		p.thick = pr ? (2 * Math.max(0, a)) / pr : 0; p.ink = Math.max(0, a);
		// candidates (the area test over-counts crossing strokes) are checked with the largest circle that fits in the ink
		p.hollow = !noHollow && p.thick > HOLLOW * u && inkRadius(p, paths.filter((q) => q.paper && q.x0 >= p.x0 - 4 && q.x1 <= p.x1 + 4 && q.y0 >= p.y0 - 4 && q.y1 <= p.y1 + 4)) > HOLLOW * u;
	}
	return { vb, paths, u };
}

function cluster(paths, gap, merge, drop, legacy, keep) {
	const par = paths.map((_, i) => i);
	const find = (i) => (par[i] === i ? i : (par[i] = find(par[i])));
	if (legacy) {
		// bounding boxes within `gap` (chains through long thin paths, fine for the small memphis shapes)
		for (let i = 0; i < paths.length; i++) for (let j = i + 1; j < paths.length; j++) {
			const p = paths[i], q = paths[j];
			if (p.x0 - gap <= q.x1 && q.x0 - gap <= p.x1 && p.y0 - gap <= q.y1 && q.y0 - gap <= p.y1) par[find(j)] = find(i);
		}
	} else {
		// geometric: any two paths with outline points closer than `gap`
		const grid = new Map();
		paths.forEach((p, i) => { for (const [x, y] of p.pts) { const k = `${Math.floor(x / gap)},${Math.floor(y / gap)}`; if (!grid.has(k)) grid.set(k, new Set()); grid.get(k).add(i); } });
		paths.forEach((p, i) => {
			for (const [x, y] of p.pts) {
				const cx = Math.floor(x / gap), cy = Math.floor(y / gap);
				for (let dx = -1; dx <= 1; dx++) for (let dy = -1; dy <= 1; dy++) for (const j of grid.get(`${cx + dx},${cy + dy}`) || []) if (j !== i) par[find(j)] = find(i);
			}
		});
	}
	const by = new Map();
	paths.forEach((p, i) => { const r = find(i); if (!by.has(r)) by.set(r, []); by.get(r).push(p); });
	let list = [...by.values()].sort((a, b) => a[0].i - b[0].i);
	for (const [a, b] of merge) { list[a] = [...list[a], ...list[b]].sort((x, y) => x.i - y.i); list[b] = []; }
	const out = [];
	list.forEach((ps, idx) => {
		if (!ps.length) return;
		const x0 = Math.min(...ps.map((p) => p.x0)), y0 = Math.min(...ps.map((p) => p.y0)), x1 = Math.max(...ps.map((p) => p.x1)), y1 = Math.max(...ps.map((p) => p.y1));
		out.push({ idx, paths: ps, x0, y0, x1, y1, cx: (x0 + x1) / 2, cy: (y0 + y1) / 2, w: x1 - x0, h: y1 - y0, dropped: keep ? !keep.includes(idx) : drop.includes(idx), hasInk: ps.some((p) => !p.paper) });
	});
	return out;
}

function debugSheet(id, cfg) {
	for (const sh of cfg.sheets) {
		const { vb, paths } = parseSheet(path.join(root, 'patterns-raw', sh.sheet + '.svg'), cfg.noHollow);
		if (process.env.DUMP) paths.filter((p) => !p.paper && p.x0 > 1300 && p.x1 < 1850 && p.y0 > 800 && p.y1 < 1400).forEach((p) => console.log(p.i, Math.round(p.thick), Math.round(p.area), Math.round(p.perim), p.hollow, p.pts.length));
		const motifs = cluster(paths, sh.gap, sh.merge || [], sh.drop || [], sh.legacy, sh.keep);
		const body = paths.map((p) => `<path fill="${p.paper ? '#fff' : p.hollow ? '#e5a' : '#222'}" d="${p.d}"/>`).join('');
		const labels = motifs.map((m) => `<rect x="${m.x0}" y="${m.y0}" width="${m.w}" height="${m.h}" fill="none" stroke="${m.dropped ? '#e00' : '#0a0'}" stroke-width="5"/><text x="${m.x0 + 6}" y="${m.y0 + 70}" font-size="76" font-family="Arial" font-weight="700" fill="#d11" stroke="#fff" stroke-width="6" paint-order="stroke">${m.idx}</text>`).join('');
		fs.writeFileSync(path.join(root, 'patterns-raw', `debug-${sh.sheet}.svg`), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${vb[0]} ${vb[1]}"><rect width="${vb[0]}" height="${vb[1]}" fill="#fff"/>${body}${labels}</svg>`);
		console.log(sh.sheet, 'clusters', motifs.length, 'dropped', motifs.filter((m) => m.dropped).length);
	}
}

// ---- placement ------------------------------------------------------------------------------------------------
// Occupancy-driven packing on the wrapping tile. Every motif has a real footprint (its filled silhouette sampled every
// FP_STEP units, plus its outline), so rotation and scale are honoured, not a bounding circle. A distance-to-ink field
// (cell = CELL units, wrapping) is kept up to date; each step takes the roomiest hole, picks a motif, a rotation drawn
// from ROT_MIX and a size drawn from SCALES, shrinks it until its footprint keeps GAP units clear of everything placed,
// and stamps it. It stops when no hole bigger than `fill` (tile units) is left that anything fits into.
const CELL = 5, FP_STEP = 4, DCAP = 150;
let GAP = 24;
const GW = Math.round(W / CELL), GH = Math.round(H / CELL);
// Size multipliers (quantised, so a line-weight compensated copy of each motif exists per level) and how often each is drawn.
const SCALES = [[0.66, 0.22], [0.86, 0.28], [1.1, 0.28], [1.45, 0.22]];
const JITTER = 0.06; // each placement is also off its level by up to this much (line weight follows the level, so keep it small)
const COMP = 1.0; // how much of the line-weight change caused by scaling is cancelled by an extra stroke
// Rotation: most motifs lean at most ~45 degrees like the Telegram sets, a third are turned any way like the Lucide sets.
const ROT_NEAR = 0.7, ROT_MAXDEG = 45;

function fillPoly(pts, step, set) {
	let y0 = Infinity, y1 = -Infinity;
	for (const [, y] of pts) { y0 = Math.min(y0, y); y1 = Math.max(y1, y); }
	for (let iy = Math.ceil(y0 / step); iy * step <= y1; iy++) {
		const y = iy * step + 0.01, xs = [];
		for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
			const [xi, yi] = pts[i], [xj, yj] = pts[j];
			if ((yi > y) !== (yj > y)) xs.push(xi + ((y - yi) / (yj - yi)) * (xj - xi));
		}
		xs.sort((a, b) => a - b);
		for (let k = 0; k + 1 < xs.length; k += 2) for (let ix = Math.ceil(xs[k] / step); ix * step <= xs[k + 1]; ix++) set.set(`${ix},${iy}`, [ix * step, iy * step]);
	}
}
/** Footprint of a motif in tile units around its bounding-box centre: filled silhouette samples plus outline points. */
function footprint(m) {
	const set = new Map();
	for (const p of m.paths) {
		if (p.paper) continue;
		const q = p.pts.map(([x, y]) => [(x - m.cx) * m.norm, (y - m.cy) * m.norm]);
		fillPoly(q, FP_STEP, set);
		for (const [x, y] of q) { const ix = Math.round(x / 3), iy = Math.round(y / 3); set.set(`o${ix},${iy}`, [ix * 3, iy * 3]); }
	}
	const pts = [...set.values()];
	return { pts, rmax: Math.sqrt(Math.max(...pts.map(([x, y]) => x * x + y * y))) };
}
// median line thickness of a motif's ink (sheet units), used to cancel the change of line weight when it is scaled
function lineThickness(m) { const t = m.paths.filter((p) => !p.paper && !p.hollow && p.thick > 0).map((p) => p.thick).sort((a, b) => a - b); return t.length ? t[Math.floor(t.length / 2)] : 0; }

function build(id, cfg) {
	TARGET = cfg.target ?? 110; ERODE = cfg.erode ?? 0;
	GAP = cfg.gap ?? 26; const fill = cfg.fill ?? 74, maxUses = cfg.maxUses ?? MAX_USES;
	const all = [];
	cfg.sheets.forEach((sh, si) => {
		const { paths } = parseSheet(path.join(root, 'patterns-raw', sh.sheet + '.svg'), cfg.noHollow);
		for (const m of cluster(paths, sh.gap, sh.merge || [], sh.drop || [], sh.legacy, sh.keep)) if (!m.dropped && m.hasInk) { m.idx = `${si}_${m.idx}`; m.si = si; m.erode = sh.erode ?? cfg.erode ?? 0; all.push(m); }
	});
	const rnd = rng(cfg.seed + (+process.env.SEEDADD || 0));
	const maxd = (m) => Math.max(m.w, m.h);
	const medians = cfg.sheets.map((_, si) => { const v = all.filter((m) => m.si === si).map(maxd).sort((a, b) => a - b); return v[Math.floor(v.length / 2)]; });
	for (const m of all) {
		const median = medians[m.si];
		m.small = maxd(m) < median * SMALL_FRACTION;
		// every motif is normalised to the same on-tile size so a sheet's scale never matters; confetti keeps its relative size
		m.norm = (TARGET * Math.min(1, Math.max(0.2, maxd(m) / median / 0.9))) / maxd(m);
		m.t0 = lineThickness(m); m.ink = m.paths.reduce((s, p) => s + (p.paper || p.hollow ? 0 : p.ink || 0), 0) * m.norm * m.norm;
	}
	// variants: every shape also appears resized, each variant counted (and use-limited) as its own motif
	const pool = (cfg.variants ? all.flatMap((m) => cfg.variants.map((v, vi) => ({ ...m, vkey: `${m.idx}v${vi}`, norm: m.norm * v.sc }))) : all.map((m) => ({ ...m, vkey: m.idx })));
	for (const m of pool) { m.fp = footprint(m); m.lv = Math.floor(rnd() * (SCALES.length - 1)); } // each motif only comes in two neighbouring size levels: fewer <g> copies in the file
	const big = pool.filter((m) => !m.small), small = pool.filter((m) => m.small);

	const wrapX = (x) => ((x % W) + W) % W, wrapY = (y) => ((y % H) + H) % H;
	const wd = (p, q) => { let dx = Math.abs(p.x - q.x), dy = Math.abs(p.y - q.y); dx = Math.min(dx, W - dx); dy = Math.min(dy, H - dy); return Math.hypot(dx, dy); };
	const dist = new Float32Array(GW * GH).fill(DCAP), blocked = new Uint8Array(GW * GH);
	const cellOf = (x, y) => ((Math.floor(wrapY(y) / CELL) % GH) * GW) + (Math.floor(wrapX(x) / CELL) % GW);
	const R = Math.ceil(DCAP / CELL);
	const stamp = (pts) => { // pts: absolute tile positions
		for (const [px, py] of pts) {
			const cx = Math.floor(px / CELL), cy = Math.floor(py / CELL);
			for (let dy = -R; dy <= R; dy++) {
				const gy = (((cy + dy) % GH) + GH) % GH, ddy = (dy * CELL + CELL / 2 - (py - cy * CELL)) ** 2;
				for (let dx = -R; dx <= R; dx++) {
					const gx = (((cx + dx) % GW) + GW) % GW, d = Math.sqrt(ddy + (dx * CELL + CELL / 2 - (px - cx * CELL)) ** 2), k = gy * GW + gx;
					if (d < dist[k]) dist[k] = d;
				}
			}
		}
	};
	const placed = [], use = new Map(), at = new Map(), INKC = 12, INKR = 24, inkGrid = new Float64Array(INKC * INKR);
	const meanInk = all.reduce((s, m) => s + m.ink, 0) / all.length;
	const localInk = (x, y) => { let s = 0; const gx = Math.floor(x / (W / INKC)), gy = Math.floor(y / (H / INKR)); for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) s += inkGrid[((gy + dy + INKR) % INKR) * INKC + ((gx + dx + INKC) % INKC)]; return s; };
	const drawRot = () => (rnd() < ROT_NEAR ? (rnd() * 2 - 1) * ROT_MAXDEG : (rnd() * 2 - 1) * 180);
	const drawScale = () => { let r = rnd(); for (let i = 0; i < SCALES.length; i++) { r -= SCALES[i][1]; if (r <= 0) return i; } return 1; };
	const tryFit = (m, cx, cy, rot, flip, s, mind) => {
		const a = (rot * Math.PI) / 180, co = Math.cos(a) * s, si = Math.sin(a) * s, out = [];
		for (const [x, y] of m.fp.pts) {
			const fx = x * flip, px = cx + fx * co - y * si, py = cy + fx * si + y * co;
			if (dist[cellOf(px, py)] < mind) return null;
			out.push([wrapX(px), wrapY(py)]);
		}
		return out;
	};
	let holes = 0, stop = false;
	for (let iter = 0; iter < 2000 && !stop; iter++) {
		// roomiest unblocked hole (a random one among the near-best, so the scatter never lines up)
		let best = 0;
		for (let k = 0; k < dist.length; k++) if (!blocked[k] && dist[k] > best) best = dist[k];
		if (best < fill) break;
		const near = [];
		for (let k = 0; k < dist.length; k++) if (!blocked[k] && dist[k] >= best * 0.93) near.push(k);
		const k0 = near[Math.floor(rnd() * near.length)];
		const cx = (k0 % GW) * CELL + CELL / 2, cy = Math.floor(k0 / GW) * CELL + CELL / 2, hole = dist[k0];
		// candidate motifs: least used first, never next to itself, big ones before confetti
		const okMotif = (m) => (use.get(m.vkey) || 0) < maxUses && (at.get(m.vkey) || []).every((o) => wd({ x: cx, y: cy }, o) >= MIN_SAME);
		const order = (arr) => arr.filter(okMotif).map((m) => [use.get(m.vkey) || 0, rnd(), m]).sort((a, b) => a[0] - b[0] || a[1] - b[1]).map((t) => t[2]);
		// even ink: a hole in a thin neighbourhood gets a heavier motif first, one in a heavy neighbourhood a lighter one
		const lo = localInk(cx, cy), avg = placed.reduce((s, p) => s + p.m.ink * p.s * p.s, 0) / (INKC * INKR) * 9, pref = lo < avg ? -1 : 1;
		const ob = order(big), minUse = ob.length ? use.get(ob[0].vkey) || 0 : 0;
		let cands = [...ob.filter((m) => (use.get(m.vkey) || 0) <= minUse + 3).map((m) => [pref * m.ink * (0.8 + 0.4 * rnd()), m]).sort((a, b) => a[0] - b[0]).map((t2) => t2[1]).slice(0, 16), ...order(small).slice(0, 6)];
		let done = false;
		for (const m of cands) {
			const want = rnd() < 0.75 ? (pref < 0 ? m.lv + 1 : m.lv) : Math.min(m.lv + 1, Math.max(m.lv, drawScale())), flip = rnd() < 0.5 ? -1 : 1;
			for (const rot of [drawRot(), drawRot()]) {
				for (let si = want; si >= m.lv && !done; si--) {
					const lvl = SCALES[si][0], s = lvl * (1 + (rnd() * 2 - 1) * JITTER), r = m.fp.rmax * s;
					if (r + GAP > hole + 18 && si > m.lv) continue; // clearly too big for this hole: skip to a smaller level
					for (const [ox, oy] of [[0, 0], [6, 0], [-6, 0], [0, 6], [0, -6], [10, 10], [-10, -10], [10, -10], [-10, 10]]) {
						const x = cx + ox, y = cy + oy, pts = tryFit(m, x, y, rot, flip, s, GAP);
						if (!pts) continue;
						stamp(pts.filter((_, i) => i % 2 === 0));
						placed.push({ m, x: wrapX(x), y: wrapY(y), s, lvl, si, rot, flip, rad: r });
						inkGrid[Math.floor(wrapY(y) / (H / INKR)) * INKC + Math.floor(wrapX(x) / (W / INKC))] += m.ink * s * s; use.set(m.vkey, (use.get(m.vkey) || 0) + 1); if (!at.has(m.vkey)) at.set(m.vkey, []); at.get(m.vkey).push({ x, y });
						done = true; break;
					}
				}
				if (done) break;
			}
			if (done) break;
		}
		if (!done) { // nothing fits here: close the hole
			holes++;
			const rr = Math.max(3, Math.floor(hole / 2 / CELL));
			const gx0 = k0 % GW, gy0 = Math.floor(k0 / GW);
			for (let dy = -rr; dy <= rr; dy++) for (let dx = -rr; dx <= rr; dx++) if (dx * dx + dy * dy <= rr * rr) blocked[(((gy0 + dy) % GH + GH) % GH) * GW + (((gx0 + dx) % GW + GW) % GW)] = 1;
		}
	}

	// ---- output: motifs as <g> in <defs>, instantiated with <use>, composed inside one mask ----
	// One <g> per (motif, size level): the stroke that thickens / shaves the line art is sized for that level so the line weight does not
	// follow the scale (the sheets' lines scale with the motif, nature's stroke does not).
	const gid = (p) => `m${p.m.idx}${p.m.vkey.slice(p.m.idx.length)}_${p.si}`;
	const pathEl = (p, m, s) => {
		if (p.paper) return `<path fill="#000" d="${p.d}"/>`;
		if (p.hollow) return `<path fill="none" stroke="#fff" stroke-width="${(HOLLOW_LINE / (m.norm * s)).toFixed(1)}" stroke-linejoin="round" d="${p.d}"/>`;
		const e = m.erode - COMP * m.t0 * m.norm * (1 - s); // > 0 shaves, < 0 thickens (tile units, at the motif's final size)
		return Math.abs(e) > 0.05 ? `<path stroke="${e > 0 ? '#000' : '#fff'}" stroke-width="${(Math.abs(e) / (m.norm * s)).toFixed(1)}" stroke-linejoin="round" d="${p.d}"/>` : `<path d="${p.d}"/>`;
	};
	const defMap = new Map();
	for (const p of placed) { const id2 = gid(p); if (!defMap.has(id2)) defMap.set(id2, `<g id="${id2}" transform="translate(${-p.m.cx.toFixed(1)} ${-p.m.cy.toFixed(1)})">${p.m.paths.map((q) => pathEl(q, p.m, p.lvl)).join('')}</g>`); }
	const uses = [];
	let copies = 0;
	for (const p of placed) {
		for (const ox of [-W, 0, W]) for (const oy of [-H, 0, H]) {
			const px = p.x + ox, py = p.y + oy;
			if (px + p.rad < 0 || px - p.rad > W || py + p.rad < 0 || py - p.rad > H) continue;
			if (ox || oy) copies++;
			const k = p.m.norm * p.s;
			uses.push(`<use href="#${gid(p)}" transform="translate(${px.toFixed(1)} ${py.toFixed(1)}) rotate(${p.rot.toFixed(1)}) scale(${(k * p.flip).toFixed(4)} ${k.toFixed(4)})"/>`);
		}
	}
	// ink = white in the mask, paper fills = black (holes). One black rect through the mask is the only drawn element.
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}"><defs>${[...defMap.values()].join('')}<mask id="ink" maskUnits="userSpaceOnUse" x="0" y="0" width="${W}" height="${H}"><rect width="${W}" height="${H}" fill="#000"/><g fill="#fff">${uses.join('')}</g></mask></defs><rect width="${W}" height="${H}" fill="#000" mask="url(#ink)"/></svg>\n`;
	fs.writeFileSync(path.join(OUT, `${id}.svg`), svg);
	const cnt = new Map(); for (const p of placed) cnt.set(p.m.vkey, (cnt.get(p.m.vkey) || 0) + 1);
	const sizes = placed.map((p) => 2 * p.rad), mean = sizes.reduce((a, b) => a + b, 0) / sizes.length, rots = placed.map((p) => p.rot);
	const sd = (v) => { const m = v.reduce((a, b) => a + b, 0) / v.length; return Math.sqrt(v.reduce((a, b) => a + (b - m) ** 2, 0) / v.length); };
	console.log(id, { distinct: cnt.size, maxUses: Math.max(...cnt.values()), placed: placed.length, wrapCopies: copies, sizeCv: +(sd(sizes) / mean).toFixed(2), rotSd: Math.round(sd(rots)), within35: +(rots.filter((r) => Math.abs(r) <= 35).length / rots.length).toFixed(2), closedHoles: holes, kb: Math.round(svg.length / 1024) });
}

const arg = process.argv[2] || 'all';
const debug = process.argv.includes('--debug');
for (const [id, cfg] of Object.entries(CONFIG)) {
	if (arg !== 'all' && arg !== id) continue;
	if (debug) debugSheet(id, cfg); else build(id, cfg);
}

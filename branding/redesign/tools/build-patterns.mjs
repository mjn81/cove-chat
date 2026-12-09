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

/** Per sheet: seed, clustering gap, clusters to drop, clusters to merge. Indices are shown by --debug. */
const CONFIG = {
	// coastal set: squiggle fragments 34-40 dropped
	cove: { sheet: 'cove-motifs', seed: 7, gap: 30, target: 105, erode: 1.6, drop: [34, 35, 36, 37, 38, 39, 40], merge: [] },
	// 5 = a ring of dots with no meaning
	botanical: { seed: 11, gap: 40, target: 128, drop: [5], merge: [] },
	// 11 and 13 = shapeless squiggles; 31-36 = sparkle debris
	mythic: { seed: 23, gap: 40, target: 120, drop: [11, 13, 31, 32, 33, 34, 35, 36], merge: [] },
	// the two 3x3 dot grids and the dash groups were split into single dots by the gap rule: merged back
	memphis: { seed: 5, gap: 40, target: 122, drop: [], merge: [[45,47], [45,55], [45,58], [45,49], [45,54], [45,57], [45,61], [45,48], [46,60], [46,53], [46,59], [46,56], [46,50], [46,51], [46,52], [46,62], [37, 41], [37, 43], [38, 36], [38, 40], [38, 44], [39, 42]] },
	// 16/17/19/20 = broken awning and window frames, 21-23 = bare arches, 5/6/10 = bare rounded squares, 8 = a plain circle
	city: { seed: 31, gap: 40, target: 108, erode: 0.9, drop: [5, 6, 8, 10, 16, 17, 19, 20, 21, 22, 23], merge: [] },
	// 22-24 and 27-34 = loose arcs, scribbles and letter fragments
	studio: { seed: 13, gap: 40, target: 120, drop: [22, 23, 24, 27, 28, 29, 30, 31, 32, 33, 34], merge: [] },
	// 19-21, 23, 24, 27 = squiggles, 3 = bare circles
	science: { seed: 41, gap: 40, target: 128, drop: [3, 19, 20, 21, 23, 24, 27], merge: [] },
};

// Per sheet (CONFIG): `target` = longest side of a full-size motif in tile units (4 units = 1px at 360px wide), `cols` x `rows` = the
// staggered grid, `erode` = how many tile units of stroke are shaved off the line art (thins heavy sheets to nature's 1px line).
// They are tuned so each tile's ink coverage and icon size match nature.svg at 360x740 (see the coverage report in the PR).
let TARGET = 110, COLS = 9, ROWS = 18, ERODE = 0;
const SMALL_FRACTION = 0.45; // motifs under this fraction of the median size are "confetti"

function rng(seed) {
	let a = seed >>> 0;
	return () => { a |= 0; a = a + 0x6D2B79F5 | 0; let t = Math.imul(a ^ a >>> 15, 1 | a); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; };
}

function parseSheet(file) {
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
		return { i, d: d.replace(/(\d+\.\d)\d+/g, '$1'), paper, x0, y0, x1, y1 };
	});
	return { vb, paths };
}

function cluster(paths, gap, merge, drop) {
	const par = paths.map((_, i) => i);
	const find = (i) => (par[i] === i ? i : (par[i] = find(par[i])));
	for (let i = 0; i < paths.length; i++) for (let j = i + 1; j < paths.length; j++) {
		const p = paths[i], q = paths[j];
		if (p.x0 - gap <= q.x1 && q.x0 - gap <= p.x1 && p.y0 - gap <= q.y1 && q.y0 - gap <= p.y1) par[find(j)] = find(i);
	}
	const by = new Map();
	paths.forEach((p, i) => { const r = find(i); if (!by.has(r)) by.set(r, []); by.get(r).push(p); });
	let list = [...by.values()].sort((a, b) => a[0].i - b[0].i);
	for (const [a, b] of merge) { list[a] = [...list[a], ...list[b]].sort((x, y) => x.i - y.i); list[b] = []; }
	const out = [];
	list.forEach((ps, idx) => {
		if (!ps.length) return;
		const x0 = Math.min(...ps.map((p) => p.x0)), y0 = Math.min(...ps.map((p) => p.y0)), x1 = Math.max(...ps.map((p) => p.x1)), y1 = Math.max(...ps.map((p) => p.y1));
		out.push({ idx, paths: ps, x0, y0, x1, y1, cx: (x0 + x1) / 2, cy: (y0 + y1) / 2, w: x1 - x0, h: y1 - y0, dropped: drop.includes(idx), hasInk: ps.some((p) => !p.paper) });
	});
	return out;
}

function debugSheet(id, cfg) {
	const file = path.join(root, 'patterns-raw', (cfg.sheet || id) + '.svg');
	const { vb, paths } = parseSheet(file);
	const motifs = cluster(paths, cfg.gap, cfg.merge, cfg.drop);
	const body = paths.map((p) => `<path fill="${p.paper ? '#fff' : '#222'}" d="${p.d}"/>`).join('');
	const labels = motifs.map((m) => `<rect x="${m.x0}" y="${m.y0}" width="${m.w}" height="${m.h}" fill="none" stroke="${m.dropped ? '#e00' : '#0a0'}" stroke-width="5"/><text x="${m.x0 + 6}" y="${m.y0 + 70}" font-size="76" font-family="Arial" font-weight="700" fill="#d11" stroke="#fff" stroke-width="6" paint-order="stroke">${m.idx}</text>`).join('');
	fs.writeFileSync(path.join(root, 'patterns-raw', `debug-${id}.svg`), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${vb[0]} ${vb[1]}"><rect width="${vb[0]}" height="${vb[1]}" fill="#fff"/>${body}${labels}</svg>`);
	console.log(id, 'clusters', motifs.length, 'dropped', motifs.filter((m) => m.dropped).length);
}

function build(id, cfg) {
	TARGET = cfg.target ?? 110; COLS = cfg.cols ?? 9; ROWS = cfg.rows ?? 18; ERODE = cfg.erode ?? 0;
	const file = path.join(root, 'patterns-raw', (cfg.sheet || id) + '.svg');
	const { paths } = parseSheet(file);
	const all = cluster(paths, cfg.gap, cfg.merge, cfg.drop).filter((m) => !m.dropped && m.hasInk);
	const rnd = rng(cfg.seed);
	const maxd = (m) => Math.max(m.w, m.h);
	const sorted = all.map(maxd).sort((a, b) => a - b);
	const median = sorted[Math.floor(sorted.length / 2)];
	for (const m of all) {
		m.small = maxd(m) < median * SMALL_FRACTION;
		// every motif is normalised to the same on-tile size so a sheet's scale never matters; confetti keeps its relative size
		m.norm = (TARGET * Math.min(1, Math.max(0.2, maxd(m) / median / 0.9))) / maxd(m);
		m.r = (Math.hypot(m.w, m.h) / 2) * m.norm;
	}
	const big = all.filter((m) => !m.small), small = all.filter((m) => m.small);

	const wd = (p, q) => { let dx = Math.abs(p.x - q.x), dy = Math.abs(p.y - q.y); dx = Math.min(dx, W - dx); dy = Math.min(dy, H - dy); return Math.hypot(dx, dy); };
	const cw = W / COLS, rh = H / ROWS;
	const cells = [];
	for (let r = 0; r < ROWS; r++) for (let c = 0; c < COLS; c++) cells.push({ r, c, x: (c + (r % 2 ? 0.5 : 0) + 0.5) * cw, y: (r + 0.5) * rh });
	// motif assignment: least used first, never equal to an already placed neighbour (wrap aware)
	const grid = {}, use = big.map(() => 0);
	const key = (r, c) => `${(r + ROWS) % ROWS},${(c + COLS) % COLS}`;
	const order = cells.map((_, i) => i).sort(() => rnd() - 0.5);
	for (const i of order) {
		const { r, c } = cells[i], odd = r % 2;
		const nb = [[r, c - 1], [r, c + 1], [r - 1, c - 1 + odd], [r - 1, c + odd], [r + 1, c - 1 + odd], [r + 1, c + odd], [r - 2, c], [r + 2, c]].map(([rr, cc]) => grid[key(rr, cc)]);
		const cand = big.map((_, k) => k).filter((k) => !nb.includes(k));
		const min = Math.min(...cand.map((k) => use[k]));
		const pool = cand.filter((k) => use[k] === min);
		const k = pool[Math.floor(rnd() * pool.length)];
		grid[key(r, c)] = k; use[k]++;
	}
	const placed = [];
	const place = (m, x, y, sc, rot) => placed.push({ m, x, y, sc, rot, flip: rnd() < 0.5 ? -1 : 1, rad: m.r * sc * 0.82 });
	for (const i of order) {
		const cell = cells[i], m = big[grid[key(cell.r, cell.c)]];
		const rot = (rnd() - 0.5) * 2 * 16, sc = 0.78 + rnd() * 0.42, rad = m.r * sc * 0.82;
		let best = null;
		for (let t = 0; t < 40; t++) {
			const x = ((cell.x + (rnd() - 0.5) * 2 * cw * 0.2) % W + W) % W, y = ((cell.y + (rnd() - 0.5) * 2 * rh * 0.24) % H + H) % H;
			const clr = Math.min(1e9, ...placed.map((o) => wd({ x, y }, o) - rad - o.rad));
			if (!best || clr > best.clr) best = { x, y, clr };
		}
		place(m, best.x, best.y, sc, rot);
	}
	const mainWorst = Math.min(...placed.map((p, i) => Math.min(...placed.filter((_, j) => j !== i).map((o) => wd(p, o) - p.rad - o.rad))));
	// confetti into the biggest holes
	let confetti = 0;
	if (small.length) {
		const want = Math.round(placed.length * 0.5);
		for (let n = 0; n < want; n++) {
			const m = small[n % small.length];
			const sc = 0.9 + rnd() * 0.25, rad = m.r * sc * 0.9;
			let best = null;
			for (let t = 0; t < 400; t++) {
				const x = rnd() * W, y = rnd() * H;
				const clr = Math.min(...placed.map((o) => wd({ x, y }, o) - rad - o.rad));
				if (!best || clr > best.clr) best = { x, y, clr };
			}
			if (best.clr < 6) continue;
			place(m, best.x, best.y, sc, (rnd() - 0.5) * 2 * 40); confetti++;
		}
	}

	// ---- output: motifs as <g> in <defs>, instantiated with <use>, composed inside one mask ----
	const used = [...new Set(placed.map((p) => p.m))];
	const defs = used.map((m) => `<g id="m${m.idx}" transform="translate(${-m.cx.toFixed(1)} ${-m.cy.toFixed(1)})">${m.paths.map((p) => `<path${p.paper ? ' fill="#000"' : ERODE ? ` stroke="#000" stroke-width="${(ERODE / m.norm).toFixed(1)}" stroke-linejoin="round"` : ''} d="${p.d}"/>`).join('')}</g>`).join('');
	const uses = [];
	let copies = 0;
	for (const p of placed) {
		for (const ox of [-W, 0, W]) for (const oy of [-H, 0, H]) {
			const px = p.x + ox, py = p.y + oy;
			if (px + p.rad < 0 || px - p.rad > W || py + p.rad < 0 || py - p.rad > H) continue;
			if (ox || oy) copies++;
			uses.push(`<use href="#m${p.m.idx}" transform="translate(${px.toFixed(1)} ${py.toFixed(1)}) rotate(${p.rot.toFixed(1)}) scale(${(p.m.norm * p.sc * p.flip).toFixed(4)} ${(p.m.norm * p.sc).toFixed(4)})"/>`);
		}
	}
	// ink = white in the mask, paper fills = black (holes). One black rect through the mask is the only drawn element.
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${H}"><defs>${defs}<mask id="ink" maskUnits="userSpaceOnUse" x="0" y="0" width="${W}" height="${H}"><rect width="${W}" height="${H}" fill="#000"/><g fill="#fff">${uses.join('')}</g></mask></defs><rect width="${W}" height="${H}" fill="#000" mask="url(#ink)"/></svg>\n`;
	fs.writeFileSync(path.join(OUT, `${id}.svg`), svg);
	console.log(id, { motifs: all.length, big: big.length, small: small.length, placed: placed.length, confetti, wrapCopies: copies, worstMainClearance: Math.round(mainWorst), kb: Math.round(svg.length / 1024) });
}

const arg = process.argv[2] || 'all';
const debug = process.argv.includes('--debug');
for (const [id, cfg] of Object.entries(CONFIG)) {
	if (arg !== 'all' && arg !== id) continue;
	if (debug) debugSheet(id, cfg); else build(id, cfg);
}

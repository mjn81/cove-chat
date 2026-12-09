// Numeric fit of the bubble tail to the Telegram iOS reference (tail-ref.json).
// Not part of the bundle. Usage: node scripts/fit-tail.mjs [--eval] [--seed N]
// Geometry is in CSS points; origin = bubble side edge x and bottom line, x right, y down.
import fs from 'node:fs';

const ref = JSON.parse(fs.readFileSync(new URL('./tail-ref.json', import.meta.url), 'utf8'));
const S = ref.scale;
const { x0: RX0, y0: RY0, w: RW, h: RH } = ref;
const ptX = (px) => (px - ref.originX) / S;
const ptY = (py) => (py - ref.originY) / S;

// ---------- geometry ----------
const NAMES = ['rx', 'ry', 'a', 'p1', 'c2x', 'c2y', 'e1x', 'e1y', 'w1', 'e2x', 'e2y', 'w2', 'ang', 'w3', 'ux', 'g'];

function cubic(p0, p1, p2, p3, n = 28) {
	const out = [];
	for (let i = 1; i <= n; i++) {
		const t = i / n, u = 1 - t;
		out.push([
			u * u * u * p0[0] + 3 * u * u * t * p1[0] + 3 * u * t * t * p2[0] + t * t * t * p3[0],
			u * u * u * p0[1] + 3 * u * u * t * p1[1] + 3 * u * t * t * p2[1] + t * t * t * p3[1],
		]);
	}
	return out;
}
const norm = (v) => { const l = Math.hypot(v[0], v[1]) || 1; return [v[0] / l, v[1] / l]; };

export function build(p) {
	let [rx, ry, a, p1, c2x, c2y, e1x, e1y, w1, e2x, e2y, w2, ang, w3, ux, g] = p;
	// underside end point U on the body corner ellipse (centre (-rx,-ry))
	const dx = Math.min(rx, Math.max(0, rx - ux));
	const th = Math.acos(Math.max(-1, Math.min(1, dx / rx)));
	const U = [-rx + rx * Math.cos(th), -ry + ry * Math.sin(th)];
	const tU = norm([rx * Math.sin(th), -ry * Math.cos(th)]); // toward the side edge
	const S0 = [0, -a], c1 = [0, -a + p1], c2 = [c2x, c2y], E1 = [e1x, e1y];
	const d1 = norm([E1[0] - c2[0], E1[1] - c2[1]]);
	const c3 = [E1[0] + w1 * d1[0], E1[1] + w1 * d1[1]];
	const E2 = [e2x, e2y];
	const du = [-Math.cos(ang), -Math.sin(ang)];
	const c4 = [E2[0] - w2 * du[0], E2[1] - w2 * du[1]];
	// keep the underside handle from overshooting the join point (no loop, no stroke bump inside the body)
	w3 = Math.min(w3, (0.9 * (E2[0] - U[0])) / Math.cos(ang));
	const c5 = [E2[0] + w3 * du[0], E2[1] + w3 * du[1]];
	const c6 = [U[0] + g * tU[0], U[1] + g * tU[1]];
	const segs = [
		{ p0: S0, p1: c1, p2: c2, p3: E1 },
		{ p0: E1, p1: c3, p2: c4, p3: E2 },
		{ p0: E2, p1: c5, p2: c6, p3: U },
	];
	// the shape's inner edge must lie outside the svg box (viewBox starts at -12) so the clip hides its drop shadow
	const xl = Math.min(U[0] - 3, -14.5);
	const tail = [[xl, -10], [0, -10], [0, -a]];
	for (const s of segs) tail.push(...cubic(s.p0, s.p1, s.p2, s.p3));
	const body = [[-200, -200], [0, -200], [0, -ry]];
	for (let i = 1; i <= 40; i++) {
		const t = (i / 40) * Math.PI / 2;
		body.push([-rx + rx * Math.cos(t), -ry + ry * Math.sin(t)]);
	}
	body.push([-200, 0]);
	return { tail, body, segs, U, S0, xl };
}

// ---------- rasteriser (exact in x, 8 sub-scanlines in y) ----------
const SUB = 8;
function spansAt(poly, y) {
	const xs = [];
	for (let i = 0, n = poly.length; i < n; i++) {
		const A = poly[i], B = poly[(i + 1) % n];
		if ((A[1] <= y && B[1] > y) || (B[1] <= y && A[1] > y)) xs.push(A[0] + ((y - A[1]) / (B[1] - A[1])) * (B[0] - A[0]));
	}
	xs.sort((m, n) => m - n);
	const sp = [];
	for (let i = 0; i + 1 < xs.length; i += 2) sp.push([xs[i], xs[i + 1]]);
	return sp;
}
function unite(a, b) {
	const all = a.concat(b).sort((m, n) => m[0] - n[0]);
	const out = [];
	for (const s of all) {
		if (out.length && s[0] <= out[out.length - 1][1]) out[out.length - 1][1] = Math.max(out[out.length - 1][1], s[1]);
		else out.push([s[0], s[1]]);
	}
	return out;
}
export function raster(geom) {
	const cov = new Float64Array(RW * RH);
	for (let j = 0; j < RH; j++) {
		for (let k = 0; k < SUB; k++) {
			const py = RY0 + j + (k + 0.5) / SUB;
			const y = ptY(py);
			const sp = unite(spansAt(geom.body, y), spansAt(geom.tail, y));
			for (const [xa, xb] of sp) {
				const pa = ref.originX + xa * S - RX0, pb = ref.originX + xb * S - RX0;
				const i0 = Math.max(0, Math.floor(pa)), i1 = Math.min(RW - 1, Math.floor(pb));
				for (let i = i0; i <= i1; i++) cov[j * RW + i] += (Math.min(pb, i + 1) - Math.max(pa, i)) / SUB;
			}
		}
	}
	return cov;
}

// ---------- metrics ----------
// left of this ref-px column the crop contains something other than the bubble underside (a second element below)
const XMIN = 170;
export function iou(c) {
	let inter = 0, uni = 0;
	for (let i = 0; i < c.length; i++) { if (RX0 + (i % RW) < XMIN) continue; inter += Math.min(c[i], ref.cov[i]); uni += Math.max(c[i], ref.cov[i]); }
	return inter / uni;
}
// marching squares at 0.5 on pixel-centre samples -> segments in pt
function contour(c) {
	const segs = [];
	const v = (i, j) => c[j * RW + i];
	const P = (i, j) => [ptX(RX0 + i + 0.5), ptY(RY0 + j + 0.5)];
	const lerp = (A, B, a, b) => { const t = (0.5 - a) / (b - a); return [A[0] + (B[0] - A[0]) * t, A[1] + (B[1] - A[1]) * t]; };
	for (let j = 0; j < RH - 1; j++) for (let i = 0; i < RW - 1; i++) {
		const a = v(i, j), b = v(i + 1, j), cc = v(i + 1, j + 1), d = v(i, j + 1);
		const pts = [];
		const e = [[P(i, j), P(i + 1, j), a, b], [P(i + 1, j), P(i + 1, j + 1), b, cc], [P(i + 1, j + 1), P(i, j + 1), cc, d], [P(i, j + 1), P(i, j), d, a]];
		for (const [A, B, va, vb] of e) if ((va >= 0.5) !== (vb >= 0.5)) pts.push(lerp(A, B, va, vb));
		if (pts.length === 2) segs.push([pts[0], pts[1]]);
		else if (pts.length === 4) { segs.push([pts[0], pts[1]], [pts[2], pts[3]]); }
	}
	return segs;
}
function dseg(p, s) {
	const [A, B] = s;
	const vx = B[0] - A[0], vy = B[1] - A[1];
	const L = vx * vx + vy * vy;
	let t = L ? ((p[0] - A[0]) * vx + (p[1] - A[1]) * vy) / L : 0;
	t = Math.max(0, Math.min(1, t));
	return Math.hypot(p[0] - (A[0] + t * vx), p[1] - (A[1] + t * vy));
}
// ignore contour parts near the crop border (the crop edge is not a bubble edge)
const inner = (p) => p[0] > ptX(XMIN + 2) && p[0] < ptX(RX0 + RW - 2) && p[1] > ptY(RY0 + 1.5) && p[1] < ptY(RY0 + RH - 1.5);
let refSegs = null;
export function maxDev(c) {
	refSegs = refSegs || contour(Float64Array.from(ref.cov));
	const ours = contour(c);
	let worst = 0, where = null;
	const one = (from, to, tag) => {
		for (const s of from) for (const p of s) {
			if (!inner(p)) continue;
			let m = Infinity;
			for (const t of to) m = Math.min(m, dseg(p, t));
			if (m > worst) { worst = m; where = { tag, p: p.map((n) => +n.toFixed(2)) }; }
		}
	};
	one(refSegs, ours, 'ref->ours');
	one(ours, refSegs, 'ours->ref');
	return { worst, where };
}

// ---------- optimiser ----------
const LO = [8, 8, 3, 0.5, 0, -6, 0, -3, 0.1, 0, -2, 0.1, 0, 0.1, 2, 0.5];
const HI = [28, 28, 14, 8, 8, 0, 9, 0, 6, 9, 0, 6, 1.5, 12, 24, 14];
const clamp = (p) => p.map((v, i) => Math.min(HI[i], Math.max(LO[i], v)));
function loss(p) {
	p = clamp(p);
	const g = build(p);
	const c = raster(g);
	const I = iou(c);
	const { worst } = maxDev(c);
	return 1 - I + 0.35 * Math.max(0, worst - 0.15);
}
function nelderMead(f, x0, step, iters) {
	const n = x0.length;
	let sim = [x0.slice()];
	for (let i = 0; i < n; i++) { const x = x0.slice(); x[i] += step[i]; sim.push(x); }
	let fs_ = sim.map(f);
	for (let it = 0; it < iters; it++) {
		const idx = fs_.map((v, i) => i).sort((a, b) => fs_[a] - fs_[b]);
		sim = idx.map((i) => sim[i]); fs_ = idx.map((i) => fs_[i]);
		const cen = Array(n).fill(0);
		for (let i = 0; i < n; i++) for (let k = 0; k < n; k++) cen[k] += sim[i][k] / n;
		const mv = (t) => cen.map((v, k) => v + t * (sim[n][k] - v));
		const xr = mv(-1), fr = f(xr);
		if (fr < fs_[0]) {
			const xe = mv(-2), fe = f(xe);
			if (fe < fr) { sim[n] = xe; fs_[n] = fe; } else { sim[n] = xr; fs_[n] = fr; }
		} else if (fr < fs_[n - 1]) { sim[n] = xr; fs_[n] = fr; }
		else {
			const xc = mv(fr < fs_[n] ? -0.5 : 0.5), fc = f(xc);
			if (fc < Math.min(fr, fs_[n])) { sim[n] = xc; fs_[n] = fc; }
			else for (let i = 1; i <= n; i++) { sim[i] = sim[0].map((v, k) => v + 0.5 * (sim[i][k] - v)); fs_[i] = f(sim[i]); }
		}
	}
	const b = fs_.indexOf(Math.min(...fs_));
	return { x: sim[b], f: fs_[b] };
}

// start: the previous hand-drawn geometry expressed in this parameterisation
export const START = [22, 16, 12.2, 3.8, 1.5, -2.9, 5.5, -0.5, 0.6, 6.1, -0.4, 0.5, 0.2, 5, 10, 5];
// the previous implementation, as rendered: 22x16 corner + the old SHAPE path (translated so the bottom line is y=0)
export function oldGeom() {
	const T = (x, y) => [x, y - 22];
	const tail = [T(-12, -8), T(0, -8), T(0, 12.2)];
	const add = (a, b, c, d) => tail.push(...cubic(T(...a), T(...b), T(...c), T(...d)));
	add([0, 12.2], [0, 16], [1.5, 19.1], [4.9, 20.8]);
	add([4.9, 20.8], [5.5, 21.1], [6.1, 21.2], [6.1, 21.6]);
	add([6.1, 21.6], [6.1, 22], [5.7, 22], [5.2, 21.85]);
	add([5.2, 21.85], [0, 20.5], [-5, 19.7], [-10, 19.4]);
	const body = [[-200, -200], [0, -200], [0, -16]];
	for (let i = 1; i <= 40; i++) { const t = (i / 40) * Math.PI / 2; body.push([-22 + 22 * Math.cos(t), -16 + 16 * Math.sin(t)]); }
	body.push([-200, 0]);
	return { tail, body };
}

// IoU of the 0.5-thresholded masks (what "the silhouette" means; the soft IoU also counts the reference's resampling noise)
export function binIoU(c) {
	let inter = 0, uni = 0;
	for (let i = 0; i < c.length; i++) {
		if (RX0 + (i % RW) < XMIN) continue;
		const a = c[i] >= 0.5, b = ref.cov[i] >= 0.5;
		if (a && b) inter++;
		if (a || b) uni++;
	}
	return inter / uni;
}
// SVG path in the component's coordinates: x unchanged, y = bottom line at H (y_fit + H), shape top at -8
export function svgPaths(p, H = 22) {
	const g = build(p);
	const f = (n) => String(+n.toFixed(2));
	const Y = (y) => y + H;
	const [s0, s1, s2] = g.segs;
	const pt = (q) => `${f(q[0])} ${f(Y(q[1]))}`;
	const curve = `M0 ${f(Y(g.S0[1]))}C${pt(s0.p1)} ${pt(s0.p2)} ${pt(s0.p3)}C${pt(s1.p1)} ${pt(s1.p2)} ${pt(s1.p3)}C${pt(s2.p1)} ${pt(s2.p2)} ${pt(s2.p3)}`;
	// after the join the shape follows the body's own corner ellipse out to the left of the svg box, so no edge of the shape
	// (and no drop shadow) shows inside the box other than the real outline
	const yAtXl = -p[1] + p[1] * Math.sqrt(1 - Math.min(1, (p[0] + g.xl) / p[0]) ** 2);
	const shape = `M${f(g.xl)} -8H0V${f(Y(g.S0[1]))}${curve.slice(curve.indexOf('C'))}A${f(p[0])} ${f(p[1])} 0 0 1 ${f(g.xl)} ${f(Y(yAtXl))}Z`;
	return { shape, curve, corner: `${f(p[0])}px ${f(p[1])}px`, minX: g.xl, maxX: Math.max(...g.tail.map((q) => q[0])) };
}

const args = process.argv.slice(2);
if (import.meta.url === new URL(process.argv[1], 'file:///').href || process.argv[1]?.endsWith('fit-tail.mjs')) {
	const old = raster(oldGeom());
	const od = maxDev(old);
	console.log(`BEFORE  IoU=${iou(old).toFixed(4)}  maxDev=${od.worst.toFixed(3)}pt at ${JSON.stringify(od.where)}`);
	if (args.includes('--show')) {
		const { params } = JSON.parse(fs.readFileSync(new URL('./tail-fit.json', import.meta.url), 'utf8'));
		const c = raster(build(params));
		console.log(`AFTER   soft IoU=${iou(c).toFixed(4)}  binary IoU=${binIoU(c).toFixed(4)}  maxDev=${maxDev(c).worst.toFixed(3)}pt`);
		console.log(`BEFORE  binary IoU=${binIoU(old).toFixed(4)}`);
		const perfect = Float64Array.from(ref.cov, (v) => (v >= 0.5 ? 1 : 0));
		console.log(`ceiling soft IoU (a perfect silhouette vs the noisy reference) = ${iou(perfect).toFixed(4)}`);
		console.log(JSON.stringify(svgPaths(params), null, 1));
	} else if (!args.includes('--eval')) {
		let rng = (() => { let s = +(args[args.indexOf('--seed') + 1] || 7); return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 4294967296); })();
		let best = { x: START, f: loss(START) };
		for (let round = 0; round < 14; round++) {
			const x0 = round === 0 ? best.x : best.x.map((v, i) => v + (rng() - 0.5) * (HI[i] - LO[i]) * 0.06 * (round % 3 === 0 ? 2 : 1));
			const step = HI.map((h, i) => (h - LO[i]) * 0.04);
			const r = nelderMead(loss, clamp(x0), step, 900);
			if (r.f < best.f) best = { x: clamp(r.x), f: r.f };
			const g = build(best.x), c = raster(g);
			console.log(`round ${round}  loss=${best.f.toFixed(5)}  IoU=${iou(c).toFixed(4)}  maxDev=${maxDev(c).worst.toFixed(3)}`);
		}
		const g = build(best.x), c = raster(g);
		console.log('PARAMS', JSON.stringify(Object.fromEntries(NAMES.map((k, i) => [k, +best.x[i].toFixed(3)]))));
		fs.writeFileSync(new URL('./tail-fit.json', import.meta.url), JSON.stringify({ params: best.x, iou: iou(c), maxDev: maxDev(c).worst }));
	}
}

// Rebuilds doodles/wallpaper-tile.svg from the motif groups in doodles/raw/wallpaper-tile.svg.
// Staggered (hex-like) layout, seeded jitter, rotation +-15deg, scale 0.85-1.1, wrap-around copies so the tile repeats seamlessly.
import fs from 'node:fs';
const here = new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const s = fs.readFileSync(here + 'doodles/raw/wallpaper-tile.svg', 'utf8');
const SEED = +(process.env.SEED || 18);
let a = SEED >>> 0;
const rnd = () => { a |= 0; a = a + 0x6D2B79F5 | 0; let t = Math.imul(a ^ a >>> 15, 1 | a); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; };

const W = 4358;
const raw = [...s.matchAll(/<path\b[^>]*?\/>/g)].map(m => m[0]).slice(1); // drop background rect
const paths = raw.map(p => {
  const d = p.match(/ d="([^"]+)"/)[1], fill = p.match(/fill="([^"]+)"/)[1];
  const n = d.match(/-?\d+(\.\d+)?/g).map(Number);
  let x0 = 1e9, y0 = 1e9, x1 = -1e9, y1 = -1e9;
  for (let k = 0; k + 1 < n.length; k += 2) { x0 = Math.min(x0, n[k]); x1 = Math.max(x1, n[k]); y0 = Math.min(y0, n[k + 1]); y1 = Math.max(y1, n[k + 1]); }
  const m = fill.match(/rgb\((\d+),(\d+),(\d+)\)/); const [r, g, b] = m.slice(1).map(Number);
  const kind = (r > 235 && g > 235 && b > 235) ? 'paper' : (r > 180 && r - b > 60 && g < 175) ? 'accent' : 'ink';
  return { d: d.replace(/(\d+\.\d{1})\d+/g, '$1'), kind, x0, y0, x1, y1 };
});
// cluster: union-find on bbox proximity (gap <= 30)
const par = paths.map((_, i) => i); const find = i => par[i] === i ? i : (par[i] = find(par[i]));
const G = 30;
for (let i = 0; i < paths.length; i++) for (let j = i + 1; j < paths.length; j++) {
  const p = paths[i], q = paths[j];
  if (p.x0 - G <= q.x1 && q.x0 - G <= p.x1 && p.y0 - G <= q.y1 && q.y0 - G <= p.y1) par[find(j)] = find(i);
}
const byRoot = new Map();
paths.forEach((p, i) => { const r = find(i); if (!byRoot.has(r)) byRoot.set(r, { paths: [], x0: 1e9, y0: 1e9, x1: -1e9, y1: -1e9 }); const m = byRoot.get(r); m.paths.push(p); m.x0 = Math.min(m.x0, p.x0); m.y0 = Math.min(m.y0, p.y0); m.x1 = Math.max(m.x1, p.x1); m.y1 = Math.max(m.y1, p.y1); });
const motifs = [...byRoot.values()];
for (const m of motifs) { m.cx = (m.x0 + m.x1) / 2; m.cy = (m.y0 + m.y1) / 2; m.w = m.x1 - m.x0; m.h = m.y1 - m.y0; m.r = Math.hypot(m.w, m.h) / 2; }
console.log('motifs', motifs.length, motifs.map(m => `${Math.round(m.w)}x${Math.round(m.h)}`).join(' '));

const COLS = 7, ROWS = 8, cw = W / COLS, rh = W / ROWS;
const cells = [];
for (let r = 0; r < ROWS; r++) for (let c = 0; c < COLS; c++) cells.push({ r, c, x: (c + (r % 2 ? 0.5 : 0) + 0.5) * cw, y: (r + 0.5) * rh });
// assign motif types: least used first, never equal to an already-placed neighbour (wrap aware)
const grid = {}; const use = motifs.map(() => 0);
const key = (r, c) => `${(r + ROWS) % ROWS},${(c + COLS) % COLS}`;
const order = cells.map((_, i) => i).sort(() => rnd() - 0.5);
for (const i of order) {
  const { r, c } = cells[i]; const odd = r % 2;
  const nb = [[r, c - 1], [r, c + 1], [r - 1, c - 1 + odd], [r - 1, c + odd], [r + 1, c - 1 + odd], [r + 1, c + odd], [r - 2, c], [r + 2, c]].map(([rr, cc]) => grid[key(rr, cc)]);
  const cand = motifs.map((_, k) => k).filter(k => !nb.includes(k));
  const min = Math.min(...cand.map(k => use[k]));
  const pool = cand.filter(k => use[k] === min);
  const k = pool[Math.floor(rnd() * pool.length)];
  grid[key(r, c)] = k; use[k]++;
}
const attr = p => p.kind === 'ink' ? 'currentColor' : p.kind === 'accent' ? 'var(--doodle-accent, #E8735A)' : 'var(--doodle-paper, transparent)';
const out = []; let placed = 0, copies = 0; const done = [];
const wd = (p, q) => { let dx = Math.abs(p.x - q.x), dy = Math.abs(p.y - q.y); dx = Math.min(dx, W - dx); dy = Math.min(dy, W - dy); return Math.hypot(dx, dy); };
let worst = 1e9;
for (const i of order) {
  const cell = cells[i]; const m = motifs[grid[key(cell.r, cell.c)]];
  const rot = ((rnd() - 0.5) * 2 * 15).toFixed(1), sc = +(0.85 + rnd() * 0.25).toFixed(3); const rad = m.r * sc * 0.9;
  // best-candidate: among 40 jittered positions keep the one with the largest clearance to what is already placed
  let best = null;
  for (let t = 0; t < 40; t++) {
    const x = ((cell.x + (rnd() - 0.5) * 2 * cw * 0.22) % W + W) % W, y = ((cell.y + (rnd() - 0.5) * 2 * rh * 0.30) % W + W) % W;
    const clr = Math.min(1e9, ...done.map(o => wd({ x, y }, o) - rad - o.rad));
    if (!best || clr > best.clr) best = { x, y, clr };
  }
  worst = Math.min(worst, best.clr);
  const { x, y } = best; done.push({ x, y, rad }); placed++;
  const body = m.paths.map(p => `<path fill="${attr(p)}" d="${p.d}"/>`).join('');
  for (const ox of [-W, 0, W]) for (const oy of [-W, 0, W]) {
    const px = x + ox, py = y + oy;
    if (px + rad < 0 || px - rad > W || py + rad < 0 || py - rad > W) continue;
    if (ox || oy) copies++;
    out.push(`<g transform="translate(${px.toFixed(0)} ${py.toFixed(0)}) rotate(${rot}) scale(${sc}) translate(${-m.cx.toFixed(0)} ${-m.cy.toFixed(0)})">${body}</g>`);
  }
}
let hole = 0; for (let gx = 0; gx < W; gx += 70) for (let gy = 0; gy < W; gy += 70) hole = Math.max(hole, Math.min(...done.map(o => wd({ x: gx, y: gy }, o) - o.rad))); console.log('min clearance px', worst.toFixed(0), 'largest empty gap radius', hole.toFixed(0));const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${W} ${W}" fill="none">${out.join('')}</svg>\n`;
fs.writeFileSync(here + 'doodles/wallpaper-tile.svg', svg);
console.log({ placed, wrapCopies: copies, kb: (svg.length / 1024).toFixed(0), uses: use.join(',') });





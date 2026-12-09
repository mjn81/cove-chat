// Cleans raw Recraft SVGs (data): drops metadata/background, maps colours to theme variables.
import fs from 'node:fs';
import path from 'node:path';
const root = new URL('../doodles/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const rawDir = path.join(root, 'raw');
const PAPER = process.env.PAPER || 'var(--doodle-paper, transparent)';
for (const f of fs.readdirSync(rawDir).filter(x => x.endsWith('.svg') && !/-v\d/.test(x) && x !== 'wallpaper-tile.svg' && (!process.env.ONLY || x === process.env.ONLY))) {
  let s = fs.readFileSync(path.join(rawDir, f), 'utf8');
  const vb = s.match(/viewBox="([^"]+)"/)[1];
  const [, , W, H] = vb.split(/\s+/).map(Number);
  const paths = [...s.matchAll(/<path\b[^>]*?\/>/g)].map(m => m[0]);
  const out = [];
  let dropped = 0, ink = 0, acc = 0, paper = 0;
  for (const p of paths) {
    const d = p.match(/ d="([^"]+)"/)[1];
    const fill = p.match(/fill="([^"]+)"/)[1];
    let color;
    const m = fill.match(/rgb\((\d+),(\d+),(\d+)\)/);
    if (!m) { color = 'currentColor'; ink++; } else {
      const [r, g, b] = m.slice(1).map(Number);
      if (r > 235 && g > 235 && b > 235) {
        const nums = d.match(/-?\d+(\.\d+)?/g).map(Number);
        const covers = d.startsWith('M 0 0') && Math.max(...nums) >= Math.min(W, H) * 0.95 && nums.length <= 12;
        if (covers) { dropped++; continue; }
        color = PAPER; paper++;
      } else if (r > 180 && r - b > 60 && g < 175) { color = 'var(--doodle-accent, #E8735A)'; acc++; }
      else if (f === 'no-chat-open.svg' && r > 180 && g > 195 && b > 195) { color = 'var(--doodle-accent, #E8735A)'; acc++; } // light accent fill (the paper plane)
      else { color = 'currentColor'; ink++; }
    }
    out.push(`<path fill="${color}" d="${d.replace(/(\d+\.\d{1})\d+/g, '$1')}"/>`);
  }
  let outVb = vb;
  if (f !== 'wallpaper-tile.svg') { // crop the viewBox to the drawing (+ padding) so doodles fill their frame
    let x0 = 1e9, y0 = 1e9, x1 = -1e9, y1 = -1e9;
    for (const o of out) for (const m of o.matchAll(/(-?\d+(?:\.\d+)?) (-?\d+(?:\.\d+)?)/g)) { const x = +m[1], y = +m[2]; if (x > 0 && y > 0 && x <= W && y <= H) { x0 = Math.min(x0, x); x1 = Math.max(x1, x); y0 = Math.min(y0, y); y1 = Math.max(y1, y); } }
    const pad = 0.07 * Math.max(x1 - x0, y1 - y0), cx = (x0 + x1) / 2, cy = (y0 + y1) / 2;
    const w = x1 - x0 + 2 * pad, h = y1 - y0 + 2 * pad, side = f === 'not-found.svg' || f === 'connect.svg' ? null : Math.max(w, h);
    const ww = side || w, hh = side || h;
    outVb = [cx - ww / 2, cy - hh / 2, ww, hh].map(v => Math.round(v)).join(' ');
  }
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${outVb}" fill="none">${out.join('')}</svg>\n`;
  fs.writeFileSync(path.join(root, f), svg);
  console.log(f, { ink, accent: acc, paper, droppedBg: dropped, kb: (svg.length / 1024).toFixed(1) });
}


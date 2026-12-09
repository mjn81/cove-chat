// Analyse raw wallpaper tile: bbox per path, cluster into motifs.
import fs from 'node:fs';
const s = fs.readFileSync(new URL('../doodles/raw/wallpaper-tile.svg', import.meta.url), 'utf8'.replace('', ''));
const paths = [...s.matchAll(/<path\b[^>]*?\/>/g)].map(m => m[0]);
console.log('paths', paths.length);
const info = paths.map((p, i) => {
  const d = p.match(/ d="([^"]+)"/)[1], fill = p.match(/fill="([^"]+)"/)[1];
  const n = d.match(/-?\d+(\.\d+)?/g).map(Number);
  let x0 = 1e9, y0 = 1e9, x1 = -1e9, y1 = -1e9;
  for (let k = 0; k + 1 < n.length; k += 2) { x0 = Math.min(x0, n[k]); x1 = Math.max(x1, n[k]); y0 = Math.min(y0, n[k + 1]); y1 = Math.max(y1, n[k + 1]); }
  return { i, fill, x0, y0, x1, y1, len: d.length };
});
for (const p of info.slice(0, 80)) console.log(p.i, p.fill, [p.x0, p.y0, p.x1, p.y1].map(Math.round).join(','), p.len);

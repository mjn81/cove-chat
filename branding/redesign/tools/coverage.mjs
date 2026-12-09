// usage: node coverage.mjs id1 id2 ...  -> opaque pixel ratio (alpha-weighted) of each tile rendered at 360x740 (2x for accuracy)
import fs from 'node:fs';
import { createRequire } from 'node:module';
const here = decodeURIComponent(new URL('.', import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
const { chromium } = createRequire(here)(here + '../../../client-web/node_modules/.pnpm/playwright-core@1.65.1/node_modules/playwright-core');
const dir = here + '../../../client-web/src/assets/patterns/';
const ids = process.argv.slice(2);
const b = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
const p = await b.newPage();
await p.setContent('<body></body>');
const out = {};
for (const id of ids) {
  const uri = 'data:image/svg+xml;base64,' + fs.readFileSync(dir + id + '.svg').toString('base64');
  out[id] = await p.evaluate(async (u) => {
    const img = new Image(); img.src = u; await img.decode();
    const c = document.createElement('canvas'); c.width = 720; c.height = 1480;
    const g = c.getContext('2d'); g.drawImage(img, 0, 0, 720, 1480);
    const d = g.getImageData(0, 0, 720, 1480).data; let a = 0;
    for (let i = 3; i < d.length; i += 4) a += d[i];
    return a / 255 / (720 * 1480);
  }, uri);
}
await b.close();
const n = out.nature;
for (const [id, v] of Object.entries(out)) console.log(id.padEnd(10), (v * 100).toFixed(2) + '%', n ? 'ratio ' + (v / n).toFixed(2) : '');

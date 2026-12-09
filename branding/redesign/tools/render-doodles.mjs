// Renders cleaned doodles on light/dark backgrounds with playwright-core + system Edge. PW env = path to playwright-core.
import fs from 'node:fs'; import path from 'node:path'; import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright-core');
const base = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const names = fs.readdirSync(path.join(base, 'doodles')).filter(f => f.endsWith('.svg')).map(f => f.slice(0, -4));
const browser = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
const page = await browser.newPage({ viewport: { width: 640, height: 640 } });
for (const n of names) {
  const svg = fs.readFileSync(path.join(base, 'doodles', n + '.svg'), 'utf8');
  for (const [mode, bg, ink, acc] of [['light', '#F5EFE4', '#0F2A2E', '#E8735A'], ['dark', '#0C171B', '#E8F1EE', '#F08A6C']]) {
    await page.setContent(`<body style="margin:0;background:${bg};--doodle-accent:${acc};--doodle-paper:${bg};color:${ink};display:grid;place-items:center;height:640px"><div style="width:600px">${svg.replace('<svg ', '<svg style="width:100%;height:auto;display:block" ')}</div></body>`);
    await page.screenshot({ path: path.join(base, 'renders', `${n}-${mode}.png`) });
  }
}
await browser.close();

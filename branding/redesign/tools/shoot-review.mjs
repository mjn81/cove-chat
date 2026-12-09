import path from 'node:path'; import { createRequire } from 'node:module';
const { chromium } = createRequire(import.meta.url)(process.env.PW || 'playwright-core');
const base = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const browser = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
for (const w of [1280, 390]) for (const cs of ['light', 'dark']) {
  const ctx = await browser.newContext({ viewport: { width: w, height: 900 }, colorScheme: cs });
  const page = await ctx.newPage();
  await page.goto('file:///' + base.split(path.sep).join('/') + '/review.html'); await page.waitForTimeout(1200);
  const sw = await page.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
  console.log(w, cs, 'scrollWidth/innerWidth', sw.join('/'));
  await page.screenshot({ path: path.join(base, 'renders', `review2-${w}-${cs}.png`), fullPage: true });
  await ctx.close();
}
await browser.close();

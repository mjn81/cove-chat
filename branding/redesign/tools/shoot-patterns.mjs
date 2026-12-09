// Renders the wallpaper packs the way the web chat draws them: the style comes from the app's own chatBackgroundStyle() /
// CHAT_WALLPAPERS (loaded through Vite), applied to the same two layers ChatBackgroundPattern.tsx stacks (base, then the
// pattern as a CSS mask filled by the theme gradient), in light and dark with the default (cove) gradient.
//   node shoot-patterns.mjs [outDir] [id ...]
// Writes <id>-{light,dark}.png (the pack next to nature, an original), <id>-seam-{light,dark}.png (2x2 tiles, to check the seams)
// and contact-{light,dark}.png (every pack side by side).
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';

const here = decodeURIComponent(new URL('.', import.meta.url).pathname).replace(/^\/([A-Za-z]:)/, '$1');
const web = path.resolve(here, '../../../client-web');
const req = createRequire(web + '/');
const { chromium } = req(path.join(web, 'node_modules/.pnpm/playwright-core@1.65.1/node_modules/playwright-core'));
const { createServer } = req('vite');

const args = process.argv.slice(2);
const out = path.resolve(args[0] || path.join(here, '../qa-web/patterns-v3'));
fs.mkdirSync(out, { recursive: true });
const NEW = ['cove', 'botanical', 'mythic', 'memphis', 'city', 'studio', 'science'];
const ids = args.length > 1 ? args.slice(1) : NEW;
const ORIGINALS = ['nature', 'animals'];

const vite = await createServer({ root: web, appType: 'custom', server: { middlewareMode: true }, logLevel: 'silent' });
const { CHAT_WALLPAPERS, patternFillCss, chatBaseCss } = await vite.ssrLoadModule('/src/domains/themes/data/chat-gradients.ts');
const { chatBackgroundStyle } = await vite.ssrLoadModule('/src/domains/themes/utils/chat-background-style.ts');

const dataUrl = (id) => 'data:image/svg+xml;base64,' + fs.readFileSync(path.join(web, 'src/assets/patterns', id + '.svg')).toString('base64');
const kebab = (k) => k.replace(/[A-Z]/g, (c) => '-' + c.toLowerCase());
function layer(id, mode, w, h, tilesW = 1, tilesH = 1) {
	const wp = CHAT_WALLPAPERS.cove[mode];
	// the layer is the viewport-sized div of ChatBackgroundPattern; the style (mask, size, repeat, fill, opacity) is the app's
	const st = chatBackgroundStyle({ type: 'pattern', pattern: id }, { strength: 0.035, patternUrl: dataUrl(id) });
	const css = Object.entries(st).map(([k, v]) => `${kebab(k)}:${v}`).join(';');
	return `<div style="position:relative;width:${w}px;height:${h}px;overflow:hidden;background:${chatBaseCss(wp)};--chat-pattern-fill:${patternFillCss(wp)};--chat-pattern-opacity:${wp.opacity}"><div style="position:absolute;top:0;left:0;width:${w}px;height:${h}px;${css}"></div></div>`;
}
const browser = await chromium.launch({ executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' });
async function shot(file, cells, w, h, bg) {
	const page = await browser.newPage({ viewport: { width: cells.length * (w + 20) + 20, height: h + 40 } });
	await page.setContent(`<body style="margin:0;background:${bg};display:flex;gap:20px;padding:20px">${cells.join('')}</body>`);
	await page.waitForTimeout(300);
	await page.screenshot({ path: path.join(out, file) });
	await page.close();
}
for (const mode of ['light', 'dark']) {
	const bg = mode === 'light' ? '#999' : '#444';
	for (const id of ids) {
		await shot(`${id}-${mode}.png`, [layer(id, mode, 360, 740), layer(ORIGINALS[0], mode, 360, 740)], 360, 740, bg);
		await shot(`${id}-seam-${mode}.png`, [layer(id, mode, 720, 1480)], 720, 1480, bg);
	}
	await shot(`contact-${mode}.png`, [...ids, ...ORIGINALS].map((id) => layer(id, mode, 360, 740)), 360, 740, bg);
}
await browser.close();
await vite.close();
console.log('wrote', out);

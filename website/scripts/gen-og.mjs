// Generates the social preview image (1200x630) and the app icons from the brand assets.
// Run with `pnpm gen:og` after changing the tagline or branding; the PNGs are committed.
// Layout is built with satori (text becomes vector paths, so no system fonts are needed) and rasterised with sharp.
// Keep the logo, name and tagline inside the central 630px column so square crops stay intact.
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import satori from 'satori';
import sharp from 'sharp';

const require = createRequire(import.meta.url);
const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const font = (w) => readFileSync(require.resolve(`@fontsource/inter/files/inter-latin-${w}-normal.woff`));
const fonts = [500, 600, 800].map((weight) => ({ name: 'Inter', data: font(weight), weight, style: 'normal' }));

// Palette from client-web/src/index.css (default dark theme).
const C = { bg: '#201E1D', fg: '#EDEAE8', muted: '#B2ACA9', primary: '#DE8A73', card: '#2B2827', border: '#434140' };

const markSvg = readFileSync(resolve(root, '../branding/cove-mark.svg'), 'utf8');
const markUri = `data:image/svg+xml;base64,${Buffer.from(markSvg).toString('base64')}`;

const h = (style, children) => ({ type: 'div', props: { style: { display: 'flex', ...style }, children } });
const abs = (style) => ({ position: 'absolute', ...style });
// Quiet conversation motif: empty bubbles, no text, so nothing reads as a fake screenshot.
const bubble = (style) => h(abs({ height: 56, borderRadius: 28, ...style }), []);

const tree = h(
  {
    width: 1200,
    height: 630,
    position: 'relative',
    flexDirection: 'column',
    alignItems: 'center',
    justifyContent: 'center',
    background: C.bg,
    fontFamily: 'Inter',
    overflow: 'hidden',
    backgroundImage: 'radial-gradient(circle at 50% 46%, rgba(222,138,115,0.20) 0px, rgba(222,138,115,0) 430px)',
  },
  [
    // Side motif, outside the central square.
    bubble({ left: 70, top: 150, width: 250, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ left: 70, top: 226, width: 170, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ right: 70, top: 380, width: 250, background: 'rgba(222,138,115,0.26)', borderBottomRightRadius: 10 }),
    bubble({ right: 70, top: 456, width: 150, background: 'rgba(222,138,115,0.26)', borderBottomRightRadius: 10 }),
    { type: 'img', props: { src: markUri, width: 176, height: 176, style: { marginBottom: 26 } } },
    h({ fontSize: 136, fontWeight: 800, color: C.fg, letterSpacing: -5, lineHeight: 1 }, 'Cove'),
    h({ fontSize: 42, fontWeight: 600, color: C.primary, marginTop: 22, letterSpacing: -0.5 }, 'Self-hosted encrypted chat'),
    h(abs({ bottom: 44, left: 0, right: 0, justifyContent: 'center', fontSize: 27, fontWeight: 500, color: C.muted, letterSpacing: 0.2 }), 'Your community. Your server. Your keys.'),
  ],
);

const svg = await satori(tree, { width: 1200, height: 630, fonts });
await sharp(Buffer.from(svg)).png({ compressionLevel: 9, palette: true, quality: 100, colours: 256, dither: 1 }).toFile(resolve(root, 'public/og.png'));
await sharp(resolve(root, '../branding/cove-icon-512.png')).resize(180, 180).png().toFile(resolve(root, 'public/apple-touch-icon.png'));
await sharp(resolve(root, '../branding/cove-icon-512.png')).resize(192, 192).png().toFile(resolve(root, 'public/icon-192.png'));
await sharp(resolve(root, '../branding/cove-icon-512.png')).png().toFile(resolve(root, 'public/icon-512.png'));
console.log('og.png, apple-touch-icon.png, icon-192.png, icon-512.png written');

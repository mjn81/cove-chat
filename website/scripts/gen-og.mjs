// Generates the social preview image (1200x630) and the app icons from the brand mark (src/assets/cove-mark*.svg).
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

// Palette "Harbour Blue" (dark): see src/styles/tokens.css. `accent` is the light link blue, readable on the dark ground.
const C = { bg: '#0D131B', fg: '#E9EDF1', muted: '#9AA6B6', accent: '#8EB1D7', card: '#151E2B', border: '#273445' };
const PRIMARY = { light: '#2E5E8C', dark: '#3A6EA5' };

// Brand rule: the mark's shape and white waves never change; the bubble takes the palette's primary.
const markSvg = readFileSync(resolve(root, 'src/assets/cove-mark-dark.svg'), 'utf8');
// App icon (home screen, PWA): primary rounded square, white bubble, waves in the square's colour.
const iconSvg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128"><rect width="128" height="128" rx="28" fill="${PRIMARY.light}"/><g transform="translate(24 24) scale(1.25)"><path d="M22 6H42C54 6 60 12 60 22V32C60 43 54 49 42 49H30L16 59V48.5C9 46 4 40 4 32V22C4 12 10 6 22 6z" fill="#FFFFFF"/><g fill="none" stroke="${PRIMARY.light}" stroke-width="4" stroke-linecap="round"><path d="M16 23q4-5 8 0t8 0t8 0t8 0"/><path d="M21 33q2.75-4 5.5 0t5.5 0t5.5 0t5.5 0"/></g></g></svg>`;
const icon = (size) => sharp(Buffer.from(iconSvg), { density: 384 }).resize(size, size).png();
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
    backgroundImage: 'radial-gradient(circle at 50% 46%, rgba(58,110,165,0.28) 0px, rgba(58,110,165,0) 430px)',
  },
  [
    // Side motif, outside the central square.
    bubble({ left: 70, top: 150, width: 250, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ left: 70, top: 226, width: 170, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ right: 70, top: 380, width: 250, background: 'rgba(58,110,165,0.34)', borderBottomRightRadius: 10 }),
    bubble({ right: 70, top: 456, width: 150, background: 'rgba(58,110,165,0.34)', borderBottomRightRadius: 10 }),
    { type: 'img', props: { src: markUri, width: 176, height: 176, style: { marginBottom: 26 } } },
    h({ fontSize: 136, fontWeight: 800, color: C.fg, letterSpacing: -5, lineHeight: 1 }, 'Cove'),
    h({ fontSize: 42, fontWeight: 600, color: C.accent, marginTop: 22, letterSpacing: -0.5 }, 'Self-hosted encrypted chat'),
    h(abs({ bottom: 44, left: 0, right: 0, justifyContent: 'center', fontSize: 27, fontWeight: 500, color: C.muted, letterSpacing: 0.2 }), 'Your community. Your server. Your keys.'),
  ],
);

const svg = await satori(tree, { width: 1200, height: 630, fonts });
await sharp(Buffer.from(svg)).png({ compressionLevel: 9, palette: true, quality: 100, colours: 256, dither: 1 }).toFile(resolve(root, 'public/og.png'));
await icon(180).toFile(resolve(root, 'public/apple-touch-icon.png'));
await icon(192).toFile(resolve(root, 'public/icon-192.png'));
await icon(512).toFile(resolve(root, 'public/icon-512.png'));
console.log('og.png, apple-touch-icon.png, icon-192.png, icon-512.png written');

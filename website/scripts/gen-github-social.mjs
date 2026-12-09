// Generates the GitHub repository social preview (1280x640, branding/github-social-preview.png) in the same style as og.png.
// Run with `pnpm gen:social`; the PNG is committed and uploaded by hand in the repo's Settings > Social preview.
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
const markUri = `data:image/svg+xml;base64,${Buffer.from(markSvg).toString('base64')}`;

const h = (style, children) => ({ type: 'div', props: { style: { display: 'flex', ...style }, children } });
const abs = (style) => ({ position: 'absolute', ...style });
const bubble = (style) => h(abs({ height: 56, borderRadius: 28, ...style }), []);

// GitHub crops the social image unevenly in some views: keep everything inside the central 640px column.
const tree = h(
  {
    width: 1280,
    height: 640,
    position: 'relative',
    flexDirection: 'column',
    alignItems: 'center',
    justifyContent: 'center',
    background: C.bg,
    fontFamily: 'Inter',
    overflow: 'hidden',
    backgroundImage: 'radial-gradient(circle at 50% 46%, rgba(58,110,165,0.28) 0px, rgba(58,110,165,0) 440px)',
  },
  [
    bubble({ left: 80, top: 150, width: 260, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ left: 80, top: 226, width: 180, background: C.card, border: `2px solid ${C.border}`, borderBottomLeftRadius: 10 }),
    bubble({ right: 80, top: 390, width: 260, background: 'rgba(58,110,165,0.34)', borderBottomRightRadius: 10 }),
    bubble({ right: 80, top: 466, width: 160, background: 'rgba(58,110,165,0.34)', borderBottomRightRadius: 10 }),
    { type: 'img', props: { src: markUri, width: 150, height: 150, style: { marginBottom: 20 } } },
    h({ fontSize: 120, fontWeight: 800, color: C.fg, letterSpacing: -4, lineHeight: 1 }, 'Cove'),
    h({ fontSize: 40, fontWeight: 600, color: C.accent, marginTop: 18, letterSpacing: -0.5 }, 'Self-hosted encrypted chat'),
    h({ fontSize: 28, fontWeight: 500, color: C.muted, marginTop: 26, letterSpacing: 0.2 }, 'Your community. Your server. Your keys.'),
  ],
);

const svg = await satori(tree, { width: 1280, height: 640, fonts });
const out = resolve(root, '../branding/github-social-preview.png');
await sharp(Buffer.from(svg)).png({ compressionLevel: 9, palette: true, quality: 100, colours: 256, dither: 1 }).toFile(out);
console.log('github-social-preview.png written');

// Builds the landing artboard: injects checked palettes and the Cove doodles,
// cropping each doodle's viewBox to its drawing and dropping stray accent dots.
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const doodles = 'D:/Projects/NodeTalk/branding/redesign/doodles';
const bboxes = JSON.parse(readFileSync(join(here, 'bboxes.json'), 'utf8'));
// path indices (document order) of stray accent dots to remove
const strip = { 'one-binary': [6], 'empty-conversations': [3] };

let html = readFileSync(join(here, 'src/Main.template.html'), 'utf8');
const pals = JSON.parse(readFileSync('D:/Projects/NodeTalk/branding/redesign/palettes/palettes.json', 'utf8'));
const keep = ['background', 'card', 'secondary', 'border', 'foreground', 'mutedForeground', 'primary', 'primaryForeground', 'link', 'coral', 'coralForeground'];
const pick = (o) => Object.fromEntries(keep.map((k) => [k, o[k]]));
const PAL = Object.fromEntries((Array.isArray(pals) ? pals : Object.values(pals)).map((p) => [p.letter, { light: pick(p.light), dark: pick(p.dark) }]));
html = html.replace('@@PALETTES@@', JSON.stringify(PAL));

html = html.replace(/@@([a-z-]+)@@/g, (_, name) => {
  let svg = readFileSync(join(doodles, `${name}.svg`), 'utf8').trim();
  svg = svg.replace(/<\?xml[^>]*>/, '').replace(/<!--[\s\S]*?-->/g, '');
  if (strip[name]) {
    let i = -1;
    svg = svg.replace(/<path\b[^>]*?(\/>|><\/path>)/g, (m) => (strip[name].includes(++i) ? '' : m));
  }
  const b = bboxes[name];
  if (b) {
    const pad = Math.round(Math.max(b[2], b[3]) * 0.02);
    svg = svg.replace(/viewBox="[^"]*"/, `viewBox="${b[0] - pad} ${b[1] - pad} ${b[2] + 2 * pad} ${b[3] + 2 * pad}"`);
  }
  // self-closing tags are not allowed in the canvas format: expand them
  svg = svg.replace(/<(path|circle|ellipse|rect|polygon|polyline|line)([^>]*?)\s*\/>/g, '<$1$2></$1>');
  svg = svg.replace('<svg ', '<svg aria-hidden="true" preserveAspectRatio="xMidYMid meet" ');
  return svg;
});
mkdirSync(join(here, 'out/project'), { recursive: true });
writeFileSync(join(here, 'out/project/Main.dc.html'), html);
const canvas = {
  v: 3,
  createdOnFiles: { v: 1, at: '2026-12-08T23:45:00Z' },
  title: 'Cove landing redesign',
  launch: { view: 'canvas' },
  pages: [],
  boards: { 'Main.dc.html': { x: 0, y: 0, w: 1440, h: Number(process.env.H || 6400), title: 'Landing', expand: 'fill' } },
  order: ['Main.dc.html'],
  notes: {},
  designSystems: [],
};
writeFileSync(join(here, 'out/project/canvas.json'), JSON.stringify(canvas, null, 2));
console.log('Main.dc.html', html.length, 'chars; leftover markers:', (html.match(/@@/g) || []).length);

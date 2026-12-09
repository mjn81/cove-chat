// Prepares the landing doodles: crops each drawing's viewBox to its bounding box and drops the stray accent dots.
// Usage: node scripts/gen-doodles.mjs <doodles-dir>   (the directory holding landing-cove.svg, bboxes.json, ...)
// Output: src/assets/doodles/<name>.svg, inlined by components/landing/Doodle.astro so they follow the theme.
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const src = resolve(process.argv[2] ?? '');
const out = join(dirname(fileURLToPath(import.meta.url)), '../src/assets/doodles');
const names = ['landing-cove', 'encrypted-devices', 'empty-conversations', 'calls', 'one-binary', 'channel-welcome', 'languages', 'platforms', 'no-friends', 'connect'];
// Path indices (document order) of stray accent dots to remove.
// empty-conversations 1-2: the coral pebble on the sand; no-friends 6: the coral spot on the gull (owner: no stray coloured blobs).
const strip = { 'one-binary': [6], 'empty-conversations': [1, 2, 3], 'no-friends': [6] };
// Path indices (document order, after stripping) that get a class for the idle animations in landing.css.
const classes = { 'landing-cove': { 9: 'lamp', 25: 'gull g1', 26: 'gull g2' } };
// Consecutive path ranges wrapped in <g class> so they move together.
const wraps = { 'landing-cove': [[20, 22, 'boat']] };
const bboxes = JSON.parse(readFileSync(join(src, 'bboxes.json'), 'utf8'));

mkdirSync(out, { recursive: true });
for (const name of names) {
  let svg = readFileSync(join(src, `${name}.svg`), 'utf8').trim();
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
  // Every path gets pathLength="1" (so the reveal can draw it with one dash) plus any animation class.
  let n = -1;
  svg = svg.replace(/<path(?=[\s>])/g, () => {
    n++;
    const cls = classes[name]?.[n];
    let tag = `<path pathLength="1"${cls ? ` class="${cls}"` : ''}`;
    for (const [from, to, c] of wraps[name] ?? []) {
      if (n === from) tag = `<g class="${c}">${tag}`;
      if (n === to) tag = `${tag}@@CLOSE@@`;
    }
    return tag;
  });
  // close wrapped groups after the element that ends the range
  svg = svg.replace(/(<path pathLength="1"[^>]*?)@@CLOSE@@([^>]*?(\/>|><\/path>))/g, '$1$2</g>');
  svg = svg.replace('<svg ', '<svg aria-hidden="true" focusable="false" preserveAspectRatio="xMidYMid meet" ');
  writeFileSync(join(out, `${name}.svg`), svg + '\n');
  console.log(name, svg.length);
}

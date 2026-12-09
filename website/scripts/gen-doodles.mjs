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
const strip = { 'one-binary': [6], 'empty-conversations': [3] };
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
  svg = svg.replace('<svg ', '<svg aria-hidden="true" focusable="false" preserveAspectRatio="xMidYMid meet" ');
  writeFileSync(join(out, `${name}.svg`), svg + '\n');
  console.log(name, svg.length);
}

// Closes the string-shaped slit that fix-chat-start.mjs left in the two cup-body knock-out fills (paths 1 and 2 of
// doodles/chat-start.svg). In light themes the slit shows as faint lines inside the cups. Each fill gets a morphological
// closing (grow, then shrink by the same amount, mitred), which fills the slit and leaves the rest of the shape alone.
//   node fill-chat-start-cups.mjs
import fs from 'node:fs';
import path from 'node:path';
import { paper } from '../../../packages/cove-icons/scripts/geom.mjs';
import { PaperOffset } from '../../../packages/cove-icons/node_modules/paperjs-offset/dist/index.mjs';

const root = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const file = path.join(root, 'doodles/chat-start.svg');
let svg = fs.readFileSync(file, 'utf8');
const tags = [...svg.matchAll(/<path\b[^>]*?\/>/g)].map((m) => m[0]);
const R = Number(process.env.R || 70);
for (const idx of [1, 2]) {
	const d = tags[idx].match(/ d="([^"]+)"/)[1];
	const shape = new paper.CompoundPath({ pathData: d, insert: false });
	const grown = PaperOffset.offset(shape, R, { join: 'miter', insert: false });
	const closed = PaperOffset.offset(grown, -R, { join: 'miter', insert: false });
	const out = closed.pathData.replace(/(\d+\.\d)\d+/g, '$1');
	svg = svg.replace(tags[idx], tags[idx].replace(/ d="[^"]+"/, ` d="${out}"`));
}
fs.writeFileSync(file, svg);
console.log('closed cup fills 1, 2 with R =', R);

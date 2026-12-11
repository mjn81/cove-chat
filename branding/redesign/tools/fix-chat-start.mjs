// Rebuilds the string of the chat-start doodle so it hangs from the BOTTOMS of the two cups (a real cup telephone).
// Reads doodles/raw/chat-start-v1.svg (the Recraft original), cuts the old string out of the big ink outline, adds a new
// string (a filled shape of the same thickness, rounded ends, a small knot at each cup) and writes doodles/raw/chat-start.svg.
//   node fix-chat-start.mjs
import fs from 'node:fs';
import path from 'node:path';
// Needs paper and paperjs-offset (npm i --no-save paper paperjs-offset); they used to come from packages/cove-icons.
import paper from 'paper';
import { PaperOffset } from 'paperjs-offset';
paper.setup(new paper.Size(10, 10));

const root = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const rawDir = path.join(root, 'doodles/raw');
const src = fs.readFileSync(path.join(rawDir, 'chat-start-v1.svg'), 'utf8');
const K = 4358 / 800; // 800px preview space -> 4358 svg space
const P = (x, y) => new paper.Point(x * K, y * K);

const pathTags = [...src.matchAll(/<path\b[^>]*?\/>/g)].map((m) => m[0]);
const inkIdx = 1; // the single big ink outline (cups, bubbles' tails, string)
const d1 = pathTags[inkIdx].match(/ d="([^"]+)"/)[1];
let ink = new paper.CompoundPath({ pathData: d1, insert: false });

// Cut region: the old string, but not the cup walls it crosses. Wall edges measured on the raster (800px space, ~9px thick).
const loL = (y) => 299.3 - 0.273 * (y - 400); // right wall of the left cup: [loL, loL + 9]
const loR = (y) => 495.0 + 0.255 * (y - 400); // left wall of the right cup: [loR, loR + 8.8]
const M = 0.5; // leave the wall ink untouched
const quad = (xa, xb, ya, yb) => new paper.Path({ segments: [P(xa(ya), ya), P(xb(ya), ya), P(xb(yb), yb), P(xa(yb), yb)], closed: true, insert: false });
const Y0 = 425, Y1 = 495;
const cuts = [
  quad(() => 205, (y) => loL(y) - M, Y0, Y1),
  quad((y) => loL(y) + 9 + M, (y) => loR(y) - M, Y0, Y1),
  quad((y) => loR(y) + 8.8 + M, () => 600, Y0, Y1),
];
for (const c of cuts) ink = ink.subtract(c, { insert: false });

// New string: quadratic curve from the middle of the left cup's base to the middle of the right cup's base.
const a = P(220, 536), b = P(582, 536), ctrl = P(400, 609);
const curve = new paper.Path({ insert: false });
curve.moveTo(a);
curve.quadraticCurveTo(ctrl, b);
const W = 9.5 * K; // line weight of the art
const stroke = PaperOffset.offsetStroke(curve, W / 2, { cap: 'round', join: 'round', insert: false });
let out = ink.unite(stroke, { insert: false });
for (const pt of [a, b]) out = out.unite(new paper.Path.Circle({ center: pt, radius: W * 0.8, insert: false }), { insert: false });
const d = out.pathData.replace(/(\d+\.\d{2})\d+/g, '$1');

const fixed = src.replace(pathTags[inkIdx], pathTags[inkIdx].replace(/ d="[^"]+"/, ` d="${d}"`));
fs.writeFileSync(path.join(rawDir, 'chat-start.svg'), fixed);
console.log('wrote chat-start.svg', Math.round(d.length / 1024) + ' KB path');

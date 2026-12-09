// Palette verification: WCAG contrast + OKLab lightness separation under colour-vision-deficiency simulation.
// Usage: node palette-check.mjs [--json out.json]
import fs from 'node:fs';

export const LIGHT = {
  background: '#F5EFE4', card: '#FBF7EE', secondary: '#EDE5D6', accent: '#E4DACA', border: '#D8CDB9', input: '#8C8270',
  foreground: '#0F2A2E', mutedForeground: '#55625F', primary: '#18695E', primaryForeground: '#FBF7EE',
  link: '#17675C', coral: '#EC8266', coralForeground: '#0F2A2E', destructive: '#9E1F1F', success: '#277B4C', warning: '#8A5A00',
  mentionBg: '#F8DEAE', mentionFg: '#7A4800', own: '#C2E3D9', ownBorder: '#8FC2B4', ownFg: '#0F2A2E',
  incoming: '#FBF7EE', incomingBorder: '#CFC4AF',
};
export const DARK = {
  background: '#0C171B', card: '#13232A', secondary: '#1A2E35', accent: '#22393F', border: '#24393F', input: '#5E7A80',
  foreground: '#E8F1EE', mutedForeground: '#9BB0AC', primary: '#1F7A6A', primaryForeground: '#F4F8F6',
  link: '#5FCDBB', coral: '#F29A7E', coralForeground: '#0C171B', destructive: '#E8505E', success: '#5CC48F', warning: '#FAD27E',
  mentionBg: '#47381A', mentionFg: '#FAD27E', own: '#1C5E57', ownBorder: '#154A44', ownFg: '#F4F8F6',
  incoming: '#13232A', incomingBorder: '#2C474E',
};

const hex2rgb = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255);
const lin = c => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
const delin = c => { c = Math.min(1, Math.max(0, c)); return c <= 0.0031308 ? c * 12.92 : 1.055 * c ** (1 / 2.4) - 0.055; };
export const lum = h => { const [r, g, b] = hex2rgb(h).map(lin); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
export const ratio = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p); return (x + 0.05) / (y + 0.05); };

function oklabL(rgbLin) {
  const [r, g, b] = rgbLin;
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return 100 * (0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s);
}
// Machado et al. 2009, severity 1.0, applied in linear RGB
const SIM = {
  normal: [[1, 0, 0], [0, 1, 0], [0, 0, 1]],
  protanopia: [[0.152286, 1.052583, -0.204868], [0.114503, 0.786281, 0.099216], [-0.003882, -0.048116, 1.051998]],
  deuteranopia: [[0.367322, 0.860646, -0.227968], [0.280085, 0.672501, 0.047413], [-0.011820, 0.042940, 0.968881]],
  tritanopia: [[1.255528, -0.076749, -0.178779], [-0.078411, 0.930809, 0.147602], [0.004733, 0.691367, 0.303900]],
};
export const SIMS = Object.keys(SIM);
export function simulate(hex, kind) {
  const c = hex2rgb(hex).map(lin);
  const M = SIM[kind];
  const o = M.map(row => row[0] * c[0] + row[1] * c[1] + row[2] * c[2]);
  return '#' + o.map(v => Math.round(delin(v) * 255).toString(16).padStart(2, '0')).join('');
}
export const L = (hex, kind = 'normal') => oklabL(hex2rgb(simulate(hex, kind)).map(lin));
export const dL = (a, b, kind) => Math.abs(L(a, kind) - L(b, kind));

// text pairs [fg, bg, min]
export function checks(P, name) {
  const T = [
    ['foreground on background', P.foreground, P.background, 4.5], ['foreground on card', P.foreground, P.card, 4.5],
    ['foreground on secondary', P.foreground, P.secondary, 4.5], ['foreground on accent', P.foreground, P.accent, 4.5],
    ['muted-foreground on background', P.mutedForeground, P.background, 4.5], ['muted-foreground on card', P.mutedForeground, P.card, 4.5],
    ['muted-foreground on secondary', P.mutedForeground, P.secondary, 4.5], ['muted-foreground on accent', P.mutedForeground, P.accent, 4.5],
    ['primary-foreground on primary', P.primaryForeground, P.primary, 4.5], ['coral-foreground on coral', P.coralForeground, P.coral, 4.5],
    ['link on background', P.link, P.background, 4.5], ['link on card', P.link, P.card, 4.5],
    ['destructive on background', P.destructive, P.background, 4.5], ['success on background', P.success, P.background, 4.5],
    ['warning on background', P.warning, P.background, 4.5],
    ['mention-fg on mention-bg', P.mentionFg, P.mentionBg, 4.5],
    ['own-fg on own bubble', P.ownFg, P.own, 4.5], ['foreground on incoming bubble', P.foreground, P.incoming, 4.5],
    ['input-edge on background', P.input, P.background, 3], ['input-edge on card', P.input, P.card, 3],
    ['input-edge on secondary', P.input, P.secondary, 3],
    ['primary on background (button edge/icon)', P.primary, P.background, 3],
    ['border on background (decor, info)', P.border, P.background, 1],
  ];
  return T.map(([n, a, b, min]) => ({ name: n, fg: a, bg: b, ratio: ratio(a, b), min, ok: ratio(a, b) >= min }));
}
// pairs that must be told apart by lightness (aim dL >= 15 under every simulation)
export function sepPairs(P) {
  return [
    ['own vs incoming bubble', P.own, P.incoming, 'border, side and tail'],
    ['primary vs coral', P.primary, P.coral, ''],
    ['success vs destructive', P.success, P.destructive, 'always with icon/label'],
    ['destructive vs warning', P.destructive, P.warning, 'always with icon/label'],
    ['success vs warning', P.success, P.warning, 'always with icon/label'],
    ['mention vs normal row', P.mentionBg, P.background, 'left bar and @ text'],
    ['unread badge vs its surface', P.coral, P.card, ''],
    ['link vs body text', P.link, P.foreground, 'underline'],
  ].map(([n, a, b, note]) => {
    const row = { name: n, a, b, note, per: {} };
    for (const k of SIMS) row.per[k] = dL(a, b, k);
    row.min = Math.min(...Object.values(row.per));
    return row;
  });
}
export const analyse = () => ({ light: { text: checks(LIGHT), sep: sepPairs(LIGHT) }, dark: { text: checks(DARK), sep: sepPairs(DARK) } });

if (process.argv[1] && process.argv[1].endsWith('palette-check.mjs')) {
  const r = analyse();
  for (const th of ['light', 'dark']) {
    console.log('==', th);
    for (const c of r[th].text) console.log((c.ok ? 'ok  ' : 'FAIL'), c.ratio.toFixed(2).padStart(6), '>=' + c.min, c.name);
    for (const s of r[th].sep) console.log('dL ', s.min.toFixed(1).padStart(5), Object.entries(s.per).map(([k, v]) => k.slice(0, 4) + ':' + v.toFixed(0)).join(' '), s.name);
  }
  const i = process.argv.indexOf('--json');
  if (i > 0) fs.writeFileSync(process.argv[i + 1], JSON.stringify({ LIGHT, DARK, ...r }, null, 1));
}

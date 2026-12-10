// Hand-authored icons: the ones the sheets got wrong or lacked. Drawn as centre-lines on the 24 grid
// (2px padding, stroke 1.75), outlined with round caps/joins, then given the same low-frequency wobble as the sheets.
import { S, F, U, sub, xf, slash, W } from './kit.mjs'

const circ = (cx, cy, r) => `M${cx - r} ${cy}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0z`
// four-point sparkle, concave sides
const spark = (cx, cy, r, k = 0.28) =>
  `M${cx} ${cy - r}Q${cx + r * k} ${cy - r * k} ${cx + r} ${cy}Q${cx + r * k} ${cy + r * k} ${cx} ${cy + r}Q${cx - r * k} ${cy + r * k} ${cx - r} ${cy}Q${cx - r * k} ${cy - r * k} ${cx} ${cy - r}z`
const rrect = (x, y, w, h, r) =>
  `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${-(w - 2 * r)}a${r} ${r} 0 0 1 ${-r} ${-r}v${-(h - 2 * r)}a${r} ${r} 0 0 1 ${r} ${-r}z`

export const HAND = [
  ['align-left', () => S('M3.5 5.5h17M3.5 10h11M3.5 14.5h17M3.5 19h12')],
  ['align-center', () => S('M3.5 5.5h17M7 10h10M3.5 14.5h17M6.5 19h11')],
  ['align-right', () => S('M3.5 5.5h17M9.5 10h11M3.5 14.5h17M8.5 19h12')],
  ['align-justify', () => S('M3.5 5.5h17M3.5 10h17M3.5 14.5h17M3.5 19h17')],
  ['table', () => S(rrect(3.5, 4.5, 17, 15, 2.5) + 'M3.5 9.5h17M3.5 14.5h17M9.2 4.5v15M14.8 4.5v15')],
  ['filter', () => S('M3.5 6h17M7 12h10M10.5 18h3')],
  ['panel-right', () => S(rrect(3.5, 4.5, 17, 15, 2.5) + 'M14.5 4.5v15')],
  ['panel-right-close', () => S(rrect(3.5, 4.5, 17, 15, 2.5) + 'M14.5 4.5v15M7.5 9.5l2.5 2.5-2.5 2.5')],
  [
    'plane',
    () =>
      S(
        'M12 2.8c.9 0 1.5.8 1.5 1.8v4.7l7.3 4.6v1.9l-7.3-2.1v3.3l1.9 1.5v1.5L12 19.3l-3.4 1v-1.5l1.9-1.5v-3.3l-7.3 2.1v-1.9l7.3-4.6V4.6c0-1 .6-1.8 1.5-1.8z',
      ),
  ],
  ['sparkles', () => U(S(spark(10, 13, 6.8)), S(spark(18.2, 6.2, 3)), S(spark(18, 18.2, 2.5)))],
  [
    'eraser',
    () =>
      U(
        S('M4.2 15.4L14.9 4.7a2 2 0 0 1 2.8 0l2.6 2.6a2 2 0 0 1 0 2.8L10.7 19.7H6.9l-2.7-2.7a1.9 1.9 0 0 1 0-1.6z'),
        S('M8.3 11.5l6.2 6.2'),
        S('M12.5 20.5h8'),
      ),
  ],
  [
    'system-update',
    () => S(rrect(6.5, 2.8, 11, 18.4, 2.2) + 'M12 7.5v7.2M9 12l3 3 3-3'),
  ],
  [
    'image',
    () => U(S(rrect(3.5, 4.5, 17, 15, 2.5)), S('M3.8 16.5l4.6-4.4 3.6 3.6 2.6-2.6 5.5 4.8'), S(circ(8.3, 8.8, 1.5))),
  ],
  [
    'screen-share',
    (get) =>
      U(
        get('monitor'),
        S('M12 14.6V8.4M9.3 10.9L12 8.2l2.7 2.7'),
      ),
  ],
  [
    'phone-call',
    (get) => U(xf(get('phone'), { scale: 0.8, dx: -2.4, dy: 2.2 }), S('M14.8 4.6a5.4 5.4 0 0 1 4.6 4.6M14.2 8.3a2 2 0 0 1 1.5 1.5')),
  ],
  ['bell-off', (get) => slash(get('bell'), 4.2, 3.8, 19.8, 20.2)],
  ['pin-off', (get) => slash(get('pin'), 4.2, 3.8, 19.8, 20.2)],
  ['headphone-off', (get) => slash(get('headphones'), 4.2, 3.8, 19.8, 20.2, 0.9)],
  [
    'lock-open',
    () => U(S(rrect(4.5, 10.5, 15, 10, 2.2)), S('M8 10.5V7.2a4 4 0 0 1 7.6-1.7'), S('M12 14.8v2.2')),
  ],
  ['check-check', () => S('M2.8 12.8l4.4 4.4L16 8.2M10.8 16l1.2 1.2 9.2-9.2')],
  [
    'user-check',
    () => U(S(circ(10, 7.6, 3.6)), S('M3.3 20.2c.4-3.6 3-5.8 6.7-5.8.9 0 1.7.1 2.5.4'), S('M14.6 17.6l2.4 2.4 4.4-4.6')),
  ],
  [
    'file-video',
    (get) => U(get('file'), S('M10 12.2l4.6 2.7-4.6 2.7z')),
  ],
  [
    'file-audio',
    (get) => U(get('file'), S(circ(10.4, 17, 1.3) + 'M11.7 17v-5l3.6-.9v4.4' + circ(14, 15.5, 1.3))),
  ],
  [
    'file-image',
    (get) => U(get('file'), S('M7.5 18.5l3-3 2 2 1.8-1.8 2.2 2.4'), S(circ(10, 12.6, 0.9))),
  ],
  [
    'file-spreadsheet',
    (get) => U(get('file'), S('M8 13h8M8 16.5h8M12 11v8')),
  ],
  [
    'film',
    () => S(rrect(3.5, 3.5, 17, 17, 2) + 'M8 3.5v17M16 3.5v17M3.5 8.5H8M3.5 12H8M3.5 15.5H8M16 8.5h4.5M16 12h4.5M16 15.5h4.5'),
  ],
  ['dumbbell', () => S('M6.4 6.6v10.8M3.2 9v6M17.6 6.6v10.8M20.8 9v6M6.4 12h11.2')],
  [
    'folder-open',
    () =>
      S(
        'M4 19V6.2c0-.7.6-1.2 1.2-1.2h4l2 2.3h6.3c.7 0 1.2.5 1.2 1.2V10M3.6 19.2l2.3-8.1c.2-.6.7-1 1.3-1h13.2c.8 0 1.3.7 1.1 1.4l-2.2 7.2c-.2.6-.7 1-1.4 1H3.6z',
      ),
  ],
  [
    'flip-horizontal',
    () => S('M12 3.5v2.5M12 9.5v2M12 14v2M12 18.5V20.5M8.2 7.5v9.5H3.6zM15.8 7.5v9.5h4.6z'),
  ],
  ['maximize-2', () => S('M14.5 4h5.5v5.5M9.5 20H4v-5.5M20 4l-7 7M4 20l7-7')],
  [
    'minimize',
    () =>
      S(
        'M8 3.6v2.9A1.6 1.6 0 0 1 6.4 8.1H3.6M16 3.6v2.9a1.6 1.6 0 0 0 1.6 1.6h2.8M8 20.4v-2.9a1.6 1.6 0 0 0-1.6-1.6H3.6M16 20.4v-2.9a1.6 1.6 0 0 1 1.6-1.6h2.8',
      ),
  ],
  ['minimize-2', () => S('M4 14.5h5.5V20M20 9.5h-5.5V4M14.5 9.5L21 3M3 21l6.5-6.5')],
  ['ratio', () => S(rrect(3.5, 5.5, 17, 13, 2) + 'M7.5 13.5v-3.2h3.2M16.5 10.5v3.2h-3.2')],
  [
    'repeat',
    () =>
      S(
        'M17 3.5l3.5 3.5-3.5 3.5M20.5 7H7.5A3.5 3.5 0 0 0 4 10.5V12M7 20.5L3.5 17 7 13.5M3.5 17h13a3.5 3.5 0 0 0 3.5-3.5V12',
      ),
  ],
  [
    'repeat-1',
    () =>
      S(
        'M17 3.5l3.5 3.5-3.5 3.5M20.5 7H7.5A3.5 3.5 0 0 0 4 10.5V12M7 20.5L3.5 17 7 13.5M3.5 17h13a3.5 3.5 0 0 0 3.5-3.5V12M11 10.2l1.6-1.1v6.6',
      ),
  ],
  ['square-slash', () => S(rrect(3.5, 3.5, 17, 17, 2.5) + 'M8 16L16 8')],
  ['circle-arrow-down', () => S(circ(12, 12, 8.6) + 'M12 7.6v8.4M8.6 12.6l3.4 3.4 3.4-3.4')],
  ['corner-down-left', () => S('M20 4.5v8a2 2 0 0 1-2 2H4.5M9 9.6l-4.6 4.6 4.6 4.6')],
  ['corner-up-left', () => S('M20 19.5v-8a3 3 0 0 0-3-3H5M9.6 3.8L4.8 8.5l4.8 4.7')],
  ['corner-up-right', () => S('M4 19.5v-8a3 3 0 0 1 3-3h12M14.4 3.8l4.8 4.7-4.8 4.7')],
  ['download', () => S('M12 3.5v12M7 11l5 5 5-5M4.5 20.5h15')],
  ['upload', () => S('M12 16V4M7 8.6l5-5 5 5M4.5 20.5h15')],
  [
    'queue-music',
    () => S('M3.5 6h11M3.5 11h11M3.5 16h6' + circ(15.4, 17.6, 2) + 'M17.4 17.6V8.4l3.6 1.4'),
  ],
  [
    'shapes',
    () => U(S('M9.3 3.6l3.7 6.7H5.6z'), S(rrect(3.6, 14, 7, 6.6, 1.2)), S(circ(17, 17.2, 3.6)), S('M15.5 3.6h5v5h-5z')),
  ],
  ['dot', () => F(circ(12, 12, 4.5))],
  ['play-filled', () => U(S('M8 5.6v12.8l10.4-6.4z'), F('M8 5.6v12.8l10.4-6.4z'))],
  ['bookmark-filled', () => U(S('M6.8 4.6h10.4v15.8L12 16l-5.2 4.4z'), F('M6.8 4.6h10.4v15.8L12 16l-5.2 4.4z'))],
]

export const HAND_SEED = (name) => [...name].reduce((a, c) => a + c.charCodeAt(0), 0) % 17

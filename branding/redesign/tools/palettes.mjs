// Round 2: derives five full palettes (light + dark), verifies them, nudges lightness where needed, writes
//   palettes/<letter>-<slug>.css, palettes/report.json and palettes/palettes.json (used by build-review.mjs).
// Usage: node palettes.mjs
import fs from 'node:fs'; import path from 'node:path';
import { ratio, dL, SIMS, checks, sepPairs } from './palette-check.mjs';
const out = path.resolve(new URL('../palettes/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
fs.mkdirSync(out, { recursive: true });

// ---------- colour helpers ----------
const clamp = (v, a = 0, b = 100) => Math.min(b, Math.max(a, v));
export function hexToHsl(hex) {
  const [r, g, b] = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255);
  const mx = Math.max(r, g, b), mn = Math.min(r, g, b), L = (mx + mn) / 2, D = mx - mn;
  let h = 0, s = 0;
  if (D) { s = D / (1 - Math.abs(2 * L - 1)); h = mx === r ? ((g - b) / D) % 6 : mx === g ? (b - r) / D + 2 : (r - g) / D + 4; h = (h * 60 + 360) % 360; }
  return [h, s * 100, L * 100];
}
export function hslToHex(h, s, l) {
  h = ((h % 360) + 360) % 360; s = clamp(s) / 100; l = clamp(l) / 100;
  const k = n => (n + h / 30) % 12, a = s * Math.min(l, 1 - l);
  const f = n => l - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));
  return '#' + [f(0), f(8), f(4)].map(v => Math.round(v * 255).toString(16).padStart(2, '0')).join('').toUpperCase();
}
const lin = c => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
const rgb = h => [1, 3, 5].map(i => parseInt(h.slice(i, i + 2), 16) / 255);
function oklab(hex) {
  const [r, g, b] = rgb(hex).map(lin);
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b), m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b), s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s];
}
export const deltaE = (a, b) => 100 * Math.hypot(...oklab(a).map((v, i) => v - oklab(b)[i]));
const mix = (a, b, t) => '#' + rgb(a).map((v, i) => Math.round((v * (1 - t) + rgb(b)[i] * t) * 255).toString(16).padStart(2, '0')).join('').toUpperCase();
const H = (hex, dl = 0, ds = 0) => { const [h, s, l] = hexToHsl(hex); return hslToHex(h, s + ds, l + dl); };
const hsl = (h, s, l) => hslToHex(h, s, l);
const hueOf = hex => hexToHsl(hex)[0];

// move a colour's HSL lightness in `dir` (+1 lighter / -1 darker) until ok(hex) or limit
function nudge(hex, dir, ok, limit = 100) {
  let [h, s, l] = hexToHsl(hex), c = hex, n = 0;
  while (!ok(c) && n < 200) { l += dir * 0.5; if (l < 0 || l > limit) break; c = hslToHex(h, s, l); n++; }
  return ok(c) ? c : null;
}

// ---------- palette specs ----------
const SPEC = [
  { letter: 'A', slug: 'harbour-blue', name: 'Harbour Blue', mood: 'Calm ocean blue with deep navy ink, warm sand and a coral spark.',
    L: { nh: 38, ns: 38, ink: [215, 45, 16], primary: '#2E5E8C', brand: '#E07A5F', own: [210, 36, 82] },
    D: { nh: 214, ns: 34, primary: '#3A6EA5', brand: '#E07A5F', own: [212, 44, 27], inkH: 214 } },
  { letter: 'B', slug: 'twilight-indigo', name: 'Twilight Indigo', mood: 'Dusky indigo with lavender-grey paper and a warm apricot glow.',
    L: { nh: 250, ns: 22, ink: [243, 38, 17], primary: '#4B4F9E', brand: '#F0A865', own: [243, 38, 83] },
    D: { nh: 240, ns: 30, primary: '#5B5FB0', brand: '#F0A865', own: [242, 36, 28], inkH: 240 } },
  { letter: 'C', slug: 'clay-sand', name: 'Clay & Sand', mood: 'Soft terracotta on warm sand, with a cool slate-blue counterpoint.',
    L: { nh: 36, ns: 40, ink: [22, 30, 15], primary: '#A4563F', brand: '#5B7FA6', own: [16, 46, 83] },
    D: { nh: 30, ns: 8, primary: '#B0614A', brand: '#7FA2C8', own: [14, 28, 27], inkH: 30 } },
  { letter: 'D', slug: 'slate-marigold', name: 'Slate & Marigold', mood: 'Quiet blue-grey slate on stone, lifted by a single marigold note.',
    L: { nh: 40, ns: 13, ink: [208, 32, 16], primary: '#44627A', brand: '#E2A63B', own: [205, 28, 82] },
    D: { nh: 210, ns: 14, primary: '#52718A', brand: '#E2A63B', own: [207, 26, 27], inkH: 210 } },
  { letter: 'E', slug: 'rose-shell', name: 'Rose Shell', mood: 'Muted berry-rose on shell-pink sand, cooled with a sea-blue accent.',
    L: { nh: 14, ns: 36, ink: [330, 26, 16], primary: '#A0526A', brand: '#4C86A8', own: [340, 34, 85] },
    D: { nh: 322, ns: 13, primary: '#B06079', brand: '#78A9C6', own: [336, 26, 28], inkH: 322 } },
];

// ---------- build one theme ----------
function build(spec, theme, log) {
  const dark = theme === 'dark', p = dark ? spec.D : spec.L, tag = `${spec.letter}/${theme}`;
  const note = (key, from, to, why) => { if (from !== to) log.push({ palette: spec.letter, theme, key, from, to, why }); };
  const P = {};
  if (!dark) {
    const { nh, ns } = p;
    Object.assign(P, {
      background: hsl(nh, ns, 93), card: hsl(nh, Math.min(ns + 6, 60), 96.5), secondary: hsl(nh, ns - 6, 88.5), accent: hsl(nh, ns - 8, 84.5),
      border: hsl(nh, ns - 14, 79), input: hsl(nh, ns * 0.3, 45), incomingBorder: hsl(nh, ns - 14, 75),
      foreground: hsl(...p.ink), mutedForeground: hsl(p.ink[0], 14, 36), primary: p.primary, primaryForeground: hsl(nh, Math.min(ns + 10, 50), 97),
      destructive: hsl(2, 58, 38), success: hsl(150, 32, 30), warning: hsl(36, 100, 27),
    });
  } else {
    const { nh, ns } = p;
    Object.assign(P, {
      background: hsl(nh, ns, 8), card: hsl(nh, ns, 12.5), secondary: hsl(nh, ns - 3, 16), accent: hsl(nh, ns - 4, 20),
      border: hsl(nh, ns - 6, 21), input: hsl(nh, Math.max(ns * 0.5, 6), 46), incomingBorder: hsl(nh, ns - 4, 27),
      foreground: hsl(nh, Math.min(ns, 24), 93), mutedForeground: hsl(nh, Math.min(ns, 16), 66), primary: p.primary, primaryForeground: hsl(nh, Math.min(ns, 22), 96),
      destructive: hsl(2, 72, 66), success: hsl(150, 38, 58), warning: hsl(41, 85, 70),
    });
  }
  P.coral = p.brand; // internal key, exported as --accent-brand
  const surfaces = () => [P.background, P.card, P.secondary, P.accent];
  const best = (bg, cands) => cands.map(c => [c, ratio(c, bg)]).sort((a, b) => b[1] - a[1])[0];
  const dir = dark ? +1 : -1; // direction that raises contrast of text on the page surfaces

  // 1. foreground and muted text on all four surfaces
  let f0 = P.foreground; P.foreground = nudge(P.foreground, dir, c => surfaces().every(s => ratio(c, s) >= 7)) || P.foreground; note('foreground', f0, P.foreground, 'raised to >=7:1 on all surfaces');
  f0 = P.mutedForeground; P.mutedForeground = nudge(P.mutedForeground, dir, c => surfaces().every(s => ratio(c, s) >= 4.5)) || P.mutedForeground; note('mutedForeground', f0, P.mutedForeground, 'needed 4.5:1 on hover/secondary surfaces');

  // 2. primary must carry off-white text >= 4.5 (nudge text first, then the primary itself)
  let pf0 = P.primaryForeground; P.primaryForeground = nudge(P.primaryForeground, +1, c => ratio(c, P.primary) >= 4.5, 98) || P.primaryForeground; note('primaryForeground', pf0, P.primaryForeground, 'lightened toward off-white');
  if (ratio(P.primaryForeground, P.primary) < 4.5) { const p0 = P.primary; P.primary = nudge(P.primary, -1, c => ratio(P.primaryForeground, c) >= 4.5); note('primary', p0, P.primary, 'darkened so off-white button text reaches 4.5:1 (OWNER COLOUR CHANGED)'); }
  // link
  const l0 = P.primary; P.link = P.primary;
  if (!(ratio(P.link, P.background) >= 4.5 && ratio(P.link, P.card) >= 4.5 && ratio(P.link, P.secondary) >= 4.5)) {
    if (dark) { const h = hueOf(P.primary); P.link = nudge(hsl(h, 48, 66), +1, c => ratio(c, P.background) >= 4.5 && ratio(c, P.card) >= 4.5 && ratio(c, P.secondary) >= 4.5); }
    else P.link = nudge(P.primary, -1, c => ratio(c, P.background) >= 4.5 && ratio(c, P.card) >= 4.5 && ratio(c, P.secondary) >= 4.5);
    note('link', l0, P.link, 'differs from primary so links reach 4.5:1');
  }
  if (dark) { // dark: primary as a button surface must stay visible against the page (>=3:1 edge/icon rule is informational)
    const lk = nudge(hsl(hueOf(P.primary), 48, 70), +1, c => ratio(c, P.background) >= 4.5 && ratio(c, P.secondary) >= 4.5); P.link = lk; }

  // 3. accent-brand: text on it >= 4.5 (best of ink / off-white; nudge the accent if neither passes)
  const ink = dark ? P.background : P.foreground, pale = P.primaryForeground;
  const brand0 = P.coral;
  const sepOk = c => SIMS.every(k => dL(P.primary, c, k) >= 15);
  const okWith = (c, f) => ratio(f, c) >= 4.5;
  let [fg, r] = best(P.coral, [ink, pale]);
  if (r < 4.5 || !sepOk(P.coral)) {
    // candidates: lighter with dark ink, darker with off-white; both must reach 4.5:1 AND the dL>=15 rule; prefer lighter (better doodle fill), else smaller change
    const lighter = nudge(P.coral, +1, c => okWith(c, ink) && sepOk(c), 96), darker = nudge(P.coral, -1, c => okWith(c, pale) && sepOk(c), 96);
    const dist = c => c ? Math.abs(hexToHsl(c)[2] - hexToHsl(P.coral)[2]) : 1e9;
    let pick = null, pf = null;
    if (lighter && (!darker || dist(lighter) <= dist(darker) + 8)) { pick = lighter; pf = ink; } else if (darker) { pick = darker; pf = pale; }
    if (pick) { P.coral = pick; fg = pf; note('accent-brand', brand0, P.coral, `${pf === ink ? 'lightened' : 'darkened'} so ${pf === ink ? 'dark ink' : 'off-white'} text on it reaches 4.5:1 and primary-vs-accent lightness difference is >= 15 under all simulations (OWNER COLOUR CHANGED)`); }
    else { [fg, r] = best(P.coral, [ink, pale]); log.push({ palette: spec.letter, theme, key: 'accent-brand', from: brand0, to: brand0, why: 'could not satisfy text contrast and dL>=15 together; kept owner colour' }); }
  }
  P.coralForeground = fg;
  // 4. status colours as text on the page + their own foregrounds
  for (const k of ['destructive', 'success', 'warning']) {
    const c0 = P[k]; P[k] = nudge(P[k], dir, c => ratio(c, P.background) >= 4.5 && ratio(c, P.card) >= 4.5) || P[k]; note(k, c0, P[k], 'needed 4.5:1 as text on the page');
  }
  P.statusFg = {}; for (const k of ['destructive', 'success', 'warning']) {
    let [f, rr] = best(P[k], [ink, pale]);
    if (rr < 4.5) { const t = f === ink ? +1 : -1; const c0 = P[k]; const alt = nudge(P[k], t, c => ratio(f, c) >= 4.5, 96); if (alt) { P[k] = alt; note(k, c0, alt, 'adjusted so its icon/label foreground reaches 4.5:1'); } [f] = best(P[k], [ink, pale]); }
    P.statusFg[k] = f;
  }

  // 5. mentions: calm tint of the accent
  const accentForMention = dark ? P.coral : P.coral;
  P.mentionBg = mix(P.background, accentForMention, dark ? 0.12 : 0.14);
  const mh = hueOf(accentForMention), ms = clamp(hexToHsl(accentForMention)[1], 30, 70);
  P.mentionFg = dark ? hsl(mh, ms + 10, 80) : hsl(mh, ms, 24);
  const m0 = P.mentionFg; P.mentionFg = nudge(P.mentionFg, dir, c => ratio(c, P.mentionBg) >= 7) || P.mentionFg; note('mentionFg', m0, P.mentionFg, 'raised for 7:1 on mention tint');

  // 6. bubbles: own vs incoming bubble told apart by lightness (>= 15) when text contrast allows
  P.incoming = P.card;
  const [oh, os, ol] = p.own; P.own = hsl(oh, os, ol);
  P.ownFg = dark ? P.primaryForeground : P.foreground;
  const sepOwn = c => SIMS.every(k => dL(c, P.incoming, k) >= 15);
  if (!sepOwn(P.own)) { const o0 = P.own; const alt = nudge(P.own, dark ? +1 : -1, c => sepOwn(c) && ratio(P.ownFg, c) >= 7, dark ? 60 : 100); if (alt) { P.own = alt; note('own bubble', o0, alt, 'moved for own-vs-incoming lightness difference >= 15 under all simulations'); } }
  if (ratio(P.ownFg, P.own) < 4.5) { const o0 = P.own; P.own = nudge(P.own, dark ? -1 : +1, c => ratio(P.ownFg, c) >= 4.5) || P.own; note('own bubble', o0, P.own, 'text contrast'); }
  const [, , oL] = hexToHsl(P.own); P.ownBorder = hsl(oh, Math.max(os - 8, 8), dark ? oL - 6 : oL - 16);

  // 7. input edge >= 3:1 on all surfaces
  const i0 = P.input; P.input = nudge(P.input, dir, c => surfaces().every(s => ratio(c, s) >= 3)) || P.input; note('input edge', i0, P.input, 'needed 3:1 on all surfaces');
  P.doodlePaper = P.background;
  return P;
}

// ---------- extended check list ----------
function extraText(P) {
  const o = (n, a, b, min) => ({ name: n, fg: a, bg: b, ratio: ratio(a, b), min, ok: ratio(a, b) >= min });
  return [
    o('success-foreground on success', P.statusFg.success, P.success, 4.5), o('warning-foreground on warning', P.statusFg.warning, P.warning, 4.5),
    o('destructive-foreground on destructive', P.statusFg.destructive, P.destructive, 4.5),
    o('link on secondary', P.link, P.secondary, 4.5), o('destructive on card', P.destructive, P.card, 4.5), o('muted-foreground on incoming bubble', P.mutedForeground, P.incoming, 4.5),
    o('foreground on own bubble', P.ownFg, P.own, 4.5),
  ];
}

// ---------- CSS ----------
const t = (hex, note = '') => { const [h, s, l] = hexToHsl(hex); return `${Math.round(h)} ${Math.round(s)}% ${Math.round(l)}%; /* ${hex}${note ? ' ' + note : ''} */`; };
const hs = hex => { const [h, s, l] = hexToHsl(hex); return `${Math.round(h)} ${Math.round(s)}% ${Math.round(l)}%`; };
function block(sel, scheme, p, x) {
  return `${sel} {
    color-scheme: ${scheme};
    --background: ${t(p.background, 'chat area')}
    --foreground: ${t(p.foreground)}
    --card: ${t(p.card, 'bars / panels')}
    --card-foreground: ${t(p.foreground)}
    --popover: ${t(p.card, 'sidebars, menus')}
    --popover-foreground: ${t(p.foreground)}
    --primary: ${t(p.primary, 'buttons, badges')}
    --primary-foreground: ${t(p.primaryForeground)}
    --secondary: ${t(p.secondary)}
    --secondary-foreground: ${t(p.foreground)}
    --muted: ${t(p.secondary)}
    --muted-foreground: ${t(p.mutedForeground)}
    --accent: ${t(p.accent, 'hover')}
    --accent-foreground: ${t(p.foreground)}
    --destructive: ${t(p.destructive)}
    --draft: var(--destructive);
    --destructive-foreground: ${t(p.statusFg.destructive)}
    --border: ${t(p.border)}
    --input: ${t(p.input, 'field edge, 3:1 (WCAG 1.4.11)')}
    --ring: ${t(p.link)}
    --state-hover-mix: 12%;
    --state-hover-chat-mix: ${x.hoverChat};
    --state-selected-mix: 22%;
    --mention-background: ${t(p.mentionBg, 'calm accent tint; cue is the left bar + @ text')}
    --mention-foreground: ${t(p.mentionFg)}
    --mention-border: ${hs(p.mentionFg)};
    --success: ${t(p.success, 'status only, always with a check icon or label')}
    --success-foreground: ${t(p.statusFg.success)}
    --warning: ${t(p.warning, 'status only, always with a triangle icon or label')}
    --warning-foreground: ${t(p.statusFg.warning)}
    --overlay: 0 0% 0%;
    --overlay-foreground: 0 0% 100%;
    --link: ${t(p.link, 'also underlined')}
    --message-own: ${t(p.own)}
    --message-own-foreground: ${t(p.ownFg)}
    --message-incoming: ${t(p.incoming)}
    --message-incoming-foreground: ${t(p.foreground)}
    --message-incoming-border: ${t(p.incomingBorder)}
    --message-own-border: ${t(p.ownBorder)}
    --tick: ${t(p.link)}
    --bubble-shadow: ${x.shadow};
    /* new in Tidewater (--coral from round 1 is now generic) */
    --accent-brand: ${t(p.coral, 'unread badges, highlights')}
    --accent-brand-foreground: ${t(p.coralForeground)}
    --doodle-ink: ${t(p.foreground, 'illustration line colour (currentColor)')}
    --doodle-accent: ${t(p.coral, 'illustration accent fill = the palette accent')}
    --doodle-paper: ${t(p.doodlePaper, 'knock-out fill inside illustrations = chat background')}
    --wallpaper-opacity: ${x.wall};
    --radius: 0.625rem;
  }`;
}

// ---------- main ----------
const log = [], palettes = [], report = { generated: 'tools/palettes.mjs', palettes: {} };
for (const spec of SPEC) {
  const L = build(spec, 'light', log), D = build(spec, 'dark', log);
  const css = `/* Cove "Tidewater" palette ${spec.letter}: ${spec.name}. ${spec.mood}
   Generated by tools/palettes.mjs. Variable names as client-web/src/index.css; --coral is now --accent-brand.
   Doodle accent = this palette's accent. The wallpaper tile needs --doodle-paper set to the chat background. */
${block(':root,\n.light', 'light', L, { hoverChat: '5%', shadow: '0 1px 2px rgb(60 50 30 / 0.18)', wall: '0.07' })}

${block('.dark', 'dark', D, { hoverChat: '6%', shadow: '0 1px 2px rgb(0 0 0 / 0.5)', wall: '0.09' })}
`;
  fs.writeFileSync(path.join(out, `${spec.letter.toLowerCase()}-${spec.slug}.css`).replace(/\\/g, '/'), css);
  const rep = {};
  for (const [th, P] of [['light', L], ['dark', D]]) {
    const ren = s => s.replace(/coral/g, 'accent-brand');
    const text = [...checks(P), ...extraText(P)].map(c => ({ ...c, name: ren(c.name) }));
    const sep = sepPairs(P).map(s => ({ ...s, name: ren(s.name).replace('primary vs accent-brand', 'primary vs accent') }));
    rep[th] = { colours: P, text, sep, textFailures: text.filter(c => !c.ok).map(c => c.name), sepBelow15: sep.filter(s => s.min < 15).map(s => `${s.name} (${s.min.toFixed(1)}${s.note ? '; cue: ' + s.note : ''})`), mentionDeltaE: deltaE(P.mentionBg, P.background) };
  }
  report.palettes[spec.letter] = { name: spec.name, slug: spec.slug, mood: spec.mood, start: { primaryLight: spec.L.primary, accentLight: spec.L.brand, primaryDark: spec.D.primary, accentDark: spec.D.brand }, ...rep };
  palettes.push({ letter: spec.letter, slug: spec.slug, name: spec.name, mood: spec.mood, light: L, dark: D });
}
report.nudges = log;
report.reference = { oldMentionDeltaE_light: deltaE('#F8DEAE', '#F5EFE4'), oldMentionDeltaE_dark: deltaE('#47381A', '#0C171B') };
fs.writeFileSync(path.join(out, 'report.json'), JSON.stringify(report, null, 1));
fs.writeFileSync(path.join(out, 'palettes.json'), JSON.stringify(palettes, null, 1));

for (const [k, v] of Object.entries(report.palettes)) {
  console.log(`\n=== ${k} ${v.name}`);
  for (const th of ['light', 'dark']) {
    const P = v[th];
    console.log(` ${th}: fails=${P.textFailures.length ? P.textFailures.join('; ') : 'none'}  mentionDE=${P.mentionDeltaE.toFixed(1)}`);
    console.log('   dL<15:', P.sepBelow15.join(' | '));
    console.log('   primary', P.colours.primary, 'accent', P.colours.coral, 'bg', P.colours.background, 'fg', P.colours.foreground, 'own', P.colours.own);
  }
}
console.log('\nNUDGES'); for (const n of log) console.log(` ${n.palette}/${n.theme} ${n.key}: ${n.from} -> ${n.to} (${n.why})`);
console.log('old mention dE', report.reference);


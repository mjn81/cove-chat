// Builds ../review.html (self-contained). Reads cleaned doodles, logo and the palette/contrast module.
import fs from 'node:fs'; import path from 'node:path';
import { ratio, SIMS } from './palette-check.mjs';
const base = path.resolve(new URL('..', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'));
const rd = f => fs.readFileSync(path.join(base, f), 'utf8');
const names = ['not-found', 'empty-conversations', 'no-search-results', 'offline', 'connect', 'channel-welcome', 'encrypted-devices', 'no-files', 'no-friends', 'empty-pins'];
const sym = names.map(n => { const s = rd(`doodles/${n}.svg`); const vb = s.match(/viewBox="([^"]+)"/)[1]; return `<symbol id="d-${n}" viewBox="${vb}">${s.replace(/^<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '')}</symbol>`; }).join('');
const VB = Object.fromEntries(names.map(n => [n, rd(`doodles/${n}.svg`).match(/viewBox="[-\d.]+ [-\d.]+ ([\d.]+) ([\d.]+)"/).slice(1, 3).join('/')]));
const doodle = (n, cls = '') => `<svg class="doodle ${cls}" style="aspect-ratio:${VB[n]}" role="img" aria-hidden="true"><use href="#d-${n}"/></svg>`;
const logo = rd('cove-mark-tidewater.svg').replace('fill="#18695E"', 'fill="var(--primary)"').replace('<svg ', '<svg class="logo" role="img" aria-label="Cove" ');
const logoInk = rd('cove-mark-tidewater.svg').replace('fill="#18695E"', 'fill="var(--pg-fg)"').replace('<svg ', '<svg class="logo" role="img" aria-label="Cove" ');
const wpTile = rd('doodles/wallpaper-tile.svg');
const wpSym = `<symbol id="wp-tile" viewBox="0 0 4358 4358">${wpTile.replace(/^<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '')}</symbol>`;
// wallpaper layer: <use> of the one tile symbol; colours come from the theme variables in scope; opacity = --wall-op
const wallLayer = (w, h, size = 360) => { let u = ''; for (let y = 0; y < Math.ceil(h / size); y++) for (let x = 0; x < Math.ceil(w / size); x++) u += `<use href="#wp-tile" x="${x * size}" y="${y * size}" width="${size}" height="${size}"/>`; return `<svg class="walllayer" viewBox="0 0 ${w} ${h}" preserveAspectRatio="xMinYMin slice" aria-hidden="true">${u}</svg>`; };
const PAL = JSON.parse(rd('palettes/palettes.json'));
PAL.forEach(p => { p.dark.isDark = true; });
const L = PAL[0].light, D = PAL[0].dark;
const AT = '<span class="at-t">@mjn</span>';

const icons = {
  search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>', back: '<path d="m15 18-6-6 6-6"/>', send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>', mic: '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><path d="M12 19v3"/>',
  users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
  checks: '<path d="M18 6 7 17l-5-5"/><path d="m22 10-7.5 7.5L13 16"/>', alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  xcircle: '<circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/>', okcircle: '<path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><path d="m9 11 3 3L22 4"/>',
  down: '<path d="M12 5v14"/><path d="m19 12-7 7-7-7"/>', home: '<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M9 22V12h6v10"/>',
  hash: '<path d="M4 9h16"/><path d="M4 15h16"/><path d="M10 3 8 21"/><path d="M16 3l-2 18"/>', lock: '<rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
  reply: '<path d="M9 17 4 12l5-5"/><path d="M20 18v-2a4 4 0 0 0-4-4H4"/>', settings: '<path d="M4 6h16"/><path d="M4 12h16"/><path d="M4 18h16"/>',
};
const iconSyms = Object.entries(icons).map(([k, v]) => `<symbol id="i-${k}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${v}</symbol>`).join('');
const ic = (k, c = '') => `<svg class="ic ${c}" aria-hidden="true"><use href="#i-${k}"/></svg>`;

const toVars = P => `--background:${P.background};--foreground:${P.foreground};--card:${P.card};--secondary:${P.secondary};--accent:${P.accent};--border:${P.border};--input:${P.input};--muted-foreground:${P.mutedForeground};--primary:${P.primary};--primary-foreground:${P.primaryForeground};--link:${P.link};--coral:${P.coral};--coral-foreground:${P.coralForeground};--destructive:${P.destructive};--success:${P.success};--warning:${P.warning};--mention-bg:${P.mentionBg};--mention-fg:${P.mentionFg};--own:${P.own};--own-border:${P.ownBorder};--own-fg:${P.ownFg};--incoming:${P.incoming};--incoming-border:${P.incomingBorder};--doodle-paper:${P.background};--doodle-accent:${P.coral};--wall-op:${P.isDark ? '.09' : '.07'}`;

// ---------- mock-ups ----------
const tabs = `<div class="tabs"><span class="on">All</span><span>DMs <b class="badge">2</b></span><span>Explore</span></div>`;
const phoneChat = `<div class="mock phone chat">
  <div class="bar"><span class="ib">${ic('back')}</span><span class="av">G</span><div class="ttl"><strong>general</strong><small>4 members</small></div><span class="ib">${ic('search')}</span><span class="ib">${ic('users')}</span></div>
  <div class="msgs">${wallLayer(390, 620)}
    <div class="datepill">Today</div>
    <div class="row in"><span class="av sm a2">A</span><div><div class="meta"><b>alice</b> 06:13 PM</div><div class="bub in">Morning. Did the tide bring your boat in?</div></div></div>
    <div class="row out"><div><div class="bub out">Safe in the cove. Thanks for the lantern.<span class="tick">06:15 PM ${ic('checks')}</span></div></div></div>
    <div class="row in"><span class="av sm a3">B</span><div><div class="meta"><b>bram</b> 06:18 PM</div><div class="bub in mention">${AT} can you check the harbour log before noon?</div></div></div>
    <div class="unreadline"><span>3 new messages</span></div>
    <div class="row out"><div><div class="bub out">On it. Sending the notes now.<span class="tick err">${ic('xcircle')} Not sent. Tap to retry</span></div></div></div>
    <div class="row in"><span class="av sm a2">A</span><div><div class="meta"><b>alice</b> 06:21 PM</div><div class="bub in">Perfect. Also: tomorrow's low tide is at 7.</div></div></div>
    <button class="jump" aria-label="Jump to latest">${ic('down')}<b class="badge coralb">3</b></button>
  </div>
  <div class="composer"><span class="ib round">${ic('plus')}</span><span class="field">Message…</span><span class="ib">${ic('mic')}</span><span class="ib sendb">${ic('send')}</span></div>
</div>`;
const phoneEmpty = `<div class="mock phone list">
  <div class="bar"><span class="logo-sm">${logo}</span><strong class="brand">Cove</strong><span class="grow"></span><span class="ib">${ic('search')}</span></div>
  ${tabs}
  <div class="empty">${doodle('empty-conversations', 'w220')}<h3>Your cove is quiet</h3><p>Start a chat and the first message will wash ashore.</p><button class="btn pri">Start a chat</button></div>
  <div class="status ok">${ic('okcircle')} Connected to chat.example.com</div>
</div>`;
const notFound = `<div class="mock page404">
  <div class="inner">${doodle('not-found', 'w340')}<span class="pill404">Error 404</span><h2>You've sailed off the map</h2><p>This page isn't on any chart. Let's get you back to harbour.</p>
  <div class="btns"><button class="btn pri">${ic('home')} Back to harbour</button><button class="btn sec">Report a problem</button></div></div>
  <div class="foot">Cove</div>
</div>`;
const connect = `<div class="mock phone connect">
  <div class="hero">${doodle('connect', 'w300')}</div>
  <div class="card-sheet"><h2>Select a server</h2><p class="sub">Where are we heading today?</p>
  <label>Server address <i>required</i></label><div class="field big">https://chat.example.com</div>
  <button class="btn pri block">Connect</button>
  <p class="note">Cove stores your messages securely, but relies on the server for key management. Make sure you trust the host before sending sensitive data.</p></div>
  <div class="foot">Cove is open source</div>
</div>`;
const sideItems = [['general', 'alice: tomorrow\'s low tide is at 7', '06:21', 3, 1], ['bram', 'Can you check the harbour log?', '06:18', 1, 0], ['harbour-crew', 'You: Sending the notes now', '06:10', 0, 0], ['mara', 'Photo', 'Mon', 0, 0], ['tide-tables', 'Pinned: spring tides', 'Sun', 0, 0]];
const desktop = `<div class="mock desktop">
  <aside><div class="bar"><span class="logo-sm">${logo}</span><strong class="brand">Cove</strong><span class="grow"></span><span class="ib">${ic('plus')}</span></div>
  <div class="field srch">${ic('search')} Search</div>${tabs}
  ${sideItems.map(([n, m, t, u, a]) => `<div class="li${a ? ' active' : ''}"><span class="av">${n[0].toUpperCase()}</span><div class="lt"><div class="l1"><strong>${n}</strong><small>${t}</small></div><div class="l2"><span>${m}</span>${u ? `<b class="badge coralb">${u}</b>` : ''}</div></div></div>`).join('')}</aside>
  <main><div class="bar"><span class="av">G</span><div class="ttl"><strong>general</strong><small>4 members</small></div><span class="grow"></span><span class="ib">${ic('search')}</span><span class="ib">${ic('users')}</span><span class="ib">${ic('settings')}</span></div>
  <div class="msgs">${wallLayer(790, 560)}<div class="datepill">Today</div>
    <div class="row in"><span class="av sm a2">A</span><div><div class="meta"><b>alice</b> 06:13 PM</div><div class="bub in">Morning. Did the tide bring your boat in?</div></div></div>
    <div class="row out"><div><div class="bub out">Safe in the cove. Thanks for the lantern.<span class="tick">06:15 PM ${ic('checks')}</span></div></div></div>
    <div class="row in"><span class="av sm a3">B</span><div><div class="meta"><b>bram</b> 06:18 PM</div><div class="bub in mention">${AT} can you check the harbour log before noon?</div></div></div>
    <div class="row in"><span class="av sm a2">A</span><div><div class="meta"><b>alice</b> 06:21 PM</div><div class="bub in">Perfect. Also: tomorrow's low tide is at 7.</div></div></div></div>
  <div class="composer"><span class="ib round">${ic('plus')}</span><span class="field">Message…</span><span class="ib">${ic('mic')}</span><span class="ib sendb">${ic('send')}</span></div></main>
</div>`;
const themed = (html, w, label) => ['light', 'dark'].map(t => `<figure class="demo"><figcaption>${label} · ${t === 'light' ? 'Light' : 'Dark'}</figcaption><div class="fit" data-w="${w}"><div class="t-${t}" data-theme-box>${html}</div></div></figure>`).join('');

// ---------- palette cards ----------
const miniChat = () => `<div class="mock mini">
  <div class="bar"><span class="logo-sm">${logo}</span><div class="ttl"><strong>general</strong><small>4 members</small></div><span class="grow"></span><b class="badge coralb" aria-label="3 unread">3</b></div>
  <div class="msgs">${wallLayer(300, 330, 300)}
    ${doodle('channel-welcome', 'w110')}
    <div class="row in"><div><div class="bub in">Did the tide bring your boat in?</div></div></div>
    <div class="row in"><div><div class="bub in mention">${AT} harbour log before noon?</div></div></div>
    <div class="row out"><div><div class="bub out">On it. Sending now.<span class="tick">06:15 ${ic('checks')}</span></div></div></div>
  </div>
  <div class="composer"><span class="field">Message…</span><span class="ib sendb">${ic('send')}</span></div>
</div>`;
const STRIP = [['Page', 'background'], ['Card', 'card'], ['Hover', 'accent'], ['Primary', 'primary'], ['Accent', 'coral'], ['Text', 'foreground'], ['Own bubble', 'own'], ['Mention', 'mentionBg']];
const strip = (P, title, cls) => `<div class="strip ${cls}"><h4>${title}</h4><div class="sg">${STRIP.map(([n, k]) => { const bg = P[k]; const fg = ratio(bg, P.foreground) > ratio(bg, P.background) ? P.foreground : P.background; return `<div class="ps" style="background:${bg};color:${fg};border-color:${P.border}"><i>${n}</i><code>${bg}</code></div>`; }).join('')}</div>`;
const palCard = p => `<article class="palcard p-${p.letter}" id="pal-${p.letter}">
  <header><span class="letter" aria-hidden="true">${p.letter}</span><div><h3>${p.letter}. ${p.name}</h3><p>${p.mood}</p></div></header>
  <div class="logos"><span class="lg t-light">${logo}</span><span class="lg t-dark">${logo}</span><small>Logo: bubble = primary, waves stay #FFFFFF</small></div>
  <div class="strips">${strip(p.light, 'Light', 't-light')}${strip(p.dark, 'Dark', 't-dark')}</div>
  <div class="minis"><div class="t-light mwrap">${miniChat()}</div><div class="t-dark mwrap">${miniChat()}</div></div>
  <p class="stat"><span class="t-light chips2">${status2(p.light)}</span><span class="t-dark chips2">${status2(p.dark)}</span></p>
</article>`;
function status2(P) { return `<span class="chip s">${ic('okcircle')} Delivered</span><span class="chip w">${ic('alert')} Idle</span><span class="chip d">${ic('xcircle')} Not sent</span>`; }
const palCards = PAL.map(palCard).join('');
const picker = PAL.map(p => `<button type="button" class="pick" data-pal="${p.letter}" aria-pressed="${p.letter === 'A'}"><span class="dot" style="background:${p.light.primary}"></span><span class="dot" style="background:${p.light.coral}"></span><b>${p.letter}</b> ${p.name}</button>`).join('');

// ---------- accessibility table ----------
const REP = JSON.parse(rd('palettes/report.json')).palettes;
const num = (v, min, d = 1) => `<b class="${v < min ? 'lo' : ''}">${v.toFixed(d)}</b>${v < min ? ' ' + ic('alert') : ''}`;
const findT = (r, th, name) => r[th].text.find(c => c.name === name);
const findS = (r, th, name) => r[th].sep.find(c => c.name === name);
const TEXTROWS = [['Text on page', 'foreground on background', 4.5], ['Muted text on hover surface', 'muted-foreground on accent', 4.5], ['Button text on primary', 'primary-foreground on primary', 4.5], ['Text on accent (badge)', 'accent-brand-foreground on accent-brand', 4.5], ['Link on page', 'link on background', 4.5], ['Mention text on mention tint', 'mention-fg on mention-bg', 4.5], ['Own bubble text', 'own-fg on own bubble', 4.5], ['Error text', 'destructive on background', 4.5], ['Success text', 'success on background', 4.5], ['Warning text', 'warning on background', 4.5], ['Input edge on card', 'input-edge on card', 3]];
const textTable = TEXTROWS.map(([label, nm, min]) => `<tr><th scope="row">${label}<small> (${min}:1)</small></th>${PAL.map(p => { const r = REP[p.letter]; const a = findT(r, 'light', nm), b = findT(r, 'dark', nm); return `<td>L ${num(a.ratio, min)} · D ${num(b.ratio, min)}</td>`; }).join('')}</tr>`).join('');
const SEPROWS = [['Own vs incoming bubble', 'own vs incoming bubble'], ['Primary vs accent', 'primary vs accent'], ['Link vs body text', 'link vs body text'], ['Unread badge vs its surface', 'unread badge vs its surface'], ['Mention vs normal row', 'mention vs normal row'], ['Error vs warning', 'destructive vs warning'], ['Success vs error', 'success vs destructive'], ['Success vs warning', 'success vs warning']];
const sepTable = SEPROWS.map(([label, nm]) => { const note = findS(REP.A, 'light', nm).note; return `<tr><th scope="row">${label}${note ? `<small> non-colour cue: ${note}</small>` : ''}</th>${PAL.map(p => { const r = REP[p.letter]; const a = findS(r, 'light', nm), b = findS(r, 'dark', nm); return `<td>L ${num(a.min, 15, 0)} · D ${num(b.min, 15, 0)}</td>`; }).join('')}</tr>`; }).join('')
  + `<tr><th scope="row">Mention tint vs page, &Delta;E<small> lower is calmer (round one: 6.8 / 16.7)</small></th>${PAL.map(p => `<td>L <b>${REP[p.letter].light.mentionDeltaE.toFixed(1)}</b> · D <b>${REP[p.letter].dark.mentionDeltaE.toFixed(1)}</b></td>`).join('')}</tr>`;
const thead = `<tr><th scope="col">Pair</th>${PAL.map(p => `<th scope="col">${p.letter}. ${p.name}</th>`).join('')}</tr>`;

// ---------- wallpaper previews ----------
const seam = '<path d="M360 0V1080M720 0V1080M0 360H1080M0 720H1080" stroke="currentColor" stroke-width="2" stroke-dasharray="8 10" opacity=".5"/>';
const wallPanel = (theme, full) => `<figure class="wf"><figcaption>${theme === 'light' ? 'Light' : 'Dark'}, ${full ? 'full strength, dashes mark the tile edges' : theme === 'light' ? 'default 7% strength' : 'default 9% strength'}</figcaption><div class="t-${theme} wallpanel"><svg class="walllayer" style="opacity:${full ? 1 : 'var(--wall-op)'}" viewBox="0 0 1080 1080" aria-hidden="true">${[0, 1, 2].map(y => [0, 1, 2].map(x => `<use href="#wp-tile" x="${x * 360}" y="${y * 360}" width="360" height="360"/>`).join('')).join('')}${full ? seam : ''}</svg></div></figure>`;

const copy = [
  ['not-found', 'You\'ve sailed off the map', 'This page isn\'t on any chart. Let\'s get you back to harbour.', '404 page (NotFoundPage)', 'Replaces the big 404 number and the faint background icons.'],
  ['empty-conversations', 'Your cove is quiet', 'Start a chat and the first message will wash ashore.', 'Empty conversation list and empty DMs tab', ''],
  ['no-search-results', 'Nothing on the horizon', 'No matches for that. Try another word or check the spelling.', 'Search dialog and Explore with no results', ''],
  ['offline', 'The lighthouse is dark', 'Reconnecting… We\'ll pick up where you left off.', 'Offline or lost-connection screen', 'Lamp dark, calm rather than alarming.'],
  ['connect', 'Where are we heading today?', 'Enter your server\'s address to come into harbour.', 'Server select, login hero', ''],
  ['channel-welcome', 'Welcome to #general', 'This is where the channel begins. Tie up and say hello.', 'Start of a channel', ''],
  ['encrypted-devices', 'Your keys stay with you', 'Messages are sealed on this device. Add another device to read them there too.', 'Encrypted devices and key setup', ''],
  ['no-files', 'Nothing washed up yet', 'Files shared in this chat will collect here.', 'Shared files tab', ''],
  ['no-friends', "No one's moored here yet", 'Invite someone to share the harbour.', 'No friends or empty contacts', ''],
  ['empty-pins', 'Nothing anchored', 'Pin a message to keep it close.', 'Empty pins', ''],
];
const doodleCards = copy.map(([n, t, d, use, note]) => `<article class="dcard"><div class="pair"><div class="t-light panel">${doodle(n, 'wfull')}</div><div class="t-dark panel">${doodle(n, 'wfull')}</div></div><h3>${t}</h3><p>${d}</p><p class="use"><b>Used in:</b> ${use}. ${note}</p></article>`).join('');
const plannedCards = '';

const css = `
:root{color-scheme:light dark;--pg-bg:light-dark(#F4F0E8,#1A1814);--pg-card:light-dark(#FBF9F4,#242019);--pg-sec:light-dark(#EAE4D8,#2E2A22);--pg-fg:light-dark(#2A2620,#EDE8DF);--pg-mut:light-dark(#5F584E,#B1AA9C);--pg-line:light-dark(#DDD5C6,#3A352C);--pg-link:light-dark(#2A2620,#EDE8DF);--pg-pri:light-dark(#2A2620,#EDE8DF);--pg-prif:light-dark(#F4F0E8,#1A1814);--pg-coral:light-dark(#8C8374,#9A9283)}
:root[data-theme=light]{color-scheme:light}:root[data-theme=dark]{color-scheme:dark}
*{box-sizing:border-box}html{-webkit-text-size-adjust:100%}
body{margin:0;background:var(--pg-bg);color:var(--pg-fg);font:16px/1.6 "Nunito Sans",system-ui,-apple-system,"Segoe UI",sans-serif;overflow-x:hidden}
h1,h2,h3,h4{font-family:"Fraunces",Georgia,serif;font-weight:600;line-height:1.2;margin:0 0 .5em;letter-spacing:-.01em}
h1{font-size:clamp(2rem,6vw,3.4rem)}h2{font-size:clamp(1.5rem,4vw,2.1rem)}h3{font-size:1.15rem}h4{font-size:1rem}
p{margin:0 0 1em}a{color:var(--pg-link)}code{font:13px ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}
.wrap{max-width:1180px;margin:0 auto;padding:0 20px}
section{padding:56px 0;border-top:1px solid var(--pg-line)}
.lead{max-width:62ch;color:var(--pg-mut)}
.hero{display:grid;grid-template-columns:1.1fr 1fr;gap:32px;align-items:center;padding:48px 0 56px}
.hero .brandline{display:flex;gap:12px;align-items:center;margin-bottom:20px;font-family:"Fraunces",Georgia,serif;font-size:1.3rem}
.hero .brandline .logo{width:40px;height:40px}
.hero-art{background:var(--pg-card);border:1px solid var(--pg-line);border-radius:24px;padding:24px;--doodle-paper:var(--pg-card);--doodle-accent:var(--pg-coral);color:var(--pg-fg)}
.doodle{display:block;width:100%;height:auto;color:inherit}
.grid2{display:grid;grid-template-columns:1fr 1fr;gap:20px}
.pal{border-radius:20px;padding:20px}
.pal h3{margin-bottom:14px}
.swg{display:grid;grid-template-columns:repeat(auto-fill,minmax(150px,1fr));gap:8px}
.sw{border:1px solid;border-radius:12px;padding:10px 12px;display:flex;flex-direction:column;min-height:92px;font-size:12.5px;line-height:1.35}
.sw b{font-size:13px}.sw code{font-size:12px}.sw span{margin-top:auto;padding-top:6px}
.chips{display:flex;gap:8px;flex-wrap:wrap;margin-top:14px}
.chip{display:inline-flex;gap:6px;align-items:center;padding:4px 10px;border-radius:999px;border:1px solid currentColor;font-size:13px;font-weight:600}
.chip.s{color:var(--success)}.chip.w{color:var(--warning)}.chip.d{color:var(--destructive)}
.ic{width:18px;height:18px;flex:none}
.dgrid{display:grid;grid-template-columns:repeat(auto-fill,minmax(340px,1fr));gap:24px}
.dcard{background:var(--pg-card);border:1px solid var(--pg-line);border-radius:20px;padding:16px}
.dcard .pair{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:14px}
.panel{border-radius:12px;padding:14px;display:grid;place-items:center;aspect-ratio:1/1;border:1px solid var(--border);overflow:hidden}
.panel .doodle{max-width:100%;max-height:100%}
.nodraw{color:var(--muted-foreground);font-size:13px;text-align:center}
.dcard.todo{opacity:.85}
.use{font-size:14px;color:var(--pg-mut);margin:0}
.dcard p:not(.use){margin-bottom:.6em}
.pcard{background:var(--pg-card);border:1px solid var(--pg-line);border-radius:16px;padding:14px}
.pcard h4{margin-bottom:4px}.pcard .hex{margin:0 0 10px;color:var(--pg-mut);display:flex;gap:10px;flex-wrap:wrap}
.sims{display:grid;grid-template-columns:repeat(4,1fr);gap:8px}
.sim{display:flex;flex-direction:column;align-items:flex-start;gap:2px}.sim small{font-size:11px;color:var(--pg-mut);line-height:1.2}.sim .dl{font-weight:700;color:var(--pg-fg)}
.pairblk{display:flex;width:100%;height:34px;border-radius:8px;overflow:hidden;border:1px solid var(--pg-line)}.pairblk i{flex:1}
.nt{font-size:13px;color:var(--pg-mut);margin:10px 0 0}
.acc-col{display:grid;gap:14px}
table{border-collapse:collapse;width:100%;font-size:14px}th,td{text-align:left;padding:8px 10px;border-bottom:1px solid var(--pg-line);vertical-align:top}
.tablewrap{overflow-x:auto}
.demos{display:grid;grid-template-columns:1fr 1fr;gap:24px;margin:24px 0 40px}
.demos.one{grid-template-columns:1fr}
.demo{margin:0;min-width:0}.demo figcaption{font-size:14px;color:var(--pg-mut);margin-bottom:8px}
.fit{width:100%;overflow-x:auto;border-radius:18px;border:1px solid var(--pg-line)}
.fit.scaled{overflow:hidden}
.fit>div{transform-origin:0 0;margin:0 auto}
ul.chg{padding-left:1.2em}ul.chg li{margin:.4em 0}
footer{padding:32px 0 56px;color:var(--pg-mut);border-top:1px solid var(--pg-line);font-size:14px}
.altlogos{display:flex;gap:24px;flex-wrap:wrap;margin-top:20px;align-items:center}.altlogos figure{margin:0;text-align:center;font-size:13px;color:var(--pg-mut)}.altlogos .logo{width:72px;height:72px;display:block;margin:0 auto 6px}
/* ---- mock-ups ---- */
.mock{font-family:"Nunito Sans",system-ui,sans-serif;font-size:15px;line-height:1.4;color:var(--foreground);background:var(--background);position:relative;overflow:hidden}
.mock strong{font-weight:700}.mock small{color:var(--muted-foreground);font-size:12px}
.mock h2,.mock h3{font-family:"Fraunces",Georgia,serif;margin:0}
.mock .doodle{color:var(--foreground);--doodle-paper:var(--background);--doodle-accent:var(--coral);margin:0 auto}
.mock .w220{width:220px}.mock .w300{width:300px}.mock .w340{width:340px}
.phone{width:390px;height:780px;display:flex;flex-direction:column}
.bar{display:flex;align-items:center;gap:10px;padding:10px 12px;background:var(--card);border-bottom:1px solid var(--border);min-height:60px}
.grow{flex:1}.ib{display:inline-grid;place-items:center;width:36px;height:36px;color:var(--muted-foreground)}
.ib.round{background:var(--secondary);border-radius:50%;width:32px;height:32px;color:var(--foreground)}.ib.sendb{color:var(--link)}
.av{width:40px;height:40px;border-radius:50%;background:var(--primary);color:var(--primary-foreground);display:inline-grid;place-items:center;font-weight:700;flex:none}
.av.sm{width:30px;height:30px;font-size:13px}.av.a2{background:var(--coral);color:var(--coral-foreground)}.av.a3{background:var(--secondary);color:var(--foreground);border:1px solid var(--border)}
.ttl{display:flex;flex-direction:column;line-height:1.2}.brand{font-family:"Fraunces",Georgia,serif;font-size:1.25rem}
.logo-sm .logo{width:30px;height:30px;display:block}
.chat .msgs,.desktop main .msgs{flex:1;padding:14px 12px;display:flex;flex-direction:column;gap:12px;position:relative;overflow:hidden}
.datepill{align-self:center;background:var(--card);border:1px solid var(--border);border-radius:999px;padding:2px 12px;font-size:12px;color:var(--muted-foreground)}
.row{display:flex;gap:8px;align-items:flex-end}.row.out{justify-content:flex-end}.row>div{max-width:82%}
.meta{font-size:12px;color:var(--muted-foreground);margin:0 0 2px 4px}.meta b{color:var(--foreground);margin-right:4px}
.bub{padding:8px 12px;border-radius:16px;border:1px solid;box-shadow:0 1px 2px rgb(0 0 0/.12)}
.bub.in{background:var(--incoming);border-color:var(--incoming-border);color:var(--foreground);border-bottom-left-radius:4px}
.bub.out{background:var(--own);border-color:var(--own-border);color:var(--own-fg);border-bottom-right-radius:4px}
.bub .at{display:inline-flex;vertical-align:-3px;margin-right:4px}
.tick{display:flex;gap:4px;align-items:center;justify-content:flex-end;font-size:11.5px;margin-top:2px;color:var(--own-fg);opacity:.9}.tick .ic{width:16px;height:16px;color:var(--link)}
.tick.err{color:var(--destructive);opacity:1;font-weight:700}.tick.err .ic{color:var(--destructive)}
.dark-text{color:var(--foreground)}
.unreadline{display:flex;align-items:center;gap:10px;color:var(--foreground);font-size:12.5px;font-weight:700}.unreadline:before,.unreadline:after{content:"";flex:1;height:1px;background:var(--coral)}.unreadline span{background:var(--coral);color:var(--coral-foreground);padding:1px 10px;border-radius:999px}
.badge{display:inline-grid;place-items:center;min-width:20px;height:20px;padding:0 6px;border-radius:999px;font-size:12px;font-weight:800;background:var(--primary);color:var(--primary-foreground);vertical-align:1px}
.badge.coralb{background:var(--coral);color:var(--coral-foreground)}
.jump{position:absolute;right:14px;bottom:10px;width:44px;height:44px;border-radius:50%;border:1px solid var(--border);background:var(--card);color:var(--foreground);display:grid;place-items:center;cursor:default}.jump .badge{position:absolute;top:-8px;right:-4px}
.composer{display:flex;align-items:center;gap:6px;padding:10px 12px;background:var(--card);border-top:1px solid var(--border)}
.field{flex:1;border:1px solid var(--input);border-radius:12px;padding:9px 12px;color:var(--muted-foreground);background:var(--background)}
.field.big{padding:13px 14px;font-size:16px;color:var(--foreground);margin:6px 0 16px}.field.srch{flex:none;margin:10px 12px;display:flex;gap:8px;align-items:center;border-radius:999px}
.tabs{display:flex;gap:4px;padding:8px 12px 0;background:var(--card);border-bottom:1px solid var(--border)}.tabs span{padding:8px 12px;color:var(--muted-foreground);font-weight:700;border-bottom:3px solid transparent;display:inline-flex;gap:6px;align-items:center}.tabs .on{color:var(--link);border-color:var(--link)}
.empty{flex:1;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:24px 32px;gap:6px}.empty h3{font-size:1.4rem;margin-top:8px}.empty p{color:var(--muted-foreground);margin:0 0 14px;max-width:28ch}
.btn{display:inline-flex;gap:8px;align-items:center;justify-content:center;border:1px solid transparent;border-radius:10px;padding:0 20px;height:44px;font:700 15px "Nunito Sans",system-ui,sans-serif;cursor:default}
.btn.pri{background:var(--primary);color:var(--primary-foreground)}.btn.sec{background:var(--secondary);color:var(--foreground);border-color:var(--border)}.btn.block{width:100%}
.status{padding:10px 14px;background:var(--card);border-top:1px solid var(--border);display:flex;gap:8px;align-items:center;font-size:13.5px}.status.ok{color:var(--success)}.status.ok span{color:var(--foreground)}
.page404{width:820px;height:600px;display:flex;flex-direction:column;align-items:center;justify-content:center}
.page404 .inner{display:flex;flex-direction:column;align-items:center;text-align:center;padding:0 24px;max-width:480px}
.page404 h2{font-size:2rem;margin:10px 0 8px}.page404 p{color:var(--muted-foreground);font-size:16px;margin:0 0 26px}
.pill404{background:var(--primary);color:var(--primary-foreground);border-radius:999px;padding:2px 14px;font-weight:700;font-size:13px;margin-top:6px}
.btns{display:flex;gap:10px;flex-wrap:wrap;justify-content:center}.foot{position:absolute;bottom:22px;color:var(--muted-foreground);font-size:12px}
.page404 .foot{position:static;margin-top:30px}
.connect{background:var(--background)}.connect .hero{display:grid;place-items:center;flex:1;padding:24px 0 0}
.card-sheet{background:var(--card);border:1px solid var(--border);border-radius:24px 24px 0 0;padding:26px 24px 30px;margin-top:8px}
.card-sheet h2{text-align:center;font-size:1.7rem}.sub{text-align:center;color:var(--muted-foreground);margin:4px 0 22px}
.card-sheet label{font-weight:700;font-size:14px}.card-sheet label i{color:var(--destructive);font-style:normal;font-weight:600;font-size:12.5px;margin-left:6px}
.note{font-style:italic;color:var(--muted-foreground);font-size:13px;text-align:center;margin:16px 0 0}
.connect .foot{position:static;text-align:center;padding:14px 0 18px;background:var(--card)}
.desktop{width:1100px;height:660px;display:flex}
.desktop aside{width:310px;background:var(--card);border-right:1px solid var(--border);display:flex;flex-direction:column}
.desktop main{flex:1;display:flex;flex-direction:column;min-width:0}
.li{display:flex;gap:10px;padding:10px 12px;margin:0 6px;border-radius:12px;align-items:center}.li.active{background:var(--accent)}
.lt{flex:1;min-width:0}.l1,.l2{display:flex;justify-content:space-between;gap:8px;align-items:center}.l2 span{color:var(--muted-foreground);font-size:13px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
`;
const js = `(function(){var boxes=[].slice.call(document.querySelectorAll('.fit'));function fit(){boxes.forEach(function(b){var w=+b.dataset.w,inner=b.firstElementChild,s=Math.min(1,b.clientWidth/w);inner.style.width=w+'px';if(s<1){b.classList.add('scaled');inner.style.transform='scale('+s+')';b.style.height=Math.ceil(inner.offsetHeight*s)+'px'}else{b.classList.remove('scaled');inner.style.transform='';b.style.height=''}})}
window.addEventListener('resize',fit);if(document.fonts&&document.fonts.ready)document.fonts.ready.then(fit);fit();window.addEventListener('load',fit)})();`;

const palVars = PAL.map(p => ['light', 'dark'].map(t => `.p-${p.letter} .t-${t},[data-palette="${p.letter}"] .t-${t}{${toVars(p[t])};color:var(--foreground);background:var(--background);color-scheme:${t}}`).join('')).join('\n');
const css2 = `
.hero-art .doodle{max-width:520px;margin:0 auto}
.palgrid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,520px),1fr));gap:24px;margin-top:28px}
.palcard{background:var(--pg-card);border:1px solid var(--pg-line);border-radius:22px;padding:18px;min-width:0}
.palcard header{display:flex;gap:14px;align-items:flex-start;margin-bottom:14px}
.palcard header p{margin:0;color:var(--pg-mut);font-size:15px}
.palcard h3{font-size:1.35rem;margin-bottom:4px}
.letter{flex:none;width:48px;height:48px;border-radius:14px;background:var(--pg-fg);color:var(--pg-bg);display:grid;place-items:center;font:700 1.5rem "Fraunces",Georgia,serif}
.logos{display:flex;gap:12px;align-items:center;flex-wrap:wrap;margin-bottom:14px}.logos small{color:var(--pg-mut);font-size:13px}
.lg{display:grid;place-items:center;width:64px;height:64px;border-radius:16px;border:1px solid var(--border)}.lg .logo{width:40px;height:40px}
.strips{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,230px),1fr));gap:12px;margin-bottom:16px}
.strip{border-radius:14px;padding:10px;border:1px solid var(--border)}.strip h4{margin:0 0 8px;font-size:.9rem}
.sg{display:grid;grid-template-columns:repeat(4,1fr);gap:6px}
.ps{border:1px solid;border-radius:8px;padding:5px 6px;min-height:52px;display:flex;flex-direction:column;justify-content:space-between;line-height:1.25}.ps i{font-style:normal;font-size:10.5px;font-weight:700}.ps code{font-size:10.5px}
.minis{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,230px),1fr));gap:12px}
.mwrap{border-radius:16px;border:1px solid var(--border);overflow:hidden;min-width:0}
.mini{width:100%;height:430px;display:flex;flex-direction:column;font-size:13.5px}
.mini .bar{min-height:52px;padding:8px 12px}.mini .msgs{flex:1;padding:10px;display:flex;flex-direction:column;gap:9px;position:relative;overflow:hidden}
.mini .w110{width:110px}.mini .doodle{margin:0 auto 2px}
.mini .composer{padding:8px 10px}
.stat{display:flex;gap:10px;flex-wrap:wrap;margin:14px 0 0}.chips2{display:flex;gap:6px;flex-wrap:wrap;padding:8px;border-radius:12px;border:1px solid var(--border)}
.chips2 .chip{font-size:12px;padding:2px 8px}
.pickrow{display:flex;gap:8px;flex-wrap:wrap;margin:8px 0 8px}
.pick{display:inline-flex;align-items:center;gap:8px;min-height:44px;padding:0 16px 0 12px;border-radius:999px;border:2px solid var(--pg-line);background:var(--pg-card);color:var(--pg-fg);font:600 15px "Nunito Sans",system-ui,sans-serif;cursor:pointer}
.pick[aria-pressed=true]{border-color:var(--pg-fg);background:var(--pg-sec)}
.pick:focus-visible{outline:3px solid var(--pg-fg);outline-offset:3px}
.pick .dot{width:14px;height:14px;border-radius:50%;border:1px solid var(--pg-line)}
.pick b{font-family:"Fraunces",Georgia,serif}
.ptable{border-collapse:collapse;min-width:760px}.ptable th,.ptable td{white-space:nowrap}.ptable thead th{position:sticky;top:0;background:var(--pg-card)}
.ptable tbody th{white-space:normal;font-weight:600;min-width:200px}.ptable th small{display:block;font-weight:400;color:var(--pg-mut)}
.ptable td b.lo{color:var(--pg-fg);background:var(--pg-sec);border:1px dashed var(--pg-fg);border-radius:6px;padding:0 4px}
.ptable .ic{width:14px;height:14px;vertical-align:-2px}
.walllayer{position:absolute;inset:0;width:100%;height:100%;opacity:var(--wall-op);pointer-events:none;z-index:0}
.msgs>*:not(.walllayer):not(.jump){position:relative;z-index:1}
.wgrid{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px}.wf{margin:0;min-width:0}.wf figcaption{font-size:13px;color:var(--pg-mut);margin-bottom:6px}
.wallpanel{position:relative;aspect-ratio:1/1;border-radius:14px;border:1px solid var(--border);overflow:hidden}
.bub.mention{background:var(--mention-bg);color:var(--foreground);border-color:var(--incoming-border);border-left:5px solid var(--mention-fg);font-weight:400}
.at-t{font-weight:800;color:var(--mention-fg)}
.tick.err{color:var(--destructive)}
.note2{font-size:14px;color:var(--pg-mut)}
@media (max-width:599px){.wgrid{grid-template-columns:1fr}}
`;
const js2 = `(function(){var scr=document.getElementById('screens-wrap');var btns=[].slice.call(document.querySelectorAll('.pick'));btns.forEach(function(b){b.addEventListener('click',function(){scr.setAttribute('data-palette',b.dataset.pal);btns.forEach(function(o){o.setAttribute('aria-pressed',o===b?'true':'false')});var l=document.getElementById('pal-live');if(l)l.textContent='Screens now use palette '+b.dataset.pal})})})();`;

const html = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Cove Tidewater redesign, round two: choose a palette</title>
<meta name="claude:search" content="Design review, round two, for the Cove Tidewater redesign of a self-hosted encrypted chat app. The owner chooses one of five colour palettes by letter: A Harbour Blue, B Twilight Indigo, C Clay and Sand, D Slate and Marigold, E Rose Shell. Each is shown in light and dark with swatches, the recoloured logo and a phone chat preview, with contrast and colour-blind checks for all five. It also shows the hand-drawn coastal doodle set, a seamless wallpaper tile, and mock-up screens (chat, empty list, server select, 404, desktop) that can be switched between palettes.">
<meta name="viewport" content="width=device-width, initial-scale=1">
<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Fraunces:opsz,wght@9..144,500;9..144,600&family=Nunito+Sans:ital,wght@0,400;0,600;0,700;0,800;1,400&display=swap" rel="stylesheet">
<style>${css}${css2}
${palVars}
@media (max-width:899px){.demos{grid-template-columns:1fr}.hero{grid-template-columns:1fr}}
@media (max-width:599px){.grid2,.wallrow{grid-template-columns:1fr}.dgrid{grid-template-columns:1fr}.sims{grid-template-columns:repeat(2,1fr)}section{padding:40px 0}.wrap{padding:0 16px}.palcard{padding:14px}}
</style>
</head>
<body>
<svg width="0" height="0" style="position:absolute" aria-hidden="true">${sym}${iconSyms}${wpSym}</svg>
<div class="wrap">
<header class="hero"><div><div class="brandline">${logoInk} Cove</div><h1>Tidewater, round two: choose a palette</h1><p class="lead">The doodles stay. The teal and green are gone. Below are five palettes, each in light and dark. Look at them in the cards, then answer with a letter: A, B, C, D or E. This page is in neutral paper and ink on purpose, so the colours only appear inside the cards and mock-ups.</p>
<p class="note2">Also new: a doodle fix for the 404, a wallpaper that repeats without gaps, and calmer mention rows.</p></div>
<div class="hero-art">${doodle('connect')}</div></header>

<section id="concept"><h2>Concept</h2><p class="lead">A cove is a sheltered harbour, and that is what a self-hosted, end-to-end-encrypted chat is: your own safe place to keep conversations, away from open water. So every picture comes from the shoreline: a bottle on the sand for a quiet inbox, a spyglass for a search with no answer, a dark lighthouse when the connection drops. The line is one loose ink stroke with a single accent colour, so the pictures stay light and never compete with the messages. The accent colour of the chosen palette fills the doodles.</p></section>

<section id="palettes"><h2>Choose a palette</h2><p class="lead">Five directions, none of them green or teal. In every palette the light theme has no pure white surface, dark text is slightly off-white, all text pairs reach 4.5:1 and input edges 3:1. Neutrals lean toward the palette's own hue family. Success is a muted green used only as a status colour, always with an icon and a label. Each card shows swatches with hex, the logo, and a phone chat in both themes: an incoming and an own bubble, a mention (left bar and the @ text), an unread badge and a doodle.</p>
<div class="palgrid">${palCards}</div></section>

<section id="accessibility"><h2>Accessibility, all five palettes</h2><p class="lead">L is the light theme and D the dark theme. The first table is WCAG contrast (the minimum is in brackets). The second is the lightness difference &Delta;L (OKLab, 0 to 100) taken as the lowest value across normal vision, protanopia, deuteranopia and tritanopia (Machado matrices). The target is 15 or more for pairs that must be told apart. A value below target is outlined and marked with a triangle, and is never the only cue: bubbles have a border and sit on opposite sides, mentions have a bar and an @ glyph, links are underlined, and success, warning and error always carry an icon and a label.</p>
<h3>Contrast ratios</h3><div class="tablewrap"><table class="ptable"><thead>${thead}</thead><tbody>${textTable}</tbody></table></div>
<h3 style="margin-top:28px">Told apart under colour-blind simulation</h3><div class="tablewrap"><table class="ptable"><thead>${thead}</thead><tbody>${sepTable}</tbody></table></div>
<p class="lead" style="margin-top:16px">Honest limits: in light mode, success, warning and error cannot all be 15 apart in lightness while each stays readable as text on a light surface, so those rely on their icons and labels in every palette. Mention rows are meant to be calm, so they are close to the page by design; the left bar and the @ text carry them.</p></section>

<section id="doodles" data-palette="A"><h2>Doodle set</h2><p class="lead">Light and dark side by side, with where each is used and the proposed copy. The line is currentColor and the accent is --doodle-accent, so one file serves every palette and both themes. Shown here with palette A.</p>
<div class="dgrid">${doodleCards}</div>
<p class="note2" style="margin-top:14px">New this round: the 404 now shows a paper boat sailing right off the torn edge of the sea map, with the dotted route stopping at the edge. The shared-files crab was regenerated once and the first version read better, so it was kept.</p>
<h3 style="margin-top:32px">Wallpaper tile, seamless</h3><p class="lead">Rebuilt by script from the same hand-drawn motifs: staggered rows, small random rotation and scale, seeded so it is reproducible, with every motif that crosses an edge duplicated on the opposite edge. The 3 by 3 repeat below shows no seams and no empty bands. Default strength is now 7% in light and 9% in dark (the token --wallpaper-opacity).</p>
<div class="wgrid">${wallPanel('light', false)}${wallPanel('dark', false)}${wallPanel('light', true)}${wallPanel('dark', true)}</div></section>

<section id="mockups"><h2>Screens</h2><p class="lead">Built with the tokens on the current layouts. This is a reskin plus illustration, not a new information architecture. Pick a palette to swap all the screens below; each screen is shown in both themes and scales down on narrow screens.</p>
<div class="pickrow" role="group" aria-label="Palette for the screens below">${picker}</div><p class="note2" id="pal-live" aria-live="polite">Screens use palette A</p>
<div id="screens-wrap" data-palette="A">
<h3>Chat</h3><div class="demos">${themed(phoneChat, 390, 'Phone')}</div>
<h3>Empty conversation list</h3><div class="demos">${themed(phoneEmpty, 390, 'Phone')}</div>
<h3>Server select</h3><div class="demos">${themed(connect, 390, 'Phone')}</div>
<h3>404 page</h3><div class="demos">${themed(notFound, 820, 'Web')}</div>
<h3>Desktop</h3><div class="demos one">${themed(desktop, 1100, 'Desktop')}</div></div></section>

<section id="code"><h2>What changes in code</h2><ul class="chg">
<li>client-web/src/index.css: replace the .dark and .light token blocks with the chosen file from palettes/ (for example palettes/a-harbour-blue.css). --coral becomes --accent-brand and --accent-brand-foreground; add --doodle-ink, --doodle-accent, --doodle-paper and --wallpaper-opacity. Expose accent-brand in the Tailwind theme.</li>
<li>client-android Color.kt and BuiltinThemes.kt: swap the two built-in themes for the hex values in the chosen file, and add an accent-brand colour for unread badges.</li>
<li>Desktop shell: update the window background and tray icon tint to match, and use the recoloured app icon.</li>
<li>Logo and icons: bubble fill takes the palette's primary; the wave strokes stay exactly #FFFFFF; the shape is untouched.</li>
<li>EmptyState gains an illustration prop that takes a doodle name. The doodles ship as SVG components using currentColor, var(--doodle-accent) and var(--doodle-paper).</li>
<li>NotFoundPage swaps the large 404 number and faint icons for the sea-map doodle, with the new copy.</li>
<li>Mentions: a soft tint of the accent behind the message, a 5px left bar and a bold @ name, instead of the loud amber row.</li>
<li>Wallpaper: add doodles/wallpaper-tile.svg to client-web/src/assets/patterns/ as a pattern, drawn at 7% opacity in light and 9% in dark, with --doodle-paper set to the chat background.</li>
</ul></section>
<footer>Cove Tidewater redesign, round two. Doodles generated with Recraft and cleaned for theming; wallpaper, palettes and logo variants are built by script in tools/.</footer>
</div>
<script>${js}${js2}</script>
</body>
</html>`;
fs.writeFileSync(path.join(base, 'review.html'), html);
console.log('review.html', (html.length / 1024).toFixed(0) + ' KB');

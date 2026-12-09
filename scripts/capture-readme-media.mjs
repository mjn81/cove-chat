#!/usr/bin/env node
/**
 * Regenerates the README / website media in docs/screenshots/ from a scratch Cove instance.
 *
 *   node scripts/capture-readme-media.mjs [--only seed,shots,video] [--hold]
 *
 * What it does, start to finish:
 *   1. builds the backend and starts it on port 4510 with a throw-away data directory,
 *   2. starts the web client (vite dev server) on port 5210 pointing at that backend,
 *   3. seeds fictional people, channels and conversations through the real REST + WebSocket API
 *      (messages are encrypted with the channel keys exactly like a client does),
 *   4. drives the web client with playwright-core and system Edge (1440x900 at device scale factor 2),
 *   5. writes the PNGs and demo.webp to docs/screenshots/ and stops everything it started.
 *
 * Requirements: Go, Node 22+, pnpm dependencies installed in client-web/ (`make front/install`), ffmpeg on PATH, and the
 * packages `playwright-core` and `sharp`. Those two are not repo dependencies; install them anywhere and point
 * CAPTURE_NODE_MODULES at that node_modules directory (sharp is also found in website/node_modules). Set
 * EDGE_PATH if Edge is not in its default Windows location. Ports 4510 and 5210 must be free.
 *
 * The seed data is fictional: first names only, no real people and no brands.
 */
import { spawn, spawnSync } from 'node:child_process';
import { createRequire } from 'node:module';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { webcrypto } from 'node:crypto';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const OUT = path.join(ROOT, 'docs', 'screenshots');
const API_PORT = 4510;
const WEB_PORT = 5210;
const API = `http://localhost:${API_PORT}`;
const WEB = `http://localhost:${WEB_PORT}`;
const PASSWORD = 'harbor-lantern-42-demo';
const MASTER = 'readme-capture-master-password-0123456789';

// Every request and every browser context uses this User-Agent, so the seed's sign-ins and the screenshots' sign-ins
// count as the same device and the server does not post a "New login" notice into the Cove chat.
const UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36 Edg/130.0.0.0';

const args = process.argv.slice(2);
const only = new Set((args.find((a) => a.startsWith('--only='))?.slice(7) ?? args[args.indexOf('--only') + 1] ?? '').split(',').filter((s) => s && !s.startsWith('--')));
const want = (step) => only.size === 0 || only.has(step);
const HOLD = args.includes('--hold');

// ---------- dependency lookup ----------
function lib(name) {
  const dirs = [process.env.CAPTURE_NODE_MODULES, path.join(ROOT, 'node_modules'), path.join(ROOT, 'website', 'node_modules'), path.join(ROOT, 'client-web', 'node_modules')].filter(Boolean);
  for (const d of dirs) {
    try {
      return createRequire(path.join(d, '_.js'))(name);
    } catch {
      /* try the next one */
    }
  }
  throw new Error(`Cannot find "${name}". Install it and set CAPTURE_NODE_MODULES to its node_modules directory.`);
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const log = (...a) => console.log('[capture]', ...a);

// ---------- process management ----------
const children = [];
function start(cmd, argv, opts) {
  const child = spawn(cmd, argv, { stdio: ['ignore', 'pipe', 'pipe'], windowsHide: true, ...opts });
  child.output = '';
  child.stdout.on('data', (d) => (child.output += d));
  child.stderr.on('data', (d) => (child.output += d));
  children.push(child);
  return child;
}
function stopAll() {
  for (const c of children) {
    if (c.exitCode !== null) continue;
    if (process.platform === 'win32') spawnSync('taskkill', ['/pid', String(c.pid), '/t', '/f'], { stdio: 'ignore' });
    else c.kill('SIGKILL');
  }
}
process.on('exit', stopAll);
process.on('SIGINT', () => process.exit(130));

async function waitFor(url, what, ms = 90000) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    try {
      const r = await fetch(url);
      if (r.ok || r.status === 404) return;
    } catch {
      /* not up yet */
    }
    await sleep(500);
  }
  throw new Error(`${what} did not come up at ${url}`);
}

async function assertPortFree(port) {
  try {
    await fetch(`http://127.0.0.1:${port}/`, { signal: AbortSignal.timeout(1500) });
  } catch {
    return;
  }
  throw new Error(`Port ${port} is already in use`);
}

// ---------- seed helpers ----------
const b64 = (bytes) => Buffer.from(bytes).toString('base64');
const unb64 = (s) => new Uint8Array(Buffer.from(s, 'base64'));

async function rest(token, method, url, body) {
  const r = await fetch(API + url, {
    method,
    headers: { 'Content-Type': 'application/json', 'User-Agent': UA, ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const text = await r.text();
  if (!r.ok) throw new Error(`${method} ${url} -> ${r.status} ${text}`);
  return text ? JSON.parse(text) : {};
}

/**
 * The seeded conversations are spread over the last day instead of all landing in the same minute. The API cannot set a
 * message time, so the scratch backend is built with a tiny build-time overlay (see buildBackend): it subtracts the
 * number of minutes found in a file from "now" whenever a message is stored. This script writes that file before each
 * message and walks the clock forward with natural, uneven gaps. Nothing in the repository is changed, and a real
 * server never reads the file.
 */
const clock = { file: '', ago: 0, scale: 1, n: 0 };
const GAPS = [1, 2, 1, 4, 1, 3, 7, 1, 2, 9, 1, 5, 2, 12, 1, 3];
function setSkew(minutes) {
  if (clock.file) writeFileSync(clock.file, String(Math.max(0, minutes)));
}
/** Starts a conversation `ago` minutes in the past; `scale` stretches its gaps. */
function scene(ago, scale = 1) {
  clock.ago = ago;
  clock.scale = scale;
  clock.n = 0;
  setSkew(ago);
}
/** Stamps the next message with the current scene time, then moves the scene clock on by a natural gap. */
function stamp() {
  setSkew(clock.ago);
  clock.ago = Math.max(1, clock.ago - GAPS[clock.n++ % GAPS.length] * clock.scale);
}

/** Marks a chat read as of the scene's current time (the read time goes through the same overlay as message times). */
async function readNow(person, channelId) {
  setSkew(clock.ago + 0.5); // half a minute before the next message
  await sleep(150);
  person.read(channelId);
  await sleep(250);
}

/** One signed-in person: a REST token plus a live WebSocket that collects channel keys and echoes. */
class Person {
  constructor(name) {
    this.name = name;
    this.keys = new Map();
    this.waiters = [];
    this.seen = [];
  }
  async connect() {
    const me = await rest(null, 'POST', '/api/login', { username: this.name, password: PASSWORD });
    this.id = me.id;
    this.token = me.token;
    this.ws = new WebSocket(`ws://localhost:${API_PORT}/ws`, ['cove-token.' + this.token.replace(/=+$/, '')]);
    this.ws.onmessage = (e) => this.onEvent(JSON.parse(String(e.data)));
    await new Promise((res, rej) => {
      this.ws.onopen = res;
      this.ws.onerror = () => rej(new Error('websocket failed for ' + this.name));
    });
  }
  onEvent(ev) {
    if (ev.type === 'channel_key') this.keys.set(ev.payload.channel_id, unb64(ev.payload.aes_key));
    this.seen.push(ev);
    this.waiters = this.waiters.filter((w) => !w(ev));
  }
  waitEvent(pred, ms = 8000) {
    return new Promise((resolve, reject) => {
      const t = setTimeout(() => reject(new Error('timed out waiting for an event for ' + this.name)), ms);
      this.waiters.push((ev) => {
        if (!pred(ev)) return false;
        clearTimeout(t);
        resolve(ev);
        return true;
      });
    });
  }
  async key(channelId) {
    for (let i = 0; i < 40 && !this.keys.has(channelId); i++) await sleep(150);
    if (!this.keys.has(channelId)) throw new Error(`${this.name} has no key for ${channelId}`);
    return webcrypto.subtle.importKey('raw', this.keys.get(channelId), { name: 'AES-GCM' }, false, ['encrypt']);
  }
  send(type, payload) {
    this.ws.send(JSON.stringify({ type, payload }));
  }
  /** Sends a text (or poll) message and resolves with the stored message once it is echoed back. */
  async say(channelId, text, opts = {}) {
    const key = await this.key(channelId);
    const iv = webcrypto.getRandomValues(new Uint8Array(12));
    const body = opts.type === 'poll' ? JSON.stringify({ q: opts.question, o: opts.options }) : text;
    const cipher = new Uint8Array(await webcrypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, new TextEncoder().encode(body)));
    const ct = b64(cipher);
    const echo = this.waitEvent((e) => e.type === 'message' && e.payload.channel_id === channelId && e.payload.ciphertext === ct);
    stamp();
    this.send('message', {
      channel_id: channelId,
      type: opts.type ?? 'text',
      ciphertext: ct,
      nonce: b64(iv),
      compression: 'none',
      ...(opts.replyTo ? { reply_to_id: opts.replyTo } : {}),
      ...(opts.poll ? { poll: opts.poll } : {}),
    });
    const ev = await echo;
    await sleep(opts.pause ?? 120);
    return ev.payload;
  }
  react(channelId, messageId, emoji) {
    this.send('reaction_add', { channel_id: channelId, message_id: messageId, emoji });
  }
  read(channelId) {
    this.send('read_receipt', { channel_id: channelId });
  }
}

// ---------- the story the seed tells ----------
const PEOPLE = ['maya', 'jonas', 'priya', 'tomas', 'lena', 'omar', 'sofia', 'noor'];

async function seed() {
  setSkew(1500); // the Cove welcome and sign-in notices are a day old, and read below
  const people = {};
  const ids = {};
  for (const name of PEOPLE) {
    const r = await rest(null, 'POST', '/api/register', { username: name, password: PASSWORD });
    ids[name] = r.id;
  }
  for (const name of PEOPLE) {
    const p = new Person(name);
    await p.connect();
    people[name] = p;
  }
  const maya = people.maya;
  const mk = async (name, description, members, isPrivate = false) => {
    const ch = await rest(maya.token, 'POST', '/api/channels', { name, description, is_private: isPrivate, members: members.map((m) => ids[m]) });
    return ch.id;
  };
  const all = PEOPLE.filter((n) => n !== 'maya');

  const general = await mk('general', 'Announcements and everyday chat for the whole group', all);
  const design = await mk('design-crit', 'Share work in progress and get friendly feedback', ['jonas', 'priya', 'tomas', 'lena', 'sofia']);
  const hikes = await mk('weekend-hikes', 'Trails, gear and who is driving', ['jonas', 'omar', 'noor', 'tomas', 'sofia']);
  const books = await mk('book-club', 'One book a month, no spoilers before the meeting', ['priya', 'lena', 'noor', 'sofia']);
  const recipes = await mk('recipes', 'Things we actually cooked this week', ['omar', 'lena', 'sofia', 'jonas']);
  const farsi = await mk('گفتگوی دوستان', 'گپ روزمره و هماهنگی برنامه‌ها', ['priya', 'omar', 'noor']);
  const dm = {};
  for (const n of ['priya', 'jonas', 'omar']) dm[n] = (await rest(maya.token, 'POST', '/api/channels', { members: [ids[n]], is_private: true })).id;

  const P = people;
  // general: this morning, ending about an hour ago
  scene(400, 4);
  const g1 = await P.lena.say(general, 'Good morning, everyone. The office plants survived the holiday week, in case anyone was worried.');
  P.maya.react(general, g1.id, '😂');
  await P.maya.say(general, 'Great news. Who is on watering duty this week?');
  await P.omar.say(general, 'I can take Tuesday and Thursday.');
  await P.sofia.say(general, 'I will do Monday and Friday. Weekend is up for grabs!');
  const g2 = await P.maya.say(general, 'Reminder: the monthly check-in is tomorrow at 17:00. Agenda is in the pinned message.');
  await rest(maya.token, 'POST', `/api/channels/${general}/pins/${g2.id}`);
  P.jonas.react(general, g2.id, '👍');
  P.priya.react(general, g2.id, '👍');
  await readNow(maya, general); // Maya has read up to here: the two replies below show as unread
  await P.tomas.say(general, 'Thanks Maya. I will bring the demo of the new onboarding flow.');
  await P.noor.say(general, 'Can we start 10 minutes later? I have a dentist appointment right before.');
  await P.maya.say(general, 'Sure, 17:10 works for me.');

  // design-crit (the main hero conversation): the last hour or so
  scene(95, 1.6);
  await P.jonas.say(design, 'Pushed a new version of the settings page. The sidebar now collapses on narrow screens.');
  await P.priya.say(design, 'Looks much calmer. I like how the section titles got smaller.');
  const d3 = await P.maya.say(design, 'Agreed. One thing: the toggle rows feel a bit tight. Could we add a little more space between them?');
  P.jonas.react(design, d3.id, '👍');
  await P.jonas.say(design, 'Good catch. I will bump the row height from 40 to 48 and check it on the phone preview.', { replyTo: d3.id });
  const d5 = await P.tomas.say(design, 'While you are at it, the accent colour on the focus ring is hard to see on the light theme.');
  P.lena.react(design, d5.id, '👀');
  P.sofia.react(design, d5.id, '💯');
  await P.lena.say(design, 'I measured it: the contrast is 2.1:1. We need at least 3:1 for UI components.');
  await P.priya.say(design, 'I can send a darker variant of the accent. Give me ten minutes.');
  const d8 = await P.priya.say(design, 'Done, it is in the shared palette file as "accent-strong". Contrast is 4.6:1 on white.');
  P.maya.react(design, d8.id, '🎉');
  P.jonas.react(design, d8.id, '🎉');
  await rest(maya.token, 'POST', `/api/channels/${design}/pins/${d8.id}`);
  await P.maya.say(design, 'Perfect, thank you both. Let us ship the spacing and the new accent together on Thursday.', { pause: 400 });

  // hikes (poll): a few hours ago
  scene(260, 3);
  await P.omar.say(hikes, 'The forecast for Saturday looks great. Anyone up for the ridge trail?');
  await P.noor.say(hikes, 'Yes please! How long is it?');
  await P.omar.say(hikes, 'About 14 km, around five hours with breaks.');
  await P.jonas.say(hikes, 'Where do we want to meet?', {});
  const poll = await P.omar.say(hikes, '', { type: 'poll', question: 'What time should we meet on Saturday?', options: ['07:00', '08:30', '10:00'], poll: { options: 3, multiple: false, anonymous: false } });
  P.send; // keep linter quiet
  const vote = (p, i) => p.send('poll_vote', { channel_id: hikes, message_id: poll.id, option_indexes: [i] });
  vote(P.omar, 1);
  vote(P.noor, 1);
  vote(P.jonas, 0);
  vote(P.sofia, 1);
  await sleep(300);
  await readNow(maya, hikes);
  await P.tomas.say(hikes, 'I will bring a thermos of tea for the summit.');

  // book club: yesterday evening
  scene(1140, 6);
  await P.priya.say(books, 'Finished chapter 12. That twist with the lighthouse keeper was unexpected!');
  await P.lena.say(books, 'No spoilers please, I am only on chapter 8 :)');
  await P.noor.say(books, 'We will talk about it at the meeting on the 18th. Same café?');
  await P.sofia.say(books, 'Works for me. I will reserve the big table.');

  // recipes
  scene(330, 5);
  await P.omar.say(recipes, 'Made the lentil soup from last week. Added a squeeze of lemon at the end and it was a big improvement.');
  await P.lena.say(recipes, 'Lemon at the end is the secret to everything.');
  await P.sofia.say(recipes, 'Can you share the quantities? I want to make it for a dinner on Friday.');

  // Persian channel (RTL screenshot)
  scene(170, 2);
  const f1 = await P.priya.say(farsi, 'سلام به همه! برنامه‌ی آخر هفته چیه؟');
  await P.omar.say(farsi, 'سلام پریا. من فکر می‌کنم بریم کوه، هوا عالیه.');
  await P.noor.say(farsi, 'من موافقم! ساعت چند راه بیفتیم؟');
  const f4 = await P.maya.say(farsi, 'ساعت هشت و نیم خوبه. من صبحانه می‌آورم.');
  P.priya.react(farsi, f4.id, '❤️');
  P.omar.react(farsi, f4.id, '👍');
  await P.priya.say(farsi, 'عالی! پس قرارمون شنبه ساعت هشت و نیم دم ایستگاه.', { replyTo: f4.id });
  await P.noor.say(farsi, 'یادتون نره آب و میوه ببرید 🍎');

  // direct messages
  scene(70, 1.5);
  await P.priya.say(dm.priya, 'Hi Maya, do you have a minute to look at the new icon set?');
  await P.maya.say(dm.priya, 'Of course. Send it over.');
  await P.priya.say(dm.priya, 'Here is the plan: I will export everything as SVG tonight and share the folder tomorrow morning.');
  await P.maya.say(dm.priya, 'Perfect. Could you also include the dark variants?');
  await readNow(maya, dm.priya);
  await P.priya.say(dm.priya, 'Already on it. I will name them with a -dark suffix so they are easy to find.');
  scene(52, 1);
  await P.jonas.say(dm.jonas, 'Did you get a chance to review my pull request?');
  scene(1250, 1);
  await P.omar.say(dm.omar, 'Thanks for the book recommendation, I started it last night.');

  // From here on it really is "now". Everyone but Maya has read the design chat, so "Seen by" has people to show.
  setSkew(0);
  await sleep(200);
  for (const n of ['jonas', 'priya', 'tomas', 'lena']) P[n].read(design);
  P.omar.read(hikes);
  // Maya has read every chat (including the Cove notices) except four, which keep a small unread badge.
  const keepUnread = new Set([general, hikes, dm.priya, dm.jonas]);
  const mine = await rest(maya.token, 'GET', '/api/channels');
  for (const ch of Array.isArray(mine) ? mine : (mine.items ?? [])) if (!keepUnread.has(ch.id)) maya.read(ch.id);
  await sleep(2500);

  return { people, ids, channels: { general, design, hikes, books, recipes, farsi, dm }, token: maya.token };
}

// ---------- scratch-only clock overlay ----------
/**
 * Writes a `go build -overlay` description that makes the scratch server subtract a number of minutes (read from the
 * file named by COVE_CAPTURE_SKEW_FILE) from the time it stamps on a stored message, a Cove system notice and a read
 * marker. The overlay lives in the scratch directory; the repository sources are not touched.
 */
function backendOverlay(work) {
  const src = (p) => readFileSync(path.join(ROOT, 'backend', p), 'utf8').split('\r\n').join('\n');
  const swap = (text, from, to, file) => {
    if (text.split(from).length !== 2) throw new Error(`overlay: expected exactly one "${from}" in ${file}`);
    return text.replace(from, to);
  };
  const files = {
    'internal/ws/handlers.go': (t) => swap(t, '\tnow := time.Now().UTC()\n\t// The server reads file bodies', '\tnow := time.Now().UTC().Add(-store.CaptureSkew())\n\t// The server reads file bodies', 'ws/handlers.go'),
    'internal/store/system.go': (t) => swap(t, 'SentAt:      time.Now().UTC(),', 'SentAt:      time.Now().UTC().Add(-CaptureSkew()),', 'store/system.go'),
    'internal/store/store.go': (t) => swap(t, 'at := time.Now().UTC()\n\t// The reset count', 'at := time.Now().UTC().Add(-CaptureSkew())\n\t// The reset count', 'store/store.go'),
  };
  const replace = {};
  for (const [rel, fn] of Object.entries(files)) {
    const out = path.join(work, 'overlay-' + rel.replace(/[\\/]/g, '_'));
    writeFileSync(out, fn(src(rel)));
    replace[path.join(ROOT, 'backend', rel)] = out;
  }
  const extra = path.join(work, 'overlay-capture_skew.go');
  writeFileSync(
    extra,
    `package store

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// CaptureSkew is read from the file named by COVE_CAPTURE_SKEW_FILE (minutes). Scratch capture builds only.
func CaptureSkew() time.Duration {
	b, err := os.ReadFile(os.Getenv("COVE_CAPTURE_SKEW_FILE"))
	if err != nil {
		return 0
	}
	m, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	if err != nil || m < 0 {
		return 0
	}
	return time.Duration(m * float64(time.Minute))
}
`,
  );
  replace[path.join(ROOT, 'backend', 'internal', 'store', 'zz_capture_skew.go')] = extra;
  const file = path.join(work, 'overlay.json');
  writeFileSync(file, JSON.stringify({ Replace: replace }));
  return file;
}

// ---------- main ----------
let scratch;
async function main() {
  mkdirSync(OUT, { recursive: true });
  const work = (scratch = mkdtempSync(path.join(tmpdir(), 'cove-readme-media-')));
  log('scratch directory', work);

  await assertPortFree(API_PORT);
  await assertPortFree(WEB_PORT);

  const exe = path.join(work, process.platform === 'win32' ? 'cove-server.exe' : 'cove-server');
  log('building the backend');
  const version = readFileSync(path.join(ROOT, 'VERSION'), 'utf8').trim();
  const overlay = backendOverlay(work);
  const build = spawnSync('go', ['build', '-overlay', overlay, '-ldflags', `-X cove/backend/internal/version.Version=${version}`, '-o', exe, './cmd/server'], { cwd: path.join(ROOT, 'backend'), stdio: 'inherit' });
  if (build.status !== 0) throw new Error('go build failed');
  clock.file = path.join(work, 'clock-skew-minutes.txt');
  writeFileSync(clock.file, '0');

  writeFileSync(
    path.join(work, 'config.toml'),
    `[server]
domain = "localhost"
http_port = ${API_PORT}
bind_host = "127.0.0.1"
udp_port = 9510
frontend_origin = "${WEB}"
dev = true
[security]
master_password = "${MASTER}"
[database]
path = "./data/db"
[storage]
upload_dir = "./data/uploads"
[rate_limit]
global_rps = 100000
auth_rps = 100000
[voice]
webrtc_port_min = 54510
webrtc_port_max = 54560
public_ip = "127.0.0.1"
embedded_turn_enabled = false
[registration]
mode = "open"
`,
  );
  start(exe, [], { cwd: work, env: { ...process.env, COVE_CONFIG: path.join(work, 'config.toml'), COVE_CAPTURE_SKEW_FILE: clock.file } });
  await waitFor(`${API}/api/server-info`, 'the backend');
  log('backend up');

  start(process.execPath, [path.join(ROOT, 'client-web', 'node_modules', 'vite', 'bin', 'vite.js'), '--port', String(WEB_PORT), '--strictPort', '--host', 'localhost'], {
    cwd: path.join(ROOT, 'client-web'),
    env: { ...process.env, VITE_API_URL: API },
  });
  await waitFor(WEB + '/', 'vite');
  log('web client up');

  const seeded = await seed();
  log('seeded', Object.keys(seeded.channels).join(', '));

  if (want('shots') || want('calls') || want('video')) {
    const { shoot } = await import('./capture-readme-media.shots.mjs');
    await shoot({ lib, OUT, WEB, PASSWORD, UA, sleep, log, work, only });
  }

  if (HOLD) {
    log('holding: backend', API, 'web', WEB, '- Ctrl+C to stop');
    await new Promise(() => {});
  }
}

main()
  .catch((e) => {
    console.error(e);
    process.exitCode = 1;
  })
  .finally(() => {
    stopAll();
    if (scratch && !HOLD) setTimeout(() => { try { rmSync(scratch, { recursive: true, force: true }); } catch { /* still in use; the OS temp cleaner gets it */ } }, 1500);
  });

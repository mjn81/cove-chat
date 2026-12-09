/**
 * The browser half of scripts/capture-readme-media.mjs: drives the web client with playwright-core and system Edge,
 * writes optimised PNGs for the README and website, and records the short demo animation (demo.webp).
 */
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const VIEW = { width: 1440, height: 900 };
const PNG_WIDTH = 1600; // the 2880 px device-scale-factor-2 capture is downscaled to this and palette-quantised
const EDGE_CANDIDATES = [
  process.env.EDGE_PATH,
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  'C:/Program Files/Microsoft/Edge/Application/msedge.exe',
  '/usr/bin/microsoft-edge',
  '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
].filter(Boolean);

export async function shoot(env) {
  const { lib, OUT, WEB, PASSWORD, UA, sleep, log, work } = env;
  const { chromium } = lib('playwright-core');
  const sharp = lib('sharp');
  const edge = EDGE_CANDIDATES.find((p) => existsSync(p));
  if (!edge) throw new Error('Microsoft Edge not found; set EDGE_PATH');
  const only = env.only ?? new Set();
  const want = (s) => only.size === 0 || only.has(s);

  const tmp = path.join(work, 'shots');
  mkdirSync(tmp, { recursive: true });
  const browser = await chromium.launch({ executablePath: edge, args: ['--hide-scrollbars'] });

  // ---------- small helpers ----------
  async function newPage(extra = {}) {
    const context = await browser.newContext({ viewport: VIEW, deviceScaleFactor: 2, userAgent: UA, colorScheme: 'dark', locale: 'en-US', timezoneId: 'Europe/Berlin', ...extra });
    const page = await context.newPage();
    page.on('pageerror', (e) => log('page error:', e.message));
    return { context, page };
  }
  async function login(page, user) {
    await page.goto(WEB + '/login');
    await page.locator('input').first().fill(user);
    await page.locator('input').nth(1).fill(PASSWORD);
    await page.getByRole('button', { name: 'Sign In' }).click();
    await page.getByText('Search...').first().waitFor({ timeout: 30000 });
    await sleep(1500);
  }
  const openChat = async (page, name) => {
    await page.getByText(name, { exact: true }).first().click({ force: true });
    await sleep(1800);
    await page.mouse.move(820, 26); // park the pointer on the empty header so no message row shows a hover highlight
  };
  const members = async (page, open) => {
    const expanded = await page.getByText('Members', { exact: true }).first().isVisible().catch(() => false);
    if (expanded !== open) {
      await page.mouse.click(open ? 1408 : 1412, 23);
      await sleep(900);
    }
  };
  const openSettings = async (page, section) => {
    await page.getByRole('button', { name: 'Settings', exact: true }).click();
    await sleep(900);
    if (section) await page.getByText(section, { exact: true }).first().click();
    await sleep(900);
  };
  /**
   * The message list is anchored to the bottom and runs under the pin bar, so a bubble is usually cut off at the top.
   * Returns how many pixels shorter the window must be for the oldest visible bubble to start just below the bar
   * (0 when the page has no message list). The list stays anchored to the bottom, so shrinking the window moves every
   * bubble up by that amount.
   */
  const fitDelta = (page) =>
    page.evaluate(() => {
      const list = [...document.querySelectorAll('div.overflow-y-auto')].find((e) => e.scrollHeight > e.clientHeight + 5);
      if (!list) return 0;
      const top = list.getBoundingClientRect().top;
      const rows = [...list.children].map((e) => e.getBoundingClientRect()).filter((r) => r.height > 0).sort((a, b) => a.top - b.top);
      const GAP = 3;
      const cut = rows.find((r) => r.top < top && r.bottom > top);
      if (!cut) return 0;
      // The oldest element (such as the channel welcome) is shown whole by making the window taller (negative
      // result); otherwise the window is shortened so the cut bubble slides out of view.
      if (cut === rows[0] && top + GAP - cut.top <= 200) return -Math.round(top + GAP - cut.top);
      const first = rows.find((r) => r.top >= top);
      return first ? Math.max(0, Math.round(first.top - (top + GAP))) : 0;
    });

  async function save(page, name, clip, { fit = true } = {}) {
    const raw = path.join(tmp, name + '.raw.png');
    const delta = fit ? await fitDelta(page) : 0;
    if (delta !== 0) {
      await page.setViewportSize({ width: VIEW.width, height: VIEW.height - delta });
      await sleep(500);
    }
    await page.screenshot({ path: raw, clip });
    if (delta !== 0) {
      await page.setViewportSize(VIEW);
      await sleep(400);
    }
    const info = await sharp(raw).metadata();
    const width = Math.min(PNG_WIDTH, info.width);
    const out = path.join(OUT, name + '.png');
    await sharp(raw).resize({ width }).png({ palette: true, quality: 82, effort: 10, colours: 160, dither: 0.6 }).toFile(out);
    log(name + '.png', Math.round(statSync(out).size / 1024) + ' KB');
  }

  /** A browser with a fake microphone, signed in and standing in a call in #general (cameras off: avatar tiles). */
  async function callParticipant(user) {
    const b = await chromium.launch({ executablePath: edge, args: ['--hide-scrollbars', '--use-fake-ui-for-media-stream', '--use-fake-device-for-media-stream'] });
    const context = await b.newContext({ viewport: VIEW, deviceScaleFactor: 2, userAgent: UA, colorScheme: 'dark', locale: 'en-US', permissions: ['microphone'] });
    const page = await context.newPage();
    await login(page, user);
    await page.getByText('general', { exact: true }).first().click({ force: true });
    await sleep(1500);
    await page.locator('button[title="Start a call"], button[title^="Join the ongoing call"]').first().click();
    await sleep(2500);
    return { b, context, page };
  }

  // ---------- hero, chat, members, channel settings, conversations ----------
  if (want('shots')) {
    {
      const { context, page } = await newPage();
      await login(page, 'maya');
      await openChat(page, 'design-crit');
      await members(page, true);
      await save(page, 'hero');

      await members(page, false);
      await openChat(page, 'weekend-hikes');
      await save(page, 'chat');

      await openChat(page, 'priya');
      await save(page, 'conversations');

      await openChat(page, 'general');
      await members(page, true);
      await save(page, 'members');

      await openChat(page, 'design-crit');
      await page.getByRole('button', { name: 'Channel settings' }).click().catch(async () => {
        await page.mouse.click(1103, 24);
      });
      await sleep(1200);
      await save(page, 'channel-settings', undefined, { fit: false });
      await page.keyboard.press('Escape');
      await sleep(500);

      await openSettings(page, 'Appearance');
      await page.mouse.move(850, 500);
      await page.mouse.wheel(0, 1000);
      await sleep(700);
      await save(page, 'appearance', undefined, { fit: false });
      await context.close();
    }

    // light theme
    {
      const { context, page } = await newPage({ colorScheme: 'light' });
      await login(page, 'maya');
      await openSettings(page, 'Appearance');
      await page.getByRole('button', { name: 'Light', exact: true }).click().catch(() => page.getByText('Light', { exact: true }).first().click());
      await sleep(700);
      await page.getByText('Cove', { exact: true }).first().click();
      await sleep(900);
      await page.keyboard.press('Escape');
      await sleep(600);
      await openChat(page, 'design-crit');
      await save(page, 'light-chat');
      await context.close();
    }

    // right-to-left
    {
      const { context, page } = await newPage();
      await login(page, 'maya');
      await openSettings(page, 'Appearance');
      await page.mouse.move(850, 500);
      await page.mouse.wheel(0, 2500);
      await sleep(600);
      await page.locator('button:has-text("Left to right")').first().click();
      await sleep(400);
      await page.getByText('Right to left', { exact: true }).first().click();
      await sleep(700);
      await page.locator('button:has-text("English")').first().click();
      await sleep(500);
      await page.getByText('فارسی', { exact: true }).first().click();
      await sleep(1200);
      await page.keyboard.press('Escape');
      await sleep(800);
      await page.getByText('گفتگوی دوستان', { exact: true }).first().click({ force: true });
      await sleep(1800);
      await page.mouse.move(820, 26);
      await save(page, 'rtl');
      await context.close();
    }
  }

  // ---------- demo.webp ----------
  if (want('video')) {
    // Sign in once, then record a second context that reuses the session so the clip starts inside the app.
    const first = await newPage();
    await login(first.page, 'maya');
    const state = await first.context.storageState();
    await first.context.close();

    const videoDir = path.join(tmp, 'video');
    rmSync(videoDir, { recursive: true, force: true });
    const context = await browser.newContext({
      viewport: VIEW,
      deviceScaleFactor: 1,
      userAgent: UA,
      colorScheme: 'dark',
      locale: 'en-US',
      timezoneId: 'Europe/Berlin',
      storageState: state,
    });
    // A soft ring that follows the pointer, so the clip shows where the clicks happen.
    await context.addInitScript(() => {
      addEventListener('DOMContentLoaded', () => {
        const d = document.createElement('div');
        d.style.cssText = 'position:fixed;z-index:2147483647;pointer-events:none;width:26px;height:26px;margin:-13px 0 0 -13px;border-radius:50%;background:rgba(255,255,255,.28);border:2px solid rgba(255,255,255,.9);box-shadow:0 0 0 1px rgba(0,0,0,.35);left:-60px;top:-60px;transition:transform .1s';
        document.documentElement.appendChild(d);
        addEventListener('mousemove', (e) => { d.style.left = e.clientX + 'px'; d.style.top = e.clientY + 'px'; }, true);
        addEventListener('mousedown', () => { d.style.transform = 'scale(.7)'; }, true);
        addEventListener('mouseup', () => { d.style.transform = 'scale(1)'; }, true);
      });
    });
    const page = await context.newPage();
    // Record with the DevTools screencast (no extra downloads): every frame the page paints, with its timestamp.
    mkdirSync(videoDir, { recursive: true });
    const frames = [];
    const cdp = await context.newCDPSession(page);
    cdp.on('Page.screencastFrame', ({ data, metadata, sessionId }) => {
      const file = path.join(videoDir, String(frames.length).padStart(5, '0') + '.jpg');
      writeFileSync(file, Buffer.from(data, 'base64'));
      frames.push({ file, t: metadata.timestamp });
      cdp.send('Page.screencastFrameAck', { sessionId }).catch(() => {});
    });
    const move = async (loc) => {
      const box = (await loc.boundingBox()) ?? (await loc.evaluate((e) => { const r = e.parentElement.getBoundingClientRect(); return r.width ? { x: r.x, y: r.y, width: r.width, height: r.height } : null; }));
      if (!box) {
        await page.screenshot({ path: path.join(tmp, 'demo-failure.png') });
        throw new Error('demo: target not visible, see ' + path.join(tmp, 'demo-failure.png'));
      }
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 10 });
    };
    const click = async (loc, ms = 700) => {
      await move(loc);
      await loc.click({ force: true });
      await sleep(ms);
    };

    await page.goto(WEB + '/');
    await page.getByText('Search...').first().waitFor();
    await sleep(700);
    await cdp.send('Page.startScreencast', { format: 'jpeg', quality: 85, maxWidth: VIEW.width, maxHeight: VIEW.height, everyNthFrame: 1 });
    // 1. open a chat
    await click(page.getByText('design-crit', { exact: true }).first(), 1100);
    // 2. send a message
    const composer = page.locator('textarea, [contenteditable=true]').first();
    await click(composer, 300);
    await page.keyboard.type('Uploaded the new mockups, take a look when you can.', { delay: 26 });
    await sleep(300);
    await page.keyboard.press('Enter');
    await sleep(1000);
    // 3. react to a message from the context menu
    const lena = page.getByText('Done, it is in the shared palette').last();
    await move(lena);
    await lena.click({ button: 'right', force: true });
    await sleep(600);
    await click(page.locator('[role=menuitem]').nth(2), 1000);
    // 4. who has seen a message
    const mine = page.getByText('Let us ship the spacing').last();
    await move(mine);
    await mine.click({ button: 'right', force: true });
    await sleep(600);
    await click(page.getByText('Seen by', { exact: false }).last(), 1700);
    await page.keyboard.press('Escape');
    await sleep(300);
    await page.keyboard.press('Escape');
    await sleep(300);
    // 5. appearance: light theme and a wallpaper
    await click(page.getByRole('button', { name: 'Settings', exact: true }), 600);
    await click(page.getByText('Appearance', { exact: true }).first(), 700);
    await click(page.getByText('Light', { exact: true }).first(), 600);
    await click(page.getByText('Cove', { exact: true }).first(), 800);
    await page.mouse.move(850, 500, { steps: 8 });
    await page.mouse.wheel(0, 700);
    await sleep(500);
    await click(page.getByText('Travel', { exact: true }).first(), 800);
    // 6. language and layout direction
    await page.mouse.move(850, 500, { steps: 8 });
    await page.mouse.wheel(0, 2500);
    await sleep(400);
    await click(page.locator('button:has-text("Left to right")').first(), 300);
    await click(page.getByText('Right to left', { exact: true }).first(), 600);
    await click(page.locator('button:has-text("English")').first(), 300);
    await click(page.getByText('فارسی', { exact: true }).first(), 900);
    await page.keyboard.press('Escape');
    await sleep(500);
    await click(page.getByText('گفتگوی دوستان', { exact: true }).first(), 2200);
    await cdp.send('Page.stopScreencast');
    await context.close();
    log('recorded', frames.length, 'frames over', (frames.at(-1).t - frames[0].t).toFixed(1), 's');
    // Turn the timestamped frames into a constant-rate sequence (each frame is held until the next one arrives).
    const list = frames.map((f, i) => `file '${f.file.replaceAll('\\', '/')}'\nduration ${Math.max(0.02, (frames[i + 1]?.t ?? f.t + 1) - f.t).toFixed(3)}`).join('\n');
    const listFile = path.join(videoDir, 'frames.txt');
    writeFileSync(listFile, list + `\nfile '${frames.at(-1).file.replaceAll('\\', '/')}'\n`);

    const out = path.join(OUT, 'demo.webp');
    for (const [q, fps, w] of [[55, 10, 800], [45, 8, 800], [40, 8, 720], [35, 8, 640]]) {
      const r = spawnSync('ffmpeg', ['-y', '-v', 'error', '-f', 'concat', '-safe', '0', '-i', listFile, '-vf', `setpts=PTS/1.2,fps=${fps},scale=${w}:-2:flags=lanczos`, '-c:v', 'libwebp', '-quality', String(q), '-compression_level', '6', '-loop', '0', '-an', out], { stdio: 'inherit' });
      if (r.status !== 0) throw new Error('ffmpeg failed');
      const mb = statSync(out).size / 1048576;
      log('demo.webp', mb.toFixed(1) + ' MB', `(quality ${q}, ${fps} fps)`);
      if (mb < 5.5) break;
    }
  }

  // ---------- calls.png (last: a call leaves "in voice call" marks behind on the scratch server) ----------
  if (want('calls')) {
    const joined = [];
    for (const user of ['maya', 'priya', 'jonas']) joined.push(await callParticipant(user));
    await sleep(3000);
    await joined[0].page.mouse.move(700, 600);
    await save(joined[0].page, 'calls');
    for (const { b } of joined) await b.close();
  }

  await browser.close();
}

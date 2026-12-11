#!/usr/bin/env node
/**
 * Copies the Android icon outputs of the shared kit into client-android:
 *
 *   node scripts/sync-android-icons.mjs
 *
 *   node_modules/@cove-suite/icons/android/drawable/ic_cove_*.xml -> client-android/.../res/drawable/
 *   node_modules/@cove-suite/icons/android/kotlin/*.kt            -> client-android/.../java/com/cove/chat/ui/icons/
 *
 * The icons are generated in the kit repo (cove-suite/cove-kit, packages/icons). The npm package has to ship its
 * android/ folder for this to work; @cove-suite/icons@0.1.0 does not (its "files" are src, svg, mapping.json), so
 * until a later version does, this script stops with a message and changes nothing.
 */
import { copyFileSync, existsSync, mkdirSync, readdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const PKG = path.join(ROOT, 'client-web', 'node_modules', '@cove-suite', 'icons');
const MAIN = path.join(ROOT, 'client-android', 'app', 'src', 'main');

const jobs = [
  { from: path.join(PKG, 'android', 'drawable'), to: path.join(MAIN, 'res', 'drawable'), ext: '.xml' },
  { from: path.join(PKG, 'android', 'kotlin'), to: path.join(MAIN, 'java', 'com', 'cove', 'chat', 'ui', 'icons'), ext: '.kt' },
];

if (!existsSync(PKG)) {
  console.error('@cove-suite/icons is not installed: run `make front/install` first.');
  process.exit(1);
}
if (jobs.some((j) => !existsSync(j.from))) {
  console.error('The installed @cove-suite/icons does not ship an android/ folder, so there is nothing to copy.');
  console.error('The Android drawables and Compose files stay as committed; they come from the kit repo (packages/icons/android).');
  process.exit(1);
}

let copied = 0;
for (const { from, to, ext } of jobs) {
  mkdirSync(to, { recursive: true });
  for (const name of readdirSync(from)) {
    if (!name.endsWith(ext)) continue;
    copyFileSync(path.join(from, name), path.join(to, name));
    copied++;
  }
}
console.log(`copied ${copied} files into client-android`);

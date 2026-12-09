#!/usr/bin/env node
// Copies the published catalog and its avatars into the server, where they are embedded as the built-in list (the
// marketplace works offline and while the site is unreachable). Run it after changing anything in
// website/public/marketplace/v1/; a backend test fails when the two differ.
import { copyFileSync, mkdirSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const dir = join(root, "website", "public", "marketplace", "v1");
const snap = join(root, "backend", "internal", "marketplace", "snapshot");
mkdirSync(join(snap, "avatars"), { recursive: true });
copyFileSync(join(dir, "catalog.json"), join(snap, "catalog.json"));
for (const f of readdirSync(dir).filter((n) => n.endsWith(".png"))) {
  copyFileSync(join(dir, f), join(snap, "avatars", f));
}
console.log(`Copied the catalog and avatars to ${snap}`);

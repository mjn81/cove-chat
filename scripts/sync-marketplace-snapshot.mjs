#!/usr/bin/env node
// Copies the published catalog into the server, where it is embedded as the built-in list (the marketplace works
// offline and while the site is unreachable). Run it after changing website/public/marketplace/v1/catalog.json; a backend
// test fails when the two differ.
import { copyFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const from = join(root, "website", "public", "marketplace", "v1", "catalog.json");
const to = join(root, "backend", "internal", "marketplace", "snapshot", "catalog.json");
copyFileSync(from, to);
console.log(`Copied ${from} to ${to}`);

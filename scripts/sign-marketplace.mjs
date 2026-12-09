#!/usr/bin/env node
// Signs (or checks) the Bot Marketplace catalog with ed25519. The signature is detached: catalog.json.sig sits next to
// website/public/marketplace/v1/catalog.json and holds the base64 signature of the exact bytes of the catalog. A server
// that has marketplace.public_key set checks it (and refuses the catalog when marketplace.require_signature is on).
//
//   node scripts/sign-marketplace.mjs --generate --out marketplace-key.pem
//       Makes a new key pair. The private key goes to the file (keep it offline, never commit it); the public key is
//       printed in base64: that is what servers put in marketplace.public_key.
//
//   node scripts/sign-marketplace.mjs --key marketplace-key.pem [path/to/catalog.json]
//       Writes catalog.json.sig next to the catalog. The key may also come from the COVE_MARKETPLACE_KEY environment
//       variable (the PEM text) instead of --key.
//
//   node scripts/sign-marketplace.mjs --verify --public <base64 public key> [path/to/catalog.json]
//       Checks catalog.json.sig the way a server does.
//
// Run it after every change to the catalog; a catalog changed after signing no longer matches its signature.

import { createPrivateKey, createPublicKey, generateKeyPairSync, sign, verify } from "node:crypto";
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const defaultCatalog = join(root, "website", "public", "marketplace", "v1", "catalog.json");

function arg(name) {
	const i = process.argv.indexOf(name);
	return i >= 0 ? process.argv[i + 1] : undefined;
}
const flag = (name) => process.argv.includes(name);
const positional = process.argv.slice(2).filter((a, i, all) => !a.startsWith("--") && !(all[i - 1] || "").startsWith("--"));
const catalogPath = positional[0] || defaultCatalog;

function rawPublicKey(publicKeyObject) {
	// An ed25519 SubjectPublicKeyInfo is a fixed 12 byte header followed by the 32 byte key.
	return publicKeyObject.export({ type: "spki", format: "der" }).subarray(-32);
}

function fail(message) {
	console.error(message);
	process.exit(1);
}

if (flag("--generate")) {
	const out = arg("--out");
	if (!out) fail("--generate needs --out <file> for the private key");
	if (existsSync(out)) fail(`${out} already exists; refusing to overwrite a key`);
	const { publicKey, privateKey } = generateKeyPairSync("ed25519");
	writeFileSync(out, privateKey.export({ type: "pkcs8", format: "pem" }), { mode: 0o600 });
	console.log(`Private key written to ${out}. Keep it offline and out of git.`);
	console.log("Public key (marketplace.public_key):");
	console.log(rawPublicKey(publicKey).toString("base64"));
} else if (flag("--verify")) {
	const pub = arg("--public");
	if (!pub) fail("--verify needs --public <base64 public key>");
	const key = createPublicKey({
		key: Buffer.concat([Buffer.from("302a300506032b6570032100", "hex"), Buffer.from(pub, "base64")]),
		format: "der",
		type: "spki",
	});
	const ok = verify(null, readFileSync(catalogPath), key, Buffer.from(readFileSync(`${catalogPath}.sig`, "utf8").trim(), "base64"));
	console.log(ok ? "Signature is valid." : "Signature does NOT match the catalog.");
	process.exit(ok ? 0 : 2);
} else {
	const pem = process.env.COVE_MARKETPLACE_KEY || (arg("--key") ? readFileSync(arg("--key"), "utf8") : "");
	if (!pem) fail("Give the private key with --key <file> or the COVE_MARKETPLACE_KEY environment variable. See the header of this file.");
	const key = createPrivateKey(pem);
	const signature = sign(null, readFileSync(catalogPath), key).toString("base64");
	writeFileSync(`${catalogPath}.sig`, signature + "\n");
	console.log(`Wrote ${catalogPath}.sig`);
	console.log("Public key (marketplace.public_key):", rawPublicKey(createPublicKey(key)).toString("base64"));
}

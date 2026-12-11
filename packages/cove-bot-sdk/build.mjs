#!/usr/bin/env node
// Builds a bot directory into a .covebot package.
//
//   node packages/cove-bot-sdk/build.mjs <bot directory> [-o out.covebot] [-key private.key]
//
// It runs the `covebot` tool from this repository (backend/cmd/covebot), which compiles Go bots for WebAssembly with
// the standard Go toolchain, checks the package the way a server does, and signs it when a key is given. Needs Go 1.24
// or newer on the PATH.
import { spawnSync } from 'node:child_process'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const backend = resolve(here, '../../backend')
const args = process.argv.slice(2)
if (args.length === 0 || args[0].startsWith('-')) {
  console.error('usage: node build.mjs <bot directory> [-o out.covebot] [-key private.key]')
  process.exit(2)
}
// Relative paths are relative to where the command was run, not to the backend directory the tool runs in.
const abs = args.map((a, i) => (i === 0 || args[i - 1] === '-o' || args[i - 1] === '-key' ? resolve(a) : a))
const run = spawnSync('go', ['run', './cmd/covebot', 'build', ...abs], { cwd: backend, stdio: 'inherit' })
process.exit(run.status ?? 1)

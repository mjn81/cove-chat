// Copies the generated React output (src/) into client-web/src/cove-icons/, which client-web imports as '@cove/icons'
// (Vite alias + tsconfig path). client-web is built on its own (Docker context = client-web/, CI installs only there),
// so it cannot reach ../packages at build time; the vendored copy is what ships.
//   node scripts/sync-web.mjs           copy
//   node scripts/sync-web.mjs --check   exit 1 when the copy is stale
import fs from 'node:fs'
import path from 'node:path'

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'))
const SRC = path.resolve(here, '../src')
const DEST = path.resolve(here, '../../../client-web/src/cove-icons')
const check = process.argv.includes('--check')

function walk(dir, base = dir, out = []) {
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    const p = path.join(dir, e.name)
    if (e.isDirectory()) walk(p, base, out)
    else out.push(path.relative(base, p).replaceAll('\\', '/'))
  }
  return out
}

const want = walk(SRC)
const have = fs.existsSync(DEST) ? walk(DEST) : []
const stale = []
for (const f of want) {
  const a = fs.readFileSync(path.join(SRC, f))
  const bp = path.join(DEST, f)
  if (!fs.existsSync(bp) || !a.equals(fs.readFileSync(bp))) stale.push(f)
}
const extra = have.filter((f) => !want.includes(f))

if (check) {
  if (stale.length || extra.length) {
    console.error(`client-web/src/cove-icons is stale (${stale.length} changed, ${extra.length} extra). Run: node scripts/sync-web.mjs`)
    process.exit(1)
  }
  console.log('client-web/src/cove-icons is up to date')
} else {
  for (const f of extra) fs.rmSync(path.join(DEST, f))
  for (const f of stale) {
    fs.mkdirSync(path.dirname(path.join(DEST, f)), { recursive: true })
    fs.copyFileSync(path.join(SRC, f), path.join(DEST, f))
  }
  console.log(`synced ${want.length} files (${stale.length} written, ${extra.length} removed) -> client-web/src/cove-icons`)
}

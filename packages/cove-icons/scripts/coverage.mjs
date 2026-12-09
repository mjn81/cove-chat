// Reports which lucide-react / Material icons the apps use today and whether mapping.json covers them.
//   node scripts/coverage.mjs      (exit 1 when something is unmapped)
import fs from 'node:fs'
import path from 'node:path'
import { LUCIDE, MATERIAL } from './mapping.mjs'

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'))
const REPO = path.resolve(here, '../../..')

function walk(dir, re, out = []) {
  if (!fs.existsSync(dir)) return out
  for (const e of fs.readdirSync(dir, { withFileTypes: true })) {
    if (e.name === 'node_modules' || e.name === 'build' || e.name === 'dist') continue
    const p = path.join(dir, e.name)
    if (e.isDirectory()) walk(p, re, out)
    else if (re.test(e.name)) out.push(p)
  }
  return out
}

const lucide = new Set()
for (const dir of ['client-web/src', 'client-desktop'])
  for (const f of walk(path.join(REPO, dir), /\.(tsx?|jsx?)$/)) {
    const s = fs.readFileSync(f, 'utf8')
    for (const m of s.matchAll(/import\s*(?:type\s*)?\{([^}]*)\}\s*from\s*'lucide-react'/g))
      for (const x of m[1].split(',')) {
        const n = x.trim().split(/\s+as\s+/)[0]
        if (n && !/^type\s|^Lucide/.test(n)) lucide.add(n)
      }
  }

const material = new Set()
for (const f of walk(path.join(REPO, 'client-android/app/src'), /\.kt$/)) {
  const s = fs.readFileSync(f, 'utf8')
  for (const m of s.matchAll(/Icons\.(?:AutoMirrored\.)?(Filled|Outlined|Rounded|Sharp|TwoTone|Default)\.([A-Za-z0-9]+)/g))
    material.add(m[1] === 'Filled' && MATERIAL[`Filled.${m[2]}`] ? `Filled.${m[2]}` : m[2])
}

const miss = (used, map) => [...used].filter((n) => !map[n]).sort()
const ml = miss(lucide, LUCIDE)
const mm = miss(material, MATERIAL)
console.log(`lucide-react: ${lucide.size} used, ${lucide.size - ml.length} mapped`, ml.length ? `UNMAPPED: ${ml.join(', ')}` : '')
console.log(`material:     ${material.size} used, ${material.size - mm.length} mapped`, mm.length ? `UNMAPPED: ${mm.join(', ')}` : '')
process.exit(ml.length || mm.length ? 1 : 0)

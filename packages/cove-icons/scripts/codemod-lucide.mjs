// Rewrites `import { Bell, type LucideIcon } from 'lucide-react'` to Cove icons using mapping.json, renaming every
// reference in the file (TypeScript AST, so strings/comments/property names are left alone).
//   node scripts/codemod-lucide.mjs <dir-or-file>...
// Resolves `typescript` from client-web/node_modules (run `pnpm install` there first).
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'))
const req = createRequire(path.resolve(here, '../../../client-web/package.json'))
const ts = req('typescript')
const mapping = JSON.parse(fs.readFileSync(path.resolve(here, '../mapping.json'), 'utf8'))
const pascal = (id) => 'Icon' + id.split('-').map((s) => s[0].toUpperCase() + s.slice(1)).join('')
const TYPES = { LucideIcon: 'CoveIcon', LucideProps: 'CoveIconProps' }

function files(p, out = []) {
  const st = fs.statSync(p)
  if (st.isFile()) {
    if (/\.(tsx?|jsx?)$/.test(p)) out.push(p)
    return out
  }
  for (const e of fs.readdirSync(p)) {
    if (e === 'node_modules' || e === 'dist' || e === 'cove-icons') continue
    files(path.join(p, e), out)
  }
  return out
}

let totalFiles = 0
const used = new Set()
const unmapped = []
for (const target of process.argv.slice(2)) {
  for (const f of files(path.resolve(target))) {
    const text = fs.readFileSync(f, 'utf8')
    if (!text.includes('lucide-react')) continue
    const sf = ts.createSourceFile(f, text, ts.ScriptTarget.Latest, true, f.endsWith('x') ? ts.ScriptKind.TSX : ts.ScriptKind.TS)
    const rename = new Map() // local identifier -> new identifier
    const imports = new Set()
    let importNode
    let bad = false
    for (const st of sf.statements) {
      if (!ts.isImportDeclaration(st) || st.moduleSpecifier.text !== 'lucide-react') continue
      importNode = st
      for (const el of st.importClause.namedBindings.elements) {
        const orig = (el.propertyName ?? el.name).text
        const local = el.name.text
        if (TYPES[orig]) { rename.set(local, TYPES[orig]); imports.add('type ' + TYPES[orig]); continue }
        const id = mapping.lucide[orig]
        if (!id) { unmapped.push(`${f}: ${orig}`); bad = true; continue }
        rename.set(local, pascal(id)); imports.add(pascal(id)); used.add(id)
      }
    }
    if (bad || !importNode) continue
    const edits = []
    const visit = (n) => {
      if (n === importNode) return
      if (ts.isIdentifier(n) && rename.has(n.text)) {
        const p = n.parent
        const isName =
          (ts.isPropertyAccessExpression(p) && p.name === n) ||
          (ts.isPropertyAssignment(p) && p.name === n) ||
          (ts.isJsxAttribute(p) && p.name === n) ||
          (ts.isQualifiedName(p) && p.right === n) ||
          (ts.isPropertySignature(p) && p.name === n)
        if (ts.isShorthandPropertyAssignment(p)) edits.push([n.getStart(), n.getEnd(), `${n.text}: ${rename.get(n.text)}`])
        else if (!isName) edits.push([n.getStart(), n.getEnd(), rename.get(n.text)])
      }
      ts.forEachChild(n, visit)
    }
    visit(sf)
    const names = [...imports].sort((a, b) => a.replace('type ', '').localeCompare(b.replace('type ', '')))
    const quote = importNode.moduleSpecifier.getText()[0]
    const semi = text[importNode.getEnd() - 1] === ';' ? ';' : ''
    edits.push([importNode.getStart(), importNode.getEnd(), `import { ${names.join(', ')} } from ${quote}@cove/icons${quote}${semi}`])
    edits.sort((a, b) => b[0] - a[0])
    let out = text
    for (const [s, e, r] of edits) out = out.slice(0, s) + r + out.slice(e)
    fs.writeFileSync(f, out)
    totalFiles++
  }
}
if (unmapped.length) console.error('UNMAPPED (those files left untouched):\n' + unmapped.join('\n'))
console.log(`rewrote ${totalFiles} files, ${used.size} distinct Cove icons`)
process.exit(unmapped.length ? 1 : 0)

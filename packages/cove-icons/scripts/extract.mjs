// Step 1: split each Recraft sheet into per-icon cells.
// A sheet is a flat list of filled paths painted in z-order: dark (rgb 34,34,34) = ink, white = holes.
// We cluster the ink shapes by position into the 4x4 grid, then attach each white hole to the cell that contains it.
import fs from 'node:fs'
import path from 'node:path'
import paper from 'paper'

const here = path.dirname(new URL(import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1'))
export const ROOT = path.resolve(here, '..')
const SRC = path.resolve(ROOT, '../../branding/icons/source')

paper.setup(new paper.Size(10, 10))

export function readSheet(n) {
  const svg = fs.readFileSync(path.join(SRC, `sheet-${n}.svg`), 'utf8')
  const shapes = []
  for (const m of svg.matchAll(/<path ([^>]*?)\/>/g)) {
    const attrs = m[1]
    const d = /\sd="([^"]+)"/.exec(' ' + attrs)?.[1]
    const fill = /fill="([^"]+)"/.exec(attrs)?.[1]
    if (!d || !fill) continue
    const dark = fill !== 'rgb(255,255,255)'
    const cp = new paper.CompoundPath({ pathData: d })
    const b = cp.bounds
    if (b.width > 4000 && b.height > 4000) continue // page background
    shapes.push({ idx: shapes.length, d, dark, b: { x: b.x, y: b.y, w: b.width, h: b.height } })
  }
  return shapes
}

function cluster1d(items, key, gap) {
  const s = [...items].sort((a, b) => key(a) - key(b))
  const groups = []
  let cur = [],
    hi = -Infinity
  for (const it of s) {
    const lo = key(it)
    if (cur.length && lo - hi > gap) {
      groups.push(cur)
      cur = []
      hi = -Infinity
    }
    cur.push(it)
    hi = Math.max(hi, lo + (it.b.h && key === ((o) => o.b.y) ? it.b.h : it.b.w ?? 0))
  }
  if (cur.length) groups.push(cur)
  return groups
}

// Returns rows of cells; each cell is the list of shapes (ink + holes) belonging to one icon.
export function cellsOf(n, gapY = 100, gapX = 170, merge = []) {
  const shapes = readSheet(n)
  const ink = shapes.filter((s) => s.dark)
  // rows by vertical extent overlap
  const rowsInk = []
  for (const s of [...ink].sort((a, b) => a.b.y - b.b.y)) {
    const row = rowsInk.find((r) => s.b.y <= r.y1 + gapY && s.b.y + s.b.h >= r.y0 - gapY)
    if (row) {
      row.items.push(s)
      row.y0 = Math.min(row.y0, s.b.y)
      row.y1 = Math.max(row.y1, s.b.y + s.b.h)
    } else rowsInk.push({ y0: s.b.y, y1: s.b.y + s.b.h, items: [s] })
  }
  rowsInk.sort((a, b) => a.y0 - b.y0)
  const cells = []
  for (const row of rowsInk) {
    const cols = []
    for (const s of [...row.items].sort((a, b) => a.b.x - b.b.x)) {
      const col = cols.find((c) => s.b.x <= c.x1 + gapX && s.b.x + s.b.w >= c.x0 - gapX)
      if (col) {
        col.items.push(s)
        col.x0 = Math.min(col.x0, s.b.x)
        col.x1 = Math.max(col.x1, s.b.x + s.b.w)
        col.y0 = Math.min(col.y0, s.b.y)
        col.y1 = Math.max(col.y1, s.b.y + s.b.h)
      } else cols.push({ x0: s.b.x, x1: s.b.x + s.b.w, y0: s.b.y, y1: s.b.y + s.b.h, items: [s] })
    }
    cols.sort((a, b) => a.x0 - b.x0)
    cells.push(cols)
    const ri = cells.length - 1
    for (const [r, c] of merge) if (r === ri) {
      const a = cols[c], b = cols[c + 1]
      a.items.push(...b.items); a.x0 = Math.min(a.x0, b.x0); a.x1 = Math.max(a.x1, b.x1); a.y0 = Math.min(a.y0, b.y0); a.y1 = Math.max(a.y1, b.y1)
      cols.splice(c + 1, 1)
    }
  }
  // attach white holes: contained (by centre) in a cell's bounds
  const white = shapes.filter((s) => !s.dark)
  for (const w of white) {
    const cx = w.b.x + w.b.w / 2,
      cy = w.b.y + w.b.h / 2
    for (const cols of cells)
      for (const c of cols)
        if (cx >= c.x0 && cx <= c.x1 && cy >= c.y0 && cy <= c.y1) c.items.push(w)
  }
  return cells.map((cols) => cols.map((c) => c.items.sort((a, b) => a.idx - b.idx)))
}

if (process.argv[1] && process.argv[1].endsWith('extract.mjs')) {
  for (let n = 1; n <= 10; n++) {
    const rows = cellsOf(n)
    console.log(`sheet-${n}`, rows.map((r) => r.length).join(','))
  }
}

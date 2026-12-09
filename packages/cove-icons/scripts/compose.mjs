// Step 2: turn sheet cells + hand definitions into normalised 24x24 icon geometry (paper.js items).
import { cellsOf } from './extract.mjs'
import { compose, strokeWidth, offset, simplify, paper } from './geom.mjs'
import { offsetClip } from './kit.mjs'
import { W, xf, wobble } from './kit.mjs'
import { SHEET_ICONS, SHEET_MERGE, HAND_DIR, TW } from './icons.mjs'
import { HAND, HAND_SEED } from './hand.mjs'

const cellCache = new Map()
function cell(sheet, r, c) {
  if (!cellCache.has(sheet)) cellCache.set(sheet, cellsOf(sheet, 100, 170, SHEET_MERGE[sheet] ?? []))
  const cell = cellCache.get(sheet)[r]?.[c]
  if (!cell) throw new Error(`no cell sheet-${sheet} r${r} c${c}`)
  return cell
}

function cellBounds(shapes) {
  let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity
  for (const s of shapes) {
    x0 = Math.min(x0, s.b.x); y0 = Math.min(y0, s.b.y)
    x1 = Math.max(x1, s.b.x + s.b.w); y1 = Math.max(y1, s.b.y + s.b.h)
  }
  return { x0, y0, x1, y1 }
}

function applyTransform(item, o) {
  if (!o.flipX && !o.flipY && !o.rot) return item
  return xf(item, { rot: o.rot ?? 0, flipX: o.flipX, flipY: o.flipY })
}

/** Sheet cell -> normalised icon: fit into the padded box and bring the stroke to the target weight. */
export function buildSheetIcon(sheet, r, c, o = {}) {
  let shapes = cell(sheet, r, c)
  let box = null
  if (o.dropAt) {
    box = cellBounds(shapes)
    shapes = shapes.filter((s) => {
      const fx = (s.b.x + s.b.w / 2 - box.x0) / (box.x1 - box.x0)
      const fy = (s.b.y + s.b.h / 2 - box.y0) / (box.y1 - box.y0)
      return !o.dropAt.some(([a, b, cc, d]) => fx >= a && fx <= cc && fy >= b && fy <= d)
    })
  }
  const fullItem = box ? compose(cell(sheet, r, c)) : null
  let item = compose(shapes)
  item = applyTransform(item, o)
  const ref = fullItem ? applyTransform(fullItem, o) : item
  const rb = ref.bounds
  const maxdim = Math.max(rb.width, rb.height)
  const fit = o.fit ?? 20
  const tw = o.tw ?? W
  const sw0 = strokeWidth(ref)
  let d = 0, s = fit / maxdim
  if (!o.noThicken) {
    for (let i = 0; i < 4; i++) {
      s = (fit - 2 * d) / maxdim
      d = Math.max(-0.2, Math.min(0.7, (tw - sw0 * s) / 2))
    }
  }
  item.translate(new paper.Point(-rb.center.x, -rb.center.y))
  item.scale(s, new paper.Point(0, 0))
  item.translate(new paper.Point(12, 12))
  if (!o.noThicken && Math.abs(d) > 0.01) item = o.clip ? offsetClip(item, d) : offset(item, d)
  if (!o.clip) simplify(item, 0.03)
  return { item, meta: { src: `sheet-${sheet}:${r},${c}`, weight: +(sw0 * s + 2 * d).toFixed(2), dir: !!o.dir } }
}

export function buildAll({ only } = {}) {
  const out = new Map()
  const get = (name) => {
    const e = out.get(name)
    if (!e) throw new Error(`hand icon needs ${name} first`)
    return e.item.clone({ insert: false })
  }
  for (const [name, sheet, r, c, o = {}] of SHEET_ICONS) {
    if (only && !only.includes(name)) continue
    out.set(name, buildSheetIcon(sheet, r, c, { tw: TW[name], ...o }))
  }
  for (const [name, fn] of HAND) {
    if (only && !only.includes(name)) continue
    let item
    // deps of hand icons that are filtered out by `only`
    try {
      item = fn((n) => {
        if (!out.has(n)) {
          const e = SHEET_ICONS.find((x) => x[0] === n)
          if (!e) throw new Error('unknown dep ' + n)
          out.set(n, buildSheetIcon(e[1], e[2], e[3], e[4] ?? {}))
        }
        return get(n)
      })
    } catch (e) {
      throw new Error(`${name}: ${e.message}`)
    }
    wobble(item, 0.13, HAND_SEED(name))
    out.set(name, { item, meta: { src: 'hand', weight: W, dir: HAND_DIR.has(name) } })
  }
  for (const v of out.values()) {
    v.item.reorient?.(true, true)
  }
  return out
}
